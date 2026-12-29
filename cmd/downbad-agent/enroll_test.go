package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const fixtureID = "00000000-0000-4000-8000-000000000001"

var fixtureVerifier = strings.Repeat("v", 43)
var fixtureTicket = "ovi_" + strings.Repeat("t", 43)

func TestDeviceEnrollment(t *testing.T) {
	for _, mode := range []string{"deny", "expired", "redirect", "bad-ticket", "success", "replay", "not-running"} {
		t.Run(mode, func(t *testing.T) {
			var count atomic.Int32
			receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/v1/authorization/start" {
					if mode == "redirect" {
						http.Redirect(w, r, "/invalid", 307)
						return
					}
					json.NewEncoder(w).Encode(approval{ID: fixtureID, Verifier: fixtureVerifier, Code: "ABCDEF12"})
					return
				}
				if r.URL.Path != "/v1/authorization/poll" {
					t.Error("redirect followed")
					w.WriteHeader(400)
					return
				}
				n := count.Add(1)
				reply := approval{State: "pending"}
				if n > 1 {
					switch mode {
					case "deny":
						reply.State = "deny"
					case "expired":
						w.WriteHeader(404)
						return
					case "bad-ticket":
						reply = approval{State: "install", Install: "invalid"}
					default:
						if n == 2 || mode == "replay" {
							reply = approval{State: "install", Install: fixtureTicket}
						} else if n == 3 {
							reply.State = "waiting"
						} else {
							reply.State = "reported"
						}
					}
				}
				json.NewEncoder(w).Encode(reply)
			}))
			defer receiver.Close()
			var output bytes.Buffer
			installs := 0
			opened := make(chan string, 2)
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			s := setup{receiver.URL, &output, time.Millisecond, nil, func(origin, code string) error {
				if code != fixtureTicket || origin != receiver.URL {
					t.Error("wrong install target")
				}
				installs++
				return nil
			}, func() bool {
				if mode == "not-running" {
					cancel()
					return false
				}
				return true
			}, func(link string) error {
				opened <- link
				return fmt.Errorf("private error %s", fixtureVerifier)
			}, false, ""}
			if s.connect(ctx, "bad/name") == nil {
				t.Fatal("invalid hostname accepted")
			}
			err := s.connect(ctx, "fixture")
			if mode == "redirect" {
				if len(opened) != 0 || output.Len() != 0 {
					t.Fatal("invalid response opened browser")
				}
			} else {
				select {
				case link := <-opened:
					if link != receiver.URL+"/connect#request="+fixtureID || len(opened) != 0 || !strings.Contains(output.String(), "\nABCDEF12\n") || !strings.Contains(output.String(), link) {
						t.Fatal("unsafe launch or missing fallback")
					}
				case <-time.After(time.Second):
					t.Fatal("missing browser request")
				}
				if mode == "success" && !strings.Contains(output.String(), "Browser unavailable") {
					t.Fatal("no manual guidance")
				}
			}
			if (err == nil) != (mode == "success") || strings.Contains(output.String(), fixtureVerifier) || strings.Contains(output.String(), fixtureTicket) {
				t.Fatal("incorrect outcome or credential exposure")
			}
			if mode == "success" || mode == "not-running" || mode == "replay" {
				if installs != 1 {
					t.Fatal("install count", installs)
				}
			} else if installs != 0 {
				t.Fatal("unapproved install")
			}
		})
	}
}

func TestRedirectedEnrollment(t *testing.T) {
	t.Setenv("DOWNBAD_NO_BROWSER", "1")
	input, output, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	defer output.Close()
	old := os.Stdin
	os.Stdin = input
	defer func() { os.Stdin = old }()
	if err := enrollHost(); err == nil || !strings.Contains(err.Error(), "private interactive terminal") {
		t.Fatal("redirected launch should stop before contacting the service")
	}
}

// Only run on disposable GitHub runners. Never install a service in a contributor's session.
func TestHostedMachine(t *testing.T) {
	if os.Getenv("GITHUB_ACTIONS") != "true" || os.Getenv("DOWNBAD_CLEAN_HOST") != "github-hosted" {
		t.Skip("requires a disposable hosted runner")
	}
	if err := preflightHost(); err != nil {
		t.Fatal(err)
	}
	var claims, requests, reports, attempts, visits, polls, port atomic.Int32
	var proofOK, runningOK, manualStarted, refuse atomic.Bool
	var failOnce, recovered atomic.Bool
	var host hostedReceiver
	host.last.Store(&policy{})
	host.status.Store(&updateState{})
	var challenge atomic.Value
	profile := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 9*time.Minute)
	defer cancel()
	token := "ova_" + strings.Repeat("r", 43)
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" && r.URL.Path == "/connect" && r.URL.RawQuery == "" {
			visits.Add(1)
			w.Header().Set("Content-Type", "text/html")
			w.Header().Set("Cache-Control", "no-store")
			fmt.Fprintf(w, `<!doctype html><title>Disposable pninefive browser test</title>
<script type="module">
if (location.hash === "#request=%s") {
 const response = await fetch("http://127.0.0.1:%d/connect/%s", {
  method:"POST", headers:{"X-Downbad-Connect":"1"}, credentials:"omit",redirect:"error"
 });
 if (response.ok) await fetch("/fixture-check", {method:"POST",body:await response.text()});
}
</script>`, fixtureID, port.Load(), fixtureID)
			return
		}
		if r.URL.Path == "/v1/agent/updates" && r.Header.Get("Authorization") == "Bearer "+token {
			if r.Method == "GET" {
				json.NewEncoder(w).Encode(host.last.Load())
				return
			}
			var state updateState
			if r.Method != "POST" || json.NewDecoder(r.Body).Decode(&state) != nil {
				w.WriteHeader(400)
				return
			}
			host.status.Store(&state)
			w.WriteHeader(204)
			return
		}
		if r.Method != "POST" {
			w.WriteHeader(405)
			return
		}
		switch r.URL.Path {
		case "/fixture-check":
			var reply struct{ Proof string }
			if json.NewDecoder(r.Body).Decode(&reply) != nil || !verifierPattern.MatchString(reply.Proof) {
				w.WriteHeader(400)
				return
			}
			digest := sha256.Sum256([]byte(reply.Proof))
			if base64.RawURLEncoding.EncodeToString(digest[:]) != challenge.Load() {
				w.WriteHeader(403)
				return
			}
			proofOK.Store(true)
			w.WriteHeader(204)
		case "/v1/authorization/start":
			if refuse.Load() {
				w.WriteHeader(409)
				return
			}
			var body struct {
				Client, Platform, Access, Name, Challenge, MonitorTarget string
				Port                                                     int32
			}
			if json.NewDecoder(r.Body).Decode(&body) != nil || body.MonitorTarget != fixtureTarget || body.Client != "machine" || body.Platform != runtime.GOOS || body.Access != "enroll" || body.Name == "" || body.Port < 1024 || body.Port > 65535 || !verifierPattern.MatchString(body.Challenge) {
				w.WriteHeader(400)
				return
			}
			requests.Add(1)
			port.Store(body.Port)
			challenge.Store(body.Challenge)
			json.NewEncoder(w).Encode(approval{ID: fixtureID, Verifier: fixtureVerifier, Code: "ABCDEF12", Desktop: true, MonitorTarget: fixtureTarget})
		case "/v1/authorization/poll":
			var body map[string]string
			if json.NewDecoder(r.Body).Decode(&body) != nil || body["monitorTarget"] != "" || body["id"] != fixtureID || body["verifier"] != fixtureVerifier {
				w.WriteHeader(404)
				return
			}
			reply := approval{State: "waiting"}
			// Do not simulate workspace approval until browser JS has actually
			// completed CORS with the installed executable on a different port.
			if !proofOK.Load() {
				n := polls.Add(1)
				if n >= 24 {
					t.Error("loopback browser proof not received")
					w.WriteHeader(410)
					return
				}
				if n == 12 && runtime.GOOS == "darwin" {
					// Test a fresh profile if first-launch dialogs block Safari.
					manualStarted.Store(true)
					app := "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
					link := "http://" + r.Host + "/connect#request=" + fixtureID
					go func() {
						_ = exec.CommandContext(ctx, app, "--headless", "--no-first-run", "--user-data-dir="+profile, link).Run()
					}()
				}
				reply.State = "pending"
			} else if claims.Load() == 0 {
				reply = approval{State: "install", Install: fixtureTicket}
			} else if body["progress"] == "running" {
				runningOK.Store(true)
				if reports.Load() > 0 {
					reply.State = "reported"
				}
			}
			json.NewEncoder(w).Encode(reply)
		case "/v1/agent/claim":
			if r.Header.Get("Authorization") != "Bearer "+fixtureTicket || claims.Add(1) != 1 {
				w.WriteHeader(401)
				return
			}
			fmt.Fprint(w, token)
		case "/v1/agent/report":
			attempts.Add(1)
			var data sample
			if r.Header.Get("Authorization") != "Bearer "+token || json.NewDecoder(r.Body).Decode(&data) != nil || data.Memory == 0 || data.Cores == 0 || data.OS != runtime.GOOS {
				w.WriteHeader(400)
				return
			}
			if failOnce.Swap(false) {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			if !host.acceptReport(r.Header.Get("Downbad-Agent")) {
				t.Error("unexpected agent metadata")
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			reports.Add(1)
			w.Header().Set("Pninefive-Interfaces", "1")
			if len(data.Interfaces) == 2 {
				a, b := data.Interfaces[0], data.Interfaces[1]
				if a.Slot == 1 && a.Capacity == 1e9 && a.State == "ok" && a.RX != nil && a.TX != nil && b.Slot == 2 && b.State == "missing" && b.RX == nil && b.TX == nil {
					recovered.Store(true)
				}
			}
			w.WriteHeader(204)
		default:
			w.WriteHeader(404)
		}
	}))
	defer receiver.Close()
	file := filepath.Join(t.TempDir(), "downbad-agent")
	if runtime.GOOS == "windows" {
		file += ".exe"
	}
	build := exec.Command("go", "build", "-buildvcs=false", "-trimpath", "-ldflags", "-s -w -X main.enrollmentOrigin="+receiver.URL, "-o", file, ".")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, out)
	}
	launch := func() *exec.Cmd {
		if runtime.GOOS == "windows" {
			c := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-ExecutionPolicy", "Restricted", "-Command", `if ((Get-ExecutionPolicy) -ne 'Restricted') {exit 90}; & $env:FIXTURE_EXE enroll; exit $LASTEXITCODE`)
			c.Env = append(os.Environ(), "FIXTURE_EXE="+file, enrollmentTarget+"="+fixtureTarget)
			return c
		}
		c := exec.CommandContext(ctx, file, "enroll")
		c.Env = append(os.Environ(), enrollmentTarget+"="+fixtureTarget)
		return c
	}
	if runtime.GOOS == "windows" {
		// Hosted Windows runs elevated. Use the documented minimized launch and
		// a local refusal before retrying the same executable in the foreground.
		refuse.Store(true)
		logs := t.TempDir()
		c := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-ExecutionPolicy", "Restricted", "-Command", `$p=Start-Process -FilePath $env:FIXTURE_EXE -ArgumentList enroll -WindowStyle Minimized -Wait -PassThru; exit $p.ExitCode`)
		c.Env = append(os.Environ(), "FIXTURE_EXE="+file, "TEMP="+logs, "TMP="+logs)
		if c.Run() == nil || hostRunning() {
			t.Fatal("refusal was ignored")
		}
		files, _ := filepath.Glob(filepath.Join(logs, "downbad-setup-*.txt"))
		if len(files) != 1 {
			t.Fatal("missing minimized setup summary")
		}
		contents, _ := os.ReadFile(files[0])
		if !bytes.Contains(contents, []byte("Registration refused")) || bytes.Contains(contents, []byte(fixtureTicket)) {
			t.Fatal("invalid diagnostic")
		}
		t.Log("minimized registration refusal surfaced safely, retrying")
		refuse.Store(false)
	}
	out, err := launch().CombinedOutput()
	if err != nil || reports.Load() == 0 || !hostRunning() || !bytes.Contains(out, []byte("first report confirmed")) {
		t.Logf("report attempts=%d running=%t", attempts.Load(), hostRunning())
		if runtime.GOOS == "darwin" {
			output, _ := exec.Command("/bin/launchctl", "print", fmt.Sprintf("gui/%d/dev.shadylabs.downbad", os.Getuid())).Output()
			for _, line := range strings.Split(string(output), "\n") {
				line = strings.TrimSpace(line)
				if strings.HasPrefix(line, "pid = ") {
					state, _ := exec.Command("ps", "-p", strings.TrimPrefix(line, "pid = "), "-o", "state=,etime=,time=,comm=").Output()
					t.Log("agent process", string(state))
				}
				if strings.HasPrefix(line, "state =") || strings.HasPrefix(line, "last exit") || strings.HasPrefix(line, "runs =") || strings.HasPrefix(line, "last terminating") {
					t.Log(line)
				}
			}
		}
		t.Fatalf("host install: %v claims=%d reports=%d", err, claims.Load(), reports.Load())
	}
	for _, sensitive := range []string{"ABCDEF12", fixtureID, fixtureTicket, fixtureVerifier, token, fixtureTarget} {
		if bytes.Contains(out, []byte(sensitive)) {
			t.Fatal("redirected output disclosed enrollment details")
		}
	}
	if visits.Load() == 0 || !proofOK.Load() || !runningOK.Load() {
		t.Fatal("missing desktop enrollment evidence")
	}
	t.Logf("browser page requests=%d, manual Chrome fallback=%t, verified loopback proof and running service", visits.Load(), manualStarted.Load())
	if err := launch().Run(); err == nil || claims.Load() != 1 || requests.Load() != 1 {
		t.Error("repeat enrollment was not blocked")
	}
	if !host.status.Load().Managed {
		t.Fatal("host update scheduler did not register")
	}
	// Exercise actual service replacement and recovery on disposable runners.
	// Use this runner's build and receiver. The public release is never contacted.
	func() {
		h, e := platformUpdateHost(false)
		if e != nil {
			t.Fatal(e)
		}
		unlock, e := lockUpdates(filepath.Join(h.dir, "lock"))
		if e != nil {
			t.Fatal(e)
		}
		defer unlock()
		j, e := h.journal()
		if e != nil || !j.Managed || j.Current != agentVersion {
			t.Fatal("missing managed journal")
		}
		candidate, e := readExecutable(file)
		if e != nil {
			t.Fatal(e)
		}
		live := func(previous int32) bool {
			for deadline := time.Now().Add(80 * time.Second); time.Now().Before(deadline); time.Sleep(time.Second) {
				if h.running() && reports.Load() > previous {
					return true
				}
			}
			return false
		}
		before := reports.Load()
		rejected := false
		e = h.swap(j, "v900.0.1", candidate, func() bool { rejected = true; return false })
		if !rejected || e == nil || j.Failed != "v900.0.1" || j.Pending != "" || !live(before) {
			t.Fatalf("local rollback failed: %v, rejected=%v", e, rejected)
		}
		before = reports.Load()
		if e = h.swap(j, agentVersion, candidate, func() bool { return live(before) }); e != nil || j.Pending != "" || j.Failed != "" {
			t.Fatalf("local activation failed: %v", e)
		}
		origin, credential, e := h.connect()
		if e != nil || origin != receiver.URL || credential != token || claims.Load() != 1 {
			t.Fatal("enrollment changed")
		}
		t.Log("scheduler, forced health rejection, restoration, activation and fresh reporting passed")
		checkHostedNetwork(t, h, &failOnce, &recovered)
		if claims.Load() != 1 {
			t.Fatal("reconnect attempted a second enrollment")
		}
	}()
	if strings.HasPrefix(os.Getenv("GITHUB_HEAD_REF"), "test/published-migration") || os.Getenv("DOWNBAD_VERIFY_PUBLISHED_MIGRATION") == "1" {
		t.Run("PublishedMigration", func(t *testing.T) {
			host.verifyPublishedMigration(t, file, receiver.URL, token)
			if claims.Load() != 1 || requests.Load() != 1 {
				t.Error("migration attempted another enrollment")
			}
		})
	}
	var remove *exec.Cmd
	if runtime.GOOS == "linux" {
		if err := exec.Command(file, "updates", "disable").Run(); err != nil {
			t.Error("disable updates:", err)
		}
		remove = exec.Command("docker", "rm", "-f", "overline-agent")
	} else {
		remove = exec.Command(file, "uninstall")
	}
	if err = remove.Run(); err != nil || hostRunning() {
		t.Fatalf("cleanup failed %v", err)
	}
	t.Log("native install, local service, authenticated first report, duplicate prevention and cleanup passed", runtime.GOOS)
}

// Only reached from the isolated, hosted service fixture with a loopback receiver.
func checkHostedNetwork(t *testing.T, h updateHost, failOnce, recovered *atomic.Bool) {
	t.Helper()
	dir := filepath.Dir(h.dir)
	if runtime.GOOS == "linux" {
		dir = filepath.Join(dir, "services")
	}
	path := filepath.Join(dir, "interfaces")
	devices, err := net.Interfaces()
	if err != nil {
		t.Fatal("cannot select a disposable interface")
	}
	name := ""
	for _, n := range devices {
		if n.Flags&net.FlagUp != 0 && n.Flags&net.FlagLoopback == 0 && len(n.HardwareAddr) > 0 {
			name = n.Name
			break
		}
	}
	if name == "" {
		t.Fatal("no disposable adapter")
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		t.Fatal("cannot create local fixture")
	}
	defer os.Remove(path)
	_, err = fmt.Fprintf(f, "1 1Gbps %s\n2 - pninefive-no-such-fixture\n", name)
	if closeErr := f.Close(); err != nil || closeErr != nil {
		t.Fatal("cannot write local fixture")
	}
	if runtime.GOOS == "linux" && os.Chmod(path, 0644) != nil {
		t.Fatal("Docker mount permissions")
	}
	if runtime.GOOS == "windows" {
		query := `$s = Get-CimInstance Win32_Service -Filter "Name='DownBadAgent'"
if ($s.State -ne 'Running' -or $s.StartMode -ne 'Auto' -or $s.StartName -ne 'NT AUTHORITY\LocalService' -or (Get-Process -Id $s.ProcessId).SessionId -ne 0) {exit 1}`
		if exec.Command("powershell.exe", "-NoProfile", "-Command", query).Run() != nil {
			t.Fatal("expected automatic LocalService in session zero")
		}
		if h.stop() != nil || h.running() || h.start() != nil || !h.running() {
			t.Fatal("SCM stop and restart failed")
		}
		t.Log("LocalService automatic start policy, session zero, stop and restart passed. No sign-out or reboot simulated.")
	}
	failOnce.Store(true)
	for deadline := time.Now().Add(125 * time.Second); time.Now().Before(deadline); time.Sleep(time.Second) {
		if !failOnce.Load() && recovered.Load() && h.running() {
			t.Log("temporary receiver failure, reconnect, active counters and missing adapter passed")
			return
		}
	}
	t.Fatal("no selected interface data after reconnect")
}

func TestReadableApproval(t *testing.T) {
	for _, shortcut := range []bool{false, true} {
		var out bytes.Buffer
		link := "https://example.org/connect#request=" + fixtureID
		showApproval(&out, "fixture", "https://example.org", "ABCDEF12", link, shortcut)
		text := out.String()
		if !strings.Contains(text, "pninefive  /  fixture") {
			t.Error("expected the product and host in the approval header")
		}
		if strings.Contains(text, "\\n") || !strings.Contains(text, "\nABCDEF12\n") || !strings.Contains(text, "\n"+link+"\n") || strings.Contains(text, "Press C") != shortcut || strings.Count(text, "ABCDEF12") != 1 {
			t.Error("expected standalone code and URL")
		}
	}
}

func TestCopyOnlyCode(t *testing.T) {
	var out bytes.Buffer
	var copied []string
	write := func(s string) error { copied = append(copied, s); return nil }
	copyVerificationCode(&out, "ABCDEF12", write)
	if !strings.Contains(out.String(), "Code copied") {
		t.Fatal("no confirmation")
	}
	for _, invalid := range []string{fixtureTicket, fixtureVerifier, "ABCDEF12\n", "https://example.org"} {
		copyVerificationCode(&out, invalid, write)
	}
	if len(copied) != 1 || copied[0] != "ABCDEF12" {
		t.Fatal("unexpected clipboard contents")
	}
	out.Reset()
	copyVerificationCode(&out, "ABCDEF12", func(string) error { return fmt.Errorf("ABCDEF12") })
	if !strings.Contains(out.String(), "Copy unavailable") || strings.Contains(out.String(), "ABCDEF12") {
		t.Fatal("unsafe clipboard error")
	}
}
