package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestManifestAndUpload(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "sample"), []byte("abc"), 0600); err != nil {
		t.Fatal(err)
	}
	files, err := manifest(dir, []string{"sample"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "SHA256SUMS"))
	if err != nil || string(b) != "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad  sample\n" {
		t.Fatalf("bad manifest %s %v", b, err)
	}
	if len(files) != 2 || files[1].Name != "SHA256SUMS" {
		t.Fatal(files)
	}
	r := release{Target: "current", Draft: true, Assets: []asset{files[1], files[0]}}
	if err := verifyUpload(r, "current", files); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*release){
		"missing":        func(r *release) { r.Assets = r.Assets[:1] },
		"duplicate":      func(r *release) { r.Assets[0] = r.Assets[1] },
		"wrong target":   func(r *release) { r.Target = "other" },
		"changed binary": func(r *release) { r.Assets[1].Digest = "sha256:wrong" },
		"missing digest": func(r *release) { r.Assets[0].Digest = "" },
		"incomplete":     func(r *release) { r.Assets[0].State = "starter" },
		"published":      func(r *release) { r.Draft = false },
		"prerelease":     func(r *release) { r.Prerelease = true },
	} {
		t.Run(name, func(t *testing.T) {
			copy := r
			copy.Assets = append([]asset{}, r.Assets...)
			change(&copy)
			if verifyUpload(copy, "current", files) == nil {
				t.Fatal("unsafe publication")
			}
		})
	}
}

func TestStableTag(t *testing.T) {
	if !stable.MatchString("v1.10.20") {
		t.Fatal("stable version rejected")
	}
	for _, tag := range []string{"v01.2.3", "v1", "release", "v1.2.3-rc.1", "v1.2.3/other"} {
		if stable.MatchString(tag) {
			t.Fatal(tag)
		}
	}
}
