package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func TestLocator(t *testing.T) {
	if pairPage != "https://pninefive.xyz/delhi/pilot#pair=" ||
		pairLocator(strings.Repeat("A", 43), strings.Repeat("B", 22)) != "pHp_JRIUmRPcctL3umn8sV64QPSSyW4tpFD9cHFf1xg" {
		t.Fatal("unexpected public pairing locator")
	}
}

func TestGuidedConnect(t *testing.T) {
	for _, tc := range []struct {
		name               string
		want               error
		requests, launches int
	}{
		{"match", nil, 2, 1},
		{"alreadyConnected", nil, 1, 0},
		{"expired", errPairTimeout, 60, 1},
		{"closed", errPairStopped, 1, 0},
		{"declined", errPairStopped, 2, 1},
		{"wrongReply", errPairNetwork, 1, 0},
		{"offline", errPairNetwork, 1, 0},
		{"interrupted", errPairTimeout, 1, 1},
		{"browserError", errBrowser, 1, 1},
		{"pause", errPaused, 1, 1},
		{"pastTrial", errEnded, 0, 0},
		{"clockChanged", errEnded, 0, 0},
		{"limit", errLimit, 0, 0},
		{"quiet", errPaused, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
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
				start := time.Now()
				switch tc.name {
				case "pastTrial":
					s.Start = start.Add(-day).UnixMilli()
				case "clockChanged":
					s.LastPair = start.Add(time.Minute).UnixMilli()
				case "limit":
					s.Reserved = s.LimitMiB << 20
				case "quiet":
					s.QuietFrom, s.QuietUntil = start.Hour(), (start.Hour()+1)%24
				}
				w, _ := newWorker(s)
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				var output bytes.Buffer
				var nonce, locator string
				var requests, launches int
				var last time.Time
				w.client.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
					requests++
					if r.Method != "POST" || r.URL.String() != endpoint+"pair" || r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
						t.Fatal("unexpected traffic before consent")
					}
					if time.Since(start) >= pairWindow || !last.IsZero() && time.Since(last) < pairInterval {
						t.Fatal("pairing retry outside window or too frequent")
					}
					last = time.Now()
					disk, err := load(root)
					if err != nil || disk.Reserved != requests*maxWireBytes || disk.LastPair != last.UnixMilli() || disk.LastPoll != 0 || disk.Checks != 0 {
						t.Fatal("missing reservation or premature assignment")
					}
					var env envelope
					if json.NewDecoder(r.Body).Decode(&env) != nil || env.Device != w.device {
						t.Fatal("pairing envelope")
					}
					data, err := b64.DecodeString(env.Payload)
					var p poll
					if err != nil || !ed25519.Verify(w.key.Public().(ed25519.PublicKey), data, decode(env.Signature, 64)) ||
						!strictJSON(data, &p) || p.Type != "pair" || p.Version != 1 || p.Device != w.device || p.At != last.Unix() || decode(p.Nonce, 16) == nil {
						t.Fatal("invalid pairing signature or contract")
					}
					if nonce != "" && nonce != p.Nonce {
						t.Fatal("request changed during pairing")
					}
					nonce = p.Nonce
					switch tc.name {
					case "match":
						if requests == 2 {
							return response(r, 200, "{}\n"), nil
						}
					case "alreadyConnected":
						return response(r, 200, "{}"), nil
					case "closed":
						return response(r, 410, ""), nil
					case "declined":
						if requests == 2 {
							return response(r, 410, ""), nil
						}
					case "wrongReply":
						return response(r, 200, "null"), nil
					case "offline":
						return nil, errors.New("connection failed")
					}
					return response(r, 204, ""), nil
				})
				open := func(value string) error {
					launches++
					locator = value
					if nonce == "" || locator != pairLocator(w.device, nonce) || decode(locator, 32) == nil {
						t.Fatal("incorrect browser link")
					}
					switch tc.name {
					case "interrupted":
						cancel()
					case "browserError":
						return errors.New("browser path must not escape")
					case "pause":
						if err := command(ctx, dir, []string{"pause"}); err != nil {
							t.Fatal(err)
						}
					}
					return nil
				}
				err = w.pair(ctx, root, &s, open, &output)
				if err != tc.want || launches != tc.launches || requests != tc.requests {
					t.Fatalf("err=%v, launches=%d, requests=%d", err, launches, requests)
				}
				if launches > 0 && (!strings.Contains(output.String(), locator[:8]) || strings.Contains(output.String(), locator) || strings.Contains(output.String(), nonce) || strings.Contains(output.String(), w.device)) {
					t.Fatal("unsafe match display")
				}
				if tc.name == "match" {
					reloaded, err := initialize(root)
					if err != nil || !bytes.Equal(s.Seed, reloaded.Seed) || s.Reserved != reloaded.Reserved || s.Start != reloaded.Start {
						t.Fatal("identity or usage reset")
					}
					if err := reloaded.reserve(time.Now(), false); err != nil {
						t.Fatal("delayed first poll", err)
					}
					if err := reloaded.reserve(time.Now(), false); err != errLimit {
						t.Fatal("poll replay")
					}
				}
			})
		})
	}
}
func TestConnectRefusesRedirectedDesktop(t *testing.T) {
	t.Setenv("SSH_CONNECTION", "synthetic")
	for _, args := range [][]string{nil, {"connect"}} {
		dir := t.TempDir()
		if err := command(t.Context(), dir, args); err != errDesktop {
			t.Fatal("non-interactive connection")
		}
		if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
			t.Fatal("redirection wrote local state")
		}
	}
}

func TestPairingRestartPace(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		root, err := openStore(t.TempDir(), true)
		if err != nil {
			t.Fatal(err)
		}
		defer root.Close()
		s, err := initialize(root)
		if err != nil {
			t.Fatal(err)
		}
		w, _ := newWorker(s)
		w.client.Transport = roundTrip(func(r *http.Request) (*http.Response, error) { return response(r, 204, ""), nil })
		first := ""
		for range 2 {
			start := time.Now()
			s, err = initialize(root)
			if err != nil {
				t.Fatal(err)
			}
			err = w.pair(t.Context(), root, &s, func(locator string) error {
				if first != "" && (time.Since(start) < pairInterval || first == locator) {
					t.Fatal("rapid pairing or repeated locator")
				}
				first = locator
				return errBrowser
			}, io.Discard)
			if err != errBrowser {
				t.Fatal(err)
			}
		}
	})
}
