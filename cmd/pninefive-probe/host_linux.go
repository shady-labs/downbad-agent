package main

import (
	"bufio"
	"context"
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

const linuxService = "pninefive-delhi-probe.service"
const linuxWorker = "probe-worker"
const linuxMarker = "linux-service"

var errLinuxControl = errors.New("Could not change the Linux user service. Check systemctl --user status pninefive-delhi-probe.service.")

var linuxSystemctl = func(args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, "systemctl", append([]string{"--user"}, args...)...).Run()
}

func linuxUnit(root *os.Root) (string, []byte, error) {
	base := filepath.Dir(root.Name())
	worker := filepath.Join(root.Name(), linuxWorker)
	if !filepath.IsAbs(base) || strings.ContainsAny(base, "\n\r\x00") {
		return "", nil, errLocal
	}
	quote := func(s string, command bool) string {
		s = strings.NewReplacer("\\", "\\\\", "\"", "\\\"", "%", "%%").Replace(s)
		if command {
			s = strings.ReplaceAll(s, "$", "$$")
		}
		return "\"" + s + "\""
	}
	text := "[Unit]\nDescription=pninefive Community Probe\nAfter=network-online.target\n\n[Service]\nType=simple\nExecStart=" + quote(worker, true) + " service-run\nEnvironment=" + quote("XDG_CONFIG_HOME="+base, false) + "\nRestart=on-failure\nRestartSec=65\nUMask=0077\nNoNewPrivileges=yes\nPrivateTmp=yes\nProtectSystem=strict\nProtectHome=read-only\nReadWritePaths=" + quote(root.Name(), false) + "\nRestrictSUIDSGID=yes\nLockPersonality=yes\n\n[Install]\nWantedBy=default.target\n"
	return filepath.Join(base, "systemd", "user", linuxService), []byte(text), nil
}

func linuxInstalled(root *os.Root) bool {
	marker, err := root.ReadFile(linuxMarker)
	if err != nil || string(marker) != "v1\n" {
		return false
	}
	info, err := root.Lstat(linuxWorker)
	return err == nil && info.Mode().IsRegular() && restricted(info) && info.Mode().Perm()&0100 != 0
}

func installLinux(root *os.Root, source string) error {
	s, err := load(root)
	if err != nil || validateApproval(s, time.Now()) != nil {
		return errMode
	}
	unit, content, err := linuxUnit(root)
	if err != nil {
		return err
	}
	if linuxInstalled(root) {
		return errBusy
	}
	if err := linuxSystemctl("show-environment"); err != nil {
		return errors.New("The systemd user manager is unavailable. Keep the foreground probe open or ask the administrator to enable your user manager.")
	}
	info, err := os.Stat(source)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 16<<20 {
		return errLocal
	}
	data, err := os.ReadFile(source)
	if err != nil {
		return errLocal
	}
	worker, err := root.OpenFile(linuxWorker, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0700)
	if err != nil {
		return errLocal
	}
	_, err = worker.Write(data)
	closeErr := worker.Close()
	if err != nil || closeErr != nil {
		_ = root.Remove(linuxWorker)
		return errLocal
	}
	cleanup := func() { _ = root.Remove(linuxMarker); _ = root.Remove(linuxWorker) }
	if os.MkdirAll(filepath.Dir(unit), 0700) != nil {
		cleanup()
		return errLocal
	}
	f, err := os.OpenFile(unit, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		cleanup()
		return errLocal
	}
	_, err = f.Write(content)
	closeErr = f.Close()
	if err != nil || closeErr != nil {
		_ = os.Remove(unit)
		cleanup()
		return errLocal
	}
	marker, err := root.OpenFile(linuxMarker, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err == nil {
		_, err = marker.WriteString("v1\n")
		closeErr = marker.Close()
		if closeErr != nil {
			err = closeErr
		}
	}
	if err == nil {
		err = linuxSystemctl("daemon-reload")
	}
	if err == nil {
		err = linuxSystemctl("enable", "--now", linuxService)
	}
	if err != nil {
		_ = linuxSystemctl("disable", "--now", linuxService)
		_ = os.Remove(unit)
		cleanup()
		_ = linuxSystemctl("daemon-reload")
		return errors.New("Linux service installation failed. The existing identity is preserved; check your systemd user manager before retrying.")
	}
	return nil
}

func offerService(root *os.Root) error {
	if !headlessInteractive() {
		return errDesktop
	}
	fmt.Println("Install the background probe for this Linux user? [yes/NO]")
	fmt.Println("It runs while your systemd user manager is active. Signed worker updates from GitHub use up to 1 MiB for discovery and 12 MiB per download per day. GitHub sees the connection IP. No root access. Use pause, resume or remove locally.")
	input := bufio.NewScanner(os.Stdin)
	if !input.Scan() || strings.TrimSpace(input.Text()) != "yes" {
		return errors.New("Background installation declined. No Linux service was installed.")
	}
	source, err := os.Executable()
	if err != nil {
		return errLocal
	}
	if err := installLinux(root, source); err != nil {
		return err
	}
	if err := linuxSetUpdates(root, true); err != nil {
		return err
	}
	fmt.Println("Linux user service installed. Check status and the pilot page for an accepted reading. Boot without login requires administrator-configured user lingering.")
	return nil
}

func runLinuxWorker(root *os.Root) error {
	executable, err := os.Executable()
	if err != nil || !linuxWorkerAllowed(root, executable, probeReleaseKey) || !linuxInstalled(root) {
		return errLocal
	}
	// Installation holds the identity lock until the foreground connector exits.
	var lease *os.File
	for n := 0; n < 50; n++ {
		lease, err = acquire(root)
		if err != errBusy {
			break
		}
		time.Sleep(100 * time.Millisecond)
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
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	go func() { _, _ = io.Copy(io.Discard, os.Stdin); cancel() }()
	key, device := s.identity()
	w := worker{device: device, key: key, pin: decode(coordinatorKey, 32), client: probeClient()}
	ongoing, err := w.checkHosting(ctx, root, &s)
	if err == errStopped {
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
	if err == errStopped || err == errPaused {
		return nil
	}
	return err
}

func runLinuxService(root *os.Root) error {
	executable, err := os.Executable()
	if err != nil || executable != filepath.Join(root.Name(), linuxWorker) || !linuxInstalled(root) {
		return errLocal
	}
	if paused(root) {
		return nil
	}
	if saved, e := load(root); e != nil {
		return e
	} else if saved.Ended {
		return nil
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	return superviseLinux(ctx, root, executable, probeReleaseKey, fetchUpdate, 30*time.Second, 10*time.Second)
}

func hostCommand(args []string) (bool, error) {
	if elevated() {
		return false, nil
	}
	base, err := configBase()
	if err != nil {
		return false, nil
	}
	root, err := openStore(base, false)
	if err != nil {
		return false, nil
	}
	defer root.Close()
	action := "status"
	if len(args) > 0 {
		action = args[0]
	}
	if action == "worker-run" {
		if len(args) != 1 {
			return true, usage
		}
		return true, runLinuxWorker(root)
	}
	if action == "service-run" {
		if len(args) != 1 {
			return true, usage
		}
		return true, runLinuxService(root)
	}
	if !linuxInstalled(root) {
		return false, nil
	}
	if len(args) > 1 && !(len(args) == 2 && action == "connect" && args[1] == "--headless") {
		return false, nil
	}
	switch action {
	case "connect", "status":
		linuxUpdateStatus(root, probeReleaseKey)
		err := command(context.Background(), base, []string{"status"})
		if err != nil {
			return true, err
		}
		if linuxSystemctl("is-active", "--quiet", linuxService) != nil {
			fmt.Println("Service is stopped or starting. Use resume to start it.")
		} else {
			fmt.Println("Service is active.")
		}
		return true, nil
	case "updates-on", "updates-off":
		if err := linuxSetUpdates(root, action == "updates-on"); err != nil {
			return true, err
		}
		fmt.Printf("Linux automatic updates %t.\n", action == "updates-on")
		return true, nil
	case "pause":
		if err := command(context.Background(), base, []string{"pause"}); err != nil {
			return true, err
		}
		if linuxSystemctl("stop", linuxService) != nil {
			return true, errLinuxControl
		}
		return true, nil
	case "resume", "run":
		if err := command(context.Background(), base, []string{"resume"}); err != nil {
			return true, err
		}
		if linuxSystemctl("start", linuxService) != nil {
			return true, errLinuxControl
		}
		return true, nil
	case "remove":
		unit, expected, err := linuxUnit(root)
		if err != nil {
			return true, err
		}
		content, err := os.ReadFile(unit)
		if err != nil || string(content) != string(expected) {
			return true, errLocal
		}
		if linuxSystemctl("disable", "--now", linuxService) != nil {
			return true, errLinuxControl
		}
		if os.Remove(unit) != nil {
			return true, errLocal
		}
		if linuxSystemctl("daemon-reload") != nil {
			return true, errLinuxControl
		}
		linuxCleanup(root)
		for _, name := range []string{linuxUpdateOptIn, linuxActive, linuxCandidate, linuxPrevious, linuxRejected, linuxUpdateCheck, linuxUpdateOutcome, "linux-supervisor.lock"} {
			if err := root.Remove(name); err != nil && !errors.Is(err, os.ErrNotExist) {
				return true, errLocal
			}
		}
		for _, name := range []string{linuxMarker, linuxWorker} {
			if root.Remove(name) != nil {
				return true, errLocal
			}
		}
		return true, command(context.Background(), base, []string{"remove"})
	}
	return false, nil
}
