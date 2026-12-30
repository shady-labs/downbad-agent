package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func linuxApproval(t *testing.T, root *os.Root) {
	t.Helper()
	s, err := initialize(root)
	if err != nil {
		t.Fatal(err)
	}
	w, signer := newWorker(s)
	original := coordinatorKey
	coordinatorKey = b64.EncodeToString(w.pin)
	t.Cleanup(func() { coordinatorKey = original })
	nonce := b64.EncodeToString(bytes.Repeat([]byte{1}, 16))
	now := time.Now()
	s.Start = now.UnixMilli()
	raw, _ := json.Marshal(map[string]any{"v": 1, "type": "mode", "device": w.device, "nonce": nonce, "issued": now.Unix(), "ongoing": true})
	env, _ := json.Marshal(envelope{Payload: b64.EncodeToString(raw), Signature: b64.EncodeToString(ed25519.Sign(signer, raw))})
	s.Approval = &approval{Response: env, Nonce: nonce}
	if s.save(root) != nil {
		t.Fatal("save approval")
	}
}

func TestLinuxServiceConsentAndRollback(t *testing.T) {
	for _, fail := range []string{"none", "manager", "enable"} {
		t.Run(fail, func(t *testing.T) {
			base := t.TempDir()
			root, err := openStore(base, true)
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			source := filepath.Join(t.TempDir(), "reviewed-build")
			if os.WriteFile(source, []byte("synthetic executable"), 0700) != nil {
				t.Fatal("fixture")
			}
			original := linuxSystemctl
			calls := []string{}
			linuxSystemctl = func(args ...string) error {
				calls = append(calls, strings.Join(args, " "))
				if fail == "manager" && args[0] == "show-environment" || fail == "enable" && args[0] == "enable" {
					return errors.New("synthetic failure")
				}
				return nil
			}
			t.Cleanup(func() { linuxSystemctl = original })
			if err := installLinux(root, source); err != errMode || len(calls) != 0 {
				t.Fatal("installation without signed consent", err)
			}
			linuxApproval(t, root)
			if err := installLinux(root, source); (err == nil) != (fail == "none") {
				t.Fatal("unexpected installation", err)
			}
			unit, _, _ := linuxUnit(root)
			if fail == "none" {
				if !linuxInstalled(root) {
					t.Fatal("installation missing")
				}
				if info, err := os.Stat(unit); err != nil || info.Mode().Perm() != 0600 {
					t.Fatal("unit not private")
				}
				if info, err := root.Lstat(linuxWorker); err != nil || info.Mode().Perm() != 0700 {
					t.Fatal("worker not private")
				}
				before, _ := root.ReadFile(linuxWorker)
				if installLinux(root, source) != errBusy {
					t.Fatal("overwrote active installation")
				}
				after, _ := root.ReadFile(linuxWorker)
				if !bytes.Equal(before, after) {
					t.Fatal("worker replaced")
				}
			} else {
				if linuxInstalled(root) {
					t.Fatal("partial installation survived")
				}
				if _, err := os.Stat(unit); !os.IsNotExist(err) {
					t.Fatal("unit survived rollback")
				}
				if _, err := load(root); err != nil {
					t.Fatal("identity lost on failed installation")
				}
			}
		})
	}
}

func TestLinuxUnitEscapingAndExistingUnit(t *testing.T) {
	base := filepath.Join(t.TempDir(), `config with % $ " quotes`)
	root, err := openStore(base, true)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	unit, body, err := linuxUnit(root)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(body, []byte("%% $$ \\\"")) || !bytes.Contains(body, []byte("NoNewPrivileges=yes")) || bytes.Contains(body, []byte("/bin/sh")) {
		t.Fatal("unsafe systemd command quoting")
	}
	linuxApproval(t, root)
	if os.MkdirAll(filepath.Dir(unit), 0700) != nil || os.WriteFile(unit, []byte("unrelated service"), 0600) != nil {
		t.Fatal("fixture")
	}
	old := linuxSystemctl
	linuxSystemctl = func(...string) error { return nil }
	t.Cleanup(func() { linuxSystemctl = old })
	source := filepath.Join(t.TempDir(), "fixture")
	_ = os.WriteFile(source, []byte("test"), 0700)
	if installLinux(root, source) == nil {
		t.Fatal("replaced an existing unit")
	}
	got, _ := os.ReadFile(unit)
	if string(got) != "unrelated service" {
		t.Fatal("existing unit changed")
	}
}

func TestLinuxServiceLocalControls(t *testing.T) {
	base := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", base)
	root, err := openStore(base, true)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	linuxApproval(t, root)
	original := linuxSystemctl
	var calls []string
	linuxSystemctl = func(args ...string) error { calls = append(calls, strings.Join(args, " ")); return nil }
	t.Cleanup(func() { linuxSystemctl = original })
	source := filepath.Join(t.TempDir(), "fixture")
	_ = os.WriteFile(source, []byte("synthetic"), 0700)
	if err := installLinux(root, source); err != nil {
		t.Fatal(err)
	}
	before, _ := load(root)
	for _, action := range []string{"pause", "resume", "updates-on", "updates-off", "status"} {
		if handled, err := hostCommand([]string{action}); !handled || err != nil {
			t.Fatal(action, err)
		}
		if action == "updates-on" && !linuxUpdatesEnabled(root) || action == "updates-off" && linuxUpdatesEnabled(root) {
			t.Fatal("update control marker disagrees", action)
		}
		if paused(root) != (action == "pause") {
			t.Fatal("pause marker disagrees", action)
		}
	}
	after, _ := load(root)
	if !bytes.Equal(before.Seed, after.Seed) {
		t.Fatal("control rotated identity")
	}
	if handled, err := hostCommand([]string{"remove"}); !handled || err != nil {
		t.Fatal("remove", err)
	}
	if linuxInstalled(root) {
		t.Fatal("service survived removal")
	}
	if _, err := root.Lstat(stateFile); !os.IsNotExist(err) {
		t.Fatal("identity survived removal")
	}
	for _, required := range []string{"stop " + linuxService, "start " + linuxService, "disable --now " + linuxService} {
		if !strings.Contains(strings.Join(calls, "\n"), required) {
			t.Fatal("missing local service control", required)
		}
	}
}
