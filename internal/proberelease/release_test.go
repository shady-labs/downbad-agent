package proberelease

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"testing"
)

func TestLinuxArchitectureAndChannelSignatures(t *testing.T) {
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pin := base64.StdEncoding.EncodeToString(pub)
	body := []byte("synthetic executable")
	for _, arch := range []string{"amd64", "arm64"} {
		raw, err := SignLinux(key, arch, LinuxCurrent, body)
		if err != nil {
			t.Fatal(err)
		}
		tag, digest, err := VerifyLinux(pin, arch, raw)
		if err != nil || tag != LinuxCurrent || !Matches(digest, body) {
			t.Fatal("valid Linux release rejected")
		}
		other := "arm64"
		if arch == other {
			other = "amd64"
		}
		if _, _, err = VerifyLinux(pin, other, raw); err == nil {
			t.Fatal("cross-architecture update accepted")
		}
		if _, _, err = Verify(pin, raw); err == nil {
			t.Fatal("Linux signature accepted by Windows")
		}
		if _, _, err = VerifyLinux(pin, arch, append(raw, 'x')); err == nil {
			t.Fatal("tampered manifest")
		}
	}
	windows, err := Sign(key, Current, body)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = VerifyLinux(pin, "amd64", windows); err == nil {
		t.Fatal("Windows signature accepted by Linux")
	}
	if _, err = SignLinux(key, "386", LinuxCurrent, body); err == nil {
		t.Fatal("unsupported architecture")
	}
	if _, err = SignLinux(key, "amd64", Current, body); err == nil {
		t.Fatal("wrong channel tag")
	}
	if LinuxNewer(Current, LinuxCurrent) || Newer(LinuxCurrent, Current) || LinuxNewer("probe-linux-v0.0.9", LinuxCurrent) || !LinuxNewer("probe-linux-v9999.0.1", LinuxCurrent) {
		t.Fatal("channel or rollback confusion")
	}
}
