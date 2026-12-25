package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"os"
	"path/filepath"
	"runtime"

	"github.com/shady-labs/downbad-agent/internal/agentrelease"
)

const maxArtifact = 64 << 20

func readManifest(dir, key, tag string) (agentrelease.Manifest, error) {
	sums, err := readFile(filepath.Join(dir, "SHA256SUMS"), 4096)
	if err != nil {
		return nil, err
	}
	sig, err := readFile(filepath.Join(dir, "SHA256SUMS.sig"), 256)
	if err != nil {
		return nil, err
	}
	return agentrelease.Verify(key, tag, sums, string(sig))
}

func verified(dir string, m agentrelease.Manifest, name string) ([]byte, error) {
	b, err := readFile(filepath.Join(dir, name), maxArtifact)
	if err != nil {
		return nil, err
	}
	return b, m.Check(name, b)
}

func installedName() string {
	switch runtime.GOOS {
	case "windows":
		return "downbad-agent.exe"
	case "linux":
		return "overline-agent"
	default:
		return "downbad-agent"
	}
}

// A protected, self-contained backup handles interruption before or after
// replacement. Restoring twice is safe even if the first attempt succeeded.
func replaceBinary(dir string, stopped bool, next []byte) error {
	if !stopped {
		return errors.New("stop the service and explicitly confirm with -stopped")
	}
	path := filepath.Join(dir, installedName())
	prior := path + ".previous"
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() == 0 || info.Size() > maxArtifact {
		return errors.New("expected an existing agent binary")
	}
	mode := info.Mode().Perm()
	if runtime.GOOS != "windows" && (mode&0111 == 0 || mode&0022 != 0) {
		return errors.New("invalid agent permissions")
	}
	if next == nil {
		backup, err := readFile(prior, maxArtifact+sha256.Size)
		if err != nil || len(backup) <= sha256.Size {
			return errors.New("no valid previous agent")
		}
		next = backup[sha256.Size:]
		sum := sha256.Sum256(next)
		if !bytes.Equal(sum[:], backup[:sha256.Size]) {
			return errors.New("damaged agent backup")
		}
	} else {
		before, err := readFile(path, maxArtifact)
		if err != nil {
			return err
		}
		if bytes.Equal(before, next) {
			return nil
		}
		sum := sha256.Sum256(before)
		if err := replace(prior, append(sum[:], before...), 0600); err != nil {
			return err
		}
	}
	return replace(path, next, mode)
}
