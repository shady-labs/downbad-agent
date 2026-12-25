package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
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
	Desktop                            bool
}

var (
	errTerminal     = errors.New("use a private interactive terminal to run enroll again with a fallback code")
	errBadRequest   = errors.New("unsupported enrollment request")
	machineName     = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$`)
	requestID       = regexp.MustCompile(`^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)
	privateCode     = regexp.MustCompile(`^[A-F0-9]{8}$`)
	verifierPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)
	ticketPattern   = regexp.MustCompile(`^ovi_[A-Za-z0-9_-]{43}$`)
)

type setup struct {
	origin     string
	out        io.Writer
	interval   time.Duration
	install    func(string, string) error
	running    func() bool
	open       func(string) error
	unattended bool
}

func (s setup) post(ctx context.Context, action string, body map[string]any) (approval, error) {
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
	case 400:
		return result, errBadRequest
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

func showApproval(out io.Writer, name, origin, code, link string, shortcut bool) {
	fmt.Fprintf(out, "\ndown bad  /  %s (%s)\n\n", name, runtime.GOOS)
	fmt.Fprintln(out, "Choose a workspace in your browser and connect this machine.")
	fmt.Fprintln(out, "Fallback code (only if requested)")
	fmt.Fprintf(out, "%s\n\n", code)
	if shortcut {
		fmt.Fprintln(out, "Press C to copy the code. Paste in your browser with Ctrl+V.")
	}
	fmt.Fprintf(out, "Enter it only at %s within 5 minutes.\n", origin)

	fmt.Fprintln(out, "Keep this code private and out of chat.")
	fmt.Fprintln(out, "\nNo browser tab? Open this link on a trusted device:")
	fmt.Fprintln(out, link)
	fmt.Fprintln(out)
}

func copyVerificationCode(out io.Writer, code string, copyText func(string) error) {
	if !privateCode.MatchString(code) || copyText(code) != nil {
		fmt.Fprintln(out, "Copy unavailable. Type the eight characters into the browser.")
		return
	}
	fmt.Fprintln(out, "Code copied. Paste with Ctrl+V in the approval field.")
}

// Passkeys and workspace sessions live on the canonical dashboard. Open
// that origin directly and trust only it for the local browser exchange.
// CI uses one ephemeral origin for its isolated dashboard and API.
func approvalOrigin(api string) string {
	if api == "https://cockblock.vercel.app" {
		return "https://overline-pilot.vercel.app"
	}
	return api
}

func (s setup) connect(ctx context.Context, name string) error {
	if !machineName.MatchString(name) {
		return errors.New("unsupported computer name. Use manual enrollment")
	}
	body := map[string]any{"client": "machine", "access": "enroll", "name": name, "platform": runtime.GOOS}
	var desktop *desktopProof
	if s.open != nil {
		desktop, _ = newDesktopProof()
		if desktop != nil {
			defer desktop.close()
			body["port"] = desktop.listener.Addr().(*net.TCPAddr).Port
			body["challenge"] = desktop.challenge()
		}
	}
	if s.unattended && desktop == nil {
		return errTerminal
	}
	start, err := s.post(ctx, "start", body)
	// Old servers reject unknown fields before creating a request. Never
	// repeat a start after a timeout, redirect or ambiguous server failure.
	legacy := desktop != nil && errors.Is(err, errBadRequest)
	if legacy {
		desktop.close()
		if s.unattended {
			return errTerminal
		}
		delete(body, "port")
		delete(body, "challenge")
		start, err = s.post(ctx, "start", body)
	}
	if err != nil {
		return err
	}
	if !requestID.MatchString(start.ID) || !privateCode.MatchString(start.Code) || !verifierPattern.MatchString(start.Verifier) {
		return errors.New("invalid browser request")
	}
	browserOrigin := approvalOrigin(s.origin)
	link := browserOrigin + "/connect#request=" + start.ID
	if legacy {
		link = browserOrigin + "/app#developers?request=" + start.ID
	}
	if start.Desktop {
		if desktop == nil || legacy {
			return errors.New("unexpected desktop enrollment")
		}
		desktop.serve(browserOrigin, start.ID)
	} else {
		desktop.close()
		if s.unattended {
			return errTerminal
		}
	}
	var shortcut <-chan time.Time
	if !s.unattended && runtime.GOOS == "windows" && s.out == os.Stdout && terminal(os.Stdin) && terminal(os.Stdout) {
		keys := time.NewTicker(100 * time.Millisecond)
		defer keys.Stop()
		shortcut = keys.C
	}
	if !s.unattended {
		showApproval(s.out, name, browserOrigin, start.Code, link, shortcut != nil)
	} else {
		fmt.Fprintln(s.out, "Choose the workspace in your browser. If prompted for a code, cancel and retry in a private terminal.")
	}
	var opened <-chan error
	if s.open != nil {
		fmt.Fprintln(s.out, "Opening your browser…")
		done := make(chan error, 1)
		opened = done
		go func() { done <- s.open(link) }()
	}
	fmt.Fprintln(s.out, "Waiting for your browser approval…")
	nextUpdate := time.Now().Add(30 * time.Second)
	poll := map[string]any{"client": "machine", "id": start.ID, "verifier": start.Verifier}
	deadline := time.Now().Add(5 * time.Minute)
	installed := false
	pollTimer := time.NewTimer(s.interval)
	defer pollTimer.Stop()
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-opened:
			opened = nil
			if err != nil {
				if s.unattended {
					return errTerminal
				}
				fmt.Fprintln(s.out, "Browser unavailable. Open the link above manually to continue.")
			}
			continue
		case <-shortcut:
			if copyRequested() {
				copyVerificationCode(s.out, start.Code, copyCode)
			}
			continue
		case <-pollTimer.C:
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
		if installed && start.Desktop && s.running() {
			poll["progress"] = "running"
		}
		result, err := s.post(ctx, "poll", poll)
		if err != nil {
			return err
		}
		pollTimer.Reset(s.interval)
		if installed {
			if result.State == "failed" {
				return errors.New("installation failed. Check Infrastructure and local service status")
			}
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
			desktop.close()
			shortcut = nil
			if !ticketPattern.MatchString(result.Install) {
				return errors.New("invalid enrollment ticket")
			}
			fmt.Fprintln(s.out, "Approved. Installing host metrics only.")
			if err = s.install(s.origin, result.Install); err != nil {
				if start.Desktop {
					poll["progress"] = "failed"
					notify, cancel := context.WithTimeout(ctx, 4*time.Second)
					_, _ = s.post(notify, "poll", poll)
					cancel()
				}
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
	interactive := terminal(os.Stdout) && terminal(os.Stdin)
	browser := os.Getenv("DOWNBAD_NO_BROWSER") != "1" && desktopAvailable()
	if !interactive && !browser {
		return errTerminal
	}
	if interactive {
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
	s := setup{origin: enrollmentOrigin, out: os.Stdout, interval: 3 * time.Second, install: installHost, running: hostRunning, open: openBrowser, unattended: !interactive}
	if !browser {
		s.open = nil
	}
	return s.connect(context.Background(), short)
}
