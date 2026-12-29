package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestUpdateControlContract(t *testing.T) {
	token := "ova_" + strings.Repeat("x", 43)
	want := policy{true, "v1.4.0", "23:58-00:03", 123, agentVersion, 124}
	state := updateState{Managed: true, Kind: platformKind(), State: "current", Latest: agentVersion, CheckedAt: 123, CheckID: 123}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+token || r.URL.RawQuery != "" {
			t.Error("unexpected authorization or query")
		}
		switch r.Method + " " + r.URL.Path {
		case "GET /v1/agent/updates":
			json.NewEncoder(w).Encode(want)
		case "POST /v1/agent/updates":
			var got updateState
			if json.NewDecoder(r.Body).Decode(&got) != nil || got != state {
				t.Error("unexpected lifecycle payload")
			}
			w.WriteHeader(204)
		case "POST /v1/agent/report":
			var meta struct{ Version, Kind string }
			if json.Unmarshal([]byte(r.Header.Get("Downbad-Agent")), &meta) != nil || meta.Kind != platformKind() || meta.Version != agentVersion || !validTag(meta.Version) {
				t.Error("invalid version metadata")
			}
			var s sample
			d := json.NewDecoder(r.Body)
			d.DisallowUnknownFields()
			if d.Decode(&s) != nil || s.CPU != 45 {
				t.Error("legacy report changed")
			}
			w.WriteHeader(204)
		default:
			t.Error("unexpected request")
		}
	}))
	defer srv.Close()
	if got, e := lifecyclePolicy(srv.URL+"/", token); e != nil || got != want {
		t.Fatal("control GET", e, got)
	}
	if e := lifecycleState(srv.URL, token, state); e != nil {
		t.Fatal(e)
	}
	if e := new(sender).send(t.Context(), reportingClient(2*time.Second), srv.URL+"/v1/agent/report", token, sample{CPU: 45}); e != nil {
		t.Fatal(e)
	}
}
func TestRejectUnsafeUpdatePolicy(t *testing.T) {
	token := "ova_" + strings.Repeat("x", 43)
	valid := `{"automatic":true,"pin":"","checkId":1,"windowUTC":"","version":"","reportedAt":0}`
	for _, raw := range []string{"{}", strings.Repeat(" ", 4100) + valid, strings.Replace(valid, "true", "null", 1), strings.Replace(valid, `"pin":""`, `"pin":"v1.4.1-beta"`, 1), strings.Replace(valid, `"windowUTC":""`, `"windowUTC":"23:59-00:03"`, 1), strings.Replace(valid, `"checkId":1`, `"checkId":-1`, 1), strings.Replace(valid, `,"reportedAt":0`, "", 1)} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, raw) }))
		_, err := lifecyclePolicy(srv.URL, token)
		srv.Close()
		if err == nil {
			t.Error("accepted malformed control policy")
		}
	}
	var visited atomic.Bool
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { visited.Store(true) }))
	defer target.Close()
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, target.URL+"?secret="+token, 307) }))
	defer redirect.Close()
	for _, origin := range []string{redirect.URL, redirect.URL + "/sub", redirect.URL + "?x=" + token, "http://example.invalid", "https://" + token + "@example.invalid"} {
		_, err := lifecyclePolicy(origin, token)
		if err == nil || strings.Contains(err.Error(), token) {
			t.Fatal("invalid endpoint accepted or leaked")
		}
		if err = lifecycleState(origin, token, updateState{}); err == nil || strings.Contains(err.Error(), token) {
			t.Fatal("unsafe state request")
		}
	}
	if visited.Load() {
		t.Fatal("forwarded enrollment")
	}
}
func TestSetupUpdatesOptOut(t *testing.T) {
	old := lifecycleCommand
	defer func() { lifecycleCommand = old }()
	calls := 0
	lifecycleCommand = func(args []string) error {
		calls++
		if strings.Join(args, " ") != "setup" {
			t.Fatal(args)
		}
		return nil
	}
	t.Setenv("DOWNBAD_AUTO_UPDATE", "0")
	setupUpdates()
	if calls != 0 {
		t.Fatal("ignored opt-out")
	}
	t.Setenv("DOWNBAD_AUTO_UPDATE", "")
	setupUpdates()
	if calls != 1 {
		t.Fatal("missing scheduler setup")
	}
}
