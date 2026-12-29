package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	installer "github.com/shady-labs/downbad-agent"
)

func init() { enrollCommand = enrollHost }

func preflightHost() error {
	endpoint, err := exec.Command("docker", "context", "inspect", "--format", "{{.Endpoints.docker.Host}}").Output()
	if err != nil || !strings.HasPrefix(string(endpoint), "unix://") || os.Getenv("DOCKER_HOST") != "" && !strings.HasPrefix(os.Getenv("DOCKER_HOST"), "unix://") {
		return errors.New("use local Docker on the target Linux host")
	}
	if exec.Command("docker", "info").Run() != nil {
		return errors.New("check local Docker access")
	}
	if exec.Command("docker", "container", "inspect", "overline-agent").Run() == nil {
		return errors.New("agent already exists. Check Infrastructure")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	for _, name := range []string{"checks", "docker", "interfaces"} {
		if _, e := os.Lstat(filepath.Join(home, ".overline", "services", name)); !os.IsNotExist(e) {
			return errors.New("existing agent configuration. Review before installation")
		}
	}
	if _, err = exec.LookPath("curl"); err != nil {
		return errors.New("install curl first")
	}
	return nil
}
func installHost(origin, code string) error {
	script, err := installer.Linux()
	if err != nil {
		return err
	}
	c := exec.Command("/bin/sh", "-s")
	c.Stdin = strings.NewReader(script)
	c.Env = append(os.Environ(), "OVERLINE_URL="+origin, "OVERLINE_CODE="+code, "DOWNBAD_AUTO_UPDATE=0", "OVERLINE_DOCKER=0", "OVERLINE_CHECKS=")
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	return c.Run()
}
func hostRunning() bool {
	result, err := exec.Command("docker", "container", "inspect", "--format", "{{.State.Running}}", "overline-agent").Output()
	return err == nil && strings.TrimSpace(string(result)) == "true"
}

func installedRemnants() installResidue {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	list, err := exec.CommandContext(ctx, "docker", "container", "ls", "--all", "--filter", "name=^/overline-agent$", "--format", "{{.Names}}").Output()
	if err != nil {
		return unknownInstall
	}
	if strings.TrimSpace(string(list)) != "" {
		return partialInstall
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return unknownInstall
	}
	dir := filepath.Join(home, ".overline", "services")
	return remainingFiles(filepath.Join(dir, "checks"), filepath.Join(dir, "docker"), filepath.Join(dir, "interfaces"))
}
