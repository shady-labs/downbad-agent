package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Launchd runs the copied test executable. Its transport never uses the network.
func TestMain(m *testing.M) {
	if len(os.Args) != 2 || os.Args[1] != "service-run" {
		os.Exit(m.Run())
	}
	base, err := configBase()
	if err != nil {
		fail(err)
	}
	root, err := openStore(base, false)
	if err != nil {
		fail(err)
	}
	s, err := load(root)
	root.Close()
	if err != nil {
		fail(err)
	}
	w, signer := newWorker(s)
	coordinatorKey = b64.EncodeToString(w.pin)
	probeClient = func() *http.Client {
		return &http.Client{Transport: hostedDarwinCoordinator(w.device, signer)}
	}
	main()
	os.Exit(0)
}

func hostedDarwinCoordinator(device string, key ed25519.PrivateKey) roundTrip {
	reply := func(r *http.Request, value any) (*http.Response, error) {
		payload, err := json.Marshal(value)
		if err != nil {
			return nil, err
		}
		body, err := json.Marshal(envelope{Payload: b64.EncodeToString(payload), Signature: b64.EncodeToString(ed25519.Sign(key, payload))})
		if err != nil {
			return nil, err
		}
		return response(r, http.StatusOK, string(body)), nil
	}
	return func(r *http.Request) (*http.Response, error) {
		if r.Method == http.MethodGet && r.URL.String() == health {
			return response(r, http.StatusOK, "synthetic ok"), nil
		}
		if r.Method != http.MethodPost || r.Body == nil {
			return nil, errDestination
		}
		defer r.Body.Close()
		body, err := bounded(r.Body)
		var signed envelope
		if err != nil || !strictJSON(body, &signed) || signed.Device != device {
			return nil, errExchange
		}
		payload, err := b64.DecodeString(signed.Payload)
		if err != nil || !ed25519.Verify(decode(device, 32), payload, decode(signed.Signature, 64)) {
			return nil, errExchange
		}
		switch r.URL.String() {
		case endpoint + "mode":
			var request poll
			if !strictJSON(payload, &request) || request != (poll{1, "mode", device, request.At, request.Nonce}) || decode(request.Nonce, 16) == nil {
				return nil, errExchange
			}
			return reply(r, map[string]any{"v": 1, "type": "mode", "device": device, "nonce": request.Nonce, "issued": time.Now().Unix(), "ongoing": true})
		case endpoint + "beta-poll":
			var request poll
			if !strictJSON(payload, &request) || request != (poll{2, "beta-poll", device, request.At, request.Nonce}) || decode(request.Nonce, 16) == nil {
				return nil, errExchange
			}
			return reply(r, assignment(worker{device: device}))
		case endpoint + "result":
			var reading result
			if !strictJSON(payload, &reading) || reading.Version != 1 || reading.Type != "result" || reading.Device != device || reading.Status != 200 || reading.Facts != nil {
				return nil, errExchange
			}
			return response(r, http.StatusNoContent, ""), nil
		default:
			return nil, errDestination
		}
	}
}

func TestHostedDarwinProbe(t *testing.T) {
	if os.Getenv("P95_DISPOSABLE_MACOS") != "1" || os.Getenv("GITHUB_ACTIONS") != "true" || os.Getenv("RUNNER_ENVIRONMENT") != "github-hosted" {
		t.Skip("requires a disposable signed-in GitHub macOS runner")
	}
	if elevated() {
		t.Fatal("requires a standard macOS user")
	}
	if _, err := darwinLaunchctl("print", darwinDomain()); err != nil {
		t.Fatal("runner has no GUI launchd domain", err)
	}
	if _, err := darwinLaunchctl("print", darwinDomain()+"/"+darwinLabel); !errors.Is(err, errDarwinAbsent) {
		t.Fatal("refusing to use an existing probe service", err)
	}
	temp, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("TMPDIR", temp)
	home, _, _, root := darwinTestHost(t)
	source, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	before := approveDarwin(t, root, true)
	t.Cleanup(func() { _ = darwinStop(root) })
	if err := installDarwin(root, home, source); err != nil {
		t.Fatal("install launchd service", err)
	}
	first := waitHostedDarwin(t, root, func(s state) bool {
		return len(s.Recent) > 0 && s.Recent[0].Accepted && s.Recent[0].Status == 200
	})
	if !bytes.Equal(before.Seed, first.Seed) || first.Checks != 1 {
		t.Fatal("installed worker changed the paired identity or check cadence")
	}
	if handled, err := hostCommand([]string{"pause"}); !handled || err != nil || !paused(root) {
		t.Fatal("pause launchd service", err)
	}
	if loaded, _, err := darwinService(root); err != nil || loaded {
		t.Fatal("worker remained loaded after pause", err)
	}
	if err := replaceDarwinWorker(root, source); err != nil {
		t.Fatal("replace the stopped worker while keeping its identity", err)
	}
	if handled, err := hostCommand([]string{"resume"}); !handled || err != nil {
		t.Fatal("resume launchd service", err)
	}
	resumed := waitHostedDarwin(t, root, func(s state) bool { return s.Approval != nil && s.Reserved > first.Reserved })
	if !bytes.Equal(before.Seed, resumed.Seed) || first.LastCheck != resumed.LastCheck {
		t.Fatal("restart changed the pairing or scheduled an extra check")
	}
	if handled, err := hostCommand([]string{"remove"}); !handled || err != nil {
		t.Fatal("remove launchd service", err)
	}
	if loaded, _, err := darwinService(root); err != nil || loaded {
		t.Fatal("service is still registered", err)
	}
	for _, path := range []string{darwinUnitPath(root), filepath.Join(root.Name(), darwinWorker), filepath.Join(root.Name(), stateFile)} {
		if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("removal left a service or identity file", err)
		}
	}
}

func waitHostedDarwin(t *testing.T, root *os.Root, ready func(state) bool) state {
	t.Helper()
	for end := time.Now().Add(25 * time.Second); time.Now().Before(end); time.Sleep(250 * time.Millisecond) {
		loaded, running, err := darwinService(root)
		if err != nil {
			data, _ := darwinLaunchctl("print", darwinDomain()+"/"+darwinLabel)
			for line := range strings.SplitSeq(string(data), "\n") {
				if strings.HasPrefix(line, "\tpath = ") || strings.HasPrefix(line, "\tprogram = ") || strings.HasPrefix(line, "\tstate = ") {
					t.Log(line)
				}
			}
			t.Fatalf("expected plist %q and program %q: %v", darwinUnitPath(root), filepath.Join(root.Name(), darwinWorker), err)
		}
		s, err := load(root)
		if loaded && running && err == nil && ready(s) {
			return s
		}
	}
	t.Fatal("launchd worker did not complete the expected synthetic exchange")
	return state{}
}
