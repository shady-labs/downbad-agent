package main

import (
	"errors"
	"os"
	"runtime"
)

type installResidue int

const (
	unknownInstall installResidue = iota
	cleanInstall
	partialInstall
)

// Inspect only known local artifacts. Never print enrollment errors, file paths or transport data.
func remainingFiles(paths ...string) installResidue {
	state := cleanInstall
	for _, path := range paths {
		if _, err := os.Lstat(path); err == nil {
			return partialInstall
		} else if !os.IsNotExist(err) {
			state = unknownInstall
		}
	}
	return state
}

var checkService = map[string]string{"windows": "pninefive Agent in Windows Services", "darwin": "the pninefive login agent in macOS", "linux": "the overline-agent container in Docker"}[runtime.GOOS]
var installClean = errors.New("Approved, but installation failed. No local installation found. Check Infrastructure for an unfinished registration before enrolling again.")
var installPartial = errors.New("Approved, but installation failed. A local service or its files remain. Inspect " + checkService + " before retrying.")
var installUnknown = errors.New("Approved, but installation failed. Local cleanup could not be verified. Check " + checkService + " before retrying.")

func installationFailure(state installResidue) error {
	switch state {
	case cleanInstall:
		return installClean
	case partialInstall:
		return installPartial
	default:
		return installUnknown
	}
}

func disableReceipt(h updateHost, send func(string, string, updateState) error) string {
	const ok = "Automatic update checks disabled on this machine."
	origin, token, err := h.connect()
	if err != nil || send(origin, token, updateState{Kind: h.kind, State: "idle", Managed: false}) != nil {
		return ok + " Dashboard sync unconfirmed. Recheck Infrastructure → Agent updates after reconnecting."
	}
	return ok
}
