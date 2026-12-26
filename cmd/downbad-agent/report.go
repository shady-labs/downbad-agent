package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"time"
)

// Host builds initialize from VERSION. The slim Docker build injects it at build time.
var agentVersion = "dev"
var lifecycleCommand func([]string) error

func platformKind() string {
	switch runtime.GOOS {
	case "windows":
		return "windows"
	case "darwin":
		return "macos"
	default:
		if _, err := os.Stat("/.dockerenv"); err == nil || os.Getenv("OVERLINE_DISK_PATH") == "/disk" {
			return "docker"
		}
		return "linux"
	}
}

const reportPeriod = 30 * time.Second

// Never forward the credential to a redirect target or retry within a sample.
func reportingClient(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
}

type sample struct {
	OS         string   `json:"os"`
	Services   services `json:"services"`
	CPU        int      `json:"cpu"`
	Memory     uint64   `json:"memory"`
	MemoryUsed uint64   `json:"memoryUsed"`
	Disk       uint64   `json:"disk"`
	DiskUsed   uint64   `json:"diskUsed"`
	RX         uint64   `json:"rx"`
	TX         uint64   `json:"tx"`
	Uptime     uint64   `json:"uptime"`
	Cores      int      `json:"cores"`
	Kernel     string   `json:"kernel"`
	Arch       string   `json:"arch"`
}

func rate(before, after uint64, seconds float64) uint64 {
	if after < before || seconds <= 0 {
		return 0
	}
	return uint64(float64(after-before) / seconds)
}

var errLegacy = errors.New("receiver does not support observation quality, next report will use legacy fields")

// One attempt per sample. Limit fallback to the old receiver's explicit schema
// rejection. Re-probe after ten minutes so an API upgrade restores coverage.
type sender struct{ legacyUntil time.Time }

func (r *sender) send(ctx context.Context, client *http.Client, endpoint, token string, s sample) error {
	if time.Now().Before(r.legacyUntil) {
		s.Services.ObservationQuality = nil
	}
	err := report(ctx, client, endpoint, token, s)
	if errors.Is(err, errLegacy) {
		r.legacyUntil = time.Now().Add(10 * time.Minute)
	}
	return err
}

func report(ctx context.Context, client *http.Client, endpoint, token string, s sample) error {
	body, err := json.Marshal(s)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	if agentVersion != "dev" {
		meta, _ := json.Marshal(struct {
			Version string `json:"version"`
			Kind    string `json:"kind"`
		}{agentVersion, platformKind()})
		req.Header.Set("Downbad-Agent", string(meta))
	}
	res, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		// Transport errors can quote data returned by the remote endpoint.
		return errors.New("report request failed. Check the connection to the dashboard")
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusBadRequest && s.Services.ObservationQuality != nil {
		var rejection struct{ Error string }
		if json.NewDecoder(io.LimitReader(res.Body, 4096)).Decode(&rejection) == nil && rejection.Error == "Unsupported report field." {
			return errLegacy
		}
	} else {
		io.Copy(io.Discard, io.LimitReader(res.Body, 4096))
	}
	if res.StatusCode != 204 {
		return fmt.Errorf("report rejected: HTTP %d", res.StatusCode)
	}
	return nil
}
