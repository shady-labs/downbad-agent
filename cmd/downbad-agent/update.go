package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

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
	data, _, err := readExecutableMode(path)
	return data, err
}

func readExecutableMode(path string) ([]byte, os.FileMode, error) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > maxAgentBytes || (runtime.GOOS != "windows" && info.Mode()&0022 != 0) {
		return nil, 0, errors.New("expected a protected regular agent executable")
	}
	data, err := os.ReadFile(path)
	return data, info.Mode().Perm(), err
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
	if !validWindowUTC(window) {
		return false
	}
	start, end, _ := strings.Cut(window, "-")
	t := now.UTC().Format("15:04")
	if start > end {
		return t >= start || t < end
	}
	return t >= start && t < end
}

func (s *updateJournal) nextState(command string, p policy, now time.Time) string {
	// Manual migration and apply can retry a failed release after verification.
	if (command == "apply" || command == "enable") && s.Latest != s.Current {
		return "updating"
	}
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
	if command == "check" {
		return "available"
	}
	return "updating"
}

func (h *updateHost) configureNative() {
	prev := h.binary + ".last-good"
	next := h.binary + ".candidate"
	h.prepare = func(data []byte) error {
		original, mode, err := readExecutableMode(h.binary)
		if err != nil {
			return err
		}
		// Write both files before stopping the service. Keep the original executable
		// permissions for custom systemd units with a non-root service account.
		if err = atomicUpdateFile(prev, original, mode); err != nil {
			return err
		}
		return atomicUpdateFile(next, data, mode)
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
		before, mode, err := readExecutableMode(prev)
		if err != nil {
			return err
		}
		if err = h.stop(); err != nil {
			return err
		}
		if err = atomicUpdateFile(h.binary, before, mode); err != nil {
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
