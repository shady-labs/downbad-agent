package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"time"
)

const (
	pairPage     = origin + "/delhi/pilot#pair="
	pairWindow   = 5 * time.Minute
	pairInterval = 5 * time.Second
)

var (
	errDesktop     = errors.New("Use an interactive terminal on the invited computer. Over SSH on Linux or macOS use connect --headless with input and output attached to the terminal.")
	errBrowser     = errors.New("Could not open your default browser. Check its settings, reopen the invitation there, then launch the probe again.")
	errPairTimeout = errors.New("Pairing timed out. Review the invitation in your default browser and relaunch the probe.")
	errPairStopped = errors.New("Pairing unavailable. Check the invitation and consent on the pilot page. Ask the coordinator if the invitation expired.")
	errPairNetwork = errors.New("Could not confirm the connection. Check the pilot page, your internet connection and the computer clock before retrying.")
)

// Only the public lookup value crosses the browser boundary. The request
// nonce stays in process memory and signed POST bodies. No local listener.
func pairLocator(device, nonce string) string {
	sum := sha256.Sum256([]byte("p95-pair-v1." + device + "." + nonce))
	return b64.EncodeToString(sum[:])
}

func (w worker) pairingStatus(ctx context.Context, nonce string) (bool, error) {
	b, err := w.post(ctx, "pair", poll{1, "pair", w.device, time.Now().Unix(), nonce})
	switch {
	case err == errStopped:
		return false, errPairStopped
	case err != nil:
		return false, errPairNetwork
	case b == nil: // HTTP 204, awaiting the browser
		return false, nil
	case bytes.Equal(bytes.TrimSpace(b), []byte("{}")):
		return true, nil
	default:
		return false, errPairNetwork
	}
}

func (w worker) pair(parent context.Context, root *os.Root, s *state, open func(string) error, out io.Writer) error {
	ctx, cancel := context.WithTimeout(parent, pairWindow)
	defer cancel()
	nonceBytes := make([]byte, 16)
	rand.Read(nonceBytes)
	nonce := b64.EncodeToString(nonceBytes)
	opened := false
	end := time.Now().Add(pairWindow).UnixMilli()
	for {
		now := time.Now()
		if ctx.Err() != nil || now.UnixMilli() >= end {
			return errPairTimeout
		}
		if paused(root) {
			return errPaused
		}
		if err := s.active(now); err != nil {
			return err
		}
		if left := time.Until(time.UnixMilli(s.LastPair).Add(pairInterval)); left > 0 {
			select {
			case <-ctx.Done():
				return errPairTimeout
			case <-time.After(left):
				continue
			}
		}
		if s.Reserved+maxWireBytes > s.LimitMiB<<20 {
			return errLimit
		}
		s.LastPair = now.UnixMilli()
		s.Reserved += maxWireBytes
		if err := s.save(root); err != nil {
			return err
		}
		paired, err := w.pairingStatus(ctx, nonce)
		if ctx.Err() != nil || time.Now().UnixMilli() >= end {
			return errPairTimeout
		}
		if paused(root) {
			return errPaused
		}
		if err != nil {
			return err
		}
		if paired {
			return nil
		}
		if !opened {
			locator := pairLocator(w.device, nonce)
			fmt.Fprintf(out, "\n  Match this on pninefive.xyz     %s\n\n", locator[:8])
			fmt.Fprintln(out, "Confirm only if the characters match exactly. Keep this code private.")
			fmt.Fprintln(out, "Waiting for your browser confirmation for up to five minutes.")
			if open(locator) != nil {
				return errBrowser
			}
			opened = true
		}
	}
}
