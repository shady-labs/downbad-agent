package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"
)

func TestTrialReopen(t *testing.T) {
	now := time.Now()
	for _, outcome := range []struct {
		name, kind string
		code       int
		ongoing    bool
		want       error
	}{
		{"awaiting review", "", 204, false, errTrialWaiting},
		{"confirmed retest", "trial-reopen", 200, false, nil},
		{"approved ongoing", "trial-reopen", 200, true, nil},
		{"wrong grant", "mode", 200, true, errMode},
		{"revoked", "", 410, false, errStopped},
	} {
		t.Run(outcome.name, func(t *testing.T) {
			root, err := openStore(t.TempDir(), true)
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			s, err := initialize(root)
			if err != nil {
				t.Fatal(err)
			}
			s.Start, s.LastCheck, s.Checks = now.Add(-day).UnixMilli(), now.Add(-time.Minute).UnixMilli(), 288
			w, signer := newWorker(s)
			originalCheck := s.LastCheck
			w.client.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
				var env envelope
				var req poll
				if r.URL.String() != endpoint+"trial-reopen" || json.NewDecoder(r.Body).Decode(&env) != nil {
					t.Fatal("unexpected trial status request")
				}
				raw, err := b64.DecodeString(env.Payload)
				if err != nil || !strictJSON(raw, &req) || req.Device != w.device || req.Type != "trial-reopen" ||
					!ed25519.Verify(decode(w.device, 32), raw, decode(env.Signature, 64)) {
					t.Fatal("invalid persisted device proof")
				}
				persisted, err := load(root)
				if err != nil || !persisted.Ended || persisted.Reserved != maxWireBytes {
					t.Fatal("status request was not budgeted before sending", err)
				}
				if outcome.code != 200 {
					return response(r, outcome.code, ""), nil
				}
				raw, _ = json.Marshal(map[string]any{"v": 1, "type": outcome.kind, "device": w.device, "nonce": req.Nonce, "issued": req.At, "ongoing": outcome.ongoing})
				signed, _ := json.Marshal(envelope{Payload: b64.EncodeToString(raw), Signature: b64.EncodeToString(ed25519.Sign(signer, raw))})
				return response(r, 200, string(signed)), nil
			})
			ongoing, err := w.reopenTrial(t.Context(), root, &s, now)
			if !errors.Is(err, outcome.want) || ongoing != (outcome.want == nil && outcome.ongoing) {
				t.Fatal("unexpected trial decision", ongoing, err)
			}
			if s.Ended != (outcome.want != nil) || s.LastCheck != originalCheck || s.Checks != 0 || s.Reserved != maxWireBytes || s.Approval != nil {
				t.Fatal("trial transition changed unrelated state")
			}
			if _, err := w.reopenTrial(t.Context(), root, &s, now.Add(time.Minute)); err != errTrialWaiting {
				t.Fatal("early repeat was not held", err)
			}
		})
	}
}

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
