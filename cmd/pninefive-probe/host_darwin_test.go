package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func darwinTestHost(t *testing.T) (home, base, source string, root *os.Root) {
	t.Helper()
	home = filepath.Join(t.TempDir(), "home & lab")
	t.Setenv("HOME", home)
	base = filepath.Join(home, "Library", "Application Support")
	var err error
	root, err = openStore(base, true)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Close() })
	source = filepath.Join(t.TempDir(), "verified-build")
	if err := os.WriteFile(source, []byte("synthetic probe"), 0700); err != nil {
		t.Fatal(err)
	}
	return home, base, source, root
}

func approveDarwin(t *testing.T, root *os.Root, ongoing bool) state {
	t.Helper()
	s, err := initialize(root)
	if err != nil {
		t.Fatal(err)
	}
	w, signer := newWorker(s)
	original := coordinatorKey
	coordinatorKey = b64.EncodeToString(w.pin)
	t.Cleanup(func() { coordinatorKey = original })
	nonce := b64.EncodeToString(bytes.Repeat([]byte{9}, 16))
	now := time.Now()
	s.Start = now.UnixMilli()
	payload, err := json.Marshal(map[string]any{
		"v": 1, "type": "mode", "device": w.device, "nonce": nonce, "issued": now.Unix(), "ongoing": ongoing,
	})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(envelope{Payload: b64.EncodeToString(payload), Signature: b64.EncodeToString(ed25519.Sign(signer, payload))})
	if err != nil {
		t.Fatal(err)
	}
	s.Approval = &approval{Response: raw, Nonce: nonce}
	if err := s.save(root); err != nil {
		t.Fatal(err)
	}
	return s
}

func mockDarwinLaunchd(t *testing.T, root *os.Root, failBootstrap bool) *bool {
	t.Helper()
	original := darwinLaunchctl
	loaded := false
	darwinLaunchctl = func(args ...string) ([]byte, error) {
		switch args[0] {
		case "print":
			if args[1] == darwinDomain() {
				return nil, nil
			}
			if loaded && args[1] == darwinDomain()+"/"+darwinLabel {
				return fmt.Appendf(nil, "\tpath = %s\n\tprogram = %s\n\tstate = running\n", darwinUnitPath(root), filepath.Join(root.Name(), darwinWorker)), nil
			}
			return nil, errDarwinAbsent
		case "bootstrap":
			if !failBootstrap && !loaded && args[1] == darwinDomain() && strings.HasSuffix(args[2], "/"+darwinLabel+".plist") {
				loaded = true
				return nil, nil
			}
		case "bootout":
			if loaded && args[1] == darwinDomain()+"/"+darwinLabel {
				loaded = false
				return nil, nil
			}
		}
		return nil, errors.New("synthetic launchd refusal")
	}
	t.Cleanup(func() { darwinLaunchctl = original })
	return &loaded
}

func TestDarwinProbeLifecycle(t *testing.T) {
	home, _, source, root := darwinTestHost(t)
	loaded := mockDarwinLaunchd(t, root, false)
	approveDarwin(t, root, false)
	if err := installDarwin(root, home, source); !errors.Is(err, errMode) || *loaded {
		t.Fatal("trial authorized installation", err)
	}
	before := approveDarwin(t, root, true)
	if err := installDarwin(root, home, source); err != nil || !*loaded || !darwinManaged(root) {
		t.Fatal("ongoing installation failed", err)
	}
	if err := installDarwin(root, home, source); err == nil {
		t.Fatal("replaced installed worker")
	}
	units, err := darwinUnits(home, false)
	if err != nil {
		t.Fatal(err)
	}
	defer units.Close()
	plist, err := darwinPlist(root, home)
	if err != nil || !darwinUnitMatches(units, plist) || !bytes.Contains(plist, []byte("home &amp; lab")) {
		t.Fatal("invalid private plist", err)
	}
	path := filepath.Join(units.Name(), darwinLabel+".plist")
	if out, err := exec.Command("/usr/bin/plutil", "-lint", path).CombinedOutput(); err != nil {
		t.Fatalf("launchd property list: %s: %v", out, err)
	}
	if err := replaceDarwinWorker(root, source); err == nil {
		t.Fatal("replaced an active worker")
	}
	if err := controlDarwin("pause", root, units); err != nil || !paused(root) || *loaded {
		t.Fatal("pause failed", err)
	}
	if err := os.WriteFile(source, []byte("verified replacement"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := replaceDarwinWorker(root, source); err != nil {
		t.Fatal(err)
	}
	after, err := load(root)
	if err != nil || !bytes.Equal(after.Seed, before.Seed) || after.Start != before.Start || !paused(root) {
		t.Fatal("upgrade changed identity, cadence or pause", err)
	}
	if body, err := root.ReadFile(darwinWorker); err != nil || string(body) != "verified replacement" {
		t.Fatal("worker not replaced", err)
	}
	if err := controlDarwin("resume", root, units); err != nil || paused(root) || !*loaded {
		t.Fatal("resume failed", err)
	}
	if err := controlDarwin("remove", root, units); err != nil || *loaded || darwinManaged(root) || darwinUnitMatches(units, plist) {
		t.Fatal("remove failed", err)
	}
	if _, err := load(root); err == nil {
		t.Fatal("removed probe retained identity")
	}
}

func TestDarwinProbeFailedBootstrapPreservesPairing(t *testing.T) {
	home, _, source, root := darwinTestHost(t)
	loaded := mockDarwinLaunchd(t, root, true)
	before := approveDarwin(t, root, true)
	if err := installDarwin(root, home, source); err == nil || *loaded || darwinManaged(root) {
		t.Fatal("failed installation left a worker", err)
	}
	units, err := darwinUnits(home, false)
	if err != nil {
		t.Fatal(err)
	}
	defer units.Close()
	if _, err := units.Lstat(darwinLabel + ".plist"); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("failed installation left a unit", err)
	}
	after, err := load(root)
	if err != nil || !bytes.Equal(after.Seed, before.Seed) {
		t.Fatal("failed installation lost the pairing", err)
	}
}

func TestDarwinProbeLeavesExistingUnitUntouched(t *testing.T) {
	home, _, source, root := darwinTestHost(t)
	loaded := mockDarwinLaunchd(t, root, false)
	approveDarwin(t, root, true)
	units, err := darwinUnits(home, true)
	if err != nil {
		t.Fatal(err)
	}
	defer units.Close()
	const existing = "unrelated service"
	if err := units.WriteFile(darwinLabel+".plist", []byte(existing), 0600); err != nil {
		t.Fatal(err)
	}
	if err := installDarwin(root, home, source); err == nil || *loaded || darwinManaged(root) {
		t.Fatal("adopted an existing service", err)
	}
	if body, err := units.ReadFile(darwinLabel + ".plist"); err != nil || string(body) != existing {
		t.Fatal("existing unit changed", err)
	}
}

func TestDarwinProbeRefusesDifferentLoadedService(t *testing.T) {
	_, _, source, root := darwinTestHost(t)
	for _, fixture := range []struct{ path, program string }{
		{darwinUnitPath(root), "/unrelated/program"},
		{"/unrelated.plist", filepath.Join(root.Name(), darwinWorker)},
	} {
		original := darwinLaunchctl
		darwinLaunchctl = func(args ...string) ([]byte, error) {
			if args[0] != "print" {
				t.Fatalf("unexpected action against unrelated service: %s", args[0])
			}
			if args[1] == darwinDomain() {
				return nil, nil
			}
			return fmt.Appendf(nil, "\tpath = %s\n\tprogram = %s\n\tstate = running\n", fixture.path, fixture.program), nil
		}
		t.Cleanup(func() { darwinLaunchctl = original })
		if darwinStart(root) == nil || darwinStop(root) == nil || replaceDarwinWorker(root, source) == nil {
			t.Fatal("accepted a loaded service with a different loaded path or program")
		}
	}
}
