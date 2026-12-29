package main

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

// Use only synthetic requests. A previous install's reporting origin is not
// necessarily its browser approval origin or the origin used by a new install.
func TestInstalledOriginContinuity(t *testing.T) {
	const current = "https://pninefive.xyz"
	const legacy = "https://overline-pilot.vercel.app"
	token := "ova_" + strings.Repeat("a", 43)
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	for _, origin := range []string{current, legacy, "https://cockblock.vercel.app"} {
		t.Run(origin, func(t *testing.T) {
			other := current
			if origin == current {
				other = legacy
			}
			for _, status := range []int{0, 307, 308, 403, 503, 204} {
				calls := 0
				http.DefaultTransport = releaseTransport(func(req *http.Request) (*http.Response, error) {
					calls++
					if req.Body != nil {
						defer req.Body.Close()
					}
					if req.URL.Scheme+"://"+req.URL.Host != origin || req.Header.Get("Authorization") != "Bearer "+token {
						t.Fatal("credential request left the configured origin or lost identity")
					}
					code, body := status, ""
					if status == 0 {
						return nil, errors.New("offline")
					}
					switch req.Method + " " + req.URL.RequestURI() {
					case "POST /v1/agent/report", "POST /v1/agent/updates":
					case "GET /v1/agent/updates":
						if status == 204 {
							code = 200
							body = `{"automatic":false,"pin":"` + migrationTarget + `","windowUTC":"","checkId":1,"reportedAt":1,"version":"` + migrationTarget + `"}`
						}
					default:
						t.Fatal("unexpected path or method")
					}
					h := make(http.Header)
					if code == 307 || code == 308 {
						h.Set("Location", other+req.URL.Path)
					}
					return &http.Response{Request: req, StatusCode: code, Header: h, Body: io.NopCloser(strings.NewReader(body))}, nil
				})
				reportErr := new(sender).send(t.Context(), reportingClient(time.Second), origin+"/v1/agent/report", token, sample{CPU: 42})
				p, readErr := lifecycleRequest(origin, token, nil)
				_, writeErr := lifecycleRequest(origin, token, &updateState{State: "current"})
				for _, err := range []error{reportErr, readErr, writeErr} {
					if (err == nil) != (status == 204) {
						t.Fatalf("wrong outcome at status %d", status)
					}
				}
				if calls != 3 || (status == 204 && (p.Automatic || p.Pin != migrationTarget)) {
					t.Fatalf("unexpected retry or policy change at status %d", status)
				}
			}
		})
	}
}
