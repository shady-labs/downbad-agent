//go:build darwin || windows

package main

import (
	"os"
	"path/filepath"
)

func platformUpdateHost(_ bool) (updateHost, error) {
	var h updateHost
	home, err := agentDir()
	if err != nil {
		return h, err
	}
	if err = checkDesktopRoot(home); err != nil {
		return h, err
	}
	h.dir = filepath.Join(home, "updates")
	if err = makeUpdateDir(h.dir); err != nil && !os.IsExist(err) {
		return h, err
	}
	if err = checkDesktopRoot(h.dir); err != nil {
		return h, err
	}
	h.binary = filepath.Join(home, binaryName)
	h.kind = desktopKind
	h.connect = func() (string, string, error) { c, e := loadConfig(home); return c.Origin, c.Token, e }
	h.running = hostRunning
	h.start = func() error { return start(home) }
	h.stop = func() error { return updateStop(home) }
	h.configureNative()
	return h, nil
}
