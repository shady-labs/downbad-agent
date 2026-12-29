package main

import (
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

func TestReportLifecycle(t *testing.T) {
	old := "ova_" + strings.Repeat("a", 43)
	other := "ova_" + strings.Repeat("b", 43)
	replacement := "ova_" + strings.Repeat("c", 43)
	var calls, a, b atomic.Int32
	var revoked atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		var body map[string]any
		if r.Method != "POST" || r.URL.RequestURI() != "/v1/agent/report" || json.NewDecoder(r.Body).Decode(&body) != nil {
			t.Error("invalid report request")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		for _, key := range []string{"id", "workspace", "token", "server", "serverId", "host"} {
			if _, ok := body[key]; ok {
				t.Error("identity must be selected by the receiver only")
			}
		}
		key := r.Header.Get("Authorization")
		switch {
		case key == "Bearer "+old && !revoked.Load(), key == "Bearer "+replacement && revoked.Load():
			a.Add(1)
		case key == "Bearer "+other:
			b.Add(1)
		default:
			http.Error(w, key, 401)
			return
		}
		w.WriteHeader(204)
	}))
	defer srv.Close()
	c := reportingClient(10 * time.Second)
	defer c.CloseIdleConnections()
	send := func(token string, ok bool) {
		t.Helper()
		before := calls.Load()
		err := new(sender).send(context.Background(), c, srv.URL+"/v1/agent/report", token, sample{CPU: 33})
		if (err == nil) != ok || (!ok && err.Error() != "report rejected: HTTP 401") || calls.Load() != before+1 {
			t.Fatal("unexpected report result or immediate retry")
		}
	}
	send(old, true)
	send(other, true)
	revoked.Store(true)
	send(old, false)
	send("unknown", false)
	if a.Load() != 1 || b.Load() != 1 {
		t.Fatal("a denied report changed a host")
	}
	send(replacement, true)
	send(other, true)
	if a.Load() != 2 || b.Load() != 2 {
		t.Fatal("replacement or independent host not reporting")
	}
}

func TestReportFailureBounds(t *testing.T) {
	token := "ova_" + strings.Repeat("x", 43)
	c := reportingClient(10 * time.Second)
	defer c.CloseIdleConnections()
	if c.Timeout <= 0 || c.Timeout >= reportPeriod {
		t.Fatal("report timeout must fit within the sampling period")
	}
	for _, status := range []int{403, 429, 503, 307, 302} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			var calls atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if calls.Add(1) != 1 {
					w.WriteHeader(204)
					return
				}
				if status == 307 {
					w.Header().Set("Location", "/other")
				}
				if status == 302 {
					w.Header().Set("Location", "/%ZZ"+token)
				}
				http.Error(w, token, status)
			}))
			defer srv.Close()
			err := new(sender).send(context.Background(), c, srv.URL, token, sample{})
			if err == nil || strings.Contains(err.Error(), token) || calls.Load() != 1 {
				t.Fatal("report leaked a credential, retried or followed a redirect")
			}
		})
	}
}
