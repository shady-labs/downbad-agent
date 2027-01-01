package main

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/tls"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"time"
)

type customerFacts struct {
	ValidUntil int64  `json:"validUntil"`
	TLS        string `json:"tls"`
	HSTS       bool   `json:"hsts"`
	CSP        bool   `json:"csp"`
	NoSniff    bool   `json:"nosniff"`
	DNSDigest  string `json:"dnsDigest,omitempty"`
}

var dnsLabel = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$`)

// Beta targets are canonical HTTPS health endpoints. Accepting only the exact
// spelling also rejects alternate ports, credentials, empty queries and escapes.
func approvedCustomerHost(target string) string {
	if len(target) > 270 {
		return ""
	}
	u, err := url.Parse(target)
	if err != nil || target != "https://"+u.Host+u.Path {
		return ""
	}
	switch u.Path {
	case "/health", "/healthz", "/readyz":
	default:
		return ""
	}
	name := u.Host
	labels := strings.Split(name, ".")
	if len(name) > 253 || len(labels) < 2 {
		return ""
	}
	for _, label := range labels {
		if !dnsLabel.MatchString(label) {
			return ""
		}
	}
	tld := labels[len(labels)-1]
	if tld[0] < 'a' || tld[0] > 'z' {
		return ""
	}
	switch tld {
	case "local", "localhost", "lan", "internal", "intranet", "home", "invalid", "test", "example", "onion", "arpa", "alt":
		return ""
	}
	return name
}

func (w worker) measureCustomer(ctx context.Context, j job) result {
	sample := result{Version: 2, Type: "beta-result", Device: w.device, ID: j.ID}
	hostname, scope := approvedCustomerHost(j.Target), decode(j.Scope, 32)
	if hostname == "" || scope == nil || j.Policy != "delhi-customer-1" {
		sample.At, sample.Error = time.Now().Unix(), "policy"
		return sample
	}
	var digest atomic.Pointer[string]
	dialer := &net.Dialer{Timeout: deadline}
	dial := pinnedHostDial(hostname, net.DefaultResolver.LookupNetIP, dialer.DialContext, func(addrs []netip.Addr) {
		value := fingerprintDNS(w.key.Seed(), scope, addrs)
		digest.Store(&value)
	})
	return measureRequest(ctx, newProbeClient(hostname, dial), j.Target, sample, func(res *http.Response) *customerFacts {
		if value := digest.Load(); value != nil {
			return responseFacts(res, *value)
		}
		return responseFacts(res, "")
	})
}

// The device seed stays local. The coordinator-provided scope keeps identical
// address sets from being correlated between customer targets.
func fingerprintDNS(seed, scope []byte, addrs []netip.Addr) string {
	points := make([]netip.Addr, len(addrs))
	for i, addr := range addrs {
		points[i] = addr.Unmap()
	}
	slices.SortFunc(points, netip.Addr.Compare)
	mac := hmac.New(sha256.New, seed)
	mac.Write([]byte("pninefive/delhi-customer-dns/v1\n"))
	mac.Write(scope)
	for _, point := range slices.Compact(points) {
		wire := point.As16()
		mac.Write(wire[:])
	}
	return b64.EncodeToString(mac.Sum(nil))
}

func responseFacts(res *http.Response, digest string) *customerFacts {
	state := res.TLS
	if state == nil || len(state.VerifiedChains) == 0 || len(state.PeerCertificates) == 0 {
		return nil
	}
	var version string
	switch state.Version {
	case tls.VersionTLS12:
		version = "1.2"
	case tls.VersionTLS13:
		version = "1.3"
	default:
		return nil
	}
	return &customerFacts{
		ValidUntil: state.PeerCertificates[0].NotAfter.Unix(),
		TLS:        version,
		HSTS:       len(res.Header.Values("Strict-Transport-Security")) > 0,
		CSP:        len(res.Header.Values("Content-Security-Policy")) > 0,
		NoSniff:    len(res.Header.Values("X-Content-Type-Options")) > 0,
		DNSDigest:  digest,
	}
}
