package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func sign(t *testing.T, j job, k ed25519.PrivateKey) string {
	t.Helper()
	raw, err := json.Marshal(j)
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(envelope{Payload: b64.EncodeToString(raw), Signature: b64.EncodeToString(ed25519.Sign(k, raw))})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
func assignment(w worker) job {
	t := time.Now().Unix()
	return job{1, "job", w.device, b64.EncodeToString(make([]byte, 16)), "p95-health", t, t + 45, "delhi-1", ""}
}
func newWorker(s state) (worker, ed25519.PrivateKey) {
	key, pub := s.identity()
	coordinator := ed25519.NewKeyFromSeed(bytes.Repeat([]byte{3}, 32))
	return worker{device: pub, key: key, pin: coordinator.Public().(ed25519.PublicKey), client: client()}, coordinator
}
func TestSignedJob(t *testing.T) {
	w, signer := newWorker(state{Seed: make([]byte, 32)})
	j := assignment(w)
	valid := []byte(sign(t, j, signer))
	if _, err := w.verify(valid, j.Issued); err != nil {
		t.Fatal(err)
	}
	for _, edit := range []func(*job){
		func(j *job) { j.Version++ }, func(j *job) { j.Target = "other" }, func(j *job) { j.Device = "unknown" },
		func(j *job) { j.Policy = "new" }, func(j *job) { j.Type = "other" }, func(j *job) { j.ID = "bad" },
		func(j *job) { j.Expires++ }, func(j *job) { j.Issued++; j.Expires++ },
	} {
		bad := j
		edit(&bad)
		if _, err := w.verify([]byte(sign(t, bad, signer)), j.Issued); err == nil {
			t.Fatal("accepted invalid job")
		}
	}
	if _, err := w.verify(valid, j.Expires); err == nil {
		t.Fatal("accepted expired job")
	}
	if _, err := w.verify([]byte(sign(t, j, w.key)), j.Issued); err == nil {
		t.Fatal("accepted wrong issuer")
	}
}

func TestDestinationAndConnectionLimits(t *testing.T) {
	var addresses []netip.Addr
	count := 0
	dial := pinnedDial(func(_ context.Context, _, hostname string) ([]netip.Addr, error) {
		if hostname != host+"." {
			t.Fatal("relative DNS")
		}
		return addresses, nil
	}, func(_ context.Context, _, address string) (net.Conn, error) {
		count++
		addr, err := netip.ParseAddrPort(address)
		if err != nil || !public(addr.Addr().Unmap()) || addr.Port() != 443 {
			t.Fatal("dial not pinned")
		}
		a, b := net.Pipe()
		go func() { defer b.Close(); io.Copy(io.Discard, b) }()
		return a, nil
	})
	allowed := netip.MustParseAddr("::ffff:8.8.8.8")
	ctx := context.Background()
	for _, addr := range []string{"127.0.0.1", "::1", "10.0.0.1", "100.100.100.200", "169.254.169.254", "::ffff:169.254.169.254", "fc00::1", "fe80::1", "168.63.129.16", "2001:db8::1", "192.0.2.1", "64:ff9b::1", "2002:c0a8:0101::"} {
		addresses = []netip.Addr{allowed, netip.MustParseAddr(addr)}
		if _, err := dial(ctx, "tcp", host+":443"); err != errDestination {
			t.Fatalf("accepted %s", addr)
		}
	}
	if count != 0 {
		t.Fatal("dialed rejected host")
	}
	addresses = []netip.Addr{allowed}
	if _, err := dial(ctx, "tcp", "other:443"); err != errDestination {
		t.Fatal("wrong host")
	}
	conn, err := dial(ctx, "tcp", host+":443")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err = conn.Write(make([]byte, maxWireBytes+1)); err != errBudget {
		t.Fatal("wire cap")
	}
	if _, err = bounded(bytes.NewReader(make([]byte, maxBody+1))); err != errBudget {
		t.Fatal("body cap")
	}
	c := client()
	tr := c.Transport.(*http.Transport)
	if tr.Proxy != nil || tr.TLSClientConfig.InsecureSkipVerify || tr.TLSClientConfig.ServerName != host || c.Timeout != 8*time.Second || c.CheckRedirect(nil, nil) != http.ErrUseLastResponse {
		t.Fatal("HTTP settings")
	}
}

func TestBudgetAndQuietHours(t *testing.T) {
	now := time.Now()
	s := state{LimitMiB: 128}
	if s.reserve(now, true) != nil || s.reserve(now.Add(299*time.Second), true) != errLimit || s.reserve(now.Add(-time.Hour), true) != errEnded {
		t.Fatal("reservation bypass")
	}
	if s.reserve(now.Add(3*time.Hour), true) != nil || s.reserve(now.Add(3*time.Hour), true) != errLimit {
		t.Fatal("wake burst")
	}
	if s.reserve(now.Add(day), false) != errEnded {
		t.Fatal("expired identity")
	}
	s.Checks = 288
	if s.reserve(now.Add(4*time.Hour), true) != errLimit {
		t.Fatal("daily cap")
	}
	s.Reserved = 128 << 20
	if s.reserve(now.Add(4*time.Hour), false) != errLimit {
		t.Fatal("byte cap")
	}
	s.QuietFrom, s.QuietUntil = 23, 7
	for _, hour := range []int{0, 6, 7, 18, 23} {
		if s.quiet(time.Date(2026, 1, 1, hour, 0, 0, 0, time.Local)) != (hour == 23 || hour < 7) {
			t.Fatal("quiet hours")
		}
	}
}

func TestProbeLifecycle(t *testing.T) {
	dir := t.TempDir()
	sibling := filepath.Join(dir, "managed")
	if err := os.WriteFile(sibling, []byte("unchanged"), 0600); err != nil {
		t.Fatal(err)
	}
	call := func(args ...string) {
		t.Helper()
		if err := command(context.Background(), dir, args); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
	}
	call("init")
	root, err := openStore(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	before, err := load(root)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		raw, err := root.ReadFile(stateFile)
		if err != nil || bytes.Contains(raw, []byte(b64.EncodeToString(before.Seed))) || json.Valid(raw) {
			t.Fatal("expected DPAPI-protected local state")
		}
	}
	call("init")
	call("quiet", "23", "7")
	call("limit", "1")
	call("status")
	after, err := load(root)
	if err != nil || !bytes.Equal(before.Seed, after.Seed) || after.LimitMiB != 1 || after.QuietFrom != 23 {
		t.Fatal("identity not preserved")
	}
	lease, err := acquire(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = acquire(root); err != errBusy {
		t.Fatal("duplicate worker")
	}
	call("pause")
	if !paused(root) {
		t.Fatal("pause marker")
	}
	if err = command(context.Background(), dir, []string{"remove"}); err != errBusy {
		t.Fatal("removed active key")
	}
	lease.Close()
	call("resume")
	if paused(root) {
		t.Fatal("resume")
	}
	call("remove")
	if _, err := load(root); err == nil {
		t.Fatal("key not removed")
	}
	if b, err := os.ReadFile(sibling); err != nil || string(b) != "unchanged" {
		t.Fatal("unrelated state modified")
	}
}

func response(r *http.Request, status int, body string) *http.Response {
	return &http.Response{Request: r, StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}
}
func TestWorkerRound(t *testing.T) {
	for _, tc := range []string{"success", "redirect", "offline", "oversize", "pause", "revoked", "idle", "stale"} {
		t.Run(tc, func(t *testing.T) {
			dir := t.TempDir()
			root, err := openStore(dir, true)
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			s, err := initialize(root)
			if err != nil {
				t.Fatal(err)
			}
			w, signer := newWorker(s)
			j := assignment(w)
			var polls, checks, results int
			w.client.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
				if r.URL.String() == health {
					checks++
					cutoff, ok := r.Context().Deadline()
					if !ok || cutoff.After(time.Unix(j.Expires, 0)) {
						t.Fatal("measurement beyond assignment lifetime")
					}
					if r.Method != "GET" || len(r.Header) > 0 || r.Body != nil {
						t.Fatal("custom request")
					}
					switch tc {
					case "redirect":
						res := response(r, 302, "")
						res.Header.Set("Location", "https://example.invalid/")
						return res, nil
					case "pause":
						if err := command(context.Background(), dir, []string{"pause"}); err != nil {
							t.Fatal(err)
						}
					case "oversize":
						return response(r, 200, strings.Repeat("x", maxBody+1)), nil
					}
					return response(r, 200, "synthetic body"), nil
				}
				var env envelope
				if r.Method != "POST" || json.NewDecoder(r.Body).Decode(&env) != nil || env.Device != w.device {
					t.Fatal("envelope")
				}
				payload, err := b64.DecodeString(env.Payload)
				if err != nil || !ed25519.Verify(w.key.Public().(ed25519.PublicKey), payload, decode(env.Signature, 64)) {
					t.Fatal("device signature")
				}
				switch r.URL.String() {
				case endpoint + "poll":
					polls++
					var p poll
					if !strictJSON(payload, &p) || p.Type != "poll" || decode(p.Nonce, 16) == nil {
						t.Fatal("poll fields")
					}
					switch tc {
					case "offline":
						return nil, errors.New("disconnected")
					case "revoked":
						return response(r, 410, ""), nil
					case "idle":
						return response(r, 204, ""), nil
					case "stale":
						j.Issued -= 60
						j.Expires -= 60
					}
					return response(r, 200, sign(t, j, signer)), nil
				case endpoint + "result":
					results++
					var v result
					if !strictJSON(payload, &v) || v.ID != j.ID || v.Type != "result" || v.Device != w.device || v.ReservedKiB != 192 || v.LimitMiB != 128 {
						t.Fatal("result fields")
					}
					if tc == "success" && v.Status != 200 || tc == "redirect" && v.Status != 302 || tc == "oversize" && (v.Status != 0 || v.Error != "oversize") {
						t.Fatal("measurement mismatch")
					}
					return response(r, 204, ""), nil
				}
				t.Fatal("unexpected URL")
				return nil, errDestination
			})
			err = w.step(context.Background(), root, &s)
			switch tc {
			case "revoked", "stale", "offline":
				if err == nil || checks != 0 || results != 0 {
					t.Fatalf("blocked state: %v", err)
				}
			case "idle":
				if err != nil || checks != 0 || results != 0 {
					t.Fatal("idle")
				}
			case "pause":
				if err != errPaused || results != 0 {
					t.Fatalf("pause failed: %v", err)
				}
			default:
				if err != nil || checks != 1 || results != 1 || len(s.Recent) != 1 || !s.Recent[0].Accepted {
					t.Fatalf("exchange: %v", err)
				}
			}
			disk, err := load(root)
			if err != nil || w.step(context.Background(), root, &disk) == nil || polls != 1 {
				t.Fatal("replayed on restart")
			}
		})
	}
}
