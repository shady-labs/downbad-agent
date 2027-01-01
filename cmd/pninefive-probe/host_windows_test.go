package main

import (
	"bytes"
	"crypto/ed25519"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/windows/svc/mgr"
)

// The disposable SCM test installs the Go test executable itself. Only test
// builds have this entry point, and no HTTP can leave the test process.
// The Windows SCM callback enters Go on another thread. Run it only after
// package initialization has completed, just as in the production executable.
func TestMain(m *testing.M) {
	if len(os.Args) != 2 || (os.Args[1] != "service" && os.Args[1] != "worker") {
		os.Exit(m.Run())
	}
	probeReleaseKey = ""
	coordinatorKey = b64.EncodeToString(make([]byte, ed25519.PublicKeySize))
	probeClient = func() *http.Client {
		return &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
			path, version := "poll", 1
			if customerBetaSupported {
				path, version = "beta-poll", 2
			}
			if r.Method != http.MethodPost || r.URL.String() != endpoint+path {
				return nil, errDestination
			}
			data, err := bounded(r.Body)
			var request envelope
			if err != nil || !strictJSON(data, &request) {
				return nil, errExchange
			}
			device := decode(request.Device, ed25519.PublicKeySize)
			payload, err := b64.DecodeString(request.Payload)
			var signed poll
			if device == nil || err != nil || !ed25519.Verify(device, payload, decode(request.Signature, ed25519.SignatureSize)) ||
				!strictJSON(payload, &signed) || signed.Version != version || signed.Type != path ||
				signed.Device != request.Device || signed.At <= 0 || decode(signed.Nonce, 16) == nil {
				return nil, errExchange
			}
			dir, err := installDir()
			if err != nil {
				return nil, err
			}
			f, err := os.OpenFile(filepath.Join(dir, dataName, "test-poll"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
			if err != nil {
				return nil, err
			}
			f.Close()
			return response(r, 204, ""), nil
		})}
	}
	main()
	os.Exit(0)
}

func TestHostedWindowsService(t *testing.T) {
	if os.Getenv("P95_DISPOSABLE_WINDOWS") != "1" {
		t.Skip("requires clean, elevated Windows runner")
	}
	if !elevated() {
		t.Fatal("SCM test requires elevated runner")
	}
	dir, err := installDir()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = os.Lstat(dir); !os.IsNotExist(err) {
		t.Fatal("unexpected prior installation directory")
	}
	if exists, _, e := serviceStatus(); e != nil || exists {
		t.Fatal("unexpected prior service", e)
	}
	m, err := mgr.Connect()
	if err != nil {
		t.Fatal(err)
	}
	defer m.Disconnect()
	seed := bytes.Repeat([]byte{31}, 32)
	s := state{Seed: seed, LimitMiB: 64, Start: time.Now().Add(-25 * time.Hour).UnixMilli(), Checks: 288, Reserved: 64 << 20}
	if err := installation(m, dir, s); err != nil {
		t.Fatal("create service", err)
	}
	defer func() {
		if exists, _, _ := serviceStatus(); exists {
			_ = configure("remove")
		}
	}()
	deadline := time.Now().Add(24 * time.Second)
	marker := filepath.Join(dir, dataName, "test-poll")
	for time.Now().Before(deadline) {
		if _, err := os.Stat(marker); err == nil {
			break
		}
		time.Sleep(150 * time.Millisecond)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatal("no child poll after budget rollover", err)
	}
	root, err := openStore(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := load(root)
	root.Close()
	if err != nil || !bytes.Equal(saved.Seed, seed) || saved.Reserved != maxWireBytes || saved.Checks != 0 || saved.LastPoll == 0 {
		t.Fatal("expected same identity and a persisted fresh reservation", err)
	}
	for _, action := range []string{"updates-off", "updates-on", "pause", "resume", "remove"} {
		if err := configure(action); err != nil {
			t.Fatal(action, err)
		}
		exists, running, err := serviceStatus()
		if err != nil || exists != (action != "remove") || running != (action != "pause" && action != "remove") {
			t.Fatal(action, exists, running, err)
		}
		if action == "pause" || action == "resume" {
			svc, err := m.OpenService(serviceName)
			if err != nil {
				t.Fatal(err)
			}
			cfg, err := svc.Config()
			svc.Close()
			if err != nil || action == "pause" && cfg.StartType != mgr.StartDisabled || action == "resume" && cfg.StartType != mgr.StartAutomatic {
				t.Fatal("wrong boot policy", action, err)
			}
		}
		if action == "updates-off" || action == "updates-on" {
			_, err := os.Stat(filepath.Join(dir, dataName, "updates-disabled"))
			if (err == nil) != (action == "updates-off") {
				t.Fatal("unexpected update policy", action, err)
			}
		}
	}
	if _, err = os.Lstat(dir); !os.IsNotExist(err) {
		t.Fatal("uninstall retained service data")
	}
}
