package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestObservationQuality(t *testing.T) {
	d := t.TempDir()
	path := filepath.Join(d, "docker")
	if s := collectServices(d); s.DockerComplete || s.DockerAgeSeconds != nil || s.Docker != "off" {
		t.Fatal(s)
	}
	for _, size := range []int{0, 50, 51} {
		data := ""
		for i := 0; i < size; i++ {
			data += fmt.Sprintf("worker%d\trunning\tUp (healthy)\n", i)
		}
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		s := collectServices(d)
		if s.DockerComplete != (size <= 50) || s.DockerAgeSeconds == nil || s.DockerLimit != 50 || len(s.Containers) != min(50, size) {
			t.Fatalf("coverage for %d", size)
		}
		if size == 51 && (s.DockerIssue != "limited" || s.Docker != "limited") {
			t.Fatal("unmarked truncation")
		}
	}
	if err := os.WriteFile(path, []byte("bad\trunning\tUp (unhealthy)\n"+strings.Repeat("other\trunning\tUp\n", 50)), 0600); err != nil {
		t.Fatal(err)
	}
	if s := collectServices(d); s.DockerComplete || s.Containers[0].Health != "unhealthy" {
		t.Fatal("reordered truncation")
	}
	past := time.Now().Add(-24 * time.Hour)
	if err := os.Chtimes(path, past, past); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d, "checks"), []byte("secret http://user@localhost/secret\n"), 0600); err != nil {
		t.Fatal(err)
	}
	s := collectServices(d)
	raw, _ := json.Marshal(s)
	if s.DockerIssue != "stale" || s.DockerComplete || *s.DockerAgeSeconds < 86399 || s.ChecksComplete || s.ChecksIssue != "invalid" || bytes.Contains(raw, []byte("secret")) {
		t.Fatal("bad or leaked observation")
	}
	if err := os.WriteFile(filepath.Join(d, "docker.issue"), []byte("permission\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if latest := collectServices(d); latest.DockerIssue != "permission" || latest.DockerComplete {
		t.Fatal("collector failure was hidden")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if s := collectServicesContext(ctx, d, false); s.ChecksComplete || s.ChecksIssue != "unavailable" || collectionIssue(os.ErrPermission) != "permission" {
		t.Fatal("unsafe evidence")
	}
}
func TestLegacyFallback(t *testing.T) {
	var n atomic.Int32
	r := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		var body struct{ Services map[string]any }
		if json.NewDecoder(req.Body).Decode(&body) != nil {
			t.Error("invalid request")
		}
		_, quality := body.Services["dockerComplete"]
		attempt := n.Add(1)
		if quality != (attempt != 2) {
			t.Error("wrong compatibility mode")
		}
		if attempt == 1 {
			http.Error(w, `{"error":"Unsupported report field."}`, 400)
			return
		}
		w.WriteHeader(204)
	}))
	defer r.Close()
	var reporter sender
	send := func() error {
		return reporter.send(context.Background(), r.Client(), r.URL, "fixture", sample{Services: collectServices(t.TempDir())})
	}
	if !errors.Is(send(), errLegacy) || n.Load() != 1 || send() != nil {
		t.Fatal("legacy fallback")
	}
	reporter.legacyUntil = time.Now()
	if send() != nil || n.Load() != 3 {
		t.Fatal("upgrade probe")
	}
}

func TestTransientPollAndLostTicket(t *testing.T) {
	for _, mode := range []string{"interrupted", "lost", "denied", "limited", "expired", "start-error", "install-error"} {
		t.Run(mode, func(t *testing.T) {
			var polls, starts atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if strings.HasSuffix(r.URL.Path, "start") {
					starts.Add(1)
					if mode == "start-error" {
						w.WriteHeader(503)
						return
					}
					json.NewEncoder(w).Encode(approval{ID: fixtureID, Verifier: fixtureVerifier, Code: "ABCDEF12"})
					return
				}
				n := polls.Add(1)
				if n == 1 {
					if mode == "limited" {
						w.Header().Set("Retry-After", "600")
						w.WriteHeader(429)
						return
					}
					if mode == "lost" {
						w.Header().Set("Content-Length", "1000")
						fmt.Fprint(w, `{"state":"install"`)
						return
					}
					w.WriteHeader(503)
					return
				}
				state := "install"
				switch mode {
				case "lost":
					state = "waiting"
				case "denied":
					state = "deny"
				case "expired":
					state = "expired"
				}
				if n > 2 {
					state = "reported"
				}
				json.NewEncoder(w).Encode(approval{State: state, Install: fixtureTicket})
			}))
			defer srv.Close()
			installs := 0
			var out bytes.Buffer
			s := setup{origin: srv.URL, interval: time.Millisecond, out: &out, install: func(string, string) error {
				installs++
				if mode == "install-error" {
					return errors.New(fixtureTicket)
				}
				return nil
			}, running: func() bool { return true }}
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			err := s.connect(ctx, "test")
			if starts.Load() != 1 || (err == nil) != (mode == "interrupted") || (mode == "limited" && polls.Load() != 1) || installs > 1 || (installs == 1) != (mode == "interrupted" || mode == "install-error") || strings.Contains(fmt.Sprint(err)+out.String(), fixtureTicket) {
				t.Fatalf("unexpected enrollment outcome starts=%d polls=%d installs=%d", starts.Load(), polls.Load(), installs)
			}
			if mode == "lost" && !strings.Contains(err.Error(), "unclaimed") {
				t.Error("missing recovery instructions")
			}
		})
	}
}
func TestBoundedTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { time.Sleep(80 * time.Millisecond) }))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, err := (setup{origin: srv.URL}).post(ctx, "poll", nil)
	var transient *pollUnavailable
	if !errors.As(err, &transient) {
		t.Fatal("timeout was not retryable")
	}
	now := time.Now().UTC().Truncate(time.Second)
	if retryDelay(now.Add(12*time.Second).Format(http.TimeFormat), now) != 12*time.Second {
		t.Fatal("date ignored")
	}
}

func TestReportFixtureRoundTrip(t *testing.T) {
	for _, variant := range []string{"empty", "partial", "legacy"} {
		b, e := os.ReadFile("../../testdata/report-" + variant + ".json")
		if e != nil {
			t.Fatal(e)
		}
		var data sample
		if e := json.Unmarshal(b, &data); e != nil {
			t.Fatal(e)
		}
		raw, e := json.Marshal(data)
		var want, got map[string]any
		if e != nil || json.Unmarshal(raw, &got) != nil || json.Unmarshal(b, &want) != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("wire format changed for %s", variant)
		}
	}
}
