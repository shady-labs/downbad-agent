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
