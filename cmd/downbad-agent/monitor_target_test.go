package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const fixtureTarget = "https://api.example.com/healthz"

func TestCombinedEnrollment(t *testing.T) {
	for _, mode := range []string{
		"approve", "deny", "rejected",
		"missing", "changed", "unexpected",
	} {
		t.Run(mode, func(t *testing.T) {
			var starts, polls atomic.Int32
			target := fixtureTarget
			if mode == "unexpected" {
				target = ""
			}
			receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var body map[string]any
				if r.Method != "POST" || r.URL.RawQuery != "" || json.NewDecoder(r.Body).Decode(&body) != nil {
					t.Error("unexpected request")
					w.WriteHeader(400)
					return
				}
				switch r.URL.Path {
				case "/v1/authorization/start":
					starts.Add(1)
					if target == "" && body["monitorTarget"] != nil || target != "" && body["monitorTarget"] != target || body["access"] != "enroll" {
						t.Error("wrong plan")
					}
					if mode == "rejected" {
						w.WriteHeader(400)
						return
					}
					echo := fixtureTarget
					if mode == "missing" {
						echo = ""
					}
					if mode == "changed" {
						echo = "https://example.org"
					}
					json.NewEncoder(w).Encode(approval{ID: fixtureID, Verifier: fixtureVerifier, Code: "ABCDEF12", MonitorTarget: echo})
				case "/v1/authorization/poll":
					if body["monitorTarget"] != nil {
						t.Error("target sent during polling")
					}
					if polls.Add(1) == 1 {
						if mode == "deny" {
							json.NewEncoder(w).Encode(approval{State: "deny"})
							return
						}
						json.NewEncoder(w).Encode(approval{State: "install", Install: fixtureTicket})
						return
					}
					json.NewEncoder(w).Encode(approval{State: "reported"})
				default:
					t.Error("unexpected network request")
					w.WriteHeader(400)
				}
			}))
			defer receiver.Close()
			var output bytes.Buffer
			installs := 0
			s := setup{monitorTarget: target, origin: receiver.URL, out: &output, interval: time.Millisecond,
				running: func() bool { return installs == 1 }, install: func(origin, code string) error {
					if origin != receiver.URL || code != fixtureTicket {
						t.Fatal("invalid installer options")
					}
					installs++
					return nil
				}}
			if mode == "rejected" {
				s.open = func(string) error { t.Error("unexpected browser launch"); return nil }
			}
			ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
			defer cancel()
			err := s.connect(ctx, "fixture")
			if starts.Load() != 1 || strings.Contains(output.String()+fmt.Sprint(err), fixtureTarget) {
				t.Fatal("proposal replayed or disclosed")
			}
			if mode == "approve" {
				if err != nil || installs != 1 || !strings.Contains(output.String(), "first uptime result") {
					t.Fatal("combined install incomplete")
				}
			} else if err == nil || installs != 0 || mode != "deny" && (polls.Load() != 0 || output.Len() != 0) {
				t.Fatal("unexpected fallback or installation")
			}
		})
	}
}
