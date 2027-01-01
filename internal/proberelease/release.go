// Package proberelease defines platform-separated probe update trust boundaries.
// A normal agent signature, coordinator job or modified tag cannot authorize a probe.
package proberelease

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"regexp"
	"strconv"
	"strings"
)

const (
	Binary    = "pninefive-probe-windows-amd64.exe"
	Manifest  = "probe-update.txt"
	Current   = "probe-v0.4.0"
	PublicKey = "NGtk7y4nPrziWr48Qk5ur/PPiY+gLv2p1xixeSMsLLs="
	domain    = "pninefive-probe/windows-amd64/v1\n"
)

var invalid = errors.New("invalid probe release")
var version = regexp.MustCompile(`^probe-v(0|[1-9][0-9]{0,7})\.(0|[1-9][0-9]{0,7})\.(0|[1-9][0-9]{0,7})$`)

func Newer(tag, current string) bool { return newer(version, tag, current) }

func newer(pattern *regexp.Regexp, tag, current string) bool {
	a, b := pattern.FindStringSubmatch(tag), pattern.FindStringSubmatch(current)
	if a == nil || b == nil {
		return false
	}
	for i := 1; i <= 3; i++ {
		x, _ := strconv.Atoi(a[i])
		y, _ := strconv.Atoi(b[i])
		if x != y {
			return x > y
		}
	}
	return false
}

func Sign(key ed25519.PrivateKey, tag string, body []byte) ([]byte, error) {
	return sign(version, domain, key, tag, body)
}

func sign(pattern *regexp.Regexp, signingDomain string, key ed25519.PrivateKey, tag string, body []byte) ([]byte, error) {
	if len(key) != ed25519.PrivateKeySize || !pattern.MatchString(tag) || len(body) == 0 {
		return nil, invalid
	}
	sum := sha256.Sum256(body)
	text := tag + "\n" + hex.EncodeToString(sum[:]) + "\n"
	sig := ed25519.Sign(key, []byte(signingDomain+text))
	return []byte(text + base64.StdEncoding.EncodeToString(sig) + "\n"), nil
}

func Verify(pin string, raw []byte) (tag, digest string, err error) {
	return verify(version, domain, pin, raw)
}

func verify(pattern *regexp.Regexp, signingDomain, pin string, raw []byte) (tag, digest string, err error) {
	fields := strings.Split(string(raw), "\n")
	key, e := base64.StdEncoding.DecodeString(pin)
	if e != nil || len(key) != ed25519.PublicKeySize || len(fields) != 4 || fields[3] != "" || !pattern.MatchString(fields[0]) || len(fields[1]) != 64 {
		return "", "", invalid
	}
	if _, e = hex.DecodeString(fields[1]); e != nil {
		return "", "", invalid
	}
	sig, e := base64.StdEncoding.DecodeString(fields[2])
	if e != nil || !ed25519.Verify(key, []byte(signingDomain+fields[0]+"\n"+fields[1]+"\n"), sig) {
		return "", "", invalid
	}
	return fields[0], fields[1], nil
}
func Matches(digest string, data []byte) bool {
	sum := sha256.Sum256(data)
	return len(data) > 0 && hex.EncodeToString(sum[:]) == digest
}

// Linux uses a distinct tag feed and architecture-bound signatures. Windows
// clients never discover Linux-only tags or accept their manifests.
const LinuxCurrent = "probe-linux-v0.2.0"

var linuxVersion = regexp.MustCompile(`^probe-linux-v(0|[1-9][0-9]{0,7})\.(0|[1-9][0-9]{0,7})\.(0|[1-9][0-9]{0,7})$`)

func LinuxNewer(tag, current string) bool { return newer(linuxVersion, tag, current) }
func LinuxBinary(arch string) string {
	if arch != "amd64" && arch != "arm64" {
		return ""
	}
	return "pninefive-probe-linux-" + arch
}
func LinuxManifest(arch string) string {
	if LinuxBinary(arch) == "" {
		return ""
	}
	return "probe-update-linux-" + arch + ".txt"
}
func SignLinux(key ed25519.PrivateKey, arch, tag string, body []byte) ([]byte, error) {
	if LinuxBinary(arch) == "" {
		return nil, invalid
	}
	return sign(linuxVersion, "pninefive-probe/linux-"+arch+"/v1\n", key, tag, body)
}
func VerifyLinux(pin, arch string, raw []byte) (tag, digest string, err error) {
	if LinuxBinary(arch) == "" {
		return "", "", invalid
	}
	return verify(linuxVersion, "pninefive-probe/linux-"+arch+"/v1\n", pin, raw)
}
