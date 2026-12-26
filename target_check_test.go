package installer

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func checkTargetExit(t *testing.T, cmd *exec.Cmd, want int, message string) {
	t.Helper()
	out, err := cmd.CombinedOutput()
	if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != want || !bytes.Contains(out, []byte(message)) || bytes.Contains(out, []byte("private-fixture")) {
		t.Fatalf("check target result mismatch: %v", err)
	}
}

func TestWindowsTargetCheck(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows only")
	}
	name, e := os.Hostname()
	if e != nil {
		t.Fatal(e)
	}
	run := func(expected string) *exec.Cmd {
		return exec.Command("pwsh", "-NoProfile", "-NonInteractive", "-File", "scripts/check-target.ps1", "-ExpectedHostName", expected)
	}
	checkTargetExit(t, run("private-fixture.invalid"), 2, "mismatch")
	if os.Getenv("GITHUB_ACTIONS") == "true" && os.Getenv("RUNNER_ENVIRONMENT") == "github-hosted" {
		checkTargetExit(t, run(name), 0, "Windows")
	}
}

func TestUnixTargetCheck(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix only")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PATH", home+":/usr/bin:/bin")
	t.Setenv("DOCKER_HOST", "")
	t.Setenv("SSH_CONNECTION", "private-fixture")
	mock := func(name, body string) {
		t.Helper()
		if e := os.WriteFile(filepath.Join(home, name), []byte("#!/bin/sh\n"+body+"\n"), 0700); e != nil {
			t.Fatal(e)
		}
	}
	mock("uname", `case "$1" in -n) echo private-fixture.local;; -m) echo x86_64;; -s) echo "$OS_CASE";; esac`)
	mock("curl", "exit 99")
	mock("id", "echo 501")
	mock("launchctl", `[ "$2" = gui/501 ]`)
	mock("docker", `case "$*" in
 "context inspect --format {{.Endpoints.docker.Host}}") echo "$CTX" ;;
 "container ls --all --filter name=^/overline-agent$ --format {{.Names}}")
   echo private-fixture >&2
   case "$CONTAINER" in found) echo overline-agent;; inaccessible) exit 1;; esac ;;
 *) exit 92 ;;
 esac`)
	run := func(expected string) *exec.Cmd { return exec.Command("/bin/sh", "scripts/check-target.sh", expected) }
	host := "private-fixture.local"
	t.Setenv("OS_CASE", "Linux")
	t.Setenv("CTX", "ssh://private-fixture")
	checkTargetExit(t, run("other-host"), 2, "mismatch")
	checkTargetExit(t, run(strings.Split(host, ".")[0]), 2, "mismatch")
	checkTargetExit(t, run(host), 4, "local Docker context")
	t.Setenv("CTX", "unix:///var/run/docker.sock")
	t.Setenv("CONTAINER", "inaccessible")
	checkTargetExit(t, run(host), 4, "Check access")
	t.Setenv("CONTAINER", "found")
	checkTargetExit(t, run(host), 3, "Existing agent")
	t.Setenv("CONTAINER", "missing")
	checkTargetExit(t, run(host), 0, "Linux amd64")
	t.Setenv("DOCKER_HOST", "tcp://private-fixture")
	checkTargetExit(t, run(host), 4, "endpoint overrides")
	t.Setenv("OS_CASE", "Darwin")
	checkTargetExit(t, run(host), 0, "macOS amd64")
	if e := os.MkdirAll(filepath.Join(home, "Library/Application Support/DownBadAgent"), 0700); e != nil {
		t.Fatal(e)
	}
	checkTargetExit(t, run(host), 3, "Existing agent")
}
