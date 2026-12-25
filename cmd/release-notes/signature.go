package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/shady-labs/downbad-agent/internal/agentrelease"
)

// Read the seed once, before any tests, builds or gh subprocesses.
func signingKey(dry bool) (ed25519.PrivateKey, error) {
	raw := os.Getenv("AGENT_SIGNING_SEED")
	if err := os.Unsetenv("AGENT_SIGNING_SEED"); err != nil {
		return nil, err
	}
	if dry {
		_, key, err := ed25519.GenerateKey(rand.Reader)
		return key, err
	}
	seed, err := base64.StdEncoding.DecodeString(raw)
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, errors.New("set the protected AGENT_SIGNING_SEED before publication")
	}
	key := ed25519.NewKeyFromSeed(seed)
	if base64.StdEncoding.EncodeToString(key.Public().(ed25519.PublicKey)) != os.Getenv("AGENT_VERIFY_KEY") {
		return nil, errors.New("AGENT_VERIFY_KEY does not match the signing key")
	}
	return key, nil
}

func signBundle(dir, tag string, key ed25519.PrivateKey) (asset, error) {
	sums, err := os.ReadFile(filepath.Join(dir, "SHA256SUMS"))
	if err != nil {
		return asset{}, err
	}
	sig := agentrelease.Sign(key, tag, sums) + "\n"
	trusted := base64.StdEncoding.EncodeToString(key.Public().(ed25519.PublicKey))
	manifest, err := agentrelease.Verify(trusted, tag, sums, sig)
	if err != nil {
		return asset{}, err
	}
	for _, name := range agentrelease.Files() {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return asset{}, err
		}
		if err := manifest.Check(name, data); err != nil {
			return asset{}, err
		}
	}
	const name = "SHA256SUMS.sig"
	if err := os.WriteFile(filepath.Join(dir, name), []byte(sig), 0644); err != nil {
		return asset{}, err
	}
	return asset{Name: name, State: "uploaded", Digest: fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(sig)))}, nil
}

// Recovery of a partial upload still requires all nine assets. Fetch only
// the signature and manifest then compare GitHub's digests for every asset.
func verifyDraft(r release) error {
	if len(r.Assets) != 9 || r.Prerelease || !stable.MatchString(r.Tag) {
		return errors.New("expected a complete signed stable release")
	}
	download := func(name string, limit int) ([]byte, error) {
		for _, a := range r.Assets {
			if a.Name == name && a.ID > 0 {
				data, err := exec.Command("gh", "api", fmt.Sprintf("%s/assets/%d", api, a.ID), "-H", "Accept: application/octet-stream").Output()
				if err != nil || len(data) > limit {
					return nil, errors.New("cannot verify uploaded signing metadata")
				}
				return data, nil
			}
		}
		return nil, errors.New("missing signing metadata")
	}
	sums, err := download("SHA256SUMS", 4096)
	if err != nil {
		return err
	}
	sig, err := download("SHA256SUMS.sig", 256)
	if err != nil {
		return err
	}
	return verifyDraftDigests(r, sums, sig, os.Getenv("AGENT_VERIFY_KEY"))
}

func verifyDraftDigests(r release, sums, sig []byte, public string) error {
	manifest, err := agentrelease.Verify(public, r.Tag, sums, string(sig))
	if err != nil {
		return err
	}
	manifest["SHA256SUMS"] = fmt.Sprintf("%x", sha256.Sum256(sums))
	manifest["SHA256SUMS.sig"] = fmt.Sprintf("%x", sha256.Sum256(sig))
	var assets []asset
	for name, digest := range manifest {
		assets = append(assets, asset{Name: name, Digest: "sha256:" + digest})
	}
	return verifyUpload(r, r.Target, assets)
}
