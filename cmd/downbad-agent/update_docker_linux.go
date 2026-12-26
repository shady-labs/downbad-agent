package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	agentContainer   = "overline-agent"
	replacementLabel = "dev.shadylabs.downbad.replaces"
)

var dockerObjectID = regexp.MustCompile("^[a-f0-9]{64}$")

// Only the host's existing Docker operator runs this helper. No socket or
// scheduler privileges are passed to either the old or the new reporter.
type agentContainerInfo struct {
	ID, Name string
	State    struct{ Running bool }
	Config   struct {
		User                 string
		Entrypoint, Cmd, Env []string
		Labels               map[string]string
	}
	HostConfig struct {
		NetworkMode                string
		Privileged, ReadonlyRootfs bool
		CapDrop, CapAdd            []string
		RestartPolicy              struct{ Name string }
	}
	Mounts []struct {
		Type, Source, Destination string
		RW                        bool
	}
}

func inspectAgent(name string) (agentContainerInfo, error) {
	var v []agentContainerInfo
	data, err := localCommand("docker", "container", "inspect", name)
	if err != nil || json.Unmarshal(data, &v) != nil || len(v) != 1 || !dockerObjectID.MatchString(v[0].ID) {
		return agentContainerInfo{}, errors.New("expected an existing local agent container")
	}
	return v[0], nil
}

func (c agentContainerInfo) supported(home string) bool {
	config, host := c.Config, c.HostConfig
	if c.Name != "/"+agentContainer || config.User != "65534:65534" || len(config.Entrypoint) != 1 || config.Entrypoint[0] != "/overline-agent" || len(config.Cmd) != 0 ||
		host.NetworkMode != "host" || host.Privileged || !host.ReadonlyRootfs || len(host.CapDrop) != 1 || host.CapDrop[0] != "ALL" || len(host.CapAdd) != 0 || host.RestartPolicy.Name != "unless-stopped" || len(c.Mounts) != 2 {
		return false
	}
	expected := map[string]string{"/overline": filepath.Join(home, ".overline", "services"), "/disk": filepath.Join(home, ".overline-disk")}
	for _, m := range c.Mounts {
		if m.Type != "bind" || m.RW || expected[m.Destination] != m.Source || m.Source == "" {
			return false
		}
		delete(expected, m.Destination)
	}
	for _, s := range config.Env {
		if !strings.HasPrefix(s, "OVERLINE_URL=") && !strings.HasPrefix(s, "OVERLINE_TOKEN=") && !strings.HasPrefix(s, "PATH=") && s != "OVERLINE_DISK_PATH=/disk" {
			return false
		}
	}
	return true
}

func configureDocker(h *updateHost, home string) error {
	if strings.ContainsAny(home, ",\"\r\n") {
		return errors.New("unexpected Docker mount path")
	}
	endpoint := os.Getenv("DOCKER_HOST")
	if endpoint == "" || os.Getenv("DOCKER_CONTEXT") != "" {
		raw, err := localCommand("docker", "context", "inspect", "--format", "{{.Endpoints.docker.Host}}")
		if err != nil {
			return errors.New("check the local Docker context")
		}
		endpoint = strings.TrimSpace(string(raw))
	}
	if !strings.HasPrefix(endpoint, "unix:///") {
		return errors.New("use a local Docker socket")
	}
	var id, origin, token, image string
	previous := filepath.Join(h.dir, "previous-container")
	h.running = func() bool { c, e := inspectAgent(agentContainer); return e == nil && c.State.Running }
	h.connect = func() (string, string, error) {
		c, e := inspectAgent(agentContainer)
		if e != nil || !c.supported(home) {
			return "", "", errors.New("unsupported agent container profile")
		}
		id = c.ID
		origin, token, e = agentEnvironment(c.Config.Env)
		return origin, token, e
	}
	h.prepare = func(data []byte) error {
		c, e := inspectAgent(agentContainer)
		if e != nil || !c.supported(home) || !c.State.Running {
			return errors.New("expected a running standard container")
		}
		url, credential, e := agentEnvironment(c.Config.Env)
		if e != nil || (origin != "" && (origin != url || token != credential)) {
			return errors.New("enrollment changed during update")
		}
		id, origin, token = c.ID, url, credential
		if !dockerObjectID.MatchString(id) {
			return errors.New("invalid agent container")
		}
		for _, dir := range []string{filepath.Join(home, ".overline", "services"), filepath.Join(home, ".overline-disk")} {
			info, e := os.Lstat(dir)
			if e != nil || !info.IsDir() {
				return errors.New("expected local install mounts")
			}
		}
		ctx, err := os.MkdirTemp(h.dir, ".stage-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(ctx)
		// The build has no network steps. Reuse only the existing CA bundle.
		if _, err = localCommand("docker", "cp", id+":/etc/ssl/certs/ca-certificates.crt", filepath.Join(ctx, "certs")); err != nil {
			return err
		}
		certs, err := os.Lstat(filepath.Join(ctx, "certs"))
		if err != nil || !certs.Mode().IsRegular() {
			return errors.New("invalid trust bundle")
		}
		if err = os.WriteFile(filepath.Join(ctx, "agent"), data, 0555); err != nil {
			return err
		}
		if err = os.Chmod(filepath.Join(ctx, "agent"), 0555); err != nil {
			return err
		}
		if err = os.Chmod(filepath.Join(ctx, "certs"), 0444); err != nil {
			return err
		}
		const dockerfile = "FROM scratch\nCOPY certs /etc/ssl/certs/ca-certificates.crt\nCOPY agent /overline-agent\nUSER 65534:65534\nENTRYPOINT [\"/overline-agent\"]\n"
		if err = os.WriteFile(filepath.Join(ctx, "Dockerfile"), []byte(dockerfile), 0600); err != nil {
			return err
		}
		out, err := localCommand("docker", "build", "--quiet", ctx)
		image = strings.TrimSpace(string(out))
		if err != nil || !strings.HasPrefix(image, "sha256:") || !dockerObjectID.MatchString(strings.TrimPrefix(image, "sha256:")) {
			return errors.New("failed to build the agent image")
		}
		return atomicUpdateFile(previous, []byte(id), 0600)
	}
	h.activate = func() error {
		c, e := inspectAgent(agentContainer)
		if e != nil || c.ID != id || !c.State.Running {
			return errors.New("container changed during update")
		}
		if _, e = localCommand("docker", "stop", id); e != nil {
			return e
		}
		if _, e = localCommand("docker", "rename", id, agentContainer+"-previous-"+id[:12]); e != nil {
			return e
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, "docker", "run", "-d", "--name", agentContainer, "--label", replacementLabel+"="+id,
			"--restart", "unless-stopped", "--network", "host", "--read-only", "--cap-drop", "ALL", "--env", "OVERLINE_URL", "--env", "OVERLINE_TOKEN",
			"--mount", "type=bind,src="+filepath.Join(home, ".overline", "services")+",dst=/overline,readonly",
			"-e", "OVERLINE_DISK_PATH=/disk", "--mount", "type=bind,src="+filepath.Join(home, ".overline-disk")+",dst=/disk,readonly", image)
		cmd.Env = append(os.Environ(), "OVERLINE_URL="+origin, "OVERLINE_TOKEN="+token)
		return cmd.Run()
	}
	prior := func() (agentContainerInfo, error) {
		saved, err := os.ReadFile(previous)
		if err != nil || !dockerObjectID.Match(saved) {
			return agentContainerInfo{}, errors.New("previous container ID unavailable")
		}
		old, err := inspectAgent(string(saved))
		if err != nil || old.ID != string(saved) || (old.Name != "/"+agentContainer && old.Name != "/"+agentContainer+"-previous-"+old.ID[:12]) {
			return agentContainerInfo{}, errors.New("previous container changed")
		}
		return old, nil
	}
	h.restore = func() error {
		old, e := prior()
		if e != nil {
			return e
		}
		if old.Name != "/"+agentContainer {
			if active, err := inspectAgent(agentContainer); err == nil {
				if active.Config.Labels[replacementLabel] != old.ID {
					return errors.New("refusing to replace unrelated container")
				}
				if _, e = localCommand("docker", "rm", "-f", active.ID); e != nil {
					return e
				}
			}
			if _, e = localCommand("docker", "rename", old.ID, agentContainer); e != nil {
				return e
			}
		}
		if !old.State.Running {
			_, e = localCommand("docker", "start", old.ID)
		}
		return e
	}
	h.finish = func() {
		if old, e := prior(); e == nil && old.Name != "/"+agentContainer && !old.State.Running {
			_, _ = localCommand("docker", "rm", old.ID)
		}
		os.Remove(previous)
	}
	return nil
}
