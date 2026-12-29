//go:build linux

package main

import (
	"context"
	"errors"
	"fmt"

	"log"
	"net/url"
	"os"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type counters struct {
	network             networkSnapshot
	total, idle, rx, tx uint64
	at                  time.Time
}

func read(path string) (string, error) {
	data, err := os.ReadFile("/proc/" + path)
	return strings.TrimSpace(string(data)), err
}

func snapshot() (counters, error) {
	c := counters{at: time.Now(), network: readInterfaces("/overline")}
	stat, err := read("stat")
	if err != nil {
		return c, err
	}
	fields := strings.Fields(strings.SplitN(stat, "\n", 2)[0])
	if len(fields) < 9 || fields[0] != "cpu" {
		return c, errors.New("missing CPU counters")
	}
	// Guest counters are already included in user and nice.
	for i, raw := range fields[1:9] {
		ticks, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			return c, err
		}
		c.total += ticks
		if i == 3 || i == 4 {
			c.idle += ticks
		}
	}
	netdev, err := read("net/dev")
	if err != nil {
		return c, err
	}
	for _, line := range strings.Split(netdev, "\n") {
		name, values, ok := strings.Cut(line, ":")
		if !ok || strings.TrimSpace(name) == "lo" {
			continue
		}
		parts := strings.Fields(values)
		if len(parts) < 9 {
			return c, errors.New("missing network counters")
		}
		rx, err := strconv.ParseUint(parts[0], 10, 64)
		if err != nil {
			return c, err
		}
		tx, err := strconv.ParseUint(parts[8], 10, 64)
		if err != nil {
			return c, err
		}
		c.network.add(strings.TrimSpace(name), rx, tx)
		c.rx += rx
		c.tx += tx
	}
	return c, nil
}

func collect(prev, now counters, diskPath string) (sample, error) {
	s := sample{OS: runtime.GOOS, Cores: runtime.NumCPU(), Arch: runtime.GOARCH}
	if now.total <= prev.total || now.idle < prev.idle || now.idle-prev.idle > now.total-prev.total {
		return s, errors.New("CPU counters reset")
	}
	s.CPU = int(100*(1-float64(now.idle-prev.idle)/float64(now.total-prev.total)) + .5)
	elapsed := now.at.Sub(prev.at).Seconds()
	s.Interfaces = now.network.delta(prev.network, prev.at, now.at)
	s.RX = rate(prev.rx, now.rx, elapsed)
	s.TX = rate(prev.tx, now.tx, elapsed)
	mem, err := read("meminfo")
	if err != nil {
		return s, err
	}
	var available uint64
	var found bool
	for _, line := range strings.Split(mem, "\n") {
		if strings.HasPrefix(line, "MemTotal:") {
			fmt.Sscanf(line, "MemTotal: %d", &s.Memory)
		}
		if strings.HasPrefix(line, "MemAvailable:") {
			_, err := fmt.Sscanf(line, "MemAvailable: %d", &available)
			found = err == nil
		}
	}
	if !found || s.Memory == 0 || available > s.Memory {
		return s, errors.New("missing memory counters")
	}
	s.MemoryUsed = (s.Memory - available) * 1024
	s.Memory *= 1024
	var fs syscall.Statfs_t
	if err := syscall.Statfs(diskPath, &fs); err != nil {
		return s, err
	}
	s.Disk = fs.Blocks * uint64(fs.Bsize)
	s.DiskUsed = (fs.Blocks - fs.Bfree) * uint64(fs.Bsize)
	uptime, err := read("uptime")
	if err != nil {
		return s, err
	}
	var seconds float64
	if _, err := fmt.Sscan(uptime, &seconds); err != nil {
		return s, err
	}
	s.Uptime = uint64(seconds)
	s.Kernel, err = read("sys/kernel/osrelease")
	return s, err
}

// Only the host build registers enrollment. The container remains a standalone reporter.
var enrollCommand func() error

func main() {
	if len(os.Args) > 1 && os.Args[1] == "updates" && lifecycleCommand != nil {
		if err := lifecycleCommand(os.Args[2:]); err != nil {
			log.Fatal(err)
		}
		return
	}
	if len(os.Args) > 1 {
		if len(os.Args) != 2 || os.Args[1] != "enroll" || enrollCommand == nil {
			log.Fatal("Usage: downbad-agent enroll")
		}
		if err := enrollCommand(); err != nil {
			log.Fatal(err)
		}
		return
	}
	origin, err := url.Parse(os.Getenv("OVERLINE_URL"))
	if err != nil || origin.Hostname() == "" || origin.User != nil || origin.RawQuery != "" || origin.Fragment != "" || (origin.Path != "" && origin.Path != "/") {
		log.Fatal("Set OVERLINE_URL to the pninefive HTTPS origin")
	}
	host := origin.Hostname()
	local := host == "localhost" || host == "127.0.0.1" || host == "::1"
	if origin.Scheme != "https" && !(local && origin.Scheme == "http") {
		log.Fatal("HTTPS is required outside loopback")
	}
	token := os.Getenv("OVERLINE_TOKEN")
	if len(token) != 47 || !strings.HasPrefix(token, "ova_") {
		log.Fatal("Set OVERLINE_TOKEN to the server reporting token")
	}
	disk := os.Getenv("OVERLINE_DISK_PATH")
	if disk == "" {
		disk = "/"
	}
	client := reportingClient(10 * time.Second)
	previous, err := snapshot()
	if err != nil {
		log.Fatal("Host counters unavailable. Check permissions.")
	}
	time.Sleep(time.Second)
	ticker := time.NewTicker(reportPeriod)
	defer ticker.Stop()
	var reporter sender
	var diag diagnostics
	for {
		var metrics sample
		current, err := snapshot()
		if err == nil {
			metrics, err = collect(previous, current, disk)
			previous = current
			if err == nil {
				metrics.Services = collectServices("/overline")
				err = reporter.send(context.Background(), client, origin.JoinPath("v1/agent/report").String(), token, metrics)
			}
		}
		diag.observe(time.Now(), metrics, current.network.invalid, err, func(_ bool, line string) { log.Print(line) })
		<-ticker.C
	}
}
