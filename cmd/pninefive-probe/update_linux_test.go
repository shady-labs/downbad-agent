package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	release "github.com/shady-labs/downbad-agent/internal/proberelease"
)

func linuxUpdateFixture(t *testing.T, body []byte) (string, updateFetch) {
	t.Helper()
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := release.SignLinux(key, runtime.GOARCH, "probe-linux-v9999.0.1", body)
	if err != nil {
		t.Fatal(err)
	}
	channel := linuxChannel()
	return base64.StdEncoding.EncodeToString(pub), func(_ context.Context, url string, limit int64) ([]byte, error) {
		switch url {
		case channel.index:
			return []byte(`[{"ref":"refs/tags/probe-v99999.0.0"},{"ref":"refs/tags/probe-linux-v9999.0.1"}]`), nil
		case downloadBase + "probe-linux-v9999.0.1/" + channel.manifest:
			return raw, nil
		case downloadBase + "probe-linux-v9999.0.1/" + channel.binary:
			if limit != 12<<20 {
				t.Error("unbounded download")
				return nil, errUpdate
			}
			return body, nil
		}
		return nil, errUpdate
	}
}
func TestLinuxUpdateVerification(t *testing.T) {
	for _, scenario := range []string{"good", "not opted in", "disabled", "wrong key", "tampered", "offline", "rollback", "cache tamper"} {
		t.Run(scenario, func(t *testing.T) {
			root, err := os.OpenRoot(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			pin, get := linuxUpdateFixture(t, []byte("synthetic worker"))
			if scenario != "not opted in" {
				if linuxSetUpdates(root, true) != nil {
					t.Fatal("opt in")
				}
			}
			if scenario == "disabled" {
				if linuxSetUpdates(root, false) != nil {
					t.Fatal("opt out")
				}
			}
			if scenario == "wrong key" {
				pin = release.PublicKey
			}
			current := release.LinuxCurrent
			if scenario == "rollback" {
				current = "probe-linux-v9999.0.2"
			}
			calls := 0
			fetch := func(ctx context.Context, url string, limit int64) ([]byte, error) {
				calls++
				if scenario == "offline" {
					return nil, errors.New("offline")
				}
				if scenario == "tampered" && url == downloadBase+"probe-linux-v9999.0.1/"+linuxChannel().binary {
					return []byte("tampered"), nil
				}
				return get(ctx, url, limit)
			}
			now := time.Now()
			build, err := stageChannel(t.Context(), root, current, pin, now, fetch, linuxChannel())
			switch scenario {
			case "not opted in", "disabled":
				if err != nil || build.tag != "" || calls != 0 {
					t.Fatal("download without local opt in")
				}
			case "rollback":
				if err != nil || build.tag != "" || calls != 1 {
					t.Fatal("downgrade")
				}
			case "good", "cache tamper":
				if err != nil || build.tag != "probe-linux-v9999.0.1" {
					t.Fatal("valid candidate rejected", err)
				}
				if info, e := os.Stat(build.exe); e != nil || info.Mode().Perm() != 0700 {
					t.Fatal("candidate permissions")
				}
				if saveUpdate(root, linuxActive, build.manifest) != nil {
					t.Fatal("activate")
				}
				if scenario == "cache tamper" {
					_ = os.WriteFile(build.exe, []byte("tampered"), 0700)
				}
				installed, e := installedChannel(root, "baseline", pin, linuxChannel())
				if scenario == "good" && (e != nil || installed.exe != build.exe) || scenario == "cache tamper" && e == nil {
					t.Fatal("cache verification", e)
				}
			default:
				if err == nil || build.tag != "" {
					t.Fatal("unverified update accepted")
				}
			}
			before := calls
			for _, delta := range []time.Duration{-time.Hour, 23 * time.Hour} {
				_, _ = stageChannel(t.Context(), root, current, pin, now.Add(delta), fetch, linuxChannel())
			}
			if calls != before {
				t.Fatal("daily reservation lost on restart or clock reversal")
			}
		})
	}
}

// These signed synthetic scripts exercise real Linux processes without a Go
// toolchain, coordinator credentials, systemd changes or volunteer traffic.
func linuxWorkerFixture(label, finish string) []byte {
	return []byte("#!/bin/sh\n[ \"$1\" = worker-run ] || exit 2\nprintf '%s\\n' '" + label + "' >> \"$P95_LINUX_UPDATE_FIXTURE\"\nif [ -n \"$P95_LINUX_FAIL_FILE\" ] && [ -e \"$P95_LINUX_FAIL_FILE\" ]; then exit 7; fi\nprintf 'ready\\n'\n" + finish + "\nwhile IFS= read -r line; do :; done\n")
}
func TestLinuxWorkerUpdateAndRollback(t *testing.T) {
	for _, scenario := range []string{"healthy", "invalid executable", "early crash", "late crash", "restart failure"} {
		t.Run(scenario, func(t *testing.T) {
			root, err := os.OpenRoot(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			records := filepath.Join(t.TempDir(), "records")
			t.Setenv("P95_LINUX_UPDATE_FIXTURE", records)
			t.Setenv("P95_LINUX_FAIL_FILE", "")
			baseline := filepath.Join(t.TempDir(), "baseline")
			if os.WriteFile(baseline, linuxWorkerFixture("old", ""), 0700) != nil {
				t.Fatal("baseline")
			}
			body := linuxWorkerFixture("new", "")
			want := "old\nnew\n"
			success := true
			switch scenario {
			case "invalid executable":
				body = []byte("not an executable")
				want = "old\nold\n"
				success = false
			case "early crash":
				body = linuxWorkerFixture("bad", "sleep 0.01; exit 9")
				want = "old\nbad\nold\n"
				success = false
			case "late crash":
				body = linuxWorkerFixture("bad", "sleep 0.2; exit 9")
				want = "old\nbad\nold\n"
				success = false
			}
			pin, get := linuxUpdateFixture(t, body)
			if linuxSetUpdates(root, true) != nil {
				t.Fatal("enable")
			}
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			done := make(chan error, 1)
			go func() { done <- superviseLinux(ctx, root, baseline, pin, get, time.Millisecond, 50*time.Millisecond) }()
			for {
				b, _ := os.ReadFile(records)
				if string(b) == want {
					selected, e := installedChannel(root, baseline, pin, linuxChannel())
					if e == nil && (selected.exe != baseline) == success {
						break
					}
				}
				select {
				case e := <-done:
					t.Fatalf("premature exit %v (%q)", e, b)
				case <-ctx.Done():
					t.Fatalf("process switch timed out (%q)", b)
				case <-time.After(10 * time.Millisecond):
				}
			}
			cancel()
			if e := <-done; e != nil {
				t.Fatal(e)
			}
			selected, e := installedChannel(root, baseline, pin, linuxChannel())
			if e != nil || (selected.exe != baseline) != success {
				t.Fatal("activation mismatch", e)
			}
			if !success {
				raw, e := root.ReadFile(linuxRejected)
				tag, _, verifyErr := linuxChannel().verify(pin, raw)
				if e != nil || verifyErr != nil || tag != "probe-linux-v9999.0.1" {
					t.Fatal("failed candidate can replay")
				}
			}
			if scenario == "healthy" {
				restart, stop := context.WithTimeout(t.Context(), 5*time.Second)
				finished := make(chan error, 1)
				go func() { finished <- superviseLinux(restart, root, baseline, pin, get, time.Hour, 50*time.Millisecond) }()
				for {
					b, _ := os.ReadFile(records)
					if strings.HasSuffix(string(b), "new\nnew\n") {
						break
					}
					select {
					case e := <-finished:
						t.Fatalf("cached restart failed %v", e)
					case <-restart.Done():
						t.Fatal("cached restart timed out")
					case <-time.After(10 * time.Millisecond):
					}
				}
				stop()
				if e := <-finished; e != nil {
					t.Fatal(e)
				}
			}
			if scenario == "restart failure" {
				fail := filepath.Join(t.TempDir(), "fail")
				_ = os.WriteFile(fail, nil, 0600)
				t.Setenv("P95_LINUX_FAIL_FILE", fail)
				// The fallback script must not use the candidate's failure switch.
				old := bytes.ReplaceAll(linuxWorkerFixture("old", ""), []byte("if [ -n \"$P95_LINUX_FAIL_FILE\" ] && [ -e \"$P95_LINUX_FAIL_FILE\" ]; then exit 7; fi\n"), nil)
				_ = os.WriteFile(baseline, old, 0700)
				restart, cancelRestart := context.WithTimeout(t.Context(), 5*time.Second)
				finished := make(chan error, 1)
				go func() { finished <- superviseLinux(restart, root, baseline, pin, get, time.Hour, 50*time.Millisecond) }()
				for {
					b, _ := os.ReadFile(records)
					if strings.HasSuffix(string(b), "new\nold\n") {
						break
					}
					select {
					case e := <-finished:
						t.Fatalf("restart failed %v (%q)", e, b)
					case <-restart.Done():
						t.Fatal("restart rollback timed out")
					case <-time.After(10 * time.Millisecond):
					}
				}
				cancelRestart()
				if e := <-finished; e != nil {
					t.Fatal(e)
				}
				selected, e = installedChannel(root, baseline, pin, linuxChannel())
				if e != nil || selected.exe != baseline {
					t.Fatal("restart did not restore previous")
				}
			}
		})
	}
}

func TestLinuxUpdatesOffCancelsFetchAndPreservesIdentity(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	state, err := initialize(root)
	if err != nil {
		t.Fatal(err)
	}
	state.Checks = 7
	state.Reserved = 4096
	if state.save(root) != nil {
		t.Fatal("state")
	}
	records := filepath.Join(t.TempDir(), "records")
	t.Setenv("P95_LINUX_UPDATE_FIXTURE", records)
	t.Setenv("P95_LINUX_FAIL_FILE", "")
	baseline := filepath.Join(t.TempDir(), "worker")
	_ = os.WriteFile(baseline, linuxWorkerFixture("old", ""), 0700)
	if linuxSetUpdates(root, true) != nil {
		t.Fatal("enable")
	}
	started, cancelled := make(chan struct{}), make(chan struct{})
	get := func(ctx context.Context, _ string, _ int64) ([]byte, error) {
		close(started)
		<-ctx.Done()
		close(cancelled)
		return nil, ctx.Err()
	}
	ctx, stop := context.WithTimeout(t.Context(), 5*time.Second)
	defer stop()
	done := make(chan error, 1)
	go func() {
		done <- superviseLinux(ctx, root, baseline, release.PublicKey, get, time.Millisecond, time.Millisecond)
	}()
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("no update check")
	}
	if linuxSetUpdates(root, false) != nil {
		t.Fatal("disable")
	}
	select {
	case <-cancelled:
	case <-ctx.Done():
		t.Fatal("disabled download was not cancelled")
	}
	stop()
	if e := <-done; e != nil {
		t.Fatal(e)
	}
	after, err := load(root)
	if err != nil || !bytes.Equal(state.Seed, after.Seed) || after.Checks != 7 || after.Reserved != 4096 {
		t.Fatal("update changed identity or budget")
	}
	record, _ := os.ReadFile(records)
	if string(record) != "old\n" {
		t.Fatal("disabled update replaced the worker")
	}
}

func TestLinuxSupervisorUpgradeSupersedesOlderSignedCache(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	pin, get := linuxUpdateFixture(t, []byte("old signed worker"))
	_ = linuxSetUpdates(root, true)
	build, err := stageChannel(t.Context(), root, release.LinuxCurrent, pin, time.Now(), get, linuxChannel())
	if err != nil {
		t.Fatal(err)
	}
	if saveUpdate(root, linuxActive, build.manifest) != nil {
		t.Fatal("save")
	}
	channel := linuxChannel()
	channel.baseline = "probe-linux-v9999.0.2"
	selected, err := installedChannel(root, "new-local-supervisor", pin, channel)
	if err != nil || selected.exe != "new-local-supervisor" || selected.manifest != nil {
		t.Fatal("older cache downgraded approved supervisor", err)
	}
}
