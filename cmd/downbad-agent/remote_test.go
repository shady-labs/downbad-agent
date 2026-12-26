package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestRemoteTargetApproval(t *testing.T) {
	t.Setenv("SSH_CONNECTION", "synthetic")
	if desktopAvailable() {
		t.Fatal("attempted local desktop on SSH")
	}
	for _, mode := range []string{"decline", "approve", "redirected"} {
		t.Run(mode, func(t *testing.T) {
			var starts, polls atomic.Int32
			receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "POST" {
					t.Error("unexpected verb")
					return
				}
				switch r.URL.Path {
				case "/v1/authorization/start":
					var body map[string]any
					if starts.Add(1) != 1 || json.NewDecoder(r.Body).Decode(&body) != nil || body["name"] != "server-fixture" || body["client"] != "machine" || body["access"] != "enroll" || body["port"] != nil || body["challenge"] != nil {
						t.Error("unexpected remote setup")
					}
					json.NewEncoder(w).Encode(approval{ID: fixtureID, Verifier: fixtureVerifier, Code: "ABCDEF12"})
				case "/v1/authorization/poll":
					if mode == "decline" {
						json.NewEncoder(w).Encode(approval{State: "deny"})
						return
					}
					if polls.Add(1) == 1 {
						json.NewEncoder(w).Encode(approval{State: "install", Install: fixtureTicket})
						return
					}
					json.NewEncoder(w).Encode(approval{State: "reported"})
				default:
					t.Error("unexpected route")
				}
			}))
			defer receiver.Close()
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			var buf bytes.Buffer
			calls := 0
			s := setup{origin: receiver.URL, out: &buf, interval: time.Millisecond, unattended: mode == "redirected", running: func() bool { return calls == 1 }, install: func(origin, ticket string) error {
				if origin != receiver.URL || ticket != fixtureTicket {
					t.Fatal("unexpected enrollment")
				}
				calls++
				return nil
			}}
			err := s.connect(ctx, "server-fixture")
			if mode == "redirected" {
				if err != errTerminal || starts.Load() != 0 || buf.Len() != 0 || calls != 0 {
					t.Fatal("non-interactive remote setup disclosed a request")
				}
				return
			}
			output := buf.String()
			if !strings.Contains(output, "\nABCDEF12\n") || !strings.Contains(output, receiver.URL+"/connect#request="+fixtureID+"\n") || strings.Contains(output, fixtureVerifier) || strings.Contains(output, fixtureTicket) || strings.Contains(output, "Opening your browser") {
				t.Fatal("incorrect remote fallback")
			}
			if mode == "approve" {
				if err != nil || calls != 1 || !strings.Contains(output, "first report confirmed") {
					t.Fatal("missing approved installation")
				}
			} else if err == nil || calls != 0 {
				t.Fatal("declined installation ran")
			}
		})
	}
}
