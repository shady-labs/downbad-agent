package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"time"
)

// Bind before registering a port. The UI receives only the proof, never the
// device verifier, the installation ticket or a workspace credential.
type desktopProof struct {
	listener *net.TCPListener
	server   *http.Server
	proof    string
}

func newDesktopProof() (*desktopProof, error) {
	addr := &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)}
	ln, err := net.ListenTCP("tcp4", addr)
	if err != nil {
		return nil, err
	}
	var secret [32]byte
	rand.Read(secret[:])
	return &desktopProof{listener: ln, proof: base64.RawURLEncoding.EncodeToString(secret[:])}, nil
}

func (d *desktopProof) challenge() string {
	sum := sha256.Sum256([]byte(d.proof))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func (d *desktopProof) serve(origin, id string) {
	d.server = &http.Server{
		Handler:           d.handler(origin, id),
		ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 4 * time.Second, WriteTimeout: 4 * time.Second,
		IdleTimeout: 5 * time.Second, MaxHeaderBytes: 8192, ErrorLog: log.New(io.Discard, "", 0),
	}
	go func() { _ = d.server.Serve(d.listener) }()
}

func (d *desktopProof) close() {
	if d == nil {
		return
	}
	if d.server != nil {
		_ = d.server.Close()
	}
	_ = d.listener.Close()
}

func (d *desktopProof) handler(origin, id string) http.Handler {
	host, path := d.listener.Addr().String(), "/connect/"+id
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Vary", "Origin")
		if r.Host != host || r.RequestURI != path || len(r.Header.Values("Origin")) != 1 || r.Header.Get("Origin") != origin ||
			len(r.Header.Values("Cookie")) != 0 || len(r.Header.Values("Authorization")) != 0 || r.ContentLength != 0 {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		const header = "X-Downbad-Connect"
		switch r.Method {
		case http.MethodOptions:
			if r.Header.Get("Access-Control-Request-Method") != "POST" || len(r.Header.Values("Access-Control-Request-Headers")) != 1 || !strings.EqualFold(strings.TrimSpace(r.Header.Get("Access-Control-Request-Headers")), header) {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			h.Set("Access-Control-Allow-Origin", origin)
			h.Set("Access-Control-Allow-Methods", "POST")
			h.Set("Access-Control-Allow-Headers", header)
			if r.Header.Get("Access-Control-Request-Private-Network") == "true" {
				h.Set("Access-Control-Allow-Private-Network", "true")
			}
			w.WriteHeader(http.StatusNoContent)
		case http.MethodPost:
			if len(r.Header.Values(header)) != 1 || r.Header.Get(header) != "1" {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			h.Set("Access-Control-Allow-Origin", origin)
			h.Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]string{"proof": d.proof})
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})
}
