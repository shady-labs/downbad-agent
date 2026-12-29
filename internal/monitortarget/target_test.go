package monitortarget

import (
	"os"
	"strings"
	"testing"
)

const fixtureTarget = "https://api.example.com/healthz"

func TestEnrollmentTarget(t *testing.T) {
	for _, value := range []string{
		fixtureTarget, "https://example.org", "http://1.1.1.1:8080/ok",
		"api.example.org:443", "1.1.1.1:53", "[2606:4700:4700::1111]:53",
		"https://[2606:4700:4700::1111]/",
	} {
		t.Setenv(enrollmentTarget, value)
		if got, err := Take(); err != nil || got != value {
			t.Fatal("rejected valid endpoint")
		}
		if _, ok := os.LookupEnv(enrollmentTarget); ok {
			t.Fatal("inherited endpoint")
		}
		if got, err := Take(); err != nil || got != "" {
			t.Fatal("replayed previous target")
		}
	}
	for _, value := range []string{
		"", "https://bad url", "https://a:b@example.org",
		"http://example.org@127.0.0.1", "https://example.org/../path", "https://example.org/?key=value",
		"https://example.org/#secret", "https://example.org/%31", "https://example.org/\n",
		"https://example.org/\\", "http://example.org:0", "example.org:65536",
		"example.org:080", "https://example.org:", "https://example.org:443/",
		"https://example.org:1234/path@foo", "https://Example.org", "https://foo..example.org",
		"ftp://example.org", "localhost:25", "https://host.local",
		"https://host.localdomain", "https://host.onion", "http://host.a",
		"https://example.org/ovi_fixture", "https://example.org/ghp_fixture", "https://example.org/a;b",
		fixtureTarget + strings.Repeat("x", 41), "http://metadata.google.internal/", "127.1:80",
		"http://0x7f000001", "http://127.0.0.1", "http://[::1]",
		"https://[::ffff:127.0.0.1]", "169.254.169.254:80", "10.0.0.1:80",
		"198.18.0.1:80", "[2001:db8::1]:53", fixtureTarget + strings.Repeat("x",
			301),
	} {
		t.Setenv(enrollmentTarget, value)
		got, err := Take()
		if err == nil || got != "" || value != "" && strings.Contains(err.Error(), value) {
			t.Fatal("accepted invalid endpoint or exposed input")
		}
		if _, ok := os.LookupEnv(enrollmentTarget); ok {
			t.Fatal("invalid input left in environment")
		}
	}
}
