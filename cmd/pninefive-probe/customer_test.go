package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func customerAssignment(w worker) job {
	j := assignment(w)
	j.Version = 2
	j.Policy = "delhi-customer-1"
	j.Target = "https://check.example.com/healthz"
	j.Scope = b64.EncodeToString(bytes.Repeat([]byte{7}, 32))
	return j
}

func TestCustomerAssignment(t *testing.T) {
	w, coordinator := newWorker(state{Seed: make([]byte, 32)})
	j := customerAssignment(w)
	if verified, err := w.verify([]byte(sign(t, j, coordinator)), j.Issued); err != nil || verified != j {
		t.Fatalf("approved assignment rejected: %v", err)
	}
	for _, target := range []string{
		"http://check.example.com/healthz", "https://CHECK.example.com/healthz",
		"https://check.example.com:443/healthz", "https://user:secret@check.example.com/healthz",
		"https://check.example.com/healthz?", "https://check.example.com/healthz?k=secret",
		"https://check.example.com/healthz#fragment", "https://check.example.com/healthz#",
		"https://check.example.com/he%61lthz", "https://check.example.com/other",
		"https://check.example.com/healthz/", "https://check.example.com./healthz",
		"https://check.localhost/healthz", "https://corp.internal/healthz",
		"https://10.0.0.6/healthz", "https://[::1]/healthz", "https://check/healthz",
		"https://check.example.com//healthz", "https://-check.example.com/healthz",
	} {
		unapproved := j
		unapproved.Target = target
		if _, err := w.verify([]byte(sign(t, unapproved, coordinator)), j.Issued); err != errJob {
			t.Errorf("accepted unapproved target %q", target)
		}
	}
	for _, change := range []func(*job){
		func(v *job) { v.Scope = "" },
		func(v *job) { v.Scope = strings.Repeat("a", 44) },
		func(v *job) { v.Policy = "delhi-1" },
		func(v *job) { v.Device = "different" },
		func(v *job) { v.Issued++; v.Expires++ },
		func(v *job) { v.Expires += 300 },
	} {
		bad := j
		change(&bad)
		if _, err := w.verify([]byte(sign(t, bad, coordinator)), j.Issued); err != errJob {
			t.Fatal("accepted invalid customer proof")
		}
	}
	if _, err := w.verify([]byte(sign(t, j, w.key)), j.Issued); err != errJob {
		t.Fatal("accepted worker as coordinator")
	}
	if _, err := w.verify([]byte(sign(t, j, coordinator)), j.Expires); err != errJob {
		t.Fatal("accepted expired proof")
	}
}

func TestCustomerDialUsesOnlyValidatedAnswer(t *testing.T) {
	one := netip.MustParseAddr("8.8.8.8")
	two := netip.MustParseAddr("1.1.1.1")
	lookup := []netip.Addr{one, netip.MustParseAddr("169.254.169.254")}
	var lookups, dials int
	var observed []netip.Addr
	dial := pinnedHostDial("check.example.com", func(_ context.Context, family, name string) ([]netip.Addr, error) {
		lookups++
		if family != "ip" || name != "check.example.com." {
			t.Fatal("lookup used a different or relative name")
		}
		return lookup, nil
	}, func(_ context.Context, network, address string) (net.Conn, error) {
		dials++
		if network != "tcp" || address != "8.8.8.8:443" {
			t.Fatal("dial was not bound to the checked address")
		}
		local, other := net.Pipe()
		other.Close()
		return local, nil
	}, func(addrs []netip.Addr) { observed = addrs })
	ctx := context.Background()
	if _, err := dial(ctx, "tcp", "redirect.example.com:443"); err != errDestination || lookups != 0 {
		t.Fatal("unexpected hostname reached DNS")
	}
	if _, err := dial(ctx, "tcp", "check.example.com:443"); err != errDestination || dials != 0 || observed != nil {
		t.Fatal("mixed public and private DNS answers reached the dialer")
	}
	lookup = slices.Repeat([]netip.Addr{one}, 65)
	if _, err := dial(ctx, "tcp", "check.example.com:443"); err != errDestination || dials != 0 {
		t.Fatal("excessive answer set reached the dialer")
	}
	lookup = []netip.Addr{one, two}
	conn, err := dial(ctx, "tcp", "check.example.com:443")
	if err != nil || dials != 1 || !slices.Equal(observed, lookup) {
		t.Fatalf("approved answer rejected: %v", err)
	}
	conn.Close()
	scope := bytes.Repeat([]byte{7}, 32)
	seed := bytes.Repeat([]byte{11}, 32)
	same := []netip.Addr{two, one, netip.MustParseAddr("::ffff:8.8.8.8")}
	first := fingerprintDNS(seed, scope, lookup)
	if decode(first, 32) == nil || first != fingerprintDNS(seed, scope, same) || first == fingerprintDNS(seed, make([]byte, 32), same) {
		t.Fatal("DNS fingerprints should be normalized and scoped")
	}
}

type bodyProbe struct {
	reads, closes int
}

func (b *bodyProbe) Read([]byte) (int, error) {
	b.reads++
	return 0, errBudget
}

func (b *bodyProbe) Close() error {
	b.closes++
	return nil
}

func TestCustomerMeasurementClosesUnreadBody(t *testing.T) {
	w, _ := newWorker(state{Seed: make([]byte, 32)})
	j := customerAssignment(w)
	c := newProbeClient("check.example.com", nil)
	cert := &x509.Certificate{NotAfter: time.Unix(2_000_000_000, 0)}
	dnsDigest := b64.EncodeToString(make([]byte, 32))
	var requests int
	body := new(bodyProbe)
	c.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		requests++
		if r.URL.String() != j.Target || r.Method != http.MethodGet || len(r.Header) != 0 || r.Body != nil {
			t.Fatal("request carried an unexpected destination or data")
		}
		res := response(r, http.StatusFound, "")
		res.Body = body
		res.TLS = &tls.ConnectionState{
			Version:          tls.VersionTLS13,
			PeerCertificates: []*x509.Certificate{cert},
			VerifiedChains:   [][]*x509.Certificate{{cert}},
		}
		res.Header.Set("Strict-Transport-Security", "not a reported value")
		res.Header.Set("X-Content-Type-Options", "nosniff")
		res.Header.Set("Set-Cookie", "session=not-a-reported-value")
		res.Header.Set("Location", "https://redirect.example.com/")
		return res, nil
	})
	sample := measureRequest(context.Background(), c, j.Target, result{Version: 2, Type: "beta-result"}, func(res *http.Response) *customerFacts {
		return responseFacts(res, dnsDigest)
	})
	if requests != 1 || body.reads != 0 || body.closes != 1 || sample.Status != http.StatusFound || sample.Error != "" {
		t.Fatal("customer measurement read a body, followed a redirect or failed")
	}
	want := customerFacts{ValidUntil: 2_000_000_000, TLS: "1.3", HSTS: true, NoSniff: true, DNSDigest: dnsDigest}
	if sample.Facts == nil || *sample.Facts != want {
		t.Fatalf("unexpected typed TLS facts: %+v", sample.Facts)
	}
	synthetic := &http.Response{TLS: &tls.ConnectionState{Version: tls.VersionTLS13, PeerCertificates: []*x509.Certificate{cert}}}
	if responseFacts(synthetic, "") != nil {
		t.Fatal("an unverified chain must not produce facts")
	}
}

func TestCustomerHTTPSUsesPinnedAddressAndOriginalName(t *testing.T) {
	const name = "check.example.com"
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	until := time.Now().Add(time.Hour)
	certificate := x509.Certificate{
		SerialNumber: big.NewInt(1), DNSNames: []string{name}, NotBefore: time.Now().Add(-time.Minute), NotAfter: until,
		KeyUsage: x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign, IsCA: true, BasicConstraintsValid: true,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, &certificate, &certificate, pub, key)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(rw http.ResponseWriter, request *http.Request) {
		if request.Host != name || request.TLS.ServerName != name || request.URL.Path != "/health" {
			t.Error("HTTP or TLS identity did not match the assigned name")
		}
		rw.Header().Set("Content-Security-Policy", "default-src 'none'")
		rw.WriteHeader(http.StatusOK)
	}))
	server.TLS = &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}}
	server.StartTLS()
	defer server.Close()
	roots := x509.NewCertPool()
	roots.AddCert(parsed)
	resolved := netip.MustParseAddr("8.8.4.4")
	dial := pinnedHostDial(name, func(_ context.Context, _, host string) ([]netip.Addr, error) {
		if host != name+"." {
			t.Error("resolver received a different name")
		}
		return []netip.Addr{resolved}, nil
	}, func(ctx context.Context, network, address string) (net.Conn, error) {
		if network != "tcp" || address != "8.8.4.4:443" {
			t.Error("checked address was not passed to the dialer")
			return nil, errDestination
		}
		// Only this test dialer substitutes its loopback fixture.
		return (&net.Dialer{}).DialContext(ctx, "tcp", server.Listener.Addr().String())
	}, nil)
	client := newProbeClient(name, dial)
	client.Transport.(*http.Transport).TLSClientConfig.RootCAs = roots
	reading := measureRequest(context.Background(), client, "https://"+name+"/health", result{}, func(res *http.Response) *customerFacts {
		return responseFacts(res, "")
	})
	if reading.Error != "" || reading.Status != 200 || reading.Facts == nil || reading.Facts.ValidUntil != until.Unix() || !reading.Facts.CSP {
		t.Fatalf("certificate-verified health check failed: %+v", reading)
	}

	unverified := measureRequest(context.Background(), newProbeClient("wrong.example.com", dial), "https://"+name+"/health", result{}, func(res *http.Response) *customerFacts {
		return responseFacts(res, "")
	})
	if unverified.Error != "tls" || unverified.Status != 0 || unverified.Facts != nil {
		t.Fatalf("unverified TLS produced an observation: %+v", unverified)
	}
}

func TestBetaPollRollbackKeepsPairing(t *testing.T) {
	root, err := openStore(t.TempDir(), true)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	s, err := initialize(root)
	if err != nil {
		t.Fatal(err)
	}
	s.background = true
	w, signer := newWorker(s)
	w.customerBeta = true
	var seen []string
	w.client.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		seen = append(seen, r.URL.String())
		switch r.URL.String() {
		case endpoint + "beta-poll":
			return response(r, 404, ""), nil
		case endpoint + "poll":
			return response(r, 200, sign(t, assignment(w), signer)), nil
		case health:
			return response(r, 200, "ok"), nil
		case endpoint + "result":
			var envelope envelope
			if json.NewDecoder(r.Body).Decode(&envelope) != nil {
				t.Fatal("bad result envelope")
			}
			body, _ := b64.DecodeString(envelope.Payload)
			var report result
			if !strictJSON(body, &report) || report.Version != 1 || report.Facts != nil || report.ReservedKiB != 256 {
				t.Fatal("v1 result changed or the extra budget was not charged")
			}
			return response(r, 204, ""), nil
		default:
			t.Fatal("unexpected request")
			return nil, errDestination
		}
	})
	if err := w.step(context.Background(), root, &s); err != nil || !slices.Equal(seen, []string{endpoint + "beta-poll", endpoint + "poll", health, endpoint + "result"}) {
		t.Fatalf("fallback failed: %v", err)
	}
	disk, err := load(root)
	if err != nil || !bytes.Equal(disk.Seed, s.Seed) || disk.Ended || disk.Checks != 1 {
		t.Fatal("fallback modified the pairing or local allowance")
	}
}

func TestReviewClaimBoundToPairedHost(t *testing.T) {
	w, signer := newWorker(state{Seed: make([]byte, 32)})
	work := reviewStatement{
		Version: 2, Type: "beta-review", Device: w.device, Nonce: b64.EncodeToString(make([]byte, 16)),
		Issued: 1_000_000, Expires: 1_000_300, Claim: b64.EncodeToString(bytes.Repeat([]byte{9}, 32)),
	}
	signReview := func(proof reviewStatement, key ed25519.PrivateKey) []byte {
		raw, _ := json.Marshal(proof)
		body, _ := json.Marshal(envelope{Payload: b64.EncodeToString(raw), Signature: b64.EncodeToString(ed25519.Sign(key, raw))})
		return body
	}
	now := work.Issued + 1
	if claim, err := w.reviewClaim(signReview(work, signer), work.Nonce, now); err != nil || claim != work.Claim {
		t.Fatal("valid review proof rejected")
	}
	for _, alter := range []func(*reviewStatement){
		func(v *reviewStatement) { v.Device = "different" },
		func(v *reviewStatement) { v.Nonce = b64.EncodeToString(bytes.Repeat([]byte{1}, 16)) },
		func(v *reviewStatement) { v.Type = "job" },
		func(v *reviewStatement) { v.Expires = now },
		func(v *reviewStatement) { v.Issued = now + 1 },
		func(v *reviewStatement) { v.Expires += 1 },
		func(v *reviewStatement) { v.Claim = "https://other.example.com/" },
	} {
		bad := work
		alter(&bad)
		if _, err := w.reviewClaim(signReview(bad, signer), work.Nonce, now); err != errReview {
			t.Fatal("invalid review proof accepted")
		}
	}
	if _, err := w.reviewClaim(signReview(work, w.key), work.Nonce, now); err != errReview {
		t.Fatal("unsigned coordinator review")
	}
}

func TestCustomerReviewPlatformCapability(t *testing.T) {
	unixDesktop := runtime.GOOS == "linux" || runtime.GOOS == "darwin"
	supported := (runtime.GOOS == "windows" && runtime.GOARCH == "amd64") ||
		(unixDesktop && (runtime.GOARCH == "amd64" || runtime.GOARCH == "arm64"))
	if customerBetaSupported != supported {
		t.Fatalf("unexpected customer capability for %s/%s", runtime.GOOS, runtime.GOARCH)
	}
	if !customerBetaSupported {
		err := command(context.Background(), t.TempDir(), []string{"review-customer-scope"})
		if err == nil || !strings.Contains(err.Error(), "unavailable for this operating system or architecture") {
			t.Fatalf("unsupported platform tried to load or open a customer review: %v", err)
		}
	}
}

func TestCustomerReviewLinkUsesFixedFragment(t *testing.T) {
	var output bytes.Buffer
	if err := writeCustomerReviewLink(&output, "?secret=bad"); err == nil || output.Len() != 0 {
		t.Fatalf("invalid review claim was printed: %v", err)
	}
	claim := b64.EncodeToString(make([]byte, 32))
	if err := writeCustomerReviewLink(&output, claim); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(output.String(), reviewPage+claim+"\n") {
		t.Fatal("review link is missing its fixed fragment")
	}
}
