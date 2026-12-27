package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Disposable GitHub VM only. Do not touch existing installs.
func TestDisposableSystemd(t *testing.T) {
	if os.Getenv("DOWNBAD_CLEAN_HOST") != "github-hosted" || os.Getenv("GITHUB_ACTIONS") != "true" || os.Geteuid() != 0 {
		t.Fatal("requires disposable GitHub runner")
	}
	const unit = "/etc/systemd/system/" + nativeService
	for _, path := range []string{nativeDir, unit, "/etc/systemd/system/downbad-host-updates.service", "/etc/systemd/system/downbad-host-updates.timer"} {
		if _, e := os.Lstat(path); !os.IsNotExist(e) {
			t.Fatal("requires a clean host")
		}
	}
	old := publishedFixture(t, t.Context(), "v1.3.2", "1cc30aa9916125e3a0e5e4ff86b6c7daca6c000b6d0bf0899f52593c15551dc0")
	previous := publishedFixture(t, t.Context(), migrationPrevious, "a5f2271d9a3befb2bc9fbafea965e414888a542ef1ce1098c02e0d2a982a0bfd")
	current := publishedFixture(t, t.Context(), migrationTarget, "c0a0f3452796d727cbe572bb3da74faf8c789c398a043cdffa8835883b65c0fc")
	token := "ova_" + strings.Repeat("a", 43)
	var host hostedReceiver
	host.migration.Store(true)
	host.last.Store(&policy{})
	host.status.Store(&updateState{})
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+token {
			w.WriteHeader(401)
			return
		}
		switch r.Method + " " + r.URL.RequestURI() {
		case "POST /v1/agent/report":
			var data sample
			if json.NewDecoder(r.Body).Decode(&data) != nil || data.OS != "linux" || data.Cores == 0 || !host.acceptReport(r.Header.Get("Downbad-Agent")) {
				w.WriteHeader(400)
				return
			}
			w.WriteHeader(204)
		case "GET /v1/agent/updates":
			json.NewEncoder(w).Encode(host.last.Load())
		case "POST /v1/agent/updates":
			var st updateState
			if json.NewDecoder(r.Body).Decode(&st) != nil {
				w.WriteHeader(400)
				return
			}
			host.status.Store(&st)
			w.WriteHeader(204)
		default:
			t.Error("unexpected network call")
			w.WriteHeader(404)
		}
	}))
	defer receiver.Close()
	if err := os.Mkdir(nativeDir, 0755); err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(nativeDir)
	write := func(path string, b []byte, mode os.FileMode) {
		f, e := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = f.Write(b); e != nil {
			t.Fatal(e)
		}
		if e = f.Close(); e != nil {
			t.Fatal(e)
		}
	}
	binary := filepath.Join(nativeDir, "overline-agent")
	helper := filepath.Join(t.TempDir(), "helper")
	write(binary, old, 0755)
	write(helper, previous, 0700)
	cfg := []byte("OVERLINE_URL=" + receiver.URL + "\nOVERLINE_TOKEN=" + token + "\n")
	write(nativeDir+"/fixture.env", cfg, 0600)
	write(unit, []byte("[Unit]\nDescription=Disposable reporter\n[Service]\nUser=nobody\nNoNewPrivileges=yes\nEnvironmentFile="+nativeDir+"/fixture.env\nExecStart="+binary+"\n"), 0644)
	defer func() {
		exec.Command("systemctl", "stop", "downbad-host-updates.timer", nativeService).Run()
		os.Remove(unit)
		exec.Command("systemctl", "daemon-reload").Run()
	}()
	service := func(args ...string) {
		if err := exec.Command("systemctl", args...).Run(); err != nil {
			t.Fatal(args, err)
		}
	}
	service("daemon-reload")
	service("start", nativeService)
	verify := func(version string, want []byte, since int64) {
		for start := time.Now(); time.Since(start) < 65*time.Second; time.Sleep(time.Second) {
			p := host.last.Load()
			if p.ReportedAt > since && p.Version == version {
				b, e := os.ReadFile(binary)
				if e != nil || !bytes.Equal(b, want) || verifyNativeExecutable(binary) != nil {
					t.Fatal("installed executable mismatch")
				}
				if raw, e := os.ReadFile(nativeDir + "/fixture.env"); e != nil || !bytes.Equal(raw, cfg) {
					t.Fatal("configuration changed")
				}
				service("is-active", "--quiet", nativeService)
				return
			}
		}
		t.Fatal("no new report", version)
	}
	verify("", old, 0)
	t.Log("legacy signed service accepted with synthetic credential")
	for _, step := range []struct {
		cmd, version string
		b            []byte
	}{{"enable", migrationPrevious, previous}, {"apply", migrationTarget, current}} {
		since := host.last.Load().ReportedAt
		out, e := exec.CommandContext(t.Context(), helper, "updates", step.cmd, "linux").CombinedOutput()
		if e != nil || !bytes.Contains(out, []byte("Updated agent and verified the first report: "+step.version)) {
			if bytes.Contains(out, []byte(token)) {
				t.Fatal("unsafe helper output")
			}
			t.Fatal("signed update failed", step.cmd, e, string(out))
		}
		verify(step.version, step.b, since)
		st := host.status.Load()
		if !st.Managed || st.State != "current" || st.Latest != step.version {
			t.Fatal("status mismatch")
		}
		service("is-active", "--quiet", "downbad-host-updates.timer")
		t.Log("signed", step.version, "fresh report, original settings and timer verified")
	}
	service("restart", nativeService)
	verify(migrationTarget, current, host.last.Load().ReportedAt)
	if e := exec.Command(helper, "updates", "disable", "linux").Run(); e != nil || host.status.Load().Managed {
		t.Fatal("opt out failed")
	}
	service("is-active", "--quiet", nativeService)
	t.Log("restart and update opt-out passed")
}
