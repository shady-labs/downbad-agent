package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	nativeService = "downbad-agent.service"
	nativeDir     = "/opt/downbad-agent"
	nativeTimer   = "downbad-host-updates"
	userTimer     = "downbad-agent-updates"
	cronMarker    = "# downbad-agent-updates"
)

func localCommand(program string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	return exec.CommandContext(ctx, program, args...).Output()
}

func agentEnvironment(entries []string) (origin, token string, err error) {
	for _, entry := range entries {
		key, value, _ := strings.Cut(entry, "=")
		switch key {
		case "OVERLINE_URL":
			origin = value
		case "OVERLINE_TOKEN":
			token = value
		}
	}
	if origin == "" || !reportToken.MatchString(token) {
		return "", "", errors.New("invalid existing agent configuration")
	}
	return origin, token, nil
}

func verifyNativeExecutable(path string) error {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm() != 0755 || info.Sys().(*syscall.Stat_t).Uid != 0 {
		return errors.New("expected a root-owned mode 0755 systemd reporter")
	}
	return nil
}

func platformUpdateHost(native bool) (updateHost, error) {
	var h updateHost
	if native {
		if os.Geteuid() != 0 || secureDirectory("/opt") != nil || secureDirectory(nativeDir) != nil {
			return h, errors.New("native updates require root-managed /opt/downbad-agent")
		}
		h.dir = nativeDir + "/updates"
		h.kind = "linux"
		h.binary = nativeDir + "/overline-agent"
		if err := verifyNativeExecutable(h.binary); err != nil {
			return h, err
		}
		h.running = func() bool {
			_, err := localCommand("/usr/bin/systemctl", "is-active", "--quiet", nativeService)
			return err == nil
		}
		h.connect = func() (string, string, error) {
			result, err := localCommand("/usr/bin/systemctl", "show", "--value", "--property=MainPID", nativeService)
			pid, parseErr := strconv.Atoi(strings.TrimSpace(string(result)))
			if err != nil || parseErr != nil || pid <= 1 {
				return "", "", errors.New("start downbad-agent.service")
			}
			path := "/proc/" + strconv.Itoa(pid)
			exe, err := os.Readlink(path + "/exe")
			if err != nil || exe != h.binary {
				return "", "", errors.New("unexpected native agent executable")
			}
			env, err := os.ReadFile(path + "/environ")
			if err != nil {
				return "", "", err
			}
			return agentEnvironment(strings.Split(string(env), "\x00"))
		}
		h.start = func() error { _, err := localCommand("/usr/bin/systemctl", "start", nativeService); return err }
		h.stop = func() error { _, err := localCommand("/usr/bin/systemctl", "stop", nativeService); return err }
		h.configureNative()
		restore := h.restore
		h.restore = func() error {
			if err := verifyNativeExecutable(h.binary + ".last-good"); err != nil {
				return err
			}
			return restore()
		}
	} else {
		home, err := os.UserHomeDir()
		if err != nil || !filepath.IsAbs(home) || secureDirectory(home) != nil || secureDirectory(filepath.Join(home, ".overline")) != nil {
			return h, errors.New("use the Docker installer's original local user account")
		}
		h.dir = filepath.Join(home, ".overline", "updates")
		h.kind = "docker"
		if err = configureDocker(&h, home); err != nil {
			return h, err
		}
	}
	if err := os.Mkdir(h.dir, 0700); err != nil && !os.IsExist(err) {
		return h, err
	}
	return h, secureDirectory(h.dir)
}

func timerSettings(h updateHost) (string, string, []string, error) {
	if h.kind == "linux" {
		return nativeTimer, "/etc/systemd/system", nil, nil
	}
	// A shell-local XDG_CONFIG_HOME can differ from the login session's
	// systemd unit path. Use the install account's persistent defaults.
	home, err := os.UserHomeDir()
	if err != nil {
		return "", "", nil, err
	}
	return userTimer, filepath.Join(home, ".config", "systemd", "user"), []string{"--user"}, nil
}
func scheduleUpdate(h updateHost, path string) error {
	name, dir, flags, err := timerSettings(h)
	if err != nil {
		return err
	}
	if name == userTimer {
		if _, err = localCommand("/usr/bin/systemctl", "--user", "show", "--property=Version", "--value"); err != nil {
			return editUpdateCron(true)
		}
	}
	if !regexp.MustCompile(`^/[A-Za-z0-9._ /-]+$`).MatchString(path) {
		return errors.New("unexpected updater path")
	}
	if err = os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	cmd := "\"" + path + "\" updates run"
	if h.kind == "linux" {
		cmd += " linux"
	}
	service := "[Unit]\nDescription=pninefive signed release check\n[Service]\nType=oneshot\nTimeoutStartSec=10min\nExecStart=" + cmd + "\n"
	timer := "[Unit]\nDescription=pninefive update schedule\n[Timer]\nOnActiveSec=5min\nOnUnitActiveSec=5min\n[Install]\nWantedBy=timers.target\n"
	if err = atomicUpdateFile(filepath.Join(dir, name+".service"), []byte(service), 0644); err != nil {
		return err
	}
	if err = atomicUpdateFile(filepath.Join(dir, name+".timer"), []byte(timer), 0644); err != nil {
		return err
	}
	if _, err = localCommand("/usr/bin/systemctl", append(flags, "daemon-reload")...); err != nil {
		return err
	}
	_, err = localCommand("/usr/bin/systemctl", append(flags, "enable", "--now", name+".timer")...)
	return err
}
func unscheduleUpdate(h updateHost) error {
	name, dir, flags, err := timerSettings(h)
	if err != nil {
		return err
	}
	path := filepath.Join(dir, name)
	if _, err = os.Stat(path + ".timer"); os.IsNotExist(err) && name == userTimer {
		return editUpdateCron(false)
	}
	if _, err = localCommand("/usr/bin/systemctl", append(flags, "disable", "--now", name+".timer")...); err != nil {
		return err
	}
	for _, ext := range []string{".timer", ".service"} {
		if err = os.Remove(path + ext); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	_, err = localCommand("/usr/bin/systemctl", append(flags, "daemon-reload")...)
	return err
}

func updateCron(data []byte, enable bool) []byte {
	const line = `*/5 * * * * "$HOME/.overline/updates/updater" updates run # downbad-agent-updates`
	var b bytes.Buffer
	for _, existing := range strings.SplitAfter(string(data), "\n") {
		if !strings.HasSuffix(strings.TrimSpace(existing), cronMarker) {
			b.WriteString(existing)
		}
	}
	if enable {
		if b.Len() != 0 && !bytes.HasSuffix(b.Bytes(), []byte("\n")) {
			b.WriteByte('\n')
		}
		b.WriteString(line + "\n")
	}
	return b.Bytes()
}
func editUpdateCron(enable bool) error {
	if _, err := localCommand("/usr/bin/systemctl", "is-active", "--quiet", "cron"); err != nil {
		if _, err = localCommand("/usr/bin/systemctl", "is-active", "--quiet", "crond"); err != nil && enable {
			return errors.New("start cron or a user systemd session")
		}
	}
	cmd := exec.Command("crontab", "-l")
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	data, err := cmd.Output()
	if err != nil {
		var e *exec.ExitError
		if !errors.As(err, &e) || !bytes.Contains(e.Stderr, []byte("no crontab")) {
			return err
		}
		data = nil
	}
	next := updateCron(data, enable)
	if bytes.Equal(next, data) {
		return nil
	}
	cmd = exec.Command("crontab", "-")
	cmd.Stdin = bytes.NewReader(next)
	return cmd.Run()
}
