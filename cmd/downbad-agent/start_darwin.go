package main

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
)

const binaryName = "downbad-agent"
const labelID = "dev.shadylabs.downbad"

func install(dir string, e enrollment) error {
	if err := os.MkdirAll(filepath.Dir(dir), 0700); err != nil {
		return err
	}
	if err := os.Mkdir(dir, 0700); err != nil {
		return fmt.Errorf("cannot create %s. If already installed, use start or uninstall before reinstalling: %w", dir, err)
	}
	if err := writeInstall(dir, e); err != nil {
		return errors.Join(err, os.RemoveAll(dir))
	}
	fmt.Println("Installed pninefive in", dir)
	return start(dir)
}

func uninstall(dir string) error {
	if err := stop(dir); err != nil {
		return err
	}
	if err := removeLocalConfig(dir); err != nil {
		return err
	}
	fmt.Println("Login startup and credentials removed. Remove the application folder after exit:", dir)
	return nil
}

func runService(string) error { return errors.New("the service command requires Windows") }

func agentDir() (string, error) {
	base, err := os.UserConfigDir()
	return filepath.Join(base, "DownBadAgent"), err
}
func domain() string { return "gui/" + strconv.Itoa(os.Getuid()) }
func plistPath(dir string) string {
	return filepath.Join(dir, "..", "..", "LaunchAgents", labelID+".plist")
}
func start(dir string) error {
	var path, home bytes.Buffer
	userHome, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	if err = xml.EscapeText(&home, []byte(userHome)); err != nil {
		return err
	}
	if err := xml.EscapeText(&path, []byte(filepath.Join(dir, binaryName))); err != nil {
		return err
	}
	// gopsutil needs /usr/sbin/netstat for network counters under launchd.
	plist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
<key>Label</key><string>%s</string>
<key>ProgramArguments</key><array><string>%s</string><string>run</string></array>
<key>RunAtLoad</key><true/>
<key>KeepAlive</key><true/>
<key>ThrottleInterval</key><integer>30</integer>
<key>EnvironmentVariables</key><dict><key>HOME</key><string>%s</string><key>PATH</key><string>/usr/bin:/bin:/usr/sbin:/sbin:/usr/local/bin:/opt/homebrew/bin:/Applications/Docker.app/Contents/Resources/bin</string></dict>
</dict></plist>`, labelID, path.String(), home.String())
	file := plistPath(dir)
	if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
		return err
	}
	if err := os.WriteFile(file, []byte(plist), 0600); err != nil {
		return err
	}
	cmd := exec.Command("/bin/launchctl", "bootstrap", domain(), file)
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return err
	}
	// Start the newly registered job even in sessions that defer RunAtLoad.
	if !hostRunning() {
		if err := exec.Command("/bin/launchctl", "kickstart", domain()+"/"+labelID).Run(); err != nil {
			return fmt.Errorf("could not start the login agent: %w", err)
		}
	}
	fmt.Println("pninefive starts at login. Check Infrastructure for the first report.")
	return nil
}
func stop(dir string) error {
	file := plistPath(dir)
	if err := os.Remove(file); err != nil && !os.IsNotExist(err) {
		return err
	}
	id := domain() + "/" + labelID
	if exec.Command("/bin/launchctl", "print", id).Run() == nil {
		return exec.Command("/bin/launchctl", "bootout", id).Run()
	}
	return nil
}

func preflightHost() error {
	if os.Getuid() == 0 {
		return errors.New("run enroll as the signed-in Mac user without sudo")
	}
	dir, err := agentDir()
	if err != nil {
		return err
	}
	if exec.Command("/bin/launchctl", "print", domain()).Run() != nil {
		return errors.New("sign in to the Mac desktop before enrolling")
	}
	if exec.Command("/bin/launchctl", "print", domain()+"/"+labelID).Run() == nil {
		return errors.New("agent already registered")
	}
	return ensureAbsent(dir, plistPath(dir))
}

func hostRunning() bool {
	data, err := exec.Command("/bin/launchctl", "print", domain()+"/"+labelID).Output()
	return err == nil && bytes.Contains(data, []byte("state = running"))
}

func installedRemnants() installResidue {
	dir, err := agentDir()
	if err != nil {
		return unknownInstall
	}
	if state := remainingFiles(dir, plistPath(dir)); state != cleanInstall {
		return state
	}
	if exec.Command("/bin/launchctl", "print", domain()+"/"+labelID).Run() == nil {
		return partialInstall
	}
	// launchctl print can fail for reasons other than an absent service.
	listing, err := exec.Command("/bin/launchctl", "list").Output()
	if err != nil {
		return unknownInstall
	}
	if bytes.Contains(listing, []byte(labelID)) {
		return partialInstall
	}
	return cleanInstall
}
