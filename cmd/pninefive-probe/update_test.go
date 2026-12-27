package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"os"
	"testing"
	"time"

	release "github.com/shady-labs/downbad-agent/internal/proberelease"
)

func updateFixture(t *testing.T, data []byte) (string, updateFetch) {
	t.Helper()
	pub, private, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	const tag = "probe-v9999.0.1"
	manifest, e := release.Sign(private, tag, data)
	if e != nil {
		t.Fatal(e)
	}
	return base64.StdEncoding.EncodeToString(pub), func(_ context.Context, url string, limit int64) ([]byte, error) {
		switch url {
		case tagIndex:
			return []byte(`[{"ref":"refs/tags/probe-v0.2.0"},{"ref":"refs/tags/probe-v9999.0.1"},{"ref":"refs/tags/v99999.0.1"},{"ref":"refs/tags/probe-v99999.0.1/other"}]`), nil
		case downloadBase + tag + "/" + release.Manifest:
			return manifest, nil
		case downloadBase + tag + "/" + release.Binary:
			if limit != 12<<20 {
				return nil, errUpdate
			}
			return data, nil
		}
		return nil, errUpdate
	}
}

func TestServiceUpdates(t *testing.T) {
	for _, test := range []string{"good", "disabled", "wrong publisher", "altered binary", "tampered cache", "rollback", "network"} {
		t.Run(test, func(t *testing.T) {
			dir := t.TempDir()
			r, e := os.OpenRoot(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer r.Close()
			now := time.Now()
			pin, get := updateFixture(t, []byte("signed fixture"))
			current := release.Current
			if test == "disabled" {
				if err := r.WriteFile("updates-disabled", nil, 0600); err != nil {
					t.Fatal(err)
				}
			}
			if test == "wrong publisher" {
				pin = release.PublicKey
			}
			if test == "rollback" {
				current = "probe-v9999.0.2"
			}
			requests := 0
			fetch := func(ctx context.Context, url string, limit int64) ([]byte, error) {
				requests++
				if test == "network" {
					return nil, errors.New("offline")
				}
				if test == "altered binary" && requests == 3 {
					return []byte("bad"), nil
				}
				return get(ctx, url, limit)
			}
			stage, err := stageProbe(t.Context(), r, current, pin, now, fetch)
			switch test {
			case "disabled", "rollback":
				if stage.tag != "" || err != nil || requests > 1 || test == "disabled" && requests != 0 {
					t.Fatal("invalid check", requests, err)
				}
			case "good", "tampered cache":
				if err != nil || stage.tag != "probe-v9999.0.1" {
					t.Fatal(err)
				}
				if e := saveUpdate(r, activeManifest, stage.manifest); e != nil {
					t.Fatal(e)
				}
				if test == "tampered cache" {
					if e = os.WriteFile(stage.exe, []byte("tampered"), 0600); e != nil {
						t.Fatal(e)
					}
				}
				build, e := installed(r, "fallback", pin)
				if test == "good" && (e != nil || build.exe != stage.exe) || test != "good" && e == nil {
					t.Fatal("bad cache validation", e)
				}
			default:
				if err == nil || stage.exe != "" || test == "wrong publisher" && requests > 2 {
					t.Fatal("unsafe update")
				}
			}
			before := requests
			for _, delta := range []time.Duration{-time.Hour, 23 * time.Hour} {
				_, _ = stageProbe(t.Context(), r, current, pin, now.Add(delta), fetch)
				if requests != before {
					t.Fatal("check repeated after restart or clock change")
				}
			}
		})
	}
}
