//go:build darwin || linux

package main

import (
	"errors"
	"os"
	"os/exec"
	"runtime"
)

func openBrowser(link string) error {
	if os.Geteuid() == 0 || os.Getenv("SSH_CONNECTION") != "" || os.Getenv("SSH_TTY") != "" {
		return errors.New("remote or privileged session")
	}
	opener := "/usr/bin/open"
	if runtime.GOOS == "linux" {
		if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
			return errors.New("no desktop")
		}
		opener = "/usr/bin/xdg-open"
	}
	// Some Linux handlers remain attached for the entire browser session.
	return exec.Command(opener, link).Run()
}
