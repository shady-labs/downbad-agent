package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"

	"github.com/shady-labs/downbad-agent/internal/proberelease"
)

func TestVerifyLinuxBundle(t *testing.T) {
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pin := base64.StdEncoding.EncodeToString(pub)
	dir := t.TempDir()
	for _, arch := range []string{"amd64", "arm64"} {
		body := []byte("synthetic " + arch)
		raw, e := proberelease.SignLinux(key, arch, proberelease.LinuxCurrent, body)
		if e != nil {
			t.Fatal(e)
		}
		if os.WriteFile(filepath.Join(dir, proberelease.LinuxBinary(arch)), body, 0600) != nil || os.WriteFile(filepath.Join(dir, proberelease.LinuxManifest(arch)), raw, 0600) != nil {
			t.Fatal("fixture")
		}
	}
	if err = verifyLinuxBundle(dir, proberelease.LinuxCurrent, pin); err != nil {
		t.Fatal(err)
	}
	if verifyLinuxBundle(dir, "probe-linux-v0.1.1", pin) == nil {
		t.Fatal("wrong release version accepted")
	}
	if verifyLinuxBundle(dir, proberelease.LinuxCurrent, proberelease.PublicKey) == nil {
		t.Fatal("wrong publisher accepted")
	}
	if os.WriteFile(filepath.Join(dir, proberelease.LinuxBinary("arm64")), []byte("tampered"), 0600) != nil {
		t.Fatal("fixture")
	}
	if verifyLinuxBundle(dir, proberelease.LinuxCurrent, pin) == nil {
		t.Fatal("tampered binary accepted")
	}
}
