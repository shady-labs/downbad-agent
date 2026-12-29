//go:build windows || darwin

package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"
	gnet "github.com/shirou/gopsutil/v4/net"
)

type reading struct {
	network     networkSnapshot
	at          time.Time
	rx, tx      uint64
	busy, total float64
}

func readCounters() (reading, error) {
	return readHostCounters("")
}

func readHostCounters(dir string) (reading, error) {
	var r reading
	if dir != "" {
		r.network = readInterfaces(dir)
	}
	t, err := cpu.Times(false)
	if err != nil || len(t) == 0 {
		return r, errors.New("cannot read CPU counters")
	}
	r.total = t[0].Total()
	r.busy = r.total - t[0].Idle - t[0].Iowait
	nets, err := gnet.IOCounters(true)
	if err != nil {
		return r, err
	}
	for _, n := range nets {
		if n.Name == "lo0" || strings.Contains(strings.ToLower(n.Name), "loopback") {
			continue
		}
		r.network.add(n.Name, n.BytesRecv, n.BytesSent)
		r.rx += n.BytesRecv
		r.tx += n.BytesSent
	}
	r.at = time.Now()
	return r, nil
}

func measure(before, after reading, volume string) (sample, error) {
	s := sample{OS: runtime.GOOS, Cores: runtime.NumCPU(), Arch: runtime.GOARCH}
	if after.total <= before.total || after.busy < before.busy {
		return s, errors.New("CPU counters reset")
	}
	s.CPU = min(100, int(100*(after.busy-before.busy)/(after.total-before.total)+.5))
	elapsed := after.at.Sub(before.at).Seconds()
	s.Interfaces = after.network.delta(before.network, before.at, after.at)
	s.RX = rate(before.rx, after.rx, elapsed)
	s.TX = rate(before.tx, after.tx, elapsed)
	m, err := mem.VirtualMemory()
	if err != nil {
		return s, err
	}
	s.Memory = m.Total
	s.MemoryUsed = m.Total - min(m.Available, m.Total)
	d, err := disk.Usage(volume)
	if err != nil {
		return s, err
	}
	s.Disk = d.Total
	s.DiskUsed = d.Total - min(d.Total, d.Free)
	s.Uptime, err = host.Uptime()
	if err != nil {
		return s, err
	}
	s.Kernel, err = host.KernelVersion()
	if err != nil || s.Kernel == "" || s.Memory == 0 || s.Disk == 0 {
		return s, errors.New("host metrics unavailable")
	}
	return s, nil
}

func desktopServices(ctx context.Context, dir string, docker bool) services {
	if runtime.GOOS == "windows" || !docker {
		return collectServicesContext(ctx, dir, false)
	}
	dockerContext, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	data, err := exec.CommandContext(dockerContext, "docker", "ps", "-a", "--format", "{{.Names}}\\t{{.State}}\\t{{.Status}}").Output()
	if err == nil {
		err = os.WriteFile(filepath.Join(dir, "docker"), data, 0600)
	}
	result := collectServicesContext(ctx, dir, true)
	if err != nil {
		result.Docker = "stale"
		result.DockerComplete = false
		result.DockerIssue = collectionIssue(err)
		var exit *exec.ExitError
		if errors.As(err, &exit) && strings.Contains(strings.ToLower(string(exit.Stderr)), "permission denied") {
			result.DockerIssue = "permission"
		}
		result.Containers = []containerStatus{}
	}
	return result
}

var client = reportingClient(12 * time.Second)

func run(ctx context.Context, dir string, c config, emit func(bool, string)) {
	var reporter sender
	var diag diagnostics
	var previous reading
	for ctx.Err() == nil {
		started := time.Now()
		next := started.Add(reportPeriod)
		var s sample
		current, err := readHostCounters(dir)
		if err == nil {
			if previous.at.IsZero() {
				next = started.Add(time.Second)
			} else {
				s, err = measure(previous, current, dir)
				if err == nil {
					s.Services = desktopServices(ctx, dir, c.Docker)
					err = reporter.send(ctx, client, c.Origin+"/v1/agent/report", c.Token, s)
				}
			}
			previous = current
		}
		if ctx.Err() == nil && (err != nil || s.Services.ObservationQuality != nil) {
			diag.observe(time.Now(), s, current.network.invalid, err, emit)
		}
		timer := time.NewTimer(max(time.Second, time.Until(next)))
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}
