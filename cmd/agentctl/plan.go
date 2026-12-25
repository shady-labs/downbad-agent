package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// The plan contains only public aliases. The host operator separately approves
// an enrolled server and supplies its alias-to-target mapping on this machine.
type check struct {
	Ref      string `json:"ref"`
	Protocol string `json:"protocol"`
}
type plan struct {
	Version  int     `json:"version"`
	Server   string  `json:"server"`
	Revision int32   `json:"revision"`
	Checks   []check `json:"checks"`
	Docker   bool    `json:"docker"`
}
type approval struct {
	Server  string            `json:"server"`
	Docker  bool              `json:"docker"`
	Targets map[string]string `json:"targets"`
}

var alias = regexp.MustCompile("^[a-z][a-z0-9_-]{0,31}$")
var serverID = regexp.MustCompile("^[A-Za-z0-9_-]{1,64}$")
var legacyLabel = regexp.MustCompile("^[A-Za-z0-9_.-]{1,48}$")
var invalid = errors.New("invalid or unauthorized host plan, bindings or existing checks")

const header = "# downbad-plan-v1 "

func loadJSON(path string, v any) error {
	b, err := readFile(path, 16384)
	if err != nil {
		return invalid
	}
	if !uniqueKeys(json.NewDecoder(bytes.NewReader(b)), 0) {
		return invalid
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if d.Decode(v) != nil || d.Decode(new(any)) != io.EOF {
		return invalid
	}
	return nil
}

// Reject ambiguous input, including case variants of a field.
func uniqueKeys(d *json.Decoder, depth int) bool {
	if depth > 4 {
		return false
	}
	tok, err := d.Token()
	if err != nil || tok == nil {
		return false
	}
	delim, ok := tok.(json.Delim)
	if !ok {
		return true
	}
	seen := map[string]bool{}
	for d.More() {
		if delim == '{' {
			key, err := d.Token()
			name, ok := key.(string)
			if err != nil || !ok || seen[name] || name != strings.ToLower(name) {
				return false
			}
			seen[name] = true
		}
		if !uniqueKeys(d, depth+1) {
			return false
		}
	}
	_, err = d.Token()
	return err == nil
}

// Keep generated rows inside the legacy collector's private-check grammar.
func protocol(target string) string {
	if len(target) > 512 || len(strings.Fields(target)) != 1 || strings.TrimSpace(target) != target || strings.ContainsAny(target, "?#") {
		return ""
	}
	u, err := url.Parse(target)
	if err != nil || u.User != nil {
		return ""
	}
	host := u.Hostname()
	if host != "localhost" {
		ip, err := netip.ParseAddr(host)
		if err != nil || ip.Zone() != "" || !(ip.IsPrivate() || ip.IsLoopback()) {
			return ""
		}
	}
	if u.Port() != "" {
		port, err := strconv.Atoi(u.Port())
		if err != nil || port < 1 || port > 65535 {
			return ""
		}
	} else if u.Scheme == "tcp" || strings.HasSuffix(u.Host, ":") {
		return ""
	}
	switch u.Scheme {
	case "tcp":
		if u.Path != "" {
			return ""
		}
	case "http", "https":
	default:
		return ""
	}
	return u.Scheme
}

func apply(dir, path string, mount bool) error {
	var p plan
	var a approval
	bindings := filepath.Join(dir, "bindings.json")
	info, err := os.Lstat(bindings)
	if err != nil || runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0 {
		return errors.New("require private host bindings.json")
	}
	if loadJSON(path, &p) != nil || loadJSON(bindings, &a) != nil || p.Version != 1 || p.Revision < 1 || !serverID.MatchString(p.Server) || p.Server != a.Server || len(p.Checks) > 8 || len(p.Checks) == 0 && !p.Docker {
		return invalid
	}
	if p.Docker {
		snapshot := filepath.Join(dir, "docker")
		info, err := os.Lstat(snapshot)
		if runtime.GOOS == "windows" || !a.Docker || err != nil || time.Since(info.ModTime()) < 0 || time.Since(info.ModTime()) > 150*time.Second {
			return errors.New("Docker requires a permitted, supported, fresh local snapshot")
		}
		rows, err := readFile(snapshot, 1<<20)
		if err != nil {
			return invalid
		}
		for _, row := range strings.Split(strings.TrimSuffix(string(rows), "\n"), "\n") {
			fields := strings.Split(row, "\t")
			if row != "" && (len(fields) != 3 || len(fields[0]) > 128 || len(fields[1]) > 24 || len(row) >= 65535) {
				return invalid
			}
		}
	}
	checks := filepath.Join(dir, "checks")
	old, err := readFile(checks, 32768)
	if err != nil && !os.IsNotExist(err) {
		return invalid
	}
	next, err := mergeChecks(old, p, a)
	if err != nil || bytes.Equal(old, next) {
		return err
	}
	mode := os.FileMode(0600)
	if mount {
		if runtime.GOOS != "linux" {
			return invalid
		}
		parent, err := os.Stat(filepath.Dir(filepath.Clean(dir)))
		if err != nil || parent.Mode().Perm()&0077 != 0 {
			return errors.New("protect the parent of the Linux services directory first")
		}
		mode = 0644
	} else if info, err := os.Stat(checks); err == nil && runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0 {
		return errors.New("expected private checks or explicit -docker-mount")
	}
	return replace(checks, next, mode)
}

// Commit the revision and the actual checks together. Legacy agents ignore
// comment lines, so the same file works before and after an agent upgrade.
func mergeChecks(old []byte, p plan, a approval) ([]byte, error) {
	lines := strings.Split(strings.TrimSuffix(string(old), "\n"), "\n")
	if len(old) == 0 {
		lines = nil
	}
	var previous int64
	if len(lines) > 0 && strings.HasPrefix(lines[0], header) {
		fields := strings.Fields(strings.TrimPrefix(lines[0], header))
		if len(fields) != 3 || fields[0] != p.Server {
			return nil, invalid
		}
		var err error
		previous, err = strconv.ParseInt(fields[1], 10, 32)
		if err != nil || previous < 1 || previous > int64(p.Revision) {
			return nil, invalid
		}
		lines = lines[1:]
	}
	index := map[string]int{}
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, strings.TrimSpace(header)) {
			return nil, invalid
		}
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) != 2 || !legacyLabel.MatchString(parts[0]) || protocol(parts[1]) == "" {
			return nil, invalid
		}
		if _, ok := index[parts[0]]; ok {
			return nil, invalid
		}
		index[parts[0]] = i
	}
	seen := map[string]bool{}
	for _, c := range p.Checks {
		target := a.Targets[c.Ref]
		if seen[c.Ref] || !alias.MatchString(c.Ref) || c.Protocol == "" || protocol(target) != c.Protocol {
			return nil, invalid
		}
		seen[c.Ref] = true
		row := c.Ref + " " + target
		if i, ok := index[c.Ref]; ok {
			lines[i] = row
		} else {
			index[c.Ref] = len(lines)
			lines = append(lines, row)
		}
	}
	if len(index) > 8 {
		return nil, invalid
	}
	encoded, err := json.Marshal(p)
	if err != nil {
		return nil, invalid
	}
	marker := fmt.Sprintf("%s%s %d %x", header, p.Server, p.Revision, sha256.Sum256(encoded))
	next := []byte(strings.Join(append([]string{marker}, lines...), "\n") + "\n")
	if len(next) > 32768 || previous == int64(p.Revision) && !bytes.Equal(next, old) {
		return nil, invalid
	}
	return next, nil
}
