package main

import (
	"context"
	"crypto/ed25519"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
)

// Opt-in test bridge: a synthetic device, an isolated loopback API and an
// in-memory health responder. No production URL is reachable via this client.
func TestFixtureAPI(t *testing.T) {
	base := os.Getenv("P95_FIXTURE_API")
	if base == "" {
		t.Skip("no disposable API supplied")
	}
	u, err := url.Parse(base)
	if err != nil || u.Scheme != "http" || u.Hostname() != "127.0.0.1" || u.Port() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
		t.Fatal("expected loopback fixture")
	}
	seed := decode(os.Getenv("P95_FIXTURE_SEED"), 32)
	pin := decode(os.Getenv("P95_FIXTURE_PUBLIC"), 32)
	if seed == nil || pin == nil {
		t.Fatal("invalid test keys")
	}
	key := ed25519.NewKeyFromSeed(seed)
	h := client()
	h.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		switch r.URL.String() {
		case health:
			t.Log("measured synthetic response")
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("ok")), Request: r}, nil
		case endpoint + "pair", endpoint + "poll", endpoint + "result":
			r.URL.Scheme = "http"
			r.URL.Host = u.Host
			r.Host = u.Host
			tr := &http.Transport{DisableKeepAlives: true, DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				return (&net.Dialer{}).DialContext(ctx, "tcp", u.Host)
			}}
			return tr.RoundTrip(r)
		default:
			return nil, errDestination
		}
	})
	w := worker{device: b64.EncodeToString(key.Public().(ed25519.PublicKey)), key: key, pin: pin, client: h}
	ctx := context.Background()
	if nonce := os.Getenv("P95_FIXTURE_NONCE"); nonce != "" {
		if decode(nonce, 16) == nil {
			t.Fatal("invalid synthetic nonce")
		}
		paired, err := w.pairingStatus(ctx, nonce)
		if err != nil {
			t.Fatal(err)
		}
		if os.Getenv("P95_FIXTURE_WAITING") == "1" {
			if paired {
				t.Fatal("paired before browser consent")
			}
			return
		}
		if !paired {
			t.Fatal("browser consent not recorded")
		}
	}
	j, err := w.assignment(ctx, false)
	if err != nil || j.ID == "" {
		t.Fatalf("expected a ready signed job, received %v", err)
	}
	reading := w.measure(ctx, j)
	if os.Getenv("P95_FIXTURE_NONCE") != "" {
		reading.ReservedKiB, reading.LimitMiB = 320, 128
	}
	if _, err = w.post(ctx, "result", reading); err != nil {
		t.Fatal(err)
	}
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
