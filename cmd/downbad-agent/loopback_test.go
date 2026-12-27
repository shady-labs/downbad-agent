package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestDesktopProofBoundary(t *testing.T) {
	d, err := newDesktopProof()
	if err != nil {
		t.Fatal(err)
	}
	defer d.close()
	origin := approvalOrigin(enrollmentOrigin)
	if origin != "https://pninefive.xyz" || approvalOrigin("https://cockblock.vercel.app") != "https://overline-pilot.vercel.app" || approvalOrigin("http://127.0.0.1:8000") != "http://127.0.0.1:8000" {
		t.Fatal("approval must start on the dashboard session origin")
	}
	handler := d.handler(origin, fixtureID)
	next := func() *http.Request {
		r := httptest.NewRequest("POST", "/connect/"+fixtureID, nil)
		r.Host = d.listener.Addr().String()
		r.Header.Set("Origin", origin)
		r.Header.Set("X-Downbad-Connect", "1")
		return r
	}
	preflight := next()
	preflight.Method = "OPTIONS"
	preflight.Header.Del("X-Downbad-Connect")
	preflight.Header.Set("Access-Control-Request-Headers", "x-downbad-connect")
	preflight.Header.Set("Access-Control-Request-Method", "POST")
	preflight.Header.Set("Access-Control-Request-Private-Network", "true")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, preflight)
	if w.Code != 204 || w.Header().Get("Access-Control-Allow-Origin") != origin || w.Header().Get("Access-Control-Allow-Private-Network") != "true" || w.Body.Len() != 0 {
		t.Fatal("invalid preflight")
	}
	for name, mutate := range map[string]func(*http.Request){
		"host":          func(r *http.Request) { r.Host = "localhost" },
		"origin":        func(r *http.Request) { r.Header.Add("Origin", "null") },
		"api origin":    func(r *http.Request) { r.Header.Set("Origin", "https://cockblock.vercel.app") },
		"suffix":        func(r *http.Request) { r.Header.Set("Origin", origin+".example") },
		"header":        func(r *http.Request) { r.Header.Del("X-Downbad-Connect") },
		"method":        func(r *http.Request) { r.Method = "GET" },
		"query":         func(r *http.Request) { r.RequestURI += "?x=1" },
		"id":            func(r *http.Request) { r.RequestURI += "0" },
		"cookie":        func(r *http.Request) { r.Header.Set("Cookie", "a=b") },
		"authorization": func(r *http.Request) { r.Header.Set("Authorization", "test") },
		"body":          func(r *http.Request) { r.ContentLength = 1 },
		"preflight": func(r *http.Request) {
			*r = *preflight.Clone(context.Background())
			r.Header.Set("Access-Control-Request-Headers", "X-Downbad-Connect,other")
		},
	} {
		r := next()
		mutate(r)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code < 400 || w.Body.Len() != 0 || w.Header().Get("Access-Control-Allow-Origin") != "" || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s failed open", name)
		}
	}
}

func TestDesktopSession(t *testing.T) {
	for _, mode := range []string{"running", "failed", "legacy", "headless"} {
		t.Run(mode, func(t *testing.T) {
			desktop := mode == "running" || mode == "failed"
			var installed, verified, progress atomic.Bool
			var address, challenge atomic.Value
			receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var body struct {
					Port                int
					Challenge, Progress string
				}
				if json.NewDecoder(r.Body).Decode(&body) != nil {
					w.WriteHeader(400)
					return
				}
				if r.URL.Path == "/v1/authorization/start" {
					if mode == "legacy" && body.Port != 0 {
						w.WriteHeader(400)
						return
					}
					if desktop {
						address.Store(fmt.Sprintf("127.0.0.1:%d", body.Port))
						challenge.Store(body.Challenge)
					} else if body.Port != 0 || body.Challenge != "" {
						t.Error("manual enrollment sent desktop data")
					}
					json.NewEncoder(w).Encode(approval{ID: fixtureID, Verifier: fixtureVerifier, Code: "ABCDEF12", Desktop: desktop})
					return
				}
				reply := approval{State: "pending"}
				if installed.Load() {
					if desktop && body.Progress != mode || !desktop && body.Progress != "" {
						t.Error("unexpected progress")
					}
					progress.Store(true)
					reply.State = "reported"
				} else if verified.Load() || mode == "headless" {
					reply = approval{State: "install", Install: fixtureTicket}
				}
				json.NewEncoder(w).Encode(reply)
			}))
			defer receiver.Close()
			var output bytes.Buffer
			s := setup{origin: receiver.URL, out: &output, interval: time.Millisecond, unattended: desktop, running: func() bool { return installed.Load() }}
			if mode != "headless" {
				s.open = func(link string) error {
					want := receiver.URL + "/connect#request=" + fixtureID
					if mode == "legacy" {
						want = receiver.URL + "/app#developers?request=" + fixtureID
					}
					if link != want {
						t.Error("wrong link")
					}
					if desktop {
						r, _ := http.NewRequest("POST", "http://"+address.Load().(string)+"/connect/"+fixtureID, nil)
						r.Header.Set("Origin", receiver.URL)
						r.Header.Set("X-Downbad-Connect", "1")
						res, err := http.DefaultClient.Do(r)
						if err != nil {
							return err
						}
						defer res.Body.Close()
						var response struct{ Proof string }
						if res.StatusCode != 200 || res.Header.Get("Access-Control-Allow-Origin") != receiver.URL || res.Header.Get("Cache-Control") != "no-store" || json.NewDecoder(res.Body).Decode(&response) != nil || !verifierPattern.MatchString(response.Proof) {
							return errors.New("proof unavailable")
						}
						digest := sha256.Sum256([]byte(response.Proof))
						if base64.RawURLEncoding.EncodeToString(digest[:]) != challenge.Load() {
							t.Error("challenge mismatch")
						}
					}
					verified.Store(true)
					return nil
				}
			}
			s.install = func(origin, code string) error {
				if desktop {
					if conn, err := net.DialTimeout("tcp", address.Load().(string), time.Second); err == nil {
						conn.Close()
						t.Error("listener still open during install")
					}
				}
				installed.Store(true)
				if mode == "failed" {
					return errors.New("test error")
				}
				return nil
			}
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			err := s.connect(ctx, "fixture")
			if (err != nil) != (mode == "failed") || !progress.Load() {
				t.Fatalf("unexpected outcome %v", err)
			}
			for _, secret := range []string{fixtureVerifier, fixtureTicket, fixtureID, "ABCDEF12"} {
				if (desktop || secret == fixtureTicket || secret == fixtureVerifier) && strings.Contains(output.String(), secret) {
					t.Error("leaked secret")
				}
			}
		})
	}
}
