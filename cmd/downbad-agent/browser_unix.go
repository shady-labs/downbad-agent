//go:build darwin || linux

package main

import (
	"errors"
	"os"
	"os/exec"
	"runtime"
)

func desktopAvailable() bool {
	if os.Geteuid() == 0 || os.Getenv("SSH_CONNECTION") != "" || os.Getenv("SSH_TTY") != "" {
		return false
	}
	if runtime.GOOS == "linux" {
		_, err := os.Stat("/usr/bin/xdg-open")
		return err == nil && (os.Getenv("DISPLAY") != "" || os.Getenv("WAYLAND_DISPLAY") != "")
	}
	return true
}

func openBrowser(link string) error {
	if !desktopAvailable() {
		return errors.New("no local desktop")
	}
	opener := "/usr/bin/open"
	if runtime.GOOS == "linux" {
		opener = "/usr/bin/xdg-open"
	}
	// Some Linux handlers remain attached for the entire browser session.
	return exec.Command(opener, link).Run()
}

// Unix terminals use their native text selection.
func copyRequested() bool   { return false }
func copyCode(string) error { return errors.New("use terminal selection") }
