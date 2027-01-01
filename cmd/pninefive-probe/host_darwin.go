package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const (
	darwinLabel  = "xyz.pninefive.delhi-probe"
	darwinWorker = "probe-worker"
	darwinNext   = "probe-worker.next"
	maxDarwinBin = 16 << 20
)

var (
	errDarwinControl = errors.New("Could not control the probe login service. Sign in to the Mac desktop as the original user and retry.")
	errDarwinAbsent  = errors.New("probe login service is absent")
)

var darwinLaunchctl = func(args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	data, err := exec.CommandContext(ctx, "/bin/launchctl", args...).Output()
	var exited *exec.ExitError
	if len(args) == 2 && args[0] == "print" && args[1] == darwinDomain()+"/"+darwinLabel && errors.As(err, &exited) && exited.ExitCode() == 113 {
		return nil, errDarwinAbsent
	}
	return data, err
}

func darwinDomain() string { return fmt.Sprintf("gui/%d", os.Getuid()) }

func darwinPlist(root *os.Root, home string) ([]byte, error) {
	if !filepath.IsAbs(home) || strings.ContainsAny(home, "\x00\r\n") || root.Name() != filepath.Join(home, "Library", "Application Support", "pninefive-delhi-probe") {
		return nil, errLocal
	}
	var program, profile bytes.Buffer
	if xml.EscapeText(&program, []byte(filepath.Join(root.Name(), darwinWorker))) != nil || xml.EscapeText(&profile, []byte(home)) != nil {
		return nil, errLocal
	}
	return fmt.Appendf(nil, `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>Label</key><string>%s</string>
<key>Program</key><string>%s</string>
<key>ProgramArguments</key><array><string>%s</string><string>service-run</string></array>
<key>EnvironmentVariables</key><dict><key>HOME</key><string>%s</string></dict>
<key>RunAtLoad</key><true/>
<key>KeepAlive</key><dict><key>SuccessfulExit</key><false/></dict>
<key>ThrottleInterval</key><integer>65</integer>
<key>Umask</key><integer>63</integer>
</dict></plist>
`, darwinLabel, program.String(), program.String(), profile.String()), nil
}

// Use only the original user's LaunchAgents directory. Do not adopt a shared
// directory, a symlink or an existing unit created by something else.
func darwinUnits(home string, create bool) (*os.Root, error) {
	library := filepath.Join(home, "Library")
	for _, dir := range []string{home, library, filepath.Join(library, "Application Support")} {
		if !darwinOwnedDir(dir) {
			return nil, errLocal
		}
	}
	path := filepath.Join(library, "LaunchAgents")
	if create {
		if err := os.Mkdir(path, 0700); err != nil && !errors.Is(err, os.ErrExist) {
			return nil, errLocal
		}
	}
	if !darwinOwnedDir(path) {
		return nil, errLocal
	}
	return os.OpenRoot(path)
}

func darwinOwnedDir(path string) bool {
	info, err := os.Lstat(path)
	if err != nil || !info.IsDir() || info.Mode().Perm()&0022 != 0 {
		return false
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	return ok && int(stat.Uid) == os.Geteuid()
}

func darwinManaged(root *os.Root) bool {
	info, err := root.Lstat(darwinWorker)
	return err == nil && info.Mode().IsRegular() && restricted(info) && info.Mode().Perm()&0100 != 0
}

func darwinUnitMatches(units *os.Root, expected []byte) bool {
	name := darwinLabel + ".plist"
	info, err := units.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || !restricted(info) || info.Size() != int64(len(expected)) {
		return false
	}
	content, err := units.ReadFile(name)
	return err == nil && bytes.Equal(content, expected)
}

func writeDarwinAsset(root *os.Root, name string, mode os.FileMode, source io.Reader) error {
	f, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return errLocal
	}
	n, copyErr := io.Copy(f, io.LimitReader(source, maxDarwinBin+1))
	syncErr := f.Sync()
	closeErr := f.Close()
	if n == 0 || n > maxDarwinBin || copyErr != nil || syncErr != nil || closeErr != nil {
		_ = root.Remove(name)
		return errLocal
	}
	return nil
}

func copyDarwinWorker(root *os.Root, name, source string) error {
	f, err := os.Open(source)
	if err != nil {
		return errLocal
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxDarwinBin || info.Mode().Perm()&0022 != 0 {
		return errLocal
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || int(stat.Uid) != os.Geteuid() {
		return errLocal
	}
	return writeDarwinAsset(root, name, 0700, f)
}

func darwinUnitPath(root *os.Root) string {
	return filepath.Join(filepath.Dir(filepath.Dir(root.Name())), "LaunchAgents", darwinLabel+".plist")
}

func sameDarwinPath(reported, expected string) bool {
	if reported == expected {
		return true
	}
	if !filepath.IsAbs(reported) {
		return false
	}
	// launchd can canonicalize system aliases such as /var and /private/var.
	actualPath, actualErr := filepath.EvalSymlinks(reported)
	expectedPath, expectedErr := filepath.EvalSymlinks(expected)
	return actualErr == nil && expectedErr == nil && actualPath == expectedPath
}

func darwinService(root *os.Root) (loaded, running bool, err error) {
	data, err := darwinLaunchctl("print", darwinDomain()+"/"+darwinLabel)
	if errors.Is(err, errDarwinAbsent) {
		return false, false, nil
	}
	if err != nil {
		return false, false, errDarwinControl
	}
	var path, program string
	for line := range strings.SplitSeq(string(data), "\n") {
		if value, ok := strings.CutPrefix(line, "\tpath = "); ok {
			path = value
		}
		if value, ok := strings.CutPrefix(line, "\tprogram = "); ok {
			program = value
		}
		if line == "\tstate = running" {
			running = true
		}
	}
	if !sameDarwinPath(path, darwinUnitPath(root)) || !sameDarwinPath(program, filepath.Join(root.Name(), darwinWorker)) {
		return false, false, errors.New("A different login service is using the probe label. No service was changed.")
	}
	return true, running, nil
}

func darwinStop(root *os.Root) error {
	if _, err := darwinLaunchctl("print", darwinDomain()); err != nil {
		return errDarwinControl
	}
	loaded, _, err := darwinService(root)
	if err != nil {
		return err
	}
	if loaded {
		if _, err := darwinLaunchctl("bootout", darwinDomain()+"/"+darwinLabel); err != nil {
			return errDarwinControl
		}
	}
	return nil
}

func darwinStart(root *os.Root) error {
	loaded, running, err := darwinService(root)
	if err != nil || running {
		return err
	}
	if loaded {
		_, err := darwinLaunchctl("kickstart", darwinDomain()+"/"+darwinLabel)
		return err
	}
	_, err = darwinLaunchctl("bootstrap", darwinDomain(), darwinUnitPath(root))
	return err
}

func installDarwin(root *os.Root, home, source string) error {
	s, err := load(root)
	if err != nil || paused(root) || validateApproval(s, time.Now()) != nil {
		return errMode
	}
	if _, err := darwinLaunchctl("print", darwinDomain()); err != nil {
		return errDarwinControl
	}
	if loaded, _, err := darwinService(root); err != nil || loaded {
		return errDarwinControl
	}
	content, err := darwinPlist(root, home)
	if err != nil {
		return err
	}
	units, err := darwinUnits(home, true)
	if err != nil {
		return err
	}
	defer units.Close()
	if err := copyDarwinWorker(root, darwinWorker, source); err != nil {
		return err
	}
	if err := writeDarwinAsset(units, darwinLabel+".plist", 0600, bytes.NewReader(content)); err != nil {
		_ = root.Remove(darwinWorker)
		return err
	}
	if _, err := darwinLaunchctl("bootstrap", darwinDomain(), filepath.Join(units.Name(), darwinLabel+".plist")); err != nil {
		// Keep a recoverable installation if launchd registered the unit but did not stop it.
		if darwinStop(root) == nil {
			_ = units.Remove(darwinLabel + ".plist")
			_ = root.Remove(darwinWorker)
		} else {
			_ = markDarwinPause(root)
		}
		return errDarwinControl
	}
	return nil
}

func offerService(root *os.Root) error {
	if !interactive() {
		return errors.New("Open Terminal on the signed-in Mac to install the login service.")
	}
	fmt.Println("Install the background probe for this Mac user? [yes/NO]")
	fmt.Println("It starts when you sign in. No administrator permission needed. Use pause, resume or remove to control it. Install verified updates manually.")
	input := bufio.NewScanner(os.Stdin)
	if !input.Scan() || strings.TrimSpace(input.Text()) != "yes" {
		return errors.New("Background installation declined. No Mac login service was installed.")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return errLocal
	}
	source, err := os.Executable()
	if err != nil {
		return errLocal
	}
	if err := installDarwin(root, home, source); err != nil {
		return err
	}
	fmt.Println("Probe starts at login. Check status and the pilot page for an accepted reading.")
	return nil
}

func runDarwinService(root *os.Root) error {
	source, err := os.Executable()
	loaded, _, serviceErr := darwinService(root)
	if err != nil || !sameDarwinPath(source, filepath.Join(root.Name(), darwinWorker)) || !darwinManaged(root) || serviceErr != nil || !loaded {
		return errLocal
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	// The foreground connector holds the identity lock until installation returns.
	var lease *os.File
	for range 50 {
		lease, err = acquire(root)
		if err != errBusy {
			break
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(100 * time.Millisecond):
		}
	}
	if err != nil {
		return err
	}
	defer lease.Close()
	s, err := load(root)
	if err != nil {
		return err
	}
	if paused(root) || s.Ended {
		return nil
	}
	s.background = true
	key, device := s.identity()
	w := worker{device: device, key: key, pin: decode(coordinatorKey, 32), client: probeClient()}
	ongoing, err := w.checkHosting(ctx, root, &s)
	if errors.Is(err, errStopped) {
		s.Ended = true
		return s.save(root)
	}
	if err != nil {
		return err
	}
	if !ongoing {
		return errMode
	}
	err = run(ctx, root, &s, nil)
	if errors.Is(err, errStopped) || errors.Is(err, errPaused) || errors.Is(err, errEnded) {
		return nil
	}
	return err
}

func replaceDarwinWorker(root *os.Root, source string) error {
	if _, err := darwinLaunchctl("print", darwinDomain()); err != nil {
		return errDarwinControl
	}
	loaded, _, err := darwinService(root)
	if err != nil {
		return err
	}
	if !paused(root) || loaded {
		return errors.New("Pause the installed probe before replacing it.")
	}
	lease, err := acquire(root)
	if err != nil {
		return err
	}
	defer lease.Close()
	if err := copyDarwinWorker(root, darwinNext, source); err != nil {
		return err
	}
	if err := root.Rename(darwinNext, darwinWorker); err != nil {
		_ = root.Remove(darwinNext)
		return errLocal
	}
	fmt.Println("The worker was replaced. Run resume when you are ready. The pairing was kept.")
	return nil
}

func hostCommand(args []string) (bool, error) {
	if elevated() || len(args) == 0 || len(args) > 1 {
		return false, nil
	}
	action := args[0]
	switch action {
	case "service-run", "upgrade", "status", "pause", "resume", "remove", "run":
	default:
		return false, nil
	}
	base, err := configBase()
	if err != nil {
		return true, errLocal
	}
	root, err := openStore(base, false)
	if err != nil {
		return false, nil
	}
	defer root.Close()
	if action == "service-run" {
		return true, runDarwinService(root)
	}
	if !darwinManaged(root) {
		return false, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return true, errLocal
	}
	content, err := darwinPlist(root, home)
	if err != nil {
		return true, err
	}
	units, err := darwinUnits(home, false)
	if err != nil {
		return true, err
	}
	defer units.Close()
	if !darwinUnitMatches(units, content) {
		// A prior removal may have unregistered and deleted the plist before
		// a filesystem error prevented removal of the private worker.
		_, err := units.Lstat(darwinLabel + ".plist")
		if action != "remove" || !errors.Is(err, os.ErrNotExist) {
			return true, errLocal
		}
		if loaded, _, err := darwinService(root); err != nil || loaded {
			return true, errDarwinControl
		}
	}
	return true, controlDarwin(action, root, units)
}

func markDarwinPause(root *os.Root) error {
	f, err := root.OpenFile(pauseMarker, os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil || f.Close() != nil {
		return errLocal
	}
	return nil
}

func controlDarwin(action string, root, units *os.Root) error {
	_, running, err := darwinService(root)
	if err != nil {
		return err
	}
	switch action {
	case "status":
		s, err := load(root)
		if err != nil {
			return err
		}
		s.background = true
		s.status(root)
		if running {
			fmt.Println("Mac login service is running.")
		} else {
			fmt.Println("Mac login service is stopped or starting. Use resume to start it.")
		}
	case "pause", "remove":
		if err := markDarwinPause(root); err != nil {
			return err
		}
		if err := darwinStop(root); err != nil {
			return err
		}
		if action == "remove" {
			lease, err := acquire(root)
			if err != nil {
				return err
			}
			defer lease.Close()
			if err := remove(root); err != nil {
				return err
			}
			if err := units.Remove(darwinLabel + ".plist"); err != nil && !errors.Is(err, os.ErrNotExist) {
				return errLocal
			}
			if err := root.Remove(darwinWorker); err != nil && !errors.Is(err, os.ErrNotExist) {
				return errLocal
			}
			fmt.Println("Mac login service and local identity removed. Delete the pairing in the browser too.")
		} else {
			fmt.Println("Mac login service paused.")
		}
	case "resume", "run":
		if err := root.Remove(pauseMarker); err != nil && !errors.Is(err, os.ErrNotExist) {
			return errLocal
		}
		if err := darwinStart(root); err != nil {
			_ = markDarwinPause(root)
			return err
		}
		fmt.Println("Mac login service resumed. Check status for the latest reading.")
	case "upgrade":
		if !interactive() {
			return errDesktop
		}
		source, err := os.Executable()
		if err != nil {
			return errLocal
		}
		return replaceDarwinWorker(root, source)
	}
	return nil
}
