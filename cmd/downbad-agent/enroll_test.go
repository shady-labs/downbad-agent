package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const fixtureID = "00000000-0000-4000-8000-000000000001"

var fixtureVerifier = strings.Repeat("v", 43)
var fixtureTicket = "ovi_" + strings.Repeat("t", 43)

func TestDeviceEnrollment(t *testing.T) {
	for _, mode := range []string{"deny", "expired", "redirect", "bad-ticket", "success", "replay", "not-running"} {
		t.Run(mode, func(t *testing.T) {
			var count atomic.Int32
			receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/v1/authorization/start" {
					if mode == "redirect" {
						http.Redirect(w, r, "/invalid", 307)
						return
					}
					json.NewEncoder(w).Encode(approval{ID: fixtureID, Verifier: fixtureVerifier, Code: "ABCDEF12"})
					return
				}
				if r.URL.Path != "/v1/authorization/poll" {
					t.Error("redirect followed")
					w.WriteHeader(400)
					return
				}
				n := count.Add(1)
				reply := approval{State: "pending"}
				if n > 1 {
					switch mode {
					case "deny":
						reply.State = "deny"
					case "expired":
						w.WriteHeader(404)
						return
					case "bad-ticket":
						reply = approval{State: "install", Install: "invalid"}
					default:
						if n == 2 || mode == "replay" {
							reply = approval{State: "install", Install: fixtureTicket}
						} else if n == 3 {
							reply.State = "waiting"
						} else {
							reply.State = "reported"
						}
					}
				}
				json.NewEncoder(w).Encode(reply)
			}))
			defer receiver.Close()
			var output bytes.Buffer
			installs := 0
			opened := make(chan string, 2)
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			s := setup{receiver.URL, &output, time.Millisecond, nil, func(origin, code string) error {
				if code != fixtureTicket || origin != receiver.URL {
					t.Error("wrong install target")
				}
				installs++
				return nil
			}, func() bool {
				if mode == "not-running" {
					cancel()
					return false
				}
				return true
			}, func(link string) error {
				opened <- link
				return fmt.Errorf("private error %s", fixtureVerifier)
			}, false, ""}
			if s.connect(ctx, "bad/name") == nil {
				t.Fatal("invalid hostname accepted")
			}
			err := s.connect(ctx, "fixture")
			if mode == "redirect" {
				if len(opened) != 0 || output.Len() != 0 {
					t.Fatal("invalid response opened browser")
				}
			} else {
				select {
				case link := <-opened:
					if link != receiver.URL+"/connect#request="+fixtureID || len(opened) != 0 || !strings.Contains(output.String(), "\nABCDEF12\n") || !strings.Contains(output.String(), link) {
						t.Fatal("unsafe launch or missing fallback")
					}
				case <-time.After(time.Second):
					t.Fatal("missing browser request")
				}
				if mode == "success" && !strings.Contains(output.String(), "Browser unavailable") {
					t.Fatal("no manual guidance")
				}
			}
			if (err == nil) != (mode == "success") || strings.Contains(output.String(), fixtureVerifier) || strings.Contains(output.String(), fixtureTicket) {
				t.Fatal("incorrect outcome or credential exposure")
			}
			if mode == "success" || mode == "not-running" || mode == "replay" {
				if installs != 1 {
					t.Fatal("install count", installs)
				}
			} else if installs != 0 {
				t.Fatal("unapproved install")
			}
		})
	}
}

func TestRedirectedEnrollment(t *testing.T) {
	t.Setenv("DOWNBAD_NO_BROWSER", "1")
	input, output, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	defer output.Close()
	old := os.Stdin
	os.Stdin = input
	defer func() { os.Stdin = old }()
	if err := enrollHost(); err == nil || !strings.Contains(err.Error(), "private interactive terminal") {
		t.Fatal("redirected launch should stop before contacting the service")
	}
}

func TestReadableApproval(t *testing.T) {
	for _, shortcut := range []bool{false, true} {
		var out bytes.Buffer
		link := "https://example.org/connect#request=" + fixtureID
		showApproval(&out, "fixture", "https://example.org", "ABCDEF12", link, shortcut)
		text := out.String()
		if !strings.Contains(text, "pninefive  /  fixture") {
			t.Error("expected the product and host in the approval header")
		}
		if strings.Contains(text, "\\n") || !strings.Contains(text, "\nABCDEF12\n") || !strings.Contains(text, "\n"+link+"\n") || strings.Contains(text, "Press C") != shortcut || strings.Count(text, "ABCDEF12") != 1 {
			t.Error("expected standalone code and URL")
		}
	}
}

func TestCopyOnlyCode(t *testing.T) {
	var out bytes.Buffer
	var copied []string
	write := func(s string) error { copied = append(copied, s); return nil }
	copyVerificationCode(&out, "ABCDEF12", write)
	if !strings.Contains(out.String(), "Code copied") {
		t.Fatal("no confirmation")
	}
	for _, invalid := range []string{fixtureTicket, fixtureVerifier, "ABCDEF12\n", "https://example.org"} {
		copyVerificationCode(&out, invalid, write)
	}
	if len(copied) != 1 || copied[0] != "ABCDEF12" {
		t.Fatal("unexpected clipboard contents")
	}
	out.Reset()
	copyVerificationCode(&out, "ABCDEF12", func(string) error { return fmt.Errorf("ABCDEF12") })
	if !strings.Contains(out.String(), "Copy unavailable") || strings.Contains(out.String(), "ABCDEF12") {
		t.Fatal("unsafe clipboard error")
	}
}
