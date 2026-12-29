package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/shady-labs/downbad-agent/internal/agentrelease"
)

func init() { lifecycleCommand = manageUpdates }

// One command owns the host lock until any rollback and reporting have finished.
type updateRun struct {
	host                   updateHost
	journal                *updateJournal
	origin, token, command string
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
		return h.disable(s)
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
	u := updateRun{h, s, origin, token, command}
	if interrupted {
		_ = u.send("rolled_back")
		if command == "run" {
			return nil
		}
	}
	if (command == "setup" || command == "enable") && newerTag(s.Current, agentVersion) {
		return errors.New("run the current verified agent release instead")
	}
	if command == "setup" {
		return u.setup()
	}
	return u.check()
}

func (h updateHost) disable(s *updateJournal) error {
	// Desktop uninstall may follow an interrupted first registration,
	// where the task already exists but the journal was never committed.
	if !s.Managed && h.kind != "windows" && h.kind != "macos" {
		return nil
	}
	if err := unscheduleUpdate(h); err != nil {
		return err
	}
	s.Managed = false
	if err := h.save(s); err != nil {
		return err
	}
	fmt.Println(disableReceipt(h, lifecycleState))
	return nil
}

func (u updateRun) send(state string) error {
	s := u.journal
	return lifecycleState(u.origin, u.token, updateState{
		Kind: u.host.kind, State: state, Managed: s.Managed, Latest: s.Latest,
		CheckedAt: s.CheckedAt, UpdatedAt: s.UpdatedAt, CheckID: s.CheckID,
	})
}

// Setup follows installation. Migrating a different binary requires enable
// and a signed manifest check, even if the local version label matches.
func (u updateRun) setup() error {
	h, s := u.host, u.journal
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
	}
	if err = h.register(agentVersion, data); err != nil {
		return err
	}
	s.Current, s.Managed = agentVersion, true
	if err := h.save(s); err != nil {
		return err
	}
	_ = u.send("idle")
	return nil
}

func (u updateRun) check() error {
	h, s, command := u.host, u.journal, u.command
	p, err := lifecyclePolicy(u.origin, u.token)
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
		if s.Latest == "" || s.nextState(command, p, now) != "updating" {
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
		_ = u.send("failed")
		return errors.New("invalid or older agent release refused")
	}
	_ = u.send("checking")
	release, err := checkRelease(ctx, tag)
	if err != nil {
		_ = u.send("failed")
		return err
	}
	tag = release.tag
	if newerTag(s.Current, tag) || newerTag(agentVersion, tag) {
		_ = u.send("failed")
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
	if err := h.save(s); err != nil {
		return err
	}
	state := s.nextState(command, p, now)
	if state != "updating" {
		fmt.Println("Agent updates:", state, tag)
		return u.send(state)
	}
	if data == nil {
		data, err = release.download(ctx)
		if err != nil {
			_ = u.send("failed")
			return err
		}
	}
	return u.apply(p, data)
}

func (u updateRun) apply(p policy, data []byte) error {
	h, s, tag := u.host, u.journal, u.journal.Latest
	// Downloads and Docker staging can span a policy or maintenance-window change.
	var fresh policy
	deferred := errors.New("policy unavailable or changed; update deferred")
	h.beforeActivate = func() error {
		var err error
		fresh, err = lifecyclePolicy(u.origin, u.token)
		if err != nil || fresh.Pin != p.Pin || newerTag(fresh.Version, tag) || (u.command == "run" && (!fresh.Automatic || !inMaintenanceWindow(fresh.WindowUTC, time.Now()))) {
			return deferred
		}
		if !h.running() {
			return errors.New("existing service stopped before installation")
		}
		if err = u.send("updating"); err != nil {
			return err
		}
		if u.command == "run" && !inMaintenanceWindow(fresh.WindowUTC, time.Now()) {
			return deferred
		}
		return nil
	}
	err := h.swap(s, tag, data, func() bool {
		deadline := time.Now().Add(90 * time.Second)
		for time.Now().Before(deadline) {
			if h.running() {
				last, e := lifecyclePolicy(u.origin, u.token)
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
			_ = u.send("scheduled")
		} else if s.Failed == tag {
			_ = u.send("rolled_back")
		} else {
			_ = u.send("failed")
		}
		return err
	}
	if u.command != "enable" {
		if err = h.register(tag, data); err != nil {
			_ = u.send("failed")
			return err
		}
	}
	fmt.Println("Updated agent and verified the first report:", tag)
	return u.send("current")
}
