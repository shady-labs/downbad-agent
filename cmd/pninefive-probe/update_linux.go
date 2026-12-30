package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	release "github.com/shady-labs/downbad-agent/internal/proberelease"
)

const linuxUpdateOptIn = "linux-updates-enabled"
const linuxActive = "linux-active-release"
const linuxCandidate = "linux-candidate-release"
const linuxPrevious = "linux-previous-release"
const linuxRejected = "linux-rejected-release"
const linuxUpdateCheck = "linux-release-check"
const linuxUpdateOutcome = "linux-update-status"

func linuxUpdatesEnabled(root *os.Root) bool {
	info, err := root.Lstat(linuxUpdateOptIn)
	if err != nil || !info.Mode().IsRegular() || !restricted(info) || info.Size() != 3 {
		return false
	}
	b, err := root.ReadFile(linuxUpdateOptIn)
	return err == nil && string(b) == "v1\n"
}
func linuxChannel() updateChannel {
	arch := runtime.GOARCH
	return updateChannel{release.LinuxCurrent, release.LinuxBinary(arch), release.LinuxManifest(arch), "https://api.github.com/repos/shady-labs/downbad-agent/git/matching-refs/tags/probe-linux-v", "-" + arch, linuxActive, linuxUpdateCheck, release.LinuxNewer, func(pin string, raw []byte) (string, string, error) { return release.VerifyLinux(pin, arch, raw) }, linuxUpdatesEnabled, true}
}
func linuxUpdateStatus(root *os.Root, pin string) {
	fmt.Printf("Linux systemd user service installed; automatic updates %t.\n", linuxUpdatesEnabled(root))
	if build, err := installedChannel(root, filepath.Join(root.Name(), linuxWorker), pin, linuxChannel()); err == nil {
		fmt.Println("Selected worker", build.tag)
	} else {
		fmt.Println("Stored worker update could not be verified; inspect the service before restarting.")
	}
	if info, err := root.Lstat(linuxUpdateCheck); err == nil && info.Mode().IsRegular() && info.Size() <= 32 {
		if raw, e := root.ReadFile(linuxUpdateCheck); e == nil {
			if at, e := strconv.ParseInt(string(raw), 10, 64); e == nil && at > 0 {
				fmt.Println("Last automatic update attempt", time.Unix(at, 0).UTC().Format(time.RFC3339))
			}
		}
	}
	if info, err := root.Lstat(linuxUpdateOutcome); err == nil && info.Mode().IsRegular() && info.Size() <= 32 {
		raw, _ := root.ReadFile(linuxUpdateOutcome)
		switch string(raw) {
		case "checked", "check-failed", "active", "rolled-back":
			fmt.Println("Automatic update result", string(raw))
		}
	}
}

func linuxSetUpdates(root *os.Root, on bool) error {
	if !on {
		if err := root.Remove(linuxUpdateOptIn); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	f, err := root.OpenFile(linuxUpdateOptIn, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if errors.Is(err, os.ErrExist) {
		if linuxUpdatesEnabled(root) {
			return nil
		}
		return errLocal
	}
	if err != nil {
		return err
	}
	_, err = f.WriteString("v1\n")
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		_ = root.Remove(linuxUpdateOptIn)
		return errLocal
	}
	return nil
}

func linuxStoredBuild(root *os.Root, name, baseline, pin string) (probeBuild, error) {
	if info, err := root.Lstat(name); err != nil || !info.Mode().IsRegular() || info.Size() > 1024 || !restricted(info) {
		return probeBuild{}, errUpdate
	}
	if name == linuxPrevious {
		b, err := root.ReadFile(name)
		if err == nil && bytes.Equal(b, []byte("baseline\n")) {
			return probeBuild{release.LinuxCurrent, baseline, nil}, nil
		}
	}
	channel := linuxChannel()
	channel.active = name
	// This also supports a worker whose compiled version equals the manifest.
	channel.baseline = "probe-linux-v0.0.0"
	return installedChannel(root, baseline, pin, channel)
}
func linuxWorkerAllowed(root *os.Root, exe, pin string) bool {
	if exe == filepath.Join(root.Name(), linuxWorker) {
		return true
	}
	for _, name := range []string{linuxActive, linuxCandidate, linuxPrevious} {
		if build, err := linuxStoredBuild(root, name, "", pin); err == nil && build.manifest != nil && build.exe == exe {
			return true
		}
	}
	return false
}

type linuxProcess struct {
	cmd   *exec.Cmd
	input io.WriteCloser
	done  chan struct{}
	err   error
}

func (p *linuxProcess) stop() {
	_ = p.input.Close()
	select {
	case <-p.done:
		return
	case <-time.After(12 * time.Second):
	}
	_ = p.cmd.Process.Kill()
	<-p.done
}
func startLinuxWorker(ctx context.Context, exe string) (*linuxProcess, error) {
	cmd := exec.Command(exe, "worker-run")
	cmd.Stderr = os.Stderr
	input, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	output, err := cmd.StdoutPipe()
	if err != nil {
		_ = input.Close()
		return nil, err
	}
	if err = cmd.Start(); err != nil {
		_ = input.Close()
		_ = output.Close()
		return nil, err
	}
	p := &linuxProcess{cmd: cmd, input: input, done: make(chan struct{})}
	ready := make(chan bool, 1)
	go func() {
		rd := bufio.NewReader(output)
		line, prefix, e := rd.ReadLine()
		ready <- e == nil && !prefix && string(line) == "ready"
		_, _ = io.Copy(os.Stdout, rd)
		p.err = cmd.Wait()
		close(p.done)
	}()
	select {
	case ok := <-ready:
		if ok {
			return p, nil
		}
	case <-ctx.Done():
	case <-time.After(20 * time.Second):
	}
	p.stop()
	return nil, errors.New("Linux probe worker failed its startup check")
}

func linuxRememberPrevious(root *os.Root, current probeBuild) error {
	raw := current.manifest
	if raw == nil {
		raw = []byte("baseline\n")
	}
	return saveUpdate(root, linuxPrevious, raw)
}
func linuxCommit(root *os.Root, previous, next probeBuild) error {
	if err := linuxRememberPrevious(root, previous); err != nil {
		return err
	}
	return saveUpdate(root, linuxActive, next.manifest)
}
func linuxRestore(root *os.Root, current, previous probeBuild) error {
	if current.manifest != nil {
		_ = saveUpdate(root, linuxUpdateOutcome, []byte("rolled-back"))
		if err := saveUpdate(root, linuxRejected, current.manifest); err != nil {
			return err
		}
	}
	if previous.manifest == nil {
		if err := root.Remove(linuxActive); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	} else if err := saveUpdate(root, linuxActive, previous.manifest); err != nil {
		return err
	}
	return nil
}
func linuxCleanup(root *os.Root, keep ...string) {
	f, err := root.Open(".")
	if err != nil {
		return
	}
	defer f.Close()
	entries, err := f.ReadDir(-1)
	if err != nil {
		return
	}
	for _, entry := range entries {
		name := entry.Name()
		tag, ok := strings.CutSuffix(name, linuxChannel().suffix)
		if !ok || !release.LinuxNewer(tag, "probe-linux-v0.0.0") {
			continue
		}
		retained := false
		for _, exe := range keep {
			if name == filepath.Base(exe) {
				retained = true
			}
		}
		if !retained {
			_ = root.Remove(name)
		}
	}
}

// The fixed supervisor owns update metadata. Workers alone hold the identity
// lock, so replacing a process never resets its key, cadence or daily budget.
func superviseLinux(ctx context.Context, root *os.Root, baseline, pin string, get updateFetch, initial, grace time.Duration) error {
	lease, err := root.OpenFile("linux-supervisor.lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer lease.Close()
	if lock(lease) != nil {
		return errBusy
	}
	channel := linuxChannel()
	current, err := installedChannel(root, baseline, pin, channel)
	if err != nil {
		return err
	}
	_ = root.Remove(linuxCandidate)
	previous, prevErr := linuxStoredBuild(root, linuxPrevious, baseline, pin)
	if prevErr != nil || !channel.newer(current.tag, previous.tag) || channel.newer(channel.baseline, previous.tag) {
		previous = probeBuild{}
	}
	process, err := startLinuxWorker(ctx, current.exe)
	if err != nil && previous.exe != "" {
		if err = linuxRestore(root, current, previous); err != nil {
			return err
		}
		current = previous
		previous = probeBuild{}
		process, err = startLinuxWorker(ctx, current.exe)
	}
	if err != nil {
		return err
	}
	defer func() {
		if process != nil {
			process.stop()
		}
	}()
	timer := time.NewTimer(initial)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-process.done:
			if ctx.Err() != nil || process.err == nil {
				return nil
			}
			if previous.exe == "" {
				return process.err
			}
			if err = linuxRestore(root, current, previous); err != nil {
				return err
			}
			current = previous
			previous = probeBuild{}
			process, err = startLinuxWorker(ctx, current.exe)
			if err != nil {
				return err
			}
			continue
		case <-timer.C:
		}
		timer.Reset(time.Minute)
		if !channel.enabled(root) || paused(root) {
			continue
		}
		floor := current.tag
		if b, e := root.ReadFile(linuxRejected); e == nil {
			tag, _, e := channel.verify(pin, b)
			if e != nil {
				return errUpdate
			}
			if channel.newer(tag, floor) {
				floor = tag
			}
		}
		beforeCheck, _ := root.ReadFile(channel.checked)
		fetchCtx, cancel := context.WithCancel(ctx)
		type prepared struct {
			build probeBuild
			err   error
		}
		result := make(chan prepared, 1)
		go func() {
			b, e := stageChannel(fetchCtx, root, floor, pin, time.Now(), get, channel)
			result <- prepared{b, e}
		}()
		ticker := time.NewTicker(time.Second)
		var candidate prepared
	wait:
		for {
			select {
			case <-ctx.Done():
				cancel()
				<-result
				ticker.Stop()
				return nil
			case <-process.done:
				cancel()
				<-result
				candidate = prepared{err: errUpdate}
				break wait
			case <-ticker.C:
				if !channel.enabled(root) || paused(root) {
					cancel()
				}
			case candidate = <-result:
				break wait
			}
		}
		cancel()
		ticker.Stop()
		next := candidate.build
		afterCheck, _ := root.ReadFile(channel.checked)
		if !bytes.Equal(beforeCheck, afterCheck) {
			outcome := "checked"
			if candidate.err != nil {
				outcome = "check-failed"
			}
			_ = saveUpdate(root, linuxUpdateOutcome, []byte(outcome))
		}
		if candidate.err != nil || next.tag == "" || !channel.enabled(root) || paused(root) || ctx.Err() != nil {
			linuxCleanup(root, current.exe, previous.exe)
			continue
		}
		if err = saveUpdate(root, linuxCandidate, next.manifest); err != nil {
			continue
		}
		process.stop()
		process = nil
		if ctx.Err() != nil || paused(root) {
			_ = root.Remove(linuxCandidate)
			return nil
		}
		if !channel.enabled(root) {
			_ = root.Remove(linuxCandidate)
			process, err = startLinuxWorker(ctx, current.exe)
			if err != nil {
				return err
			}
			continue
		}
		process, err = startLinuxWorker(ctx, next.exe)
		if err == nil {
			select {
			case <-ctx.Done():
				return nil
			case <-process.done:
				err = errUpdate
			case <-time.After(grace):
				if !channel.enabled(root) || paused(root) {
					err = errUpdate
				} else {
					err = linuxCommit(root, current, next)
				}
			}
		}
		if err != nil {
			if process != nil {
				process.stop()
				process = nil
			}
			if e := saveUpdate(root, linuxRejected, next.manifest); e != nil {
				return e
			}
			_ = root.Remove(linuxCandidate)
			_ = root.Remove(filepath.Base(next.exe))
			if ctx.Err() != nil || paused(root) {
				return nil
			}
			process, err = startLinuxWorker(ctx, current.exe)
			if err != nil {
				return err
			}
			_ = saveUpdate(root, linuxUpdateOutcome, []byte("rolled-back"))
			fmt.Println("Linux update was not activated; previous worker restored.")
			continue
		}
		_ = root.Remove(linuxCandidate)
		previous = current
		current = next
		linuxCleanup(root, current.exe, previous.exe)
		_ = saveUpdate(root, linuxUpdateOutcome, []byte("active"))
		fmt.Println("Linux probe worker updated to", current.tag)
	}
}
