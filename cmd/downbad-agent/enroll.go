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
	"strconv"
	"strings"
	"time"

	"github.com/shady-labs/downbad-agent/internal/monitortarget"
)

// The hosted binary has no runtime origin override. CI links a loopback receiver.
var enrollmentOrigin = "https://pninefive.xyz"

type approval struct {
	MonitorTarget                                       string `json:"monitorTarget,omitempty"`
	ID, Code, Verifier, State, Install, EnrollmentState string
	Desktop                                             bool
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
	origin        string
	out           io.Writer
	interval      time.Duration
	inspect       func() installResidue
	install       func(string, string) error
	running       func() bool
	open          func(string) error
	unattended    bool
	monitorTarget string
}

type pollUnavailable struct{ after time.Duration }

func (*pollUnavailable) Error() string {
	return "polling interrupted. Check Infrastructure before retrying"
}

func retryDelay(value string, now time.Time) time.Duration {
	if seconds, err := strconv.ParseUint(value, 10, 64); err == nil {
		return time.Duration(min(seconds, 300)) * time.Second
	}
	if date, err := http.ParseTime(value); err == nil {
		return max(0, date.Sub(now))
	}
	return 0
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
		if action == "poll" {
			return result, &pollUnavailable{}
		}
		return result, errors.New("cannot confirm enrollment. Check connectivity and Infrastructure before retrying")
	}
	defer res.Body.Close()
	if action == "poll" {
		switch res.StatusCode {
		case 408, 429, 500, 502, 503, 504:
			return result, &pollUnavailable{retryDelay(res.Header.Get("Retry-After"), time.Now())}
		}
	}
	switch res.StatusCode {
	case 200:
	case 400:
		return result, errBadRequest
	case 403:
		return result, errors.New("enrollment disabled or access changed")
	case 404, 410:
		return result, errors.New("request expired or unavailable. Check Infrastructure before requesting a fresh code")
	case 409:
		return result, errors.New("registration refused. Check the existing server and workspace limit in Infrastructure before retrying")
	default:
		return result, fmt.Errorf("setup unavailable (HTTP %d)", res.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, 4097))
	if err != nil && action == "poll" {
		return result, &pollUnavailable{}
	}
	if err != nil || len(b) > 4096 || json.Unmarshal(b, &result) != nil {
		return approval{}, errors.New("invalid enrollment response")
	}
	return result, nil
}

func showApproval(out io.Writer, name, origin, code, link string, shortcut bool) {
	fmt.Fprintf(out, "\npninefive  /  %s (%s)\n\n", name, runtime.GOOS)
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

type enrollmentSession struct {
	setup
	desktop   *desktopProof
	start     approval
	poll      map[string]any
	deadline  time.Time
	installed bool
}

func (s setup) connect(ctx context.Context, name string) error {
	if !machineName.MatchString(name) {
		return errors.New("unsupported computer name. Use manual enrollment")
	}
	session := enrollmentSession{setup: s}
	if s.open != nil {
		session.desktop, _ = newDesktopProof()
		defer session.desktop.close()
	}
	link, err := session.begin(ctx, name)
	if err != nil {
		return err
	}
	if s.monitorTarget != "" {
		fmt.Fprintln(s.out, "Verify the exact uptime target and server together in your browser before approving.")
	}
	var shortcut <-chan time.Time
	if !s.unattended && runtime.GOOS == "windows" && s.out == os.Stdout && terminal(os.Stdin) && terminal(os.Stdout) {
		keys := time.NewTicker(100 * time.Millisecond)
		defer keys.Stop()
		shortcut = keys.C
	}
	if !s.unattended {
		showApproval(s.out, name, approvalOrigin(s.origin), session.start.Code, link, shortcut != nil)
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
	return session.wait(ctx, opened, shortcut)
}

func (s *enrollmentSession) begin(ctx context.Context, name string) (string, error) {
	body := map[string]any{"client": "machine", "access": "enroll", "name": name, "platform": runtime.GOOS}
	if s.monitorTarget != "" {
		body["monitorTarget"] = s.monitorTarget
	}
	desktop := s.desktop
	if desktop != nil {
		body["port"] = desktop.listener.Addr().(*net.TCPAddr).Port
		body["challenge"] = desktop.challenge()
	}
	if s.unattended && desktop == nil {
		return "", errTerminal
	}
	s.deadline = time.Now().Add(5 * time.Minute)
	start, err := s.post(ctx, "start", body)
	// Old servers reject unknown fields before creating a request. Never
	// repeat a start after a timeout, redirect or ambiguous server failure.
	legacy := s.monitorTarget == "" && desktop != nil && errors.Is(err, errBadRequest)
	if legacy {
		desktop.close()
		if s.unattended {
			return "", errTerminal
		}
		delete(body, "port")
		delete(body, "challenge")
		start, err = s.post(ctx, "start", body)
	}
	if err != nil {
		return "", err
	}
	if start.MonitorTarget != s.monitorTarget {
		return "", errors.New("the server did not confirm this monitoring plan. Nothing installed")
	}
	if !requestID.MatchString(start.ID) || !privateCode.MatchString(start.Code) || !verifierPattern.MatchString(start.Verifier) {
		return "", errors.New("invalid browser request")
	}
	browserOrigin := approvalOrigin(s.origin)
	link := browserOrigin + "/connect#request=" + start.ID
	if legacy {
		link = browserOrigin + "/app#developers?request=" + start.ID
	}
	if start.Desktop {
		if desktop == nil || legacy {
			return "", errors.New("unexpected desktop enrollment")
		}
		desktop.serve(browserOrigin, start.ID)
	} else {
		desktop.close()
		if s.unattended {
			return "", errTerminal
		}
	}
	s.start = start
	s.poll = map[string]any{"client": "machine", "id": start.ID, "verifier": start.Verifier}
	return link, nil
}

func (s *enrollmentSession) wait(ctx context.Context, opened <-chan error, shortcut <-chan time.Time) error {
	fmt.Fprintln(s.out, "Waiting for your browser approval…")
	nextUpdate := time.Now().Add(30 * time.Second)
	failures := 0
	pollTimer := time.NewTimer(min(s.interval, time.Until(s.deadline)))
	defer pollTimer.Stop()
	for time.Now().Before(s.deadline) {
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
				copyVerificationCode(s.out, s.start.Code, copyCode)
			}
			continue
		case <-pollTimer.C:
		}
		if !time.Now().Before(s.deadline) {
			break
		}
		if !time.Now().Before(nextUpdate) {
			phase := "Waiting for browser approval"
			if s.installed {
				phase = "Checking service and first report"
			}
			fmt.Fprintf(s.out, "%s (%s remaining)…\n", phase, time.Until(s.deadline).Round(time.Second))
			nextUpdate = time.Now().Add(30 * time.Second)
		}
		if s.installed && s.start.Desktop && s.running() {
			s.poll["progress"] = "running"
		}
		request, cancel := context.WithDeadline(ctx, s.deadline)
		result, err := s.post(request, "poll", s.poll)
		cancel()
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if !time.Now().Before(s.deadline) {
			break
		}
		if err != nil {
			var unavailable *pollUnavailable
			if !errors.As(err, &unavailable) {
				return err
			}
			failures++
			delay := max(unavailable.after, min(15*time.Second, s.interval<<min(failures, 4)))
			if delay >= time.Until(s.deadline) {
				return unavailable
			}
			fmt.Fprintf(s.out, "Polling interrupted. Retrying in %s without restarting setup.\n", delay)
			pollTimer.Reset(delay)
			continue
		}
		failures = 0
		pollTimer.Reset(min(s.interval, time.Until(s.deadline)))
		done, err := s.advance(ctx, result)
		if done || err != nil {
			return err
		}
		if s.installed {
			shortcut = nil
		}
	}
	if s.installed {
		return errors.New("installed, first report or service confirmation missing. Inspect the existing service in Infrastructure")
	}
	return errors.New("approval timed out. Nothing installed. Run enroll again for a new link and code")
}

// Once installed, no response can trigger a second installation.
func (s *enrollmentSession) advance(ctx context.Context, result approval) (bool, error) {
	if result.EnrollmentState == "expired" || result.State == "expired" {
		return false, errors.New("request expired. Check Infrastructure before starting again")
	}
	if s.installed {
		if result.State == "failed" {
			return false, errors.New("installation failed. Check Infrastructure and local service status")
		}
		if result.State == "reported" && s.running() {
			fmt.Fprintf(s.out, "Connected. Agent running and first report confirmed.\n%s/app#infrastructure\n", s.origin)
			if s.monitorTarget != "" {
				fmt.Fprintln(s.out, "Check your browser for the linked monitor and first uptime result.")
			}
			return true, nil
		}
		if result.State == "waiting" || result.State == "reported" {
			return false, nil
		}
		return false, errors.New("unexpected status after installation. Check Infrastructure")
	}

	switch result.State {
	case "pending":
		return false, nil
	case "deny":
		return false, errors.New("request denied. Nothing installed")
	case "waiting", "unclaimed":
		return false, errors.New("install reply missing. Check the machine and workspace in Infrastructure. Only recover a confirmed unclaimed server after expiry")
	case "install":
		return false, s.installApproved(ctx, result.Install)
	default:
		return false, errors.New("unexpected approval state. Nothing installed")
	}
}

func (s *enrollmentSession) installApproved(ctx context.Context, ticket string) error {
	s.desktop.close()
	if !ticketPattern.MatchString(ticket) {
		return errors.New("invalid enrollment ticket")
	}
	fmt.Fprintln(s.out, "Approved. Installing the host metrics agent.")
	if err := s.install(s.origin, ticket); err != nil {
		if s.start.Desktop {
			s.poll["progress"] = "failed"
			notify, cancel := context.WithTimeout(ctx, 4*time.Second)
			_, _ = s.post(notify, "poll", s.poll)
			cancel()
		}
		if s.inspect != nil {
			return installationFailure(s.inspect())
		}
		return installUnknown
	}
	s.installed = true
	s.deadline = time.Now().Add(2 * time.Minute)
	fmt.Fprintln(s.out, "Waiting for the first report…")
	return nil
}

func enrollHost() (result error) {
	interactive := terminal(os.Stdout) && terminal(os.Stdin)
	browser := os.Getenv("DOWNBAD_NO_BROWSER") != "1" && desktopAvailable()
	if runtime.GOOS == "windows" {
		defer func() {
			if result != nil {
				notifySetupFailure(result, interactive)
			}
		}()
	}
	if !interactive && !browser {
		return errTerminal
	}
	if interactive && runtime.GOOS != "windows" {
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
	target, err := monitortarget.Take()
	if err != nil {
		return err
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
	s := setup{monitorTarget: target, origin: enrollmentOrigin, out: os.Stdout, interval: 3 * time.Second, inspect: installedRemnants, install: installHost, running: hostRunning, open: openBrowser, unattended: !interactive}
	if !browser {
		s.open = nil
	}
	if err := s.connect(context.Background(), short); err != nil {
		return err
	}
	setupUpdates()
	return nil
}
