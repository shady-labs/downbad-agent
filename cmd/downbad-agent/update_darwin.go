package main

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

const desktopKind = "macos"
const updateLabel = labelID + ".updates"

func makeUpdateDir(dir string) error { return os.Mkdir(dir, 0700) }

func checkDesktopRoot(dir string) error {
	if os.Geteuid() == 0 {
		return errors.New("use the logged-in Mac account without sudo")
	}
	return secureDirectory(dir)
}
func updateStop(home string) error { return stop(home) }

func updatePlist(h updateHost) string {
	return filepath.Join(filepath.Dir(plistPath(filepath.Dir(h.dir))), updateLabel+".plist")
}

func scheduleUpdate(h updateHost, path string) error {
	var executable, home bytes.Buffer
	userHome, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	if err = xml.EscapeText(&home, []byte(userHome)); err != nil {
		return err
	}
	if err := xml.EscapeText(&executable, []byte(path)); err != nil {
		return err
	}
	data := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
<key>Label</key><string>%s</string>
<key>ProgramArguments</key><array><string>%s</string><string>updates</string><string>run</string></array>
<key>EnvironmentVariables</key><dict><key>HOME</key><string>%s</string></dict>
<key>StartInterval</key><integer>300</integer>
</dict></plist>`, updateLabel, executable.String(), home.String())
	file := updatePlist(h)
	if err := atomicUpdateFile(file, []byte(data), 0600); err != nil {
		return err
	}
	if exec.Command("/bin/launchctl", "print", domain()+"/"+updateLabel).Run() == nil {
		// The fixed path now resolves to the new helper. Never boot out our own job.
		return nil
	}
	return exec.Command("/bin/launchctl", "bootstrap", domain(), file).Run()
}
func unscheduleUpdate(h updateHost) error {
	if err := os.Remove(updatePlist(h)); err != nil && !os.IsNotExist(err) {
		return err
	}
	id := domain() + "/" + updateLabel
	if exec.Command("/bin/launchctl", "print", id).Run() == nil {
		return exec.Command("/bin/launchctl", "bootout", id).Run()
	}
	return nil
}
