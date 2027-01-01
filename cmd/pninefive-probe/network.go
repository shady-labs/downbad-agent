package main

import (
	"context"
	"crypto/tls"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"sync/atomic"
	"time"
)

const (
	host         = "pninefive.xyz"
	origin       = "https://" + host
	health       = origin + "/health"
	deadline     = 8 * time.Second
	maxWireBytes = 64 << 10
	maxBody      = 4096
)

var errDestination = errors.New("unapproved destination")
var errBudget = errors.New("transfer limit")

// Exclude special-use ranges that can still satisfy IsGlobalUnicast,
// including cloud fabric, translation and transition addresses.
var special = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("168.63.129.16/32"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.88.99.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("2001::/23"),
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"),
	netip.MustParsePrefix("3fff::/20"),
}

func public(ip netip.Addr) bool {
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.Zone() != "" || ip.Is4In6() {
		return false
	}
	if ip.Is6() && !netip.MustParsePrefix("2000::/3").Contains(ip) {
		return false
	}
	for _, p := range special {
		if p.Contains(ip) {
			return false
		}
	}
	return true
}

// Each request gets one fresh connection. Reserve before I/O so a concurrent
// TLS read/write can never overrun the budget, even if a peer sends junk.
type limitedConn struct {
	net.Conn
	remaining atomic.Int64
}

func (c *limitedConn) transfer(b []byte, operation func([]byte) (int, error)) (int, error) {
	var size int64
	for {
		left := c.remaining.Load()
		if left <= 0 {
			return 0, errBudget
		}
		size = min(left, int64(len(b)))
		if c.remaining.CompareAndSwap(left, left-size) {
			break
		}
	}
	n, err := operation(b[:size])
	c.remaining.Add(size - int64(n))
	return n, err
}
func (c *limitedConn) Read(b []byte) (int, error) { return c.transfer(b, c.Conn.Read) }
func (c *limitedConn) Write(b []byte) (int, error) {
	n, err := c.transfer(b, c.Conn.Write)
	if err == nil && n < len(b) {
		err = errBudget
	}
	return n, err
}

type lookupFunc func(context.Context, string, string) ([]netip.Addr, error)
type dialFunc func(context.Context, string, string) (net.Conn, error)

func pinnedDial(lookup lookupFunc, dial dialFunc) dialFunc {
	return pinnedHostDial(host, lookup, dial, nil)
}

// Keep the TLS name and Host header bound to this one approved DNS name.
// The transport dials the checked address directly and never resolves it again.
func pinnedHostDial(name string, lookup lookupFunc, dial dialFunc, observed func([]netip.Addr)) dialFunc {
	return func(ctx context.Context, network, address string) (net.Conn, error) {
		if network != "tcp" || address != net.JoinHostPort(name, "443") {
			return nil, errDestination
		}
		addrs, err := lookup(ctx, "ip", name+".")
		if err != nil {
			return nil, err
		}
		if len(addrs) == 0 || (observed != nil && len(addrs) > 64) {
			return nil, errDestination
		}
		for _, ip := range addrs {
			if !public(ip.Unmap()) {
				return nil, errDestination
			}
		}
		// Pin the checked answer. The original host is still used for TLS and HTTP.
		c, err := dial(ctx, "tcp", netip.AddrPortFrom(addrs[0].Unmap(), 443).String())
		if err != nil {
			return nil, err
		}
		if observed != nil {
			observed(addrs)
		}
		limited := &limitedConn{Conn: c}
		limited.remaining.Store(maxWireBytes)
		return limited, nil
	}
}

func client() *http.Client {
	d := &net.Dialer{Timeout: deadline}
	return newProbeClient(host, pinnedDial(net.DefaultResolver.LookupNetIP, d.DialContext))
}

func newProbeClient(name string, dial dialFunc) *http.Client {
	return &http.Client{
		Transport: &http.Transport{
			DialContext:       dial,
			DisableKeepAlives: true, DisableCompression: true,
			TLSClientConfig:        &tls.Config{MinVersion: tls.VersionTLS12, ServerName: name},
			MaxResponseHeaderBytes: 8192,
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		Timeout:       deadline,
	}
}

func bounded(r io.Reader) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, maxBody+1))
	if len(b) > maxBody {
		return nil, errBudget
	}
	return b, err
}
