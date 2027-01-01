package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"time"
)

const reviewPage = origin + "/delhi/pilot#review="

var errReview = errors.New("Could not verify a customer-scope review. Ask the coordinator to send an offer and try again on the already paired computer.")

// The caller verifies that out is attached to the paired user's terminal.
// Keep the short-lived claim out of child process arguments and logs.
func writeCustomerReviewLink(out io.Writer, claim string) error {
	if decode(claim, 32) == nil {
		return errBrowser
	}
	_, err := fmt.Fprintln(out, "Open this private link in your trusted browser to review the offered scope. It expires in five minutes. Keep the link out of logs and messages.\n"+reviewPage+claim)
	return err
}

type reviewStatement struct {
	Version int    `json:"v"`
	Type    string `json:"type"`
	Device  string `json:"device"`
	Nonce   string `json:"nonce"`
	Issued  int64  `json:"issued"`
	Expires int64  `json:"expires"`
	Claim   string `json:"claim"`
}

func (w worker) reviewCustomerScope(ctx context.Context, open func(string) error) error {
	if len(w.pin) != ed25519.PublicKeySize {
		return errReview
	}
	random := make([]byte, 16)
	rand.Read(random)
	nonce := b64.EncodeToString(random)
	data, err := w.post(ctx, "beta-review", poll{2, "beta-review", w.device, time.Now().Unix(), nonce})
	if err != nil || ctx.Err() != nil {
		return errReview
	}
	claim, err := w.reviewClaim(data, nonce, time.Now().Unix())
	if err != nil {
		return err
	}
	if err := open(claim); err != nil {
		return errBrowser
	}
	return nil
}

func (w worker) reviewClaim(data []byte, nonce string, now int64) (string, error) {
	var env envelope
	var message reviewStatement
	if len(w.pin) != ed25519.PublicKeySize || decode(nonce, 16) == nil || !strictJSON(data, &env) || env.Device != "" {
		return "", errReview
	}
	raw, err := b64.DecodeString(env.Payload)
	if err != nil || !ed25519.Verify(w.pin, raw, decode(env.Signature, ed25519.SignatureSize)) || !strictJSON(raw, &message) {
		return "", errReview
	}
	if message.Version != 2 || message.Type != "beta-review" || message.Device != w.device || message.Nonce != nonce ||
		message.Issued > now || message.Issued <= now-300 || message.Expires <= now ||
		message.Expires > message.Issued+300 || decode(message.Claim, 32) == nil {
		return "", errReview
	}
	return message.Claim, nil
}
