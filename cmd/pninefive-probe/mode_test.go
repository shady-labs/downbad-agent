package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

func TestHostingMode(t *testing.T) {
	root, err := openStore(t.TempDir(), true)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	s, err := initialize(root)
	if err != nil {
		t.Fatal(err)
	}
	w, signer := newWorker(s)
	original := coordinatorKey
	defer func() { coordinatorKey = original }()
	coordinatorKey = b64.EncodeToString(w.pin)
	for _, tc := range []string{"trial", "bad issuer", "wrong device", "wrong nonce", "stale", "future", "missing flag", "revoked", "approved"} {
		t.Run(tc, func(t *testing.T) {
			w.client.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
				if r.Method != "POST" || r.URL.String() != endpoint+"mode" {
					t.Fatal("unexpected URL")
				}
				var env envelope
				var req poll
				if json.NewDecoder(r.Body).Decode(&env) != nil {
					t.Fatal("bad body")
				}
				raw, e := b64.DecodeString(env.Payload)
				if e != nil || !strictJSON(raw, &req) || req.Type != "mode" || req.Device != w.device || req.Version != 1 || decode(req.Nonce, 16) == nil || !ed25519.Verify(decode(w.device, 32), raw, decode(env.Signature, 64)) {
					t.Fatal("bad request")
				}
				signed := map[string]any{"v": 1, "type": "mode", "device": w.device, "nonce": req.Nonce, "issued": req.At, "ongoing": true}
				key := signer
				switch tc {
				case "revoked":
					return response(r, 410, ""), nil
				case "trial":
					signed["ongoing"] = false
				case "bad issuer":
					key = w.key
				case "wrong device":
					signed["device"] = "different"
				case "wrong nonce":
					signed["nonce"] = "different"
				case "stale":
					signed["issued"] = req.At - 121
				case "future":
					signed["issued"] = req.At + 40
				case "missing flag":
					delete(signed, "ongoing")
				}
				payload, _ := json.Marshal(signed)
				b, _ := json.Marshal(envelope{Payload: b64.EncodeToString(payload), Signature: b64.EncodeToString(ed25519.Sign(key, payload))})
				return response(r, 200, string(b)), nil
			})
			before := s.Reserved
			ok, err := w.checkHosting(t.Context(), root, &s)
			if ok != (tc == "approved") || (err == nil) != (tc == "approved" || tc == "trial") {
				t.Fatal("unexpected permission", ok, err)
			}
			saved, e := load(root)
			if e != nil || saved.Reserved != before+maxWireBytes || (saved.Approval != nil) != ok || saved.background {
				t.Fatal("unexpected state", e)
			}
			if (validateApproval(saved, time.Now()) == nil) != ok {
				t.Fatal("offline verifier disagrees")
			}
			if validateApproval(saved, time.Now().Add(3*time.Minute)) == nil {
				t.Fatal("stale approval")
			}
			saved.Seed = bytes.Repeat([]byte{5}, 32)
			if validateApproval(saved, time.Now()) == nil {
				t.Fatal("reused grant on different machine")
			}
		})
	}
}

func TestOngoingWindow(t *testing.T) {
	now := time.Now()
	s := state{Start: now.Add(-day).UnixMilli(), Checks: 288, Reserved: 32 << 20, LimitMiB: 32, LastCheck: now.Add(-time.Second).UnixMilli()}
	if s.window(now) != errEnded {
		t.Fatal("trial extended without service")
	}
	s.background = true
	if s.reserve(now, true) != errLimit || s.Checks != 0 || s.Reserved != 0 {
		t.Fatal("cadence or budget reset")
	}
	if s.reserve(now.Add(5*time.Minute), true) != nil || s.Checks != 1 || s.Reserved != 2*maxWireBytes {
		t.Fatal("first check of new window")
	}
	if s.window(now.Add(-time.Minute)) != errEnded {
		t.Fatal("rollback accepted")
	}
	s.Ended = true
	if s.window(now.Add(2*day)) != errEnded {
		t.Fatal("revoked identity renewed")
	}
}
