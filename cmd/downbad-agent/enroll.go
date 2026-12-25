package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"runtime"
	"strings"
	"time"
)

// The hosted binary has no runtime origin override. CI links a loopback receiver.
var enrollmentOrigin = "https://cockblock.vercel.app"

type approval struct {
	ID, Code, Verifier, State, Install string
}

var (
	machineName     = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$`)
	requestID       = regexp.MustCompile(`^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)
	privateCode     = regexp.MustCompile(`^[A-F0-9]{8}$`)
	verifierPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)
	ticketPattern   = regexp.MustCompile(`^ovi_[A-Za-z0-9_-]{43}$`)
)

type setup struct {
	origin   string
	out      io.Writer
	interval time.Duration
	install  func(string, string) error
	running  func() bool
	open     func(string) error
}

func (s setup) post(ctx context.Context, action string, body map[string]string) (approval, error) {
	var result approval
	data, err := json.Marshal(body)
	if err != nil {
		return result, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.origin+"/v1/authorization/"+action, bytes.NewReader(data))
	if err != nil {
		return result, errors.New("invalid setup address")
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := reportingClient(15 * time.Second).Do(req)
	if err != nil {
		return result, errors.New("cannot confirm enrollment. Check connectivity and Infrastructure before retrying")
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case 200:
	case 403:
		return result, errors.New("enrollment disabled or access changed")
	case 404:
		return result, errors.New("request expired or unavailable. Check Infrastructure before requesting a fresh code")
	case 409:
		return result, errors.New("machine name already exists or workspace limit reached. Check Infrastructure")
	default:
		return result, fmt.Errorf("setup unavailable (HTTP %d)", res.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, 4097))
	if err != nil || len(b) > 4096 || json.Unmarshal(b, &result) != nil {
		return approval{}, errors.New("invalid enrollment response")
	}
	return result, nil
}

func (s setup) connect(ctx context.Context, name string) error {
	if !machineName.MatchString(name) {
		return errors.New("unsupported computer name. Use manual enrollment")
	}
	start, err := s.post(ctx, "start", map[string]string{"client": "machine", "access": "enroll", "name": name, "platform": runtime.GOOS})
	if err != nil {
		return err
	}
	if !requestID.MatchString(start.ID) || !privateCode.MatchString(start.Code) || !verifierPattern.MatchString(start.Verifier) {
		return errors.New("invalid browser request")
	}
	link := s.origin + "/app#developers?request=" + start.ID
	fmt.Fprintf(s.out, "Connect %s (%s) to down bad\\n\\n    VERIFICATION CODE    %s\\n\\nKeep this code private. Enter it only on %s.\\nSelect the workspace and approve installation within five minutes.\\nIf no tab opens, use this link in a trusted browser:\\n%s\\n", name, runtime.GOOS, start.Code, s.origin, link)
	var opened <-chan error
	if s.open != nil {
		fmt.Fprintln(s.out, "Requesting your default browser…")
		done := make(chan error, 1)
		opened = done
		go func() { done <- s.open(link) }()
	}
	fmt.Fprintln(s.out, "Waiting for your browser approval…")
	nextUpdate := time.Now().Add(30 * time.Second)
	poll := map[string]string{"client": "machine", "id": start.ID, "verifier": start.Verifier}
	deadline := time.Now().Add(5 * time.Minute)
	installed := false
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-opened:
			opened = nil
			if err != nil {
				fmt.Fprintln(s.out, "Browser unavailable. Open the link above manually to continue.")
			}
			continue
		case <-time.After(s.interval):
		}
		if !time.Now().Before(deadline) {
			break
		}
		if !time.Now().Before(nextUpdate) {
			phase := "Waiting for browser approval"
			if installed {
				phase = "Checking service and first report"
			}
			fmt.Fprintf(s.out, "%s (%s remaining)…\n", phase, time.Until(deadline).Round(time.Second))
			nextUpdate = time.Now().Add(30 * time.Second)
		}
		result, err := s.post(ctx, "poll", poll)
		if err != nil {
			return err
		}
		if installed {
			if result.State == "reported" && s.running() {
				fmt.Fprintf(s.out, "Connected. Agent running and first report confirmed.\n%s/app#infrastructure\n", s.origin)
				return nil
			}
			if result.State == "waiting" || result.State == "reported" {
				continue
			}
			return errors.New("unexpected status after installation. Check Infrastructure")
		}
		switch result.State {
		case "pending":
			continue
		case "deny":
			return errors.New("request denied. Nothing installed")
		case "install":
			if !ticketPattern.MatchString(result.Install) {
				return errors.New("invalid enrollment ticket")
			}
			fmt.Fprintln(s.out, "Approved. Installing host metrics only.")
			if err = s.install(s.origin, result.Install); err != nil {
				return fmt.Errorf("installation stopped. Check Infrastructure before retrying: %w", err)
			}
			installed = true
			deadline = time.Now().Add(2 * time.Minute)
			fmt.Fprintln(s.out, "Waiting for the first report…")
		default:
			return errors.New("unexpected approval state. Nothing installed")
		}
	}
	if installed {
		return errors.New("installed, confirmation pending. Check Infrastructure before retrying")
	}
	return errors.New("approval timed out. Nothing installed. Run enroll again for a new link and code")
}

func enrollHost() (result error) {
	// Only disposable, loopback-linked test binaries use captured synthetic codes.
	if enrollmentOrigin == "https://cockblock.vercel.app" {
		if !terminal(os.Stdout) || !terminal(os.Stdin) {
			return errors.New("enroll needs a private interactive terminal. Launch visibly without redirecting input or output")
		}
		defer func() {
			if result != nil {
				fmt.Fprintf(os.Stdout, "Setup stopped: %v\nCheck Infrastructure before retrying. Press Enter to close.\n", result)
				var line string
				fmt.Scanln(&line)
			} else {
				time.Sleep(5 * time.Second)
			}
		}()
	}
	fmt.Fprintln(os.Stdout, "Checking this machine before enrollment…")
	if err := preflightHost(); err != nil {
		return err
	}
	name, err := os.Hostname()
	if err != nil {
		return err
	}
	short, _, _ := strings.Cut(name, ".")
	s := setup{enrollmentOrigin, os.Stdout, 3 * time.Second, installHost, hostRunning, openBrowser}
	if os.Getenv("DOWNBAD_NO_BROWSER") == "1" {
		s.open = nil
	}
	return s.connect(context.Background(), short)
}
