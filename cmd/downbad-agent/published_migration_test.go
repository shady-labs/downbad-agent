package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"github.com/shady-labs/downbad-agent/internal/agentrelease"
)

const migrationTarget = "v1.5.0"

// Mirror the API. Reading the policy or posting a helper status must never
// advance the last report or certify a version that has not reported.
type hostedReceiver struct {
	last      atomic.Pointer[policy]
	status    atomic.Pointer[updateState]
	migration atomic.Bool
}

func (s *hostedReceiver) acceptReport(raw string) bool {
	var header struct{ Version, Kind string }
	if raw != "" {
		if json.Unmarshal([]byte(raw), &header) != nil || header.Kind == "" || (header.Version != agentVersion && !(s.migration.Load() && header.Version == migrationTarget)) {
			return false
		}
	} else if !s.migration.Load() {
		return false
	}
	s.last.Store(&policy{Version: header.Version, ReportedAt: time.Now().UnixMilli()})
	return true
}

// Read only immutable tags. Independently pin the manifest, authenticate the
// version and check the exact OS/architecture executable before staging it.
func publishedFixture(t *testing.T, ctx context.Context, tag, digest string) []byte {
	t.Helper()
	sums, err := readAsset(ctx, tag, "SHA256SUMS", 4096)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(sums)) != digest {
		t.Fatalf("%s release manifest unavailable or changed: %v", tag, err)
	}
	sig, err := readAsset(ctx, tag, "SHA256SUMS.sig", 256)
	if err != nil {
		t.Fatal(err)
	}
	manifest, err := agentrelease.Verify(updateKey, tag, sums, string(sig))
	if err != nil {
		t.Fatal(err)
	}
	binary, err := (signedRelease{tag: tag, sums: manifest}).download(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return binary
}

func verifyHostedReporter(t *testing.T, h updateHost, want []byte) {
	t.Helper()
	path := h.binary
	if runtime.GOOS == "linux" {
		path = filepath.Join(t.TempDir(), "reporter")
		if err := exec.Command("docker", "cp", "overline-agent:/overline-agent", path).Run(); err != nil {
			t.Fatal("read installed container executable:", err)
		}
	}
	data, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(data, want) {
		t.Fatal("running installation differs from the signed release")
	}
}

func publishedSchedulerPresent() bool {
	switch runtime.GOOS {
	case "windows":
		return exec.Command("schtasks.exe", "/Query", "/TN", "DownBadAgentUpdates").Run() == nil
	case "darwin":
		return exec.Command("/bin/launchctl", "print", fmt.Sprintf("gui/%d/dev.shadylabs.downbad.updates", os.Getuid())).Run() == nil
	case "linux":
		if exec.Command("/usr/bin/systemctl", "--user", "is-active", "--quiet", "downbad-agent-updates.timer").Run() == nil {
			return true
		}
		data, err := exec.Command("crontab", "-l").Output()
		return err == nil && bytes.Contains(data, []byte("# downbad-agent-updates"))
	}
	return false
}

func (s *hostedReceiver) verifyPublishedMigration(t *testing.T, fixture, origin, token string) {
	if os.Getenv("GITHUB_ACTIONS") != "true" || os.Getenv("DOWNBAD_CLEAN_HOST") != "github-hosted" {
		t.Skip("requires the isolated hosted installation")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 6*time.Minute)
	defer cancel()
	old := publishedFixture(t, ctx, "v1.3.2", "1cc30aa9916125e3a0e5e4ff86b6c7daca6c000b6d0bf0899f52593c15551dc0")
	target := publishedFixture(t, ctx, migrationTarget, "7052c4f476d39b27c2c59bd63da06b10e5f28b9e9c84ffae721167279d16883e")
	helper := filepath.Join(t.TempDir(), agentrelease.Binary(runtime.GOOS, runtime.GOARCH))
	if err := os.WriteFile(helper, target, 0700); err != nil {
		t.Fatal(err)
	}

	// Keep the one disposable enrollment and supervisor. Restore just the old
	// reporter, then remove the fixture's journal to reproduce an unmanaged host.
	if err := exec.CommandContext(ctx, fixture, "updates", "disable").Run(); err != nil || s.status.Load().Managed || publishedSchedulerPresent() {
		t.Fatalf("disable fixture scheduler: %v", err)
	}
	h, err := platformUpdateHost(false)
	if err != nil {
		t.Fatal(err)
	}
	verifyIdentity := func() {
		t.Helper()
		url, key, e := h.connect()
		if e != nil || url != origin || key != token || !h.running() {
			t.Fatal("existing service or enrollment changed")
		}
	}
	verifyIdentity()
	s.migration.Store(true)
	func() {
		unlock, e := lockUpdates(filepath.Join(h.dir, "lock"))
		if e != nil {
			t.Fatal(e)
		}
		defer unlock()
		state, e := h.journal()
		if e != nil || state.Managed || state.Pending != "" {
			t.Fatal("fixture was still managed or pending")
		}
		previous := s.last.Load().ReportedAt
		e = h.swap(state, "v1.3.2", old, func() bool {
			for deadline := time.Now().Add(75 * time.Second); time.Now().Before(deadline); time.Sleep(time.Second) {
				report := s.last.Load()
				if report.Version == "" && report.ReportedAt > previous && h.running() {
					return true
				}
			}
			return false
		})
		if e != nil {
			t.Fatal("legacy reporter restoration:", e)
		}
		if err := os.Remove(filepath.Join(h.dir, "lifecycle.json")); err != nil {
			t.Fatal(err)
		}
	}()
	verifyHostedReporter(t, h, old)
	verifyIdentity()
	before := s.last.Load()
	if before.Version != "" || before.ReportedAt <= 0 {
		t.Fatal("missing headerless legacy report")
	}
	t.Log("verified signed v1.3.2 and v1.5.0 assets and accepted an authenticated headerless v1.3.2 report")
	out, err := exec.CommandContext(ctx, helper, "updates", "enable").CombinedOutput()
	if err != nil || !bytes.Contains(out, []byte("Updated agent and verified the first report: "+migrationTarget)) {
		t.Fatalf("published updates enable did not confirm migration: %v", err)
	}
	for _, value := range []string{fixtureTicket, fixtureID, fixtureVerifier, token} {
		if bytes.Contains(out, []byte(value)) {
			t.Fatal("migration exposed enrollment details")
		}
	}
	verifyIdentity()
	verifyHostedReporter(t, h, target)
	after, status := s.last.Load(), s.status.Load()
	if after.Version != migrationTarget || after.ReportedAt <= before.ReportedAt || !status.Managed || status.State != "current" || status.Latest != migrationTarget || status.UpdatedAt <= 0 {
		t.Fatal("missing fresh accepted report or completion status")
	}
	state, err := h.journal()
	if err != nil || !publishedSchedulerPresent() || !state.Managed || state.Current != migrationTarget || state.Pending != "" || state.Failed != "" {
		t.Fatal("missing schedule or unexpected migration journal")
	}
	t.Log("published updates enable verified v1.5.0, active scheduler, original identity and fresh reporting")
}
