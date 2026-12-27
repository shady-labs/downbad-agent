package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/shady-labs/downbad-agent/internal/agentrelease"
)

var stable = agentrelease.Stable

func command(name string, args ...string) *exec.Cmd {
	c := exec.Command(name, args...)
	c.Stderr = os.Stderr
	c.Stdout = os.Stderr
	return c
}

func git(args ...string) (string, error) {
	c := command("git", args...)
	c.Stdout = nil
	b, err := c.Output()
	return strings.TrimSpace(string(b)), err
}

func preflight(tag string, call request) (string, error) {
	status, err := git("status", "--porcelain")
	if err != nil {
		return "", err
	}
	if status != "" {
		return "", errors.New("release requires a clean checkout")
	}
	head, err := git("rev-parse", "HEAD")
	if err != nil {
		return "", err
	}
	var branch struct{ SHA string }
	if err := call("GET", "repos/"+repo+"/commits/master", nil, &branch); err != nil {
		return "", err
	}
	if head != branch.SHA {
		return "", errors.New("check out the latest agent master before releasing")
	}
	var refs []struct{ Ref string }
	if err := call("GET", "repos/"+repo+"/git/matching-refs/tags/"+tag, nil, &refs); err != nil {
		return "", err
	}
	for _, ref := range refs {
		if ref.Ref == "refs/tags/"+tag {
			return "", errors.New("tag already exists")
		}
	}
	return head, nil
}

func build(dir string) ([]asset, error) {
	for _, args := range [][]string{{"mod", "verify"}, {"vet", "./..."}, {"test", "-race", "-count=1", "./..."}} {
		if err := command("go", args...).Run(); err != nil {
			return nil, err
		}
	}
	var files []string
	for _, platform := range []string{"darwin", "linux", "windows"} {
		for _, arch := range []string{"amd64", "arm64"} {
			name := agentrelease.Binary(platform, arch)
			fmt.Fprintln(os.Stderr, "Building", name)
			c := command("go", "build", "-mod=readonly", "-buildvcs=false", "-trimpath", "-ldflags=-s -w", "-o", filepath.Join(dir, name), "./cmd/downbad-agent")
			c.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS="+platform, "GOARCH="+arch)
			if err := c.Run(); err != nil {
				return nil, err
			}
			files = append(files, name)
		}
	}
	installer := command("go", "run", "./cmd/installer")
	installer.Stdout = nil
	data, err := installer.Output()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "install.sh")
	if err := os.WriteFile(path, data, 0755); err != nil {
		return nil, err
	}
	if err := command("sh", "-n", path).Run(); err != nil {
		return nil, err
	}
	return manifest(dir, append(files, "install.sh"))
}

func manifest(dir string, files []string) ([]asset, error) {
	var sums strings.Builder
	var assets []asset
	for _, name := range files {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, err
		}
		if len(b) == 0 {
			return nil, fmt.Errorf("empty asset %s", name)
		}
		digest := fmt.Sprintf("%x", sha256.Sum256(b))
		fmt.Fprintf(&sums, "%s  %s\n", digest, name)
		assets = append(assets, asset{Name: name, State: "uploaded", Digest: "sha256:" + digest})
	}
	data := []byte(sums.String())
	if err := os.WriteFile(filepath.Join(dir, "SHA256SUMS"), data, 0644); err != nil {
		return nil, err
	}
	return append(assets, asset{Name: "SHA256SUMS", State: "uploaded", Digest: fmt.Sprintf("sha256:%x", sha256.Sum256(data))}), nil
}

func verifyUpload(r release, sha string, assets []asset) error {
	if r.Target != sha || !r.Draft || r.Prerelease || len(r.Assets) != len(assets) {
		return errors.New("unexpected release target, state or asset count")
	}
	expected := map[string]string{}
	for _, a := range assets {
		expected[a.Name] = a.Digest
	}
	for _, a := range r.Assets {
		if a.State != "uploaded" || a.Digest == "" || expected[a.Name] != a.Digest {
			return fmt.Errorf("unverified upload %s", a.Name)
		}
		delete(expected, a.Name)
	}
	return nil
}

func fullRelease(tag string, dry bool, t *template.Template) error {
	// Build the checked-in module without a parent workspace or user build flags.
	for k, v := range map[string]string{"GOWORK": "off", "GOFLAGS": ""} {
		if err := os.Setenv(k, v); err != nil {
			return err
		}
	}
	if !stable.MatchString(tag) {
		return errors.New("expected stable version vX.Y.Z")
	}
	key, err := signingKey(dry)
	if err != nil {
		return err
	}
	var sha string
	if !dry {
		sha, err = preflight(tag, github)
		if err != nil {
			return err
		}
	}
	dir, err := os.MkdirTemp("", "downbad-release-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	assets, err := build(dir)
	if err != nil {
		return err
	}
	signature, err := signBundle(dir, tag, key)
	if err != nil {
		return err
	}
	assets = append(assets, signature)
	if dry {
		body, err := render(t, release{Tag: tag, Body: "GitHub will generate changes from the release commit.", Assets: assets})
		if err != nil {
			return err
		}
		fmt.Println(body)
		return nil
	}
	head, err := preflight(tag, github)
	if err != nil {
		return err
	}
	if head != sha {
		return errors.New("source changed during build")
	}
	var existing []release
	if err := github("GET", api+"?per_page=100", nil, &existing); err != nil {
		return err
	}
	for _, r := range existing {
		if r.Tag == tag {
			return fmt.Errorf("release or draft already exists for %s", tag)
		}
	}
	args := []string{"release", "create", tag, "--repo", repo, "--draft", "--target", sha, "--title", "pninefive agent " + tag, "--notes", ""}
	for _, a := range assets {
		args = append(args, filepath.Join(dir, a.Name))
	}
	if err := command("gh", args...).Run(); err != nil {
		return fmt.Errorf("draft creation failed, inspect GitHub drafts before retrying: %w", err)
	}
	id, err := lookupID(tag)
	if err != nil {
		return err
	}
	return formatRelease(id, tag, true, t, github, func(r release) error {
		if err := verifyUpload(r, sha, assets); err != nil {
			return err
		}
		current, err := preflight(tag, github)
		if err != nil {
			return err
		}
		if current != sha {
			return errors.New("master changed before publication")
		}
		return nil
	})
}
