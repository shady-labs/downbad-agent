package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/shady-labs/downbad-agent/internal/agentrelease"
)

func TestUpdatePolicySelection(t *testing.T) {
	for _, version := range []string{"", "1.2.0", "v01.2.3", "v1.0.0-beta", "v1.2.3+hash", "v1.0.1000000", "v1.2.3/asset"} {
		if validTag(version) {
			t.Errorf("invalid tag %q accepted", version)
		}
	}
	if !newerTag("v1.10.2", "v1.9.9") || !newerTag("v2.0.0", "v1.99.999") || newerTag("v1.9.9", "v1.10.2") || newerTag("v1.9.9", "v1.9.9") {
		t.Error("stable version order")
	}
	now := time.Date(2026, 1, 1, 5, 30, 0, 0, time.FixedZone("+05:30", 19800))
	for _, window := range []string{"", "00:00-00:05", "23:30-00:01"} {
		if !inMaintenanceWindow(window, now) {
			t.Errorf("missed UTC window %q", window)
		}
	}
	for _, window := range []string{"00:00-00:00", "23:00-00:00", "01:15-05:45", "24:00-00:59", "bad"} {
		if inMaintenanceWindow(window, now) {
			t.Errorf("entered closed UTC window %q", window)
		}
	}
	p := policy{CheckID: now.UnixMilli()}
	s := updateJournal{Current: "v1.4.0", Latest: "v1.4.1", EligibleAt: now.Add(time.Minute).UnixMilli()}
	assert := func(want string) {
		t.Helper()
		if got := s.nextState("run", p, now); got != want {
			t.Fatalf("want %s, got %s", want, got)
		}
	}
	assert("available") // A dashboard check in manual mode cannot apply an update.
	p.Automatic = true
	assert("scheduled")
	now = now.Add(time.Minute)
	p.WindowUTC = "02:00-03:00"
	assert("scheduled")
	p.WindowUTC = ""
	assert("updating")
	s.Failed = s.Latest
	assert("rolled_back")
	s.Latest = "v1.4.2"
	assert("updating")
	s.Current = ""
	assert("updating")
	s.Current = "v1.4.0"
	s.Latest = s.Current
	assert("current")
	s.Latest = "v1.3.2"
	assert("failed")
}

func TestUpdateCommandSelection(t *testing.T) {
	s := updateJournal{Current: "v1.5.2", Latest: "v1.6.1"}
	for _, tc := range []struct {
		command               string
		automatic, rolledBack bool
		want                  string
	}{
		{"run", true, false, "updating"},
		{"check", true, false, "available"},
		{"run", false, false, "available"},
		{"run", true, true, "rolled_back"},
		{"check", true, true, "rolled_back"},
		{"apply", false, true, "updating"},
		{"enable", false, true, "updating"},
	} {
		s.Failed = ""
		if tc.rolledBack {
			s.Failed = s.Latest
		}
		if got := s.nextState(tc.command, policy{Automatic: tc.automatic}, time.Now()); got != tc.want {
			t.Errorf("%+v returned %q", tc, got)
		}
	}
}

func TestUpdateDeferredWhenPolicyChangesDuringStaging(t *testing.T) {
	s := &updateJournal{Current: "v1.5.2", Latest: "v1.6.1", Managed: true}
	states := make(chan string, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			json.NewEncoder(w).Encode(policy{Automatic: false, Version: "v1.5.2"})
			return
		}
		var state updateState
		if err := json.NewDecoder(r.Body).Decode(&state); err != nil {
			t.Error(err)
		}
		states <- state.State
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	staged, cleaned := false, false
	h := updateHost{
		kind: "linux", dir: t.TempDir(),
		prepare:  func([]byte) error { staged = true; return nil },
		finish:   func() { cleaned = true },
		running:  func() bool { return true },
		activate: func() error { t.Fatal("activated after auto-update was disabled"); return nil },
	}
	u := updateRun{host: h, journal: s, origin: server.URL, token: "ova_" + strings.Repeat("x", 43), command: "run"}
	if err := u.apply(policy{Automatic: true}, []byte("fixture")); err == nil {
		t.Fatal("expected deferral")
	}
	if !staged || !cleaned || s.Pending != "" || s.Current != "v1.5.2" || s.Failed != "" {
		t.Fatalf("staged=%v cleaned=%v journal=%+v", staged, cleaned, s)
	}
	if len(states) != 1 || <-states != "scheduled" {
		t.Fatal("expected only a scheduled report")
	}
}

func TestUpdateLock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lock")
	release, err := lockUpdates(path)
	if err != nil {
		t.Fatal(err)
	}
	if unlock, e := lockUpdates(path); e == nil {
		unlock()
		t.Error("parallel updates allowed")
	}
	release()
	unlock, e := lockUpdates(path)
	if e != nil {
		t.Fatal(e)
	}
	unlock()
}

func TestUpdateSwapRecovery(t *testing.T) {
	for _, mode := range []string{"success", "activation", "health", "interrupted", "policy", "restore"} {
		t.Run(mode, func(t *testing.T) {
			home := t.TempDir()
			h := updateHost{dir: home, binary: filepath.Join(home, "reporter")}
			if e := os.WriteFile(h.binary, []byte("old"), 0700); e != nil {
				t.Fatal(e)
			}
			running := true
			h.stop = func() error { running = false; return nil }
			h.start = func() error {
				b, e := os.ReadFile(h.binary)
				if e != nil {
					return e
				}
				if string(b) == "new" && mode == "activation" {
					return errors.New("fixture start failure")
				}
				running = true
				return nil
			}
			h.configureNative()
			s := &updateJournal{Current: "v1.4.0", Latest: "v1.4.1", Managed: true}
			if mode == "policy" {
				h.beforeActivate = func() error { return errors.New("maintenance window just closed") }
				h.activate = func() error { t.Fatal("activated after window closed"); return nil }
			}
			realRestore := h.restore
			if mode == "restore" {
				h.restore = func() error { return errors.New("fixture interrupted restore") }
			}
			if mode == "interrupted" {
				if e := h.prepare([]byte("new")); e != nil {
					t.Fatal(e)
				}
				s.Pending = s.Latest
				if e := h.save(s); e != nil {
					t.Fatal(e)
				}
				if e := h.activate(); e != nil {
					t.Fatal(e)
				}
			} else {
				e := h.swap(s, s.Latest, []byte("new"), func() bool { return mode == "success" })
				if (e == nil) != (mode == "success") {
					t.Fatalf("unexpected update result %v", e)
				}
			}
			if mode != "policy" {
				persisted, e := h.journal()
				if e != nil {
					t.Fatal(e)
				}
				s = persisted
			}
			if mode == "interrupted" || mode == "restore" {
				if s.Pending != "v1.4.1" {
					t.Fatalf("lost recovery journal %v", s)
				}
				h.restore = realRestore
				if e := h.recover(s); e != nil {
					t.Fatal(e)
				}
			}
			want, version := "old", "v1.4.0"
			if mode == "success" {
				want, version = "new", "v1.4.1"
			} else if mode != "policy" && s.Failed != s.Latest {
				t.Fatalf("missing quarantine %v", s)
			}
			b, e := os.ReadFile(h.binary)
			if e != nil || string(b) != want || !running || s.Current != version || s.Pending != "" || (s.UpdatedAt != 0) != (mode == "success") {
				t.Fatalf("unexpected terminal state: %s %v %v", b, s, e)
			}
			for _, name := range []string{".candidate", ".last-good"} {
				if _, e = os.Stat(h.binary + name); !os.IsNotExist(e) {
					t.Error("left staged file", name)
				}
			}
		})
	}
}

type releaseTransport func(*http.Request) (*http.Response, error)

func (f releaseTransport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestSignedUpdateTransport(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	const version = "v1.5.0"
	payload := []byte("fixture executable")
	var sums bytes.Buffer
	for _, name := range agentrelease.Files() {
		fmt.Fprintf(&sums, "%x  %s\n", sha256.Sum256(payload), name)
	}
	signature := agentrelease.Sign(priv, version, sums.Bytes())
	trusted := base64.StdEncoding.EncodeToString(pub)
	m, e := agentrelease.Verify(trusted, version, sums.Bytes(), signature)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = agentrelease.Verify(trusted, "v1.5.1", sums.Bytes(), signature); e == nil {
		t.Fatal("signature replay against another tag")
	}
	release := signedRelease{tag: version, sums: m}
	original := http.DefaultTransport
	defer func() { http.DefaultTransport = original }()
	location := releaseRoot + "tag/" + version
	http.DefaultTransport = releaseTransport(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("Authorization") != "" || !strings.HasPrefix(r.URL.String(), releaseRoot) {
			t.Fatalf("unexpected release request")
		}
		h := make(http.Header)
		code, body := 200, payload
		switch {
		case strings.HasSuffix(r.URL.Path, "/latest"):
			code = 302
			h.Set("Location", location)
		case strings.HasSuffix(r.URL.Path, "/SHA256SUMS"):
			body = sums.Bytes()
		case strings.HasSuffix(r.URL.Path, "/SHA256SUMS.sig"):
			body = []byte(signature)
		}
		return &http.Response{Request: r, StatusCode: code, Header: h, Body: io.NopCloser(bytes.NewReader(body))}, nil
	})
	if got, e := latestTag(t.Context()); e != nil || got != version {
		t.Fatal("latest lookup", e)
	}
	location = "https://example.invalid/tag/" + version
	if _, e = latestTag(t.Context()); e == nil {
		t.Fatal("accepted another source")
	}
	if _, e = checkRelease(t.Context(), version); e == nil {
		t.Fatal("untrusted signer accepted")
	}
	if _, e = release.download(t.Context()); e != nil {
		t.Fatal(e)
	}
	if _, e = readAsset(t.Context(), version, "test", 4); e == nil {
		t.Fatal("oversized response accepted")
	}
	payload[0] ^= 1
	if _, e = release.download(t.Context()); e == nil {
		t.Fatal("modified binary accepted")
	}
	for _, target := range []string{"https://example.invalid/asset", "http://release-assets.githubusercontent.com/asset", "https://u@release-assets.githubusercontent.com/asset", "https://release-assets.githubusercontent.com:1234/x"} {
		req, _ := http.NewRequest("GET", target, nil)
		if assetRedirect(req, nil) == nil {
			t.Fatalf("unsafe redirect %s", target)
		}
	}
}
