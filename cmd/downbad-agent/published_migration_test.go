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

const migrationTarget = "v1.5.2"
const migrationPrevious = "v1.5.1"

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
		if json.Unmarshal([]byte(raw), &header) != nil || header.Kind == "" || (header.Version != agentVersion && !(s.migration.Load() && (header.Version == migrationPrevious || header.Version == migrationTarget))) {
			return false
		}
	} else if !s.migration.Load() {
		return false
	}
	state := &policy{Version: header.Version, ReportedAt: time.Now().UnixMilli()}
	if s.migration.Load() && (header.Version == migrationPrevious || header.Version == migrationTarget) {
		state.Pin = migrationTarget
	}
	s.last.Store(state)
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
	previous := publishedFixture(t, ctx, migrationPrevious, "a5f2271d9a3befb2bc9fbafea965e414888a542ef1ce1098c02e0d2a982a0bfd")
	target := publishedFixture(t, ctx, migrationTarget, "c0a0f3452796d727cbe572bb3da74faf8c789c398a043cdffa8835883b65c0fc")
	helper := filepath.Join(t.TempDir(), agentrelease.Binary(runtime.GOOS, runtime.GOARCH))
	if err := os.WriteFile(helper, previous, 0700); err != nil {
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
	// Keep canaries outside the agent's config files. The installer uses
	// read-only bind mounts, not disposable container storage.
	var markers []string
	if runtime.GOOS == "linux" {
		home, err := os.UserHomeDir()
		if err != nil {
			t.Fatal(err)
		}
		for _, dir := range []string{filepath.Join(home, ".overline", "services"), filepath.Join(home, ".overline-disk")} {
			marker, err := os.CreateTemp(dir, ".migration-")
			if err != nil {
				t.Fatal(err)
			}
			defer os.Remove(marker.Name())
			if _, err := marker.WriteString("retained"); err != nil {
				t.Fatal(err)
			}
			if err := marker.Close(); err != nil {
				t.Fatal(err)
			}
			markers = append(markers, marker.Name())
		}
	}
	verifyIdentity := func() {
		t.Helper()
		for _, path := range markers {
			if b, err := os.ReadFile(path); err != nil || string(b) != "retained" {
				t.Fatal("lost mounted data during upgrade")
			}
		}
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
	// The old signed helper first enables updates, then performs a managed upgrade.
	for _, step := range []struct {
		command, version string
		binary           []byte
	}{
		{"enable", migrationPrevious, previous},
		{"apply", migrationTarget, target},
	} {
		before = s.last.Load()
		out, err := exec.CommandContext(ctx, helper, "updates", step.command).CombinedOutput()
		if err != nil || !bytes.Contains(out, []byte("Updated agent and verified the first report: "+step.version)) {
			t.Fatalf("published updates %s did not confirm %s: %v", step.command, step.version, err)
		}
		for _, value := range []string{fixtureTicket, fixtureID, fixtureVerifier, token} {
			if bytes.Contains(out, []byte(value)) {
				t.Fatal("migration exposed enrollment details")
			}
		}
		verifyIdentity()
		verifyHostedReporter(t, h, step.binary)
		after, status := s.last.Load(), s.status.Load()
		if after.Version != step.version || after.ReportedAt <= before.ReportedAt || !status.Managed || status.State != "current" || status.Latest != step.version || status.UpdatedAt <= 0 {
			t.Fatal("missing fresh accepted report or completion status")
		}
		state, err := h.journal()
		if err != nil || !publishedSchedulerPresent() || !state.Managed || state.Current != step.version || state.Pending != "" || state.Failed != "" {
			t.Fatal("missing schedule or unexpected migration journal")
		}
		t.Log("published updates", step.command, "verified", step.version, "active scheduler, original identity and fresh reporting")
	}
	if runtime.GOOS == "linux" {
		if err := exec.CommandContext(ctx, "docker", "restart", "overline-agent").Run(); err != nil {
			t.Fatal("restart signed container:", err)
		}
		// Require a report generated after restart, even if Docker already
		// delivered its first sample before the restart command returned.
		before := s.last.Load().ReportedAt
		for deadline := time.Now().Add(75 * time.Second); time.Now().Before(deadline); time.Sleep(time.Second) {
			if r := s.last.Load(); r.Version == migrationTarget && r.ReportedAt > before {
				verifyIdentity()
				verifyHostedReporter(t, h, target)
				t.Log("Docker restart kept both mounts, enrollment and fresh signed reporting")
				return
			}
		}
		t.Fatal("no fresh signed report after Docker restart")
	}
}
