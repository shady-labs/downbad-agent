package main

import (
	"errors"
	"strings"
	"testing"
)

func TestRedactedSummary(t *testing.T) {
	for _, stage := range []string{"approval timed out", "polling interrupted", "registration refused", "service installation", "installed, first report", "unknown"} {
		msg := failureSummary(errors.New(stage + " https://example.org/" + fixtureTicket))
		if strings.Contains(msg, "https") || strings.Contains(msg, fixtureTicket) || msg == "" {
			t.Fatal("unsafe diagnostic")
		}
	}
}

func TestWindowsRecoveryUsesDisplayName(t *testing.T) {
	for _, hint := range []string{installUnknown.Error(), installPartial.Error(), failureSummary(errors.New("service installation"))} {
		if !strings.Contains(hint, serviceDisplayName+" in Windows Services") {
			t.Fatalf("missing display name in %q", hint)
		}
	}
	if serviceName != "DownBadAgent" {
		t.Fatal("service identifier changed")
	}
}
