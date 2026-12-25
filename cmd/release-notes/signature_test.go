package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"

	"github.com/shady-labs/downbad-agent/internal/agentrelease"
)

func TestSignedRelease(t *testing.T) {
	t.Setenv("AGENT_SIGNING_SEED", "")
	t.Setenv("AGENT_VERIFY_KEY", "")
	if _, err := signingKey(false); err == nil {
		t.Fatal("accepted missing key")
	}
	key, err := signingKey(true)
	if err != nil {
		t.Fatal(err)
	}
	public := base64.StdEncoding.EncodeToString(key.Public().(ed25519.PublicKey))
	seed := base64.StdEncoding.EncodeToString(key.Seed())
	t.Setenv("AGENT_SIGNING_SEED", seed)
	if _, err := signingKey(false); err == nil {
		t.Fatal("accepted unpinned key")
	}
	t.Setenv("AGENT_SIGNING_SEED", seed)
	t.Setenv("AGENT_VERIFY_KEY", public)
	if _, err := signingKey(false); err != nil || os.Getenv("AGENT_SIGNING_SEED") != "" {
		t.Fatal("key handoff")
	}
	dir := t.TempDir()
	for _, name := range agentrelease.Files() {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	files, err := manifest(dir, agentrelease.Files())
	if err != nil {
		t.Fatal(err)
	}
	const tag = "v1.2.3"
	sig, err := signBundle(dir, tag, key)
	if err != nil {
		t.Fatal(err)
	}
	r := release{Tag: tag, Draft: true, Target: "commit", Assets: append(files, sig)}
	sums, err := os.ReadFile(filepath.Join(dir, "SHA256SUMS"))
	if err != nil {
		t.Fatal(err)
	}
	signature, err := os.ReadFile(filepath.Join(dir, sig.Name))
	if err != nil {
		t.Fatal(err)
	}
	if err := verifyDraftDigests(r, sums, signature, public); err != nil {
		t.Fatal(err)
	}
	r.Assets[0].Digest = "bad"
	if err := verifyDraftDigests(r, sums, signature, public); err == nil {
		t.Fatal("accepted tampered draft")
	}
	if err := os.WriteFile(filepath.Join(dir, "install.sh"), []byte("bad"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := signBundle(dir, tag, key); err == nil {
		t.Fatal("signed changed installer")
	}
}
