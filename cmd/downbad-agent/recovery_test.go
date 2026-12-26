package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallationRecovery(t *testing.T) {
	d := t.TempDir()
	f := filepath.Join(d, "config")
	if remainingFiles(f) != cleanInstall {
		t.Fatal("missing file")
	}
	if err := os.WriteFile(f, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if remainingFiles(f) != partialInstall || remainingFiles(filepath.Join(f, "bad")) != unknownInstall {
		t.Fatal("wrong recovery")
	}
	for st, msg := range map[installResidue]string{partialInstall: "remain", unknownInstall: "could not be verified", cleanInstall: "No local installation"} {
		if !strings.Contains(installationFailure(st).Error(), msg) {
			t.Fatal(msg)
		}
	}
}
func TestLocalUpdateReceipt(t *testing.T) {
	for _, fail := range []string{"", "connect", "send"} {
		sent := false
		err := errors.New("sensitive detail")
		h := updateHost{kind: "windows", connect: func() (string, string, error) {
			if fail == "connect" {
				return "", "", err
			}
			return "origin", "secret", nil
		}}
		receipt := disableReceipt(h, func(o, k string, s updateState) error {
			sent = true
			if o != "origin" || k != "secret" || s.Managed || s.State != "idle" || s.Kind != h.kind {
				t.Fatal("invalid status")
			}
			if fail == "send" {
				return err
			}
			return nil
		})
		if sent != (fail != "connect") || strings.Contains(receipt, "unconfirmed") != (fail != "") || strings.Contains(receipt, "secret") || strings.Contains(receipt, "sensitive") || !strings.Contains(receipt, "disabled on this machine") {
			t.Fatal("unexpected receipt")
		}
	}
}
