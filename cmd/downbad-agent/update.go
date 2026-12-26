package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/shady-labs/downbad-agent/internal/agentrelease"
)

func init() { lifecycleCommand = manageUpdates }

// Keep all authority local. The workspace can choose policy, never a command,
// executable, filesystem path, arbitrary download URL or signing key.
type updateHost struct {
	kind, dir, binary string
	connect           func() (origin, token string, err error)
	running           func() bool
	stop, start       func() error
	prepare           func([]byte) error
	activate, restore func() error
	beforeActivate    func() error
	finish            func()
}

type updateJournal struct {
	Managed                                   bool
	Current, Latest, Pin, Failed, Pending     string
	CheckedAt, UpdatedAt, CheckID, EligibleAt int64
	Phase                                     uint32
}

func atomicUpdateFile(path string, data []byte, mode os.FileMode) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".downbad-stage-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err == nil {
		err = f.Chmod(mode)
	}
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return replaceExecutable(f.Name(), path)
}

// Windows may report the service stopped just before the executable is unlocked.
func replaceExecutable(from, to string) error {
	err := os.Rename(from, to)
	if runtime.GOOS == "windows" {
		for attempt := 0; err != nil && attempt < 25; attempt++ {
			time.Sleep(200 * time.Millisecond)
			err = os.Rename(from, to)
		}
	}
	return err
}

func readExecutable(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > maxAgentBytes || (runtime.GOOS != "windows" && info.Mode()&0022 != 0) {
		return nil, errors.New("expected a protected regular agent executable")
	}
	return os.ReadFile(path)
}
func (h updateHost) journal() (*updateJournal, error) {
	path := filepath.Join(h.dir, "lifecycle.json")
	s := new(updateJournal)
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		var phase [4]byte
		if _, err = rand.Read(phase[:]); err != nil {
			return nil, err
		}
		s.Phase = binary.BigEndian.Uint32(phase[:])
		return s, nil
	}
	if err != nil || json.Unmarshal(raw, s) != nil || (s.Current != "" && !validTag(s.Current)) {
		return nil, errors.New("invalid local update state")
	}
	return s, nil
}
func (h updateHost) save(s *updateJournal) error {
	raw, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return atomicUpdateFile(filepath.Join(h.dir, "lifecycle.json"), raw, 0600)
}

func inMaintenanceWindow(window string, now time.Time) bool {
	if window == "" {
		return true
	}
	parts := strings.Split(window, "-")
	if len(parts) != 2 {
		return false
	}
	for _, p := range parts {
		if _, err := time.Parse("15:04", p); err != nil || len(p) != 5 {
			return false
		}
	}
	t := now.UTC().Format("15:04")
	if parts[0] > parts[1] {
		return t >= parts[0] || t < parts[1]
	}
	return t >= parts[0] && t < parts[1]
}

func (s *updateJournal) nextState(p policy, now time.Time) string {
	if s.Latest != "" && s.Latest == s.Failed {
		return "rolled_back"
	}
	if s.Latest == s.Current && validTag(s.Current) {
		return "current"
	}
	// A pre-version reporter stays anonymous after rollback. Permit only
	// releases newer than the quarantined migration attempt.
	baseline := s.Current
	if baseline == "" {
		baseline = s.Failed
	}
	if !newerTag(s.Latest, baseline) {
		return "failed"
	}
	if !p.Automatic {
		return "available"
	}
	if now.UnixMilli() < s.EligibleAt || !inMaintenanceWindow(p.WindowUTC, now) {
		return "scheduled"
	}
	return "updating"
}

func (h *updateHost) configureNative() {
	prev := h.binary + ".last-good"
	next := h.binary + ".candidate"
	h.prepare = func(data []byte) error {
		original, err := readExecutable(h.binary)
		if err != nil {
			return err
		}
		// Write both files before stopping the service. Keep the original executable
		// permissions for custom systemd units with a non-root service account.
		info, err := os.Stat(h.binary)
		if err != nil {
			return err
		}
		if err = atomicUpdateFile(prev, original, info.Mode().Perm()); err != nil {
			return err
		}
		return atomicUpdateFile(next, data, info.Mode().Perm())
	}
	h.activate = func() error {
		if err := h.stop(); err != nil {
			return err
		}
		if err := replaceExecutable(next, h.binary); err != nil {
			return err
		}
		return h.start()
	}
	h.restore = func() error {
		before, err := readExecutable(prev)
		if err != nil {
			return err
		}
		info, err := os.Stat(prev)
		if err != nil {
			return err
		}
		if err = h.stop(); err != nil {
			return err
		}
		if err = atomicUpdateFile(h.binary, before, info.Mode().Perm()); err != nil {
			return err
		}
		return h.start()
	}
	h.finish = func() { os.Remove(next); os.Remove(prev) }
}

// A pending record survives interruption. Do not mark the new build current
// unless its supervisor and a newly accepted report agree on the version.
func (h updateHost) recover(s *updateJournal) error {
	if s.Pending == "" {
		return nil
	}
	if err := h.restore(); err != nil {
		return errors.New("restore incomplete; check the existing local supervisor before retrying")
	}
	s.Failed, s.Pending = s.Pending, ""
	if err := h.save(s); err != nil {
		return err
	}
	h.finish()
	return nil
}

func (h updateHost) swap(s *updateJournal, tag string, data []byte, health func() bool) error {
	if err := h.prepare(data); err != nil {
		return errors.New("cannot stage signed update or rollback copy")
	}
	if h.beforeActivate != nil {
		if err := h.beforeActivate(); err != nil {
			h.finish()
			return err
		}
	}
	s.Pending = tag
	if err := h.save(s); err != nil {
		s.Pending = ""
		h.finish()
		return err
	}
	if err := h.activate(); err != nil || !health() {
		if err = h.recover(s); err != nil {
			return err
		}
		return errors.New("agent failed to start or report; restored previous installation")
	}
	s.Current, s.Pending, s.Failed, s.UpdatedAt = tag, "", "", time.Now().UnixMilli()
	if err := h.save(s); err != nil {
		return err
	}
	h.finish()
	return nil
}

func (h updateHost) register(tag string, data []byte) error {
	if !validTag(tag) {
		return errors.New("invalid helper version")
	}
	sha := sha256.Sum256(data)
	name := "updater"
	if runtime.GOOS == "windows" {
		name += "-" + tag + "-" + hex.EncodeToString(sha[:8]) + ".exe"
	}
	path := filepath.Join(h.dir, name)
	if existing, err := readExecutable(path); err != nil || sha256.Sum256(existing) != sha {
		if err = atomicUpdateFile(path, data, 0700); err != nil {
			return err
		}
	}
	if err := scheduleUpdate(h, path); err != nil {
		return errors.New("could not install update schedule; check local scheduler permissions")
	}
	// Windows may still have its previous worker open. Retry cleanup on upgrade.
	entries, _ := os.ReadDir(h.dir)
	for _, f := range entries {
		if f.Name() != name && strings.HasPrefix(f.Name(), "updater-") && f.Type().IsRegular() {
			os.Remove(filepath.Join(h.dir, f.Name()))
		}
	}
	return nil
}

func manageUpdates(args []string) error {
	if len(args) < 1 || len(args) > 2 || (len(args) == 2 && (args[1] != "linux" || runtime.GOOS != "linux")) {
		return errors.New("usage: updates setup|enable|check|run|apply|disable [linux]")
	}
	command := args[0]
	if command == "setup" && len(args) == 2 {
		return errors.New("use updates enable linux to verify an existing systemd installation")
	}
	switch command {
	case "setup", "enable", "check", "run", "apply", "disable":
	default:
		return errors.New("unknown update action")
	}
	h, err := platformUpdateHost(len(args) == 2)
	if err != nil {
		return err
	}
	unlock, err := lockUpdates(filepath.Join(h.dir, "lock"))
	if err != nil {
		return errors.New("update already in progress or unavailable")
	}
	defer unlock()
	s, err := h.journal()
	if err != nil {
		return err
	}
	interrupted := s.Pending != ""
	if err = h.recover(s); err != nil {
		return err
	}
	if command == "disable" {
		// Desktop uninstall may follow an interrupted first registration,
		// where the task already exists but the journal was never committed.
		if !s.Managed && h.kind != "windows" && h.kind != "macos" {
			return nil
		}
		if err = unscheduleUpdate(h); err != nil {
			return err
		}
		s.Managed = false
		if err = h.save(s); err != nil {
			return err
		}
		if origin, token, e := h.connect(); e == nil {
			_ = lifecycleState(origin, token, updateState{Kind: h.kind, State: "idle", Managed: false})
		}
		fmt.Println("Automatic update checks disabled on this machine.")
		return nil
	}
	if !s.Managed && command != "setup" && command != "enable" {
		return errors.New("first run updates enable on the enrolled host")
	}
	if !h.running() {
		return errors.New("start the existing reporting service before managing updates")
	}
	origin, token, err := h.connect()
	if err != nil {
		return errors.New("cannot read existing enrollment; check the installation")
	}
	send := func(state string) error {
		return lifecycleState(origin, token, updateState{Kind: h.kind, State: state, Managed: s.Managed, Latest: s.Latest, CheckedAt: s.CheckedAt, UpdatedAt: s.UpdatedAt, CheckID: s.CheckID})
	}
	if interrupted {
		_ = send("rolled_back")
		if command == "run" {
			return nil
		}
	}
	if command == "setup" || command == "enable" {
		if newerTag(s.Current, agentVersion) {
			return errors.New("run the current verified agent release instead")
		}
		// setup follows successful installation. enable is the explicit migration
		// path, and validates the package against the signed public manifest below.
		if command == "setup" {
			path, err := os.Executable()
			if err != nil {
				return err
			}
			data, err := readExecutable(path)
			if err != nil {
				return err
			}
			if h.binary != "" {
				installed, err := readExecutable(h.binary)
				if err != nil || sha256.Sum256(installed) != sha256.Sum256(data) {
					return errors.New("use updates enable to migrate a different installed version")
				}
				data = installed
			}
			if err = h.register(agentVersion, data); err != nil {
				return err
			}
			s.Current, s.Managed = agentVersion, true
			if err = h.save(s); err != nil {
				return err
			}
			_ = send("idle")
			return nil
		}
	}
	p, err := lifecyclePolicy(origin, token)
	if err != nil {
		return errors.New("update policy unavailable; existing reporter left intact")
	}
	if p.Version != s.Failed && (newerTag(p.Version, s.Current) || (s.Current == "" && validTag(p.Version))) {
		s.Current = p.Version
	}
	if command == "enable" && newerTag(s.Current, agentVersion) {
		return errors.New("installed agent is newer than this helper")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	now := time.Now()
	if command == "run" && p.CheckID <= s.CheckID && p.Pin == s.Pin && now.UnixMilli()-s.CheckedAt < int64((6*time.Hour)/time.Millisecond) {
		if s.Latest == "" || s.nextState(p, now) != "updating" {
			return nil
		}
	}
	tag := p.Pin
	if command == "enable" {
		if tag != "" && tag != agentVersion {
			return errors.New("review the pinned version before enabling updates")
		}
		tag = agentVersion
	}
	if tag != "" && (!validTag(tag) || newerTag(s.Current, tag) || newerTag(agentVersion, tag)) {
		_ = send("failed")
		return errors.New("invalid or older agent release refused")
	}
	_ = send("checking")
	release, err := checkRelease(ctx, tag)
	if err != nil {
		_ = send("failed")
		return err
	}
	tag = release.tag
	if newerTag(s.Current, tag) || newerTag(agentVersion, tag) {
		_ = send("failed")
		return errors.New("agent downgrade refused")
	}
	if tag != s.Latest {
		s.EligibleAt = now.Add(time.Duration(s.Phase%1440) * time.Minute).UnixMilli()
	}
	s.Latest, s.CheckedAt, s.CheckID, s.Pin = tag, now.UnixMilli(), p.CheckID, p.Pin
	var data []byte
	if command == "enable" {
		exe, e := os.Executable()
		if e != nil {
			return e
		}
		data, err = readExecutable(exe)
		if err != nil || release.sums.Check(agentrelease.Binary(runtime.GOOS, runtime.GOARCH), data) != nil {
			return errors.New("use an unmodified signed enrollment binary")
		}
		if err = h.register(tag, data); err != nil {
			return err
		}
		s.Managed = true
	}
	if err = h.save(s); err != nil {
		return err
	}
	state := s.nextState(p, now)
	if (command == "enable" || command == "apply") && tag != s.Current {
		state = "updating"
	}
	if command == "check" && state == "updating" {
		state = "available"
	}
	if state != "updating" {
		fmt.Println("Agent updates:", state, tag)
		return send(state)
	}
	if data == nil {
		data, err = release.download(ctx)
		if err != nil {
			_ = send("failed")
			return err
		}
	}
	// Downloads and Docker staging can span a policy or maintenance-window change.
	var fresh policy
	deferred := errors.New("policy unavailable or changed; update deferred")
	h.beforeActivate = func() error {
		var err error
		fresh, err = lifecyclePolicy(origin, token)
		if err != nil || fresh.Pin != p.Pin || newerTag(fresh.Version, tag) || (command == "run" && (!fresh.Automatic || !inMaintenanceWindow(fresh.WindowUTC, time.Now()))) {
			return deferred
		}
		if !h.running() {
			return errors.New("existing service stopped before installation")
		}
		if err = send("updating"); err != nil {
			return err
		}
		if command == "run" && !inMaintenanceWindow(fresh.WindowUTC, time.Now()) {
			return deferred
		}
		return nil
	}
	err = h.swap(s, tag, data, func() bool {
		deadline := time.Now().Add(90 * time.Second)
		for time.Now().Before(deadline) {
			if h.running() {
				last, e := lifecyclePolicy(origin, token)
				if e == nil && last.Version == tag && last.ReportedAt > fresh.ReportedAt {
					return true
				}
			}
			time.Sleep(4 * time.Second)
		}
		return false
	})
	if err != nil {
		if errors.Is(err, deferred) {
			_ = send("scheduled")
		} else if s.Failed == tag {
			_ = send("rolled_back")
		} else {
			_ = send("failed")
		}
		return err
	}
	if command != "enable" {
		if err = h.register(tag, data); err != nil {
			_ = send("failed")
			return err
		}
	}
	fmt.Println("Updated agent and verified the first report:", tag)
	return send("current")
}
