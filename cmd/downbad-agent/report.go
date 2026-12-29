package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Host builds initialize from VERSION. The slim Docker build injects it at build time.
var agentVersion = "dev"
var lifecycleCommand func([]string) error

func platformKind() string {
	switch runtime.GOOS {
	case "windows":
		return "windows"
	case "darwin":
		return "macos"
	default:
		if _, err := os.Stat("/.dockerenv"); err == nil || os.Getenv("OVERLINE_DISK_PATH") == "/disk" {
			return "docker"
		}
		return "linux"
	}
}

const reportPeriod = 30 * time.Second

// Never forward the credential to a redirect target or retry within a sample.
func reportingClient(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
}

type sample struct {
	Interfaces []interfaceReport `json:"interfaces,omitempty"`
	OS         string            `json:"os"`
	Services   services          `json:"services"`
	CPU        int               `json:"cpu"`
	Memory     uint64            `json:"memory"`
	MemoryUsed uint64            `json:"memoryUsed"`
	Disk       uint64            `json:"disk"`
	DiskUsed   uint64            `json:"diskUsed"`
	RX         uint64            `json:"rx"`
	TX         uint64            `json:"tx"`
	Uptime     uint64            `json:"uptime"`
	Cores      int               `json:"cores"`
	Kernel     string            `json:"kernel"`
	Arch       string            `json:"arch"`
}

func rate(before, after uint64, seconds float64) uint64 {
	if after < before || seconds <= 0 {
		return 0
	}
	return uint64(float64(after-before) / seconds)
}

var errLegacy = errors.New("receiver does not support observation quality, next report will use legacy fields")

// One attempt per sample. Limit fallback to the old receiver's explicit schema
// rejection. Re-probe after ten minutes so an API upgrade restores coverage.
type sender struct {
	legacyUntil time.Time
	interfaces  bool
}

func (r *sender) send(ctx context.Context, client *http.Client, endpoint, token string, s sample) error {
	if time.Now().Before(r.legacyUntil) {
		s.Services.ObservationQuality = nil
	}
	if !r.interfaces || s.Services.ObservationQuality == nil {
		s.Interfaces = nil
	}
	r.interfaces = false
	err := r.report(ctx, client, endpoint, token, s)
	if errors.Is(err, errLegacy) {
		if len(s.Interfaces) > 0 {
			// The receiver rolled back. Preserve observation quality while
			// dropping the new field on the next scheduled sample.
			return errInterfacesUnsupported
		}
		r.legacyUntil = time.Now().Add(10 * time.Minute)
	}
	return err
}

func (r *sender) report(ctx context.Context, client *http.Client, endpoint, token string, s sample) error {
	body, err := json.Marshal(s)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	if agentVersion != "dev" {
		meta, _ := json.Marshal(struct {
			Version string `json:"version"`
			Kind    string `json:"kind"`
		}{agentVersion, platformKind()})
		req.Header.Set("Downbad-Agent", string(meta))
	}
	res, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		// Transport errors can quote data returned by the remote endpoint.
		return errConnection
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusBadRequest && s.Services.ObservationQuality != nil {
		var rejection struct{ Error string }
		if json.NewDecoder(io.LimitReader(res.Body, 4096)).Decode(&rejection) == nil && rejection.Error == "Unsupported report field." {
			return errLegacy
		}
	} else {
		io.Copy(io.Discard, io.LimitReader(res.Body, 4096))
	}
	if res.StatusCode != 204 {
		return reportRejection(res.StatusCode)
	}
	r.interfaces = res.Header.Get("Pninefive-Interfaces") == "1"
	return nil
}

var errInterfacesUnsupported = errors.New("receiver no longer supports interface reports")
var errConnection = errors.New("report request failed. Check the connection to the dashboard")

type reportRejection int

func (r reportRejection) Error() string { return fmt.Sprintf("report rejected: HTTP %d", int(r)) }

// The Linux installer exports only main, report and services. Keep the shared
// collector here so the offline build also uses the exact same wire format.
const maxBps = 1_000_000_000_000_000

type interfaceReport struct {
	Slot     int     `json:"slot"`
	State    string  `json:"state"`
	RX       *uint64 `json:"rxBps,omitempty"`
	TX       *uint64 `json:"txBps,omitempty"`
	Capacity uint64  `json:"capacityBps,omitempty"`
}

// Identity is only compared in memory. A new device with the old name
// must never inherit counters from its predecessor.
type localInterface struct {
	slot     int
	name     string
	capacity uint64
	index    int
	hardware string
	rx, tx   uint64
	seen     bool
}

type networkSnapshot struct {
	selected []localInterface
	invalid  bool
}

var interfaceLine = regexp.MustCompile(`^([1-8])[ \t]+(-|[1-9][0-9]{0,15}[KMGT]?bps)[ \t]+([^\x00-\x1f\x7f]+)$`)

func parseInterfaces(data string) networkSnapshot {
	var result networkSnapshot
	invalid := networkSnapshot{invalid: true}
	if len(data) > 4096 || !utf8.ValidString(data) {
		return invalid
	}
	for _, line := range strings.Split(data, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		m := interfaceLine.FindStringSubmatch(line)
		if m == nil || len(m[3]) > 256 {
			return invalid
		}
		n := localInterface{slot: int(m[1][0] - '0'), name: m[3]}
		if m[2] != "-" {
			raw := strings.TrimSuffix(m[2], "bps")
			unit := uint64(1)
			if power := strings.IndexByte("KMGT", raw[len(raw)-1]); power >= 0 {
				for i := 0; i <= power; i++ {
					unit *= 1000
				}
				raw = raw[:len(raw)-1]
			}
			count, err := strconv.ParseUint(raw, 10, 64)
			if err != nil || count > maxBps/unit {
				return invalid
			}
			n.capacity = count * unit
		}
		for _, prior := range result.selected {
			if prior.slot == n.slot || prior.name == n.name {
				return invalid
			}
		}
		result.selected = append(result.selected, n)
	}
	return result
}

func readInterfaces(dir string) networkSnapshot {
	path := filepath.Join(dir, "interfaces")
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return networkSnapshot{}
	}
	invalid := networkSnapshot{invalid: true}
	if err != nil || !info.Mode().IsRegular() || info.Size() > 4096 {
		return invalid
	}
	f, err := os.Open(path)
	if err != nil {
		return invalid
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, 4097))
	if err != nil {
		return invalid
	}
	result := parseInterfaces(string(data))
	if len(result.selected) == 0 {
		return result
	}
	all, err := net.Interfaces()
	for i := range result.selected {
		n := &result.selected[i]
		if err != nil {
			n.index = -1
			continue
		}
		for _, device := range all {
			if device.Name == n.name && device.Flags&net.FlagLoopback == 0 {
				n.index = device.Index
				n.hardware = string(device.HardwareAddr)
				break
			}
		}
	}
	return result
}

func (snapshot networkSnapshot) add(name string, rx, tx uint64) {
	for i := range snapshot.selected {
		n := &snapshot.selected[i]
		if n.name == name {
			n.rx, n.tx, n.seen = rx, tx, true
		}
	}
}

func (current networkSnapshot) delta(previous networkSnapshot, before, after time.Time) []interfaceReport {
	if len(current.selected) == 0 {
		return nil
	}
	// Compare wall and monotonic time because sleep can pause the latter.
	elapsed := after.Sub(before)
	wall := after.Round(0).Sub(before.Round(0))
	if wall <= 0 || wall > 2*reportPeriod {
		elapsed = 0
	}
	var baseline [9]localInterface
	for _, old := range previous.selected {
		baseline[old.slot] = old
	}
	reports := make([]interfaceReport, 0, len(current.selected))
	for _, n := range current.selected {
		reports = append(reports, n.measure(baseline[n.slot], elapsed))
	}
	return reports
}

func (n localInterface) measure(old localInterface, elapsed time.Duration) interfaceReport {
	r := interfaceReport{Slot: n.slot, Capacity: n.capacity}
	switch {
	case n.index == 0:
		r.State = "missing"
	case n.index < 0 || !n.seen:
		r.State = "unavailable"
	case !old.seen || old.index <= 0:
		r.State = "warming"
	case elapsed <= 0 || elapsed > 2*reportPeriod:
		r.State = "unavailable"
	case old.name != n.name || old.index != n.index || old.hardware != n.hardware || old.capacity != n.capacity || n.rx < old.rx || n.tx < old.tx:
		r.State = "reset"
	default:
		rx := float64(n.rx-old.rx) * 8 / elapsed.Seconds()
		tx := float64(n.tx-old.tx) * 8 / elapsed.Seconds()
		if rx > maxBps || tx > maxBps {
			r.State = "unavailable"
		} else {
			in, out := uint64(rx), uint64(tx)
			r.State, r.RX, r.TX = "ok", &in, &out
		}
	}
	return r
}

// Emit a bounded, local diagnostic on transitions and every five minutes
// during a fault. Neither configuration values nor remote errors are logged.
type diagnostics struct {
	lastSuccess, lastLog time.Time
	lastState            string
}

func collectorCode(code string) string {
	switch code {
	case "permission", "invalid", "stale", "limited", "unavailable", "off", "ok", "none", "warming", "reset", "missing":
		return code
	default:
		return "unknown"
	}
}

func (d *diagnostics) observe(now time.Time, s sample, invalidInterfaces bool, err error, emit func(bool, string)) {
	status := "ok"
	switch {
	case err == nil:
		d.lastSuccess = now
	case errors.Is(err, errConnection):
		status = "connection"
	case errors.Is(err, errLegacy), errors.Is(err, errInterfacesUnsupported):
		status = "schema"
	default:
		var rejected reportRejection
		if errors.As(err, &rejected) {
			status = fmt.Sprintf("http_%d", int(rejected))
		} else {
			status = "collection"
		}
	}
	docker, checks := "unknown", "unknown"
	if svc := s.Services; svc.ObservationQuality != nil {
		docker, checks = collectorCode(svc.Docker), collectorCode(svc.Config)
		if svc.DockerIssue != "none" {
			docker = collectorCode(svc.DockerIssue)
		}
		if svc.ChecksIssue != "none" {
			checks = collectorCode(svc.ChecksIssue)
		}
	}
	netState := "off"
	if invalidInterfaces {
		netState = "invalid"
	}
	for _, r := range s.Interfaces {
		// Any fault takes precedence over warming and healthy slots.
		if r.State == "ok" && netState == "warming" {
			continue
		}
		netState = collectorCode(r.State)
		if netState != "ok" && netState != "warming" {
			break
		}
	}
	warn := err != nil || (docker != "off" && docker != "ok") || checks != "ok" || (netState != "off" && netState != "ok" && netState != "warming")
	state := fmt.Sprintf("report=%s docker=%s checks=%s interfaces=%s", status, docker, checks, netState)
	if d.lastState == state && (!warn || now.Sub(d.lastLog) < 5*time.Minute) {
		return
	}
	d.lastLog, d.lastState = now, state
	last := "unknown"
	if !d.lastSuccess.IsZero() {
		last = d.lastSuccess.UTC().Format(time.RFC3339)
	}
	emit(warn, fmt.Sprintf("pninefive version=%s last_success=%s %s", agentVersion, last, state))
}
