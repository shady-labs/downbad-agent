// Package agentrelease authenticates a pinned agent release and its manifest.
package agentrelease

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"regexp"
	"strings"
)

var Stable = regexp.MustCompile(`^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

func Binary(platform, arch string) string {
	name := "downbad-agent-" + platform + "-" + arch
	if platform == "windows" {
		name += ".exe"
	}
	return name
}

func Files() []string {
	var names []string
	for _, platform := range []string{"darwin", "linux", "windows"} {
		for _, arch := range []string{"amd64", "arm64"} {
			names = append(names, Binary(platform, arch))
		}
	}
	return append(names, "install.sh")
}

func message(tag string, sums []byte) []byte {
	return append([]byte("downbad-agent\n"+tag+"\n"), sums...)
}

func Sign(key ed25519.PrivateKey, tag string, sums []byte) string {
	return base64.StdEncoding.EncodeToString(ed25519.Sign(key, message(tag, sums)))
}

type Manifest map[string]string

func Verify(trusted, tag string, sums []byte, signature string) (Manifest, error) {
	invalid := errors.New("invalid agent release signature, version or checksum manifest")
	key, err := base64.StdEncoding.DecodeString(trusted)
	if err != nil || len(key) != ed25519.PublicKeySize || !Stable.MatchString(tag) {
		return nil, invalid
	}
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(signature))
	if err != nil || !ed25519.Verify(key, message(tag, sums), sig) {
		return nil, invalid
	}
	result := Manifest{}
	for _, line := range strings.Split(strings.TrimSuffix(string(sums), "\n"), "\n") {
		value, name, ok := strings.Cut(line, "  ")
		if !ok || len(value) != 64 || result[name] != "" {
			return nil, invalid
		}
		if _, err := hex.DecodeString(value); err != nil {
			return nil, invalid
		}
		result[name] = value
	}
	if len(result) != len(Files()) {
		return nil, invalid
	}
	for _, name := range Files() {
		if result[name] == "" {
			return nil, invalid
		}
	}
	return result, nil
}

func (m Manifest) Check(name string, data []byte) error {
	digest := sha256.Sum256(data)
	if len(data) == 0 || m[name] != hex.EncodeToString(digest[:]) {
		return errors.New("agent download checksum mismatch")
	}
	return nil
}
