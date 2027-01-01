package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const (
	stateFile   = "pilot.dat"
	nextFile    = "pilot.tmp"
	pauseMarker = "paused"
	day         = 24 * time.Hour
)

var (
	errLocal  = errors.New("local state unavailable, check your private profile or initialize once")
	errBusy   = errors.New("stop the running probe first")
	errPaused = errors.New("paused locally")
	errEnded  = errors.New("trial ended or local clock changed, no more requests")
	errLimit  = errors.New("local check or transfer limit reached")
)

type history struct {
	At       int64
	Status   int
	Total    int64
	Category string
	Accepted bool
}
type state struct {
	Seed                  []byte
	Approval              *approval `json:",omitempty"`
	background            bool      // selected only by installed service worker entry points
	Start                 int64
	LastPoll              int64
	LastCheck             int64
	LastPair              int64 `json:",omitempty"`
	QuietFrom, QuietUntil int
	LimitMiB              int
	Reserved              int
	Checks                int
	Ended                 bool
	Recent                []history
}

func (s *state) identity() (ed25519.PrivateKey, string) {
	key := ed25519.NewKeyFromSeed(s.Seed)
	return key, b64.EncodeToString(key.Public().(ed25519.PublicKey))
}
func (s *state) quiet(t time.Time) bool {
	hour := t.Hour()
	if s.QuietFrom > s.QuietUntil {
		return hour >= s.QuietFrom || hour < s.QuietUntil
	}
	return hour >= s.QuietFrom && hour < s.QuietUntil
}

// Trial identities expire after one day. Only an installed service can roll
// the daily budget forward. Keep cadence and quiet hours across resets.
func (s *state) window(now time.Time) error {
	t := now.UnixMilli()
	if s.Ended || t < s.Start || t < max(s.LastPair, s.LastPoll, s.LastCheck) {
		return errEnded
	}
	if s.Start == 0 {
		s.Start = t
	}
	if t-s.Start >= day.Milliseconds() {
		if !s.background {
			return errEnded
		}
		s.Start = t
		s.Checks, s.Reserved = 0, 0
	}
	return nil
}

func (s *state) active(now time.Time) error {
	if err := s.window(now); err != nil {
		return err
	}
	if s.quiet(now) {
		return errPaused
	}
	return nil
}

func (s *state) reserve(now time.Time, check bool) error {
	if err := s.active(now); err != nil {
		return err
	}
	t := now.UnixMilli()
	if s.LastCheck != 0 && t-s.LastCheck < 300000 {
		return errLimit
	}
	if check {
		if s.Checks >= 288 || t-s.Start > (day-2*deadline).Milliseconds() {
			return errLimit
		}
		s.LastCheck = t
		s.Checks++
		s.Reserved += 2 * maxWireBytes // GET and result
	} else {
		if s.LastPoll != 0 && t-s.LastPoll < 60000 {
			return errLimit
		}
		s.LastPoll = t
		s.Reserved += maxWireBytes
	}
	if s.Reserved > s.LimitMiB<<20 {
		return errLimit
	}
	return nil
}

func openStore(base string, create bool) (*os.Root, error) {
	dir := filepath.Join(base, "pninefive-delhi-probe")
	if create {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return nil, errLocal
		}
	}
	st, err := os.Lstat(dir)
	if err != nil || !st.IsDir() || !restricted(st) {
		return nil, errLocal
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, errLocal
	}
	return root, nil
}

func acquire(root *os.Root) (*os.File, error) {
	f, err := root.OpenFile("run.lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, errLocal
	}
	if lock(f) != nil {
		f.Close()
		return nil, errBusy
	}
	return f, nil
}
func paused(root *os.Root) bool {
	_, err := root.Lstat(pauseMarker)
	return !errors.Is(err, os.ErrNotExist)
}

func load(root *os.Root) (state, error) {
	var s state
	st, err := root.Lstat(stateFile)
	if err != nil || !st.Mode().IsRegular() || !restricted(st) || st.Size() > 65536 {
		return state{}, errLocal
	}
	b, err := root.ReadFile(stateFile)
	if err != nil {
		return state{}, errLocal
	}
	raw, err := protect(b, false)
	if err != nil || !strictJSON(raw, &s) || len(s.Seed) != 32 || s.LimitMiB < 1 || s.LimitMiB > 128 || s.Reserved < 0 || s.Reserved > 128<<20 || s.Checks < 0 || s.Checks > 288 {
		return state{}, errLocal
	}
	return s, nil
}

// All writers hold run.lock except pause, which only creates a stop marker.
// Persist reservations before starting any network operation.
func (s *state) save(root *os.Root) error {
	raw, err := json.Marshal(s)
	if err != nil {
		return errLocal
	}
	b, err := seal(raw, s.background)
	if err != nil {
		return errLocal
	}
	if err := root.Remove(nextFile); err != nil && !errors.Is(err, os.ErrNotExist) {
		return errLocal
	}
	f, err := root.OpenFile(nextFile, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return errLocal
	}
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync()
	}
	if f.Close() != nil || err != nil || root.Rename(nextFile, stateFile) != nil {
		return errLocal
	}
	return nil
}
func initialize(root *os.Root) (state, error) {
	if _, err := root.Lstat(stateFile); !errors.Is(err, os.ErrNotExist) {
		return load(root)
	}
	s := state{Seed: make([]byte, 32), LimitMiB: 128}
	rand.Read(s.Seed)
	return s, s.save(root)
}
func remove(root *os.Root) error {
	for _, name := range []string{nextFile, stateFile, pauseMarker} {
		if err := root.Remove(name); err != nil && !errors.Is(err, os.ErrNotExist) {
			return errLocal
		}
	}
	return nil
}
func (s *state) status(root *os.Root) {
	trialExpired := !s.background && s.Start > 0 && time.Since(time.UnixMilli(s.Start)) >= day
	fmt.Printf("Local pause %t · ended %t · checks %d/288 · reserved %d KiB of %d MiB\n", paused(root), s.Ended || trialExpired, s.Checks, s.Reserved>>10, s.LimitMiB)
	if s.QuietFrom != s.QuietUntil {
		fmt.Printf("Quiet %02d:00–%02d:00 local time\n", s.QuietFrom, s.QuietUntil)
	}
	for _, r := range s.Recent {
		fmt.Printf("%s · HTTP %03d · %d ms · %s · accepted %t\n", time.Unix(r.At, 0).Local().Format(time.RFC3339), r.Status, r.Total, r.Category, r.Accepted)
	}
}
