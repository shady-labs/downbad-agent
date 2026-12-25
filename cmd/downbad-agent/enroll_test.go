package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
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
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			s := setup{receiver.URL, &output, time.Millisecond, func(origin, code string) error {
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
			}}
			if s.connect(ctx, "bad/name") == nil {
				t.Fatal("invalid hostname accepted")
			}
			err := s.connect(ctx, "fixture")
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

// Only run on disposable GitHub runners. Never install a service in a contributor's session.
func TestHostedMachine(t *testing.T) {
	if os.Getenv("GITHUB_ACTIONS") != "true" || os.Getenv("DOWNBAD_CLEAN_HOST") != "github-hosted" {
		t.Skip("requires a disposable hosted runner")
	}
	if err := preflightHost(); err != nil {
		t.Fatal(err)
	}
	var claims, requests, reports, attempts atomic.Int32
	token := "ova_" + strings.Repeat("r", 43)
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			w.WriteHeader(405)
			return
		}
		switch r.URL.Path {
		case "/v1/authorization/start":
			var body map[string]string
			if json.NewDecoder(r.Body).Decode(&body) != nil || body["client"] != "machine" || body["platform"] != runtime.GOOS || body["access"] != "enroll" || body["name"] == "" {
				w.WriteHeader(400)
				return
			}
			requests.Add(1)
			json.NewEncoder(w).Encode(approval{ID: fixtureID, Verifier: fixtureVerifier, Code: "ABCDEF12"})
		case "/v1/authorization/poll":
			var body map[string]string
			if json.NewDecoder(r.Body).Decode(&body) != nil || body["id"] != fixtureID || body["verifier"] != fixtureVerifier {
				w.WriteHeader(404)
				return
			}
			reply := approval{State: "waiting"}
			if claims.Load() == 0 {
				reply = approval{State: "install", Install: fixtureTicket}
			} else if reports.Load() > 0 {
				reply.State = "reported"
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
			reports.Add(1)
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
	ctx, cancel := context.WithTimeout(context.Background(), 9*time.Minute)
	defer cancel()
	launch := func() *exec.Cmd {
		if runtime.GOOS == "windows" {
			c := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-ExecutionPolicy", "Restricted", "-Command", `if ((Get-ExecutionPolicy) -ne 'Restricted') {exit 90}; & $env:FIXTURE_EXE enroll; exit $LASTEXITCODE`)
			c.Env = append(os.Environ(), "FIXTURE_EXE="+file)
			return c
		}
		return exec.CommandContext(ctx, file, "enroll")
	}
	out, err := launch().CombinedOutput()
	if err != nil || reports.Load() == 0 || !hostRunning() || !bytes.Contains(out, []byte("first report confirmed")) {
		t.Logf("report attempts=%d running=%t", attempts.Load(), hostRunning())
		if runtime.GOOS == "darwin" {
			home, _ := os.UserHomeDir()
			log, err := os.ReadFile(filepath.Join(home, "Library", "Application Support", "DownBadAgent", "fixture.log"))
			t.Logf("startup log available=%t, bytes=%d", err == nil, len(log))
			for _, msg := range []string{"agent running", "report request failed", "cannot read CPU counters", "CPU counters reset", "invalid down bad", "not implemented", "permission denied", "no such file", "not permitted", "host metrics unavailable", "report rejected", "panic:"} {
				if bytes.Contains(log, []byte(msg)) {
					t.Log("startup diagnostic", msg)
				}
			}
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
		t.Fatalf("host install: %v claims=%d reports=%d %s", err, claims.Load(), reports.Load(), bytes.ReplaceAll(out, []byte("ABCDEF12"), []byte("[fixture]")))
	}
	if err := launch().Run(); err == nil || claims.Load() != 1 || requests.Load() != 1 {
		t.Error("repeat enrollment was not blocked")
	}
	var remove *exec.Cmd
	if runtime.GOOS == "linux" {
		remove = exec.Command("docker", "rm", "-f", "overline-agent")
	} else {
		remove = exec.Command(file, "uninstall")
	}
	if err = remove.Run(); err != nil || hostRunning() {
		t.Fatalf("cleanup failed %v", err)
	}
	t.Log("native install, local service, authenticated first report, duplicate prevention and cleanup passed", runtime.GOOS)
}
