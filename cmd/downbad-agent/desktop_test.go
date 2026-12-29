//go:build windows || darwin

package main

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestDesktopEnrollment(t *testing.T) {
	code := "ovi_" + strings.Repeat("a", 43)
	token := "ova_" + strings.Repeat("b", 43)
	claimed := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/agent/claim" || r.Method != "POST" || r.Header.Get("Authorization") != "Bearer "+code || claimed {
			w.WriteHeader(401)
			return
		}
		claimed = true
		w.Write([]byte(token))
	}))
	defer srv.Close()
	parse := func(e enrollment) (enrollment, error) {
		b, _ := json.Marshal(e)
		return parseInput(strings.NewReader(base64.StdEncoding.EncodeToString(b) + "\r\n"))
	}
	in := enrollment{srv.URL, true, code, "web http://127.0.0.1:3000/health"}
	got, err := parse(in)
	if err != nil || got != in {
		t.Fatal("enrollment parse")
	}
	c, err := claim(got)
	if err != nil || c.Token != token || c.Origin != srv.URL || !c.Docker {
		t.Fatal("claim failed")
	}
	if _, err = claim(got); err == nil {
		t.Fatal("reused claim")
	}
	in.Checks = "public https://example.com"
	if _, err = parse(in); err == nil {
		t.Fatal("public check accepted")
	}
	for _, bad := range []string{"http://example.com", "https://x.example/path", "https://user@example.org", "https://example.org?x=1"} {
		if validOrigin(bad) {
			t.Error("invalid origin", bad)
		}
	}
}

func TestDesktopHost(t *testing.T) {
	if testing.Short() {
		t.Skip("samples live host counters")
	}
	a, err := readCounters()
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(time.Second)
	b, err := readCounters()
	if err != nil {
		t.Fatal(err)
	}
	s, err := measure(a, b, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if s.CPU < 0 || s.CPU > 100 || s.Memory == 0 || s.MemoryUsed > s.Memory || s.Disk == 0 || s.DiskUsed > s.Disk || s.Cores < 1 || s.OS == "" || s.Kernel == "" {
		t.Fatal("invalid host report")
	}
}

func TestClaimLifecycle(t *testing.T) {
	code := "ovi_" + strings.Repeat("c", 43)
	expired := "ovi_" + strings.Repeat("e", 43)
	token := "ova_" + strings.Repeat("d", 43)
	var claimed atomic.Bool
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.Method != "POST" || r.URL.RequestURI() != "/v1/agent/claim" {
			t.Error("wrong claim endpoint")
			w.WriteHeader(400)
			return
		}
		switch r.Header.Get("Authorization") {
		case "Bearer " + code:
			if claimed.CompareAndSwap(false, true) {
				w.Write([]byte(token))
				return
			}
		case "Bearer " + expired:
		default:
			t.Error("unknown claim")
		}
		http.Error(w, r.Header.Get("Authorization"), 401)
	}))
	defer srv.Close()
	if client.Timeout <= 0 || client.Timeout >= reportPeriod {
		t.Fatal("unbounded enrollment timeout")
	}
	if c, err := claim(enrollment{Origin: srv.URL, Code: expired}); err == nil || c != (config{}) || strings.Contains(err.Error(), expired) {
		t.Fatal("expired code must fail safely")
	}
	start := make(chan struct{})
	const n = 8
	results := make(chan bool, n)
	for range n {
		go func() {
			<-start
			c, err := claim(enrollment{Origin: srv.URL, Code: code})
			if err != nil && (c != (config{}) || strings.Contains(err.Error(), code) || !strings.Contains(err.Error(), "already used")) {
				t.Error("claim denial must be safe and actionable")
			}
			results <- err == nil && c.Token == token
		}()
	}
	close(start)
	winners := 0
	for range n {
		if <-results {
			winners++
		}
	}
	if winners != 1 || requests.Load() != n+1 {
		t.Fatal("expected exactly one success and no retries")
	}
}

func TestClaimRejectsRedirects(t *testing.T) {
	code := "ovi_" + strings.Repeat("z", 43)
	for _, location := range []string{"/other", "/%ZZ" + code} {
		var calls atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) != 1 {
				w.WriteHeader(401)
				return
			}
			w.Header().Set("Location", location)
			http.Error(w, code, http.StatusTemporaryRedirect)
		}))
		c, err := claim(enrollment{Origin: srv.URL, Code: code})
		srv.Close()
		if c != (config{}) || err == nil || strings.Contains(err.Error(), code) || calls.Load() != 1 {
			t.Fatal("enrollment accepted a redirect, leaked a code or retried")
		}
	}
}
