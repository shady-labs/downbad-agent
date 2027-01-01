package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestLinuxHeadlessRefusesRedirection(t *testing.T) {
	if headlessInteractive() {
		t.Skip("requires redirected test input/output")
	}
	dir := t.TempDir()
	if err := command(t.Context(), dir, []string{"connect", "--headless"}); err != errDesktop {
		t.Fatalf("redirected SSH enrollment: %v", err)
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 0 {
		t.Fatal("refusal must not create an identity")
	}
	if err := headlessPairing(strings.Repeat("A", 43)); err != errDesktop {
		t.Fatal("pairing URL leaked to redirected output")
	}
}

func TestLinuxPairingLink(t *testing.T) {
	locator := b64.EncodeToString(bytes.Repeat([]byte{42}, 32))
	var out bytes.Buffer
	if err := writePairingLink(&out, locator); err != nil || !strings.Contains(out.String(), pairPage+locator) {
		t.Fatal("missing fixed-origin pairing address", err)
	}
	for _, invalid := range []string{"", locator + "&next=https://example.com", "https://example.com", strings.Repeat("A", 44)} {
		out.Reset()
		if err := writePairingLink(&out, invalid); err == nil || out.Len() != 0 {
			t.Fatal("accepted a non-locator address")
		}
	}
}

func TestLinuxCustomerReviewRefusesRedirection(t *testing.T) {
	if customerReviewInteractive() {
		t.Skip("requires redirected test input/output")
	}
	dir := t.TempDir()
	if err := command(t.Context(), dir, []string{"review-customer-scope"}); err == nil || err == errLocal {
		t.Fatalf("customer review did not reject redirected output before loading identity: %v", err)
	}
	if err := openCustomerReview(strings.Repeat("A", 43)); err != errDesktop {
		t.Fatalf("review URL was not withheld from redirected output: %v", err)
	}
}
