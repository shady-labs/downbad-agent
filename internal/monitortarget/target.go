// Package monitortarget validates the optional uptime check during enrollment.
package monitortarget

import (
	"errors"
	"net"
	"net/netip"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
)

const enrollmentTarget = "DOWNBAD_MONITOR_TARGET"

// Take consumes the optional target before child processes can inherit it.
// An explicit empty value must not downgrade to host-only enrollment.
func Take() (string, error) {
	target, ok := os.LookupEnv(enrollmentTarget)
	if !ok {
		return "", nil
	}
	if os.Unsetenv(enrollmentTarget) != nil || !validMonitorTarget(target) {
		return "", errors.New("use a public HTTP(S) endpoint or host:port without credentials, escapes, query or fragment for enrollment")
	}
	return target, nil
}

// Keep these restrictions in sync with the API's coverage_target.go.
var (
	hostLabel  = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)
	simplePath = regexp.MustCompile(`^[A-Za-z0-9/._~-]*$`)
	secretPath = regexp.MustCompile(`(?i)(ova_|ovi_|dba_|ovl_|gh[pousr]_|github_pat_|sk-|eyJ[a-z0-9]{8}|[a-z0-9_-]{40,})`)
)

// Reject ambiguous spellings without resolving or probing the endpoint. The
// hosted API independently applies its network policy before every connection.
func validMonitorTarget(target string) bool {
	if len(target) == 0 || len(target) > 300 || strings.ContainsAny(target, "@?#%\\") {
		return false
	}
	for _, r := range target {
		if r < 33 || r > 126 {
			return false
		}
	}
	var host, port string
	if strings.HasPrefix(target, "https://") || strings.HasPrefix(target, "http://") {
		u, err := url.Parse(target)
		if err != nil || u.User != nil || !simplePath.MatchString(u.Path) || secretPath.MatchString(u.Path) || u.String() != target || strings.HasSuffix(u.Host, ":") {
			return false
		}
		for part := range strings.SplitSeq(u.Path, "/") {
			if part == "." || part == ".." {
				return false
			}
		}
		host, port = u.Hostname(), u.Port()
		if u.Scheme == "http" && port == "80" || u.Scheme == "https" && port == "443" {
			return false
		}
		if strings.Contains(host, ":") != strings.HasPrefix(u.Host, "[") {
			return false
		}
		if port != "" && !validTargetPort(port) {
			return false
		}
	} else {
		var err error
		host, port, err = net.SplitHostPort(target)
		if err != nil || net.JoinHostPort(host, port) != target || !validTargetPort(port) {
			return false
		}
	}
	if addr, err := netip.ParseAddr(host); err == nil {
		if addr.String() != host || !addr.IsGlobalUnicast() || addr.IsPrivate() {
			return false
		}
		if addr.Is6() && !netip.MustParsePrefix("2000::/3").Contains(addr) {
			return false
		}
		for _, cidr := range []string{
			"0.0.0.0/8", "100.64.0.0/10", "192.0.0.0/24",
			"192.0.2.0/24", "192.88.99.0/24", "198.18.0.0/15", "198.51.100.0/24",
			"203.0.113.0/24", "240.0.0.0/4", "2001::/23", "2001:db8::/32", "2002::/16", "3fff::/20",
		} {
			if netip.MustParsePrefix(cidr).Contains(addr) {
				return false
			}
		}
		return true
	}
	if len(host) > 253 || !strings.Contains(host, ".") {
		return false
	}
	var last string
	for part := range strings.SplitSeq(host, ".") {
		if !hostLabel.MatchString(part) {
			return false
		}
		last = part
	}
	switch last {
	case "local", "localhost", "internal", "lan", "home", "arpa", "onion", "localdomain":
		return false
	}
	return len(last) >= 2 && last[0] >= 'a' && last[0] <= 'z'
}

func validTargetPort(s string) bool {
	port, err := strconv.ParseUint(s, 10, 16)
	return err == nil && port > 0 && strconv.FormatUint(port, 10) == s
}
