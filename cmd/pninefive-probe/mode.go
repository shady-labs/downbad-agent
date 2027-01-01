package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"os"
	"time"
)

var errMode = errors.New("Could not verify hosting permission. Check the invitation, clock and connection, then retry.")
var errInstall = errors.New("Background hosting was not installed. Reopen the verified probe with the original Windows account to try again.")
var errControl = errors.New("Could not change the background probe. Check the Windows service and administrator permission.")
var errTrialWaiting = errors.New("Trial complete. Review its status in Community Probes.")

// Bind the approval to the paired local identity. The elevated installer can
// verify this short-lived statement offline without a browser session.
type approval struct {
	Response []byte
	Nonce    string
}

func (w worker) verifyMode(a approval, now int64, kind string) (bool, error) {
	var e envelope
	var m struct {
		Version int    `json:"v"`
		Type    string `json:"type"`
		Device  string `json:"device"`
		Nonce   string `json:"nonce"`
		Issued  int64  `json:"issued"`
		Ongoing *bool  `json:"ongoing"`
	}
	if len(w.pin) != ed25519.PublicKeySize || !strictJSON(a.Response, &e) || e.Device != "" || decode(a.Nonce, 16) == nil {
		return false, errMode
	}
	b, err := b64.DecodeString(e.Payload)
	if err != nil || !ed25519.Verify(w.pin, b, decode(e.Signature, 64)) || !strictJSON(b, &m) || m.Device != w.device || m.Type != kind || m.Version != 1 || m.Nonce != a.Nonce || m.Ongoing == nil || m.Issued > now || now-m.Issued >= 120 {
		return false, errMode
	}
	return *m.Ongoing, nil
}

// True means a signed ongoing grant was presented. It never installs by itself.
func (w worker) checkHosting(ctx context.Context, root *os.Root, s *state) (bool, error) {
	now := time.Now()
	if err := s.active(now); err != nil {
		return false, err
	}
	if s.Reserved+maxWireBytes > s.LimitMiB<<20 {
		return false, errLimit
	}
	s.Reserved += maxWireBytes
	s.Approval = nil
	if err := s.save(root); err != nil {
		return false, err
	}
	nonce := make([]byte, 16)
	rand.Read(nonce)
	a := approval{Nonce: b64.EncodeToString(nonce)}
	data, err := w.post(ctx, "mode", poll{1, "mode", w.device, now.Unix(), a.Nonce})
	if err != nil {
		return false, err
	}
	a.Response = data
	ongoing, err := w.verifyMode(a, time.Now().Unix(), "mode")
	if err != nil || !ongoing {
		return false, err
	}
	if ctx.Err() != nil || paused(root) {
		return false, errPaused
	}
	s.Approval = &a
	if err := s.save(root); err != nil {
		return false, err
	}
	return true, nil
}

// Only a fresh grant for this public pairing reopens an expired foreground
// trial. While waiting, the existing daily budget covers status traffic and
// Ended keeps the poll/result path closed.
func (w worker) reopenTrial(ctx context.Context, root *os.Root, s *state, now time.Time) (bool, error) {
	stamp := now.UnixMilli()
	if s.background || s.Start == 0 || stamp < max(s.Start, s.LastPair, s.LastPoll, s.LastCheck) {
		return false, errEnded
	}
	if paused(root) {
		return false, errPaused
	}
	if s.quiet(now) || stamp-s.LastPair < (5*time.Minute).Milliseconds() {
		return false, errTrialWaiting
	}
	if stamp-s.Start >= day.Milliseconds() {
		s.Start, s.Reserved, s.Checks = stamp, 0, 0
	}
	if s.Reserved+maxWireBytes > s.LimitMiB<<20 {
		return false, errLimit
	}
	s.Ended, s.Approval, s.LastPair = true, nil, stamp
	s.Reserved += maxWireBytes
	if err := s.save(root); err != nil {
		return false, err
	}
	nonce := make([]byte, 16)
	rand.Read(nonce)
	a := approval{Nonce: b64.EncodeToString(nonce)}
	const kind = "trial-reopen"
	data, err := w.post(ctx, kind, poll{1, kind, w.device, now.Unix(), a.Nonce})
	if err != nil {
		return false, err
	}
	if data == nil {
		return false, errTrialWaiting
	}
	a.Response = data
	ongoing, err := w.verifyMode(a, time.Now().Unix(), kind)
	if err != nil {
		return false, err
	}
	if ctx.Err() != nil || paused(root) {
		return false, errPaused
	}
	s.Ended = false
	return ongoing, s.save(root)
}

func validateApproval(s state, now time.Time) error {
	if s.Approval == nil || s.Start == 0 || s.active(now) != nil || len(s.Seed) != ed25519.SeedSize {
		return errInstall
	}
	_, device := s.identity()
	w := worker{device: device, pin: decode(coordinatorKey, ed25519.PublicKeySize)}
	if allowed, err := w.verifyMode(*s.Approval, now.Unix(), "mode"); err != nil || !allowed {
		return errInstall
	}
	return nil
}
