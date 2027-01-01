package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"sync/atomic"
	"time"
)

const endpoint = origin + "/v1/community/"

var b64 = base64.RawURLEncoding.Strict()
var errJob = errors.New("invalid assignment")
var errStopped = errors.New("access unavailable or ended")
var errExchange = errors.New("exchange not accepted")
var errBetaUnavailable = errors.New("customer checks unavailable on this server")

// This public pin is provided when building the independently signed worker.
// An unpinned development build cannot contact the service.
var coordinatorKey string

type envelope struct {
	Device    string `json:"device,omitempty"`
	Payload   string `json:"payload"`
	Signature string `json:"signature"`
}

type poll struct {
	Version int    `json:"v"`
	Type    string `json:"type"`
	Device  string `json:"device"`
	At      int64  `json:"at"`
	Nonce   string `json:"nonce"`
}

type job struct {
	Version int    `json:"v"`
	Type    string `json:"type"`
	Device  string `json:"device"`
	ID      string `json:"id"`
	Target  string `json:"target"`
	Issued  int64  `json:"issued"`
	Expires int64  `json:"expires"`
	Policy  string `json:"policy"`
	Scope   string `json:"scope,omitempty"`
}

type result struct {
	Version     int            `json:"v"`
	Type        string         `json:"type"`
	Device      string         `json:"device"`
	ID          string         `json:"id"`
	At          int64          `json:"at"`
	Status      int            `json:"status"`
	First       int64          `json:"firstMs"`
	Total       int64          `json:"totalMs"`
	Error       string         `json:"error"`
	ReservedKiB int            `json:"reservedKiB,omitempty"`
	LimitMiB    int            `json:"limitMiB,omitempty"`
	Facts       *customerFacts `json:"facts,omitempty"`
}

func decode(s string, n int) []byte {
	b, err := b64.DecodeString(s)
	if err != nil || len(b) != n || b64.EncodeToString(b) != s {
		return nil
	}
	return b
}

func strictJSON(b []byte, out any) bool {
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	return d.Decode(out) == nil && d.Decode(new(any)) == io.EOF
}

type worker struct {
	device       string
	key          ed25519.PrivateKey
	pin          ed25519.PublicKey
	client       *http.Client
	customerBeta bool
}

func (w worker) verify(b []byte, now int64) (job, error) {
	var e envelope
	var j job
	if len(w.pin) != ed25519.PublicKeySize || !strictJSON(b, &e) || e.Device != "" {
		return j, errJob
	}
	raw, err := b64.DecodeString(e.Payload)
	if err != nil || !ed25519.Verify(w.pin, raw, decode(e.Signature, 64)) || !strictJSON(raw, &j) {
		return job{}, errJob
	}
	if j.Type != "job" || j.Device != w.device || decode(j.ID, 16) == nil || j.Issued > now || j.Issued <= now-45 || j.Expires != j.Issued+45 || now >= j.Expires {
		return job{}, errJob
	}
	switch j.Version {
	case 1:
		if j.Policy == "delhi-1" && j.Target == "p95-health" && j.Scope == "" {
			return j, nil
		}
	case 2:
		if j.Policy == "delhi-customer-1" && decode(j.Scope, 32) != nil && approvedCustomerHost(j.Target) != "" {
			return j, nil
		}
	}
	return job{}, errJob
}

func (w worker) post(ctx context.Context, path string, payload any) ([]byte, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, errExchange
	}
	body, err := json.Marshal(envelope{w.device, b64.EncodeToString(raw), b64.EncodeToString(ed25519.Sign(w.key, raw))})
	if err != nil {
		return nil, errExchange
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint+path, bytes.NewReader(body))
	if err != nil {
		return nil, errExchange
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := w.client.Do(req)
	if err != nil {
		return nil, errExchange
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case 204:
		return nil, nil
	case 403, 404, 410:
		if path == "beta-result" {
			// A withdrawn customer grant or API rollback must not end the pairing.
			return nil, errExchange
		}
		if path == "beta-poll" && res.StatusCode == 404 {
			return nil, errBetaUnavailable
		}
		return nil, errStopped
	case 200:
		if path == "poll" || path == "pair" || path == "mode" || path == "trial-reopen" || path == "beta-poll" || path == "beta-review" {
			b, err := bounded(res.Body)
			if err == nil && len(b) > 0 {
				return b, nil
			}
		}
	}
	return nil, errExchange
}

func (w worker) assignment(ctx context.Context, beta bool) (job, error) {
	path, version := "poll", 1
	if beta {
		path, version = "beta-poll", 2
	}
	nonce := make([]byte, 16)
	rand.Read(nonce)
	b, err := w.post(ctx, path, poll{version, path, w.device, time.Now().Unix(), b64.EncodeToString(nonce)})
	if err != nil || b == nil {
		return job{}, err
	}
	j, err := w.verify(b, time.Now().Unix())
	if !beta && j.Version == 2 {
		return job{}, errJob
	}
	return j, err
}

func classify(err error) string {
	var dns *net.DNSError
	var cert *tls.CertificateVerificationError
	var timeout net.Error
	switch {
	case errors.Is(err, errBudget):
		return "oversize"
	case errors.Is(err, errDestination):
		return "policy"
	case errors.As(err, &timeout) && timeout.Timeout():
		return "timeout"
	case errors.As(err, &dns):
		return "dns"
	case errors.As(err, &cert):
		return "tls"
	default:
		return "network"
	}
}

func (w worker) measure(ctx context.Context, j job) result {
	if j.Version == 2 {
		return w.measureCustomer(ctx, j)
	}
	sample := result{Version: 1, Type: "result", Device: w.device, ID: j.ID}
	return measureRequest(ctx, w.client, health, sample, nil)
}

func measureRequest(ctx context.Context, client *http.Client, target string, sample result, facts func(*http.Response) *customerFacts) result {
	start := time.Now()
	sample.At = start.Unix()
	var first atomic.Int64
	trace := &httptrace.ClientTrace{GotFirstResponseByte: func() { first.Store(time.Since(start).Milliseconds()) }}
	req, err := http.NewRequestWithContext(httptrace.WithClientTrace(ctx, trace), http.MethodGet, target, nil)
	if err != nil {
		sample.Error = "policy"
		return sample
	}
	res, err := client.Do(req)
	if err == nil {
		if facts == nil {
			_, err = bounded(res.Body)
		} else if res.StatusCode >= 100 && res.StatusCode <= 599 {
			sample.Facts = facts(res)
		}
		res.Body.Close()
	}
	sample.Total = time.Since(start).Milliseconds()
	sample.First = min(first.Load(), sample.Total)
	switch {
	case err != nil:
		sample.Error = classify(err)
	case res.StatusCode < 100 || res.StatusCode > 599:
		sample.Error = "network"
	default:
		sample.Status = res.StatusCode
	}
	return sample
}
