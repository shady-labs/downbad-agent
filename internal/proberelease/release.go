// Package proberelease defines the Windows service's update trust boundary.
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
	Current   = "probe-v0.3.0"
	PublicKey = "NGtk7y4nPrziWr48Qk5ur/PPiY+gLv2p1xixeSMsLLs="
	domain    = "pninefive-probe/windows-amd64/v1\n"
)

var invalid = errors.New("invalid probe release")
var version = regexp.MustCompile(`^probe-v(0|[1-9][0-9]{0,7})\.(0|[1-9][0-9]{0,7})\.(0|[1-9][0-9]{0,7})$`)

func Newer(tag, current string) bool {
	a, b := version.FindStringSubmatch(tag), version.FindStringSubmatch(current)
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
	if !version.MatchString(tag) || len(body) == 0 {
		return nil, invalid
	}
	sum := sha256.Sum256(body)
	text := tag + "\n" + hex.EncodeToString(sum[:]) + "\n"
	sig := ed25519.Sign(key, []byte(domain+text))
	return []byte(text + base64.StdEncoding.EncodeToString(sig) + "\n"), nil
}

func Verify(pin string, raw []byte) (tag, digest string, err error) {
	fields := strings.Split(string(raw), "\n")
	key, e := base64.StdEncoding.DecodeString(pin)
	if e != nil || len(key) != ed25519.PublicKeySize || len(fields) != 4 || fields[3] != "" || !version.MatchString(fields[0]) || len(fields[1]) != 64 {
		return "", "", invalid
	}
	if _, e = hex.DecodeString(fields[1]); e != nil {
		return "", "", invalid
	}
	sig, e := base64.StdEncoding.DecodeString(fields[2])
	if e != nil || !ed25519.Verify(key, []byte(domain+fields[0]+"\n"+fields[1]+"\n"), sig) {
		return "", "", invalid
	}
	return fields[0], fields[1], nil
}
func Matches(digest string, data []byte) bool {
	sum := sha256.Sum256(data)
	return len(data) > 0 && hex.EncodeToString(sum[:]) == digest
}
