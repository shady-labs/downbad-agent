package main

import (
	"context"
	"crypto/ed25519"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"os/signal"
	"strconv"
	"time"
)

var usage = errors.New("usage: pninefive-probe connect [--headless] | init | run | status | pause | resume | quiet START_HOUR END_HOUR | quiet off | limit MIB | remove | updates-on | updates-off | upgrade (macOS) | review-customer-scope")

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	if len(os.Args) == 1 {
		showFailure(err)
	}
	os.Exit(1)
}

func main() {
	if handled, err := hostCommand(os.Args[1:]); handled {
		if err != nil {
			fail(err)
		}
		return
	}
	if elevated() {
		fail(errors.New("Use a regular account without administrator privileges."))
	}
	base, err := configBase()
	if err != nil {
		fail(errLocal)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := command(ctx, base, os.Args[1:]); err != nil {
		fail(err)
	}
}

func command(ctx context.Context, base string, args []string) error {
	if len(args) == 0 {
		args = []string{"connect"}
	}
	headless := len(args) == 2 && args[0] == "connect" && args[1] == "--headless"
	if len(args) > 1 && !headless && args[0] != "quiet" && args[0] != "limit" {
		return usage
	}
	action := args[0]
	if action == "connect" && ((!headless && !interactive()) || (headless && !headlessInteractive())) {
		return errDesktop
	}
	if action == "review-customer-scope" {
		if !customerBetaSupported {
			return errors.New("Customer-scope review is unavailable for this operating system or architecture.")
		}
		if !customerReviewInteractive() {
			return errors.New("Open an interactive terminal in the original paired account to review customer checks.")
		}
	}
	root, err := openStore(base, action == "init" || action == "connect")
	if err != nil {
		return err
	}
	defer root.Close()
	if action == "review-customer-scope" {
		// Use the paired user's original identity without stopping the service,
		// changing pairing state or borrowing the service's private files.
		s, err := load(root)
		if err != nil {
			return err
		}
		key, device := s.identity()
		w := worker{device: device, key: key, pin: decode(coordinatorKey, ed25519.PublicKeySize), client: probeClient()}
		return w.reviewCustomerScope(ctx, openCustomerReview)
	}
	if action == "pause" {
		f, err := root.OpenFile(pauseMarker, os.O_CREATE|os.O_WRONLY, 0600)
		if err != nil || f.Close() != nil {
			return errLocal
		}
		fmt.Println("Local pause requested. The foreground probe will stop.")
		return nil
	}
	if action != "status" {
		lease, err := acquire(root)
		if err != nil {
			return err
		}
		defer lease.Close()
	}
	switch action {
	case "connect", "init":
		s, err := initialize(root)
		if err != nil {
			return err
		}
		if action == "connect" {
			open := openPairing
			if headless {
				open = headlessPairing
			}
			return run(ctx, root, &s, open)
		}
		_, id := s.identity()
		fmt.Println("pninefive Delhi · public device ID")
		fmt.Println(id)
		fmt.Println("For older device-bound invitations only. For guided setup, use connect (Linux SSH: connect --headless).")
		return nil
	case "remove":
		if err := remove(root); err != nil {
			return err
		}
		fmt.Println("Local identity and activity removed. Delete the pairing in your browser too.")
		return nil
	}
	s, err := load(root)
	if err != nil {
		return err
	}
	switch action {
	case "status":
		s.status(root)
		return nil
	case "resume":
		if err := root.Remove(pauseMarker); err != nil && !errors.Is(err, os.ErrNotExist) {
			return errLocal
		}
		fmt.Println("Local pause cleared. Use run to start after browser approval.")
		return nil
	case "quiet":
		if len(args) == 2 && args[1] == "off" {
			s.QuietFrom, s.QuietUntil = 0, 0
		} else if len(args) == 3 {
			start, a := strconv.Atoi(args[1])
			end, b := strconv.Atoi(args[2])
			if a != nil || b != nil || start < 0 || start > 23 || end < 0 || end > 23 || start == end {
				return usage
			}
			s.QuietFrom, s.QuietUntil = start, end
		} else {
			return usage
		}
	case "limit":
		if len(args) != 2 {
			return usage
		}
		mib, err := strconv.Atoi(args[1])
		if err != nil || mib < 1 || mib > 128 {
			return usage
		}
		s.LimitMiB = mib
	case "run":
		return run(ctx, root, &s, nil)
	default:
		return usage
	}
	return s.save(root)
}

// Never queue or retry a missed result. The server must issue a fresh job.
func (w worker) step(ctx context.Context, root *os.Root, s *state) error {
	if err := s.reserve(time.Now(), false); err != nil {
		return err
	}
	if err := s.save(root); err != nil {
		return err
	}
	j, err := w.assignment(ctx, w.customerBeta)
	if err == errBetaUnavailable {
		// An older API has no beta route. Charge the extra connection
		// before polling the first-party route with the same identity.
		now := time.Now()
		if ctx.Err() != nil || paused(root) {
			return errPaused
		}
		if err = s.active(now); err != nil {
			return err
		}
		if s.Reserved+maxWireBytes > s.LimitMiB<<20 {
			return errLimit
		}
		s.Reserved += maxWireBytes
		if err = s.save(root); err != nil {
			return err
		}
		j, err = w.assignment(ctx, false)
	}
	if err != nil || j.ID == "" {
		return err
	}
	if ctx.Err() != nil || paused(root) {
		return errPaused
	}
	if err := s.reserve(time.Now(), true); err != nil {
		return err
	}
	if err := s.save(root); err != nil {
		return err
	}
	now := time.Now()
	if now.Unix() < j.Issued || now.Unix() >= j.Expires {
		return errJob
	}
	// A late job does not get a new eight-second window past its expiry.
	measurement, cancel := context.WithDeadline(ctx, time.Unix(j.Expires, 0))
	r := w.measure(measurement, j)
	cancel()
	now = time.Now()
	switch {
	case ctx.Err() != nil || paused(root) || s.quiet(now):
		err = errPaused
	case now.Unix() < r.At || now.Unix() >= j.Expires || r.Total > 8500 || now.UnixMilli()-s.Start >= day.Milliseconds():
		err = errJob
	default:
		r.ReservedKiB, r.LimitMiB = s.Reserved>>10, s.LimitMiB
		_, err = w.post(ctx, r.Type, r)
	}
	h := history{r.At, r.Status, r.Total, r.Error, err == nil}
	s.Recent = append([]history{h}, s.Recent[:min(len(s.Recent), 5)]...)
	if e := s.save(root); e != nil {
		return e
	}
	fmt.Printf("HTTP %03d · %d ms · accepted %t\n", r.Status, r.Total, h.Accepted)
	return err
}

var probeClient = client

func run(parent context.Context, root *os.Root, s *state, open func(string) error) error {
	pin := decode(coordinatorKey, ed25519.PublicKeySize)
	if pin == nil {
		return errors.New("missing approved publisher configuration")
	}
	key, device := s.identity()
	w := worker{device: device, key: key, pin: pin, client: probeClient(), customerBeta: customerBetaSupported && s.background}
	if paused(root) {
		return errPaused
	}
	ctx, cancel := context.WithCancel(parent)
	done := make(chan struct{})
	go func() {
		defer close(done)
		tick := time.NewTicker(time.Second)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
				if paused(root) {
					cancel()
					return
				}
			}
		}
	}()
	defer func() { cancel(); <-done }()
	if s.background {
		fmt.Println("ready")
	} else {
		fmt.Println("pninefive · New Delhi    |    Keep this window open. Press Ctrl+C to stop.")
	}
	expired := !s.background && s.Start > 0 && s.window(time.Now()) != nil
	if open != nil && !expired {
		fmt.Println("Checking your invitation…")
		if err := w.pair(ctx, root, s, open, os.Stdout); err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		fmt.Println("Connected. Check the pilot page for accepted readings.")
	}
	fmt.Println("Waiting for a signed assignment.")
	var delay time.Duration
	var nextMode time.Time
	waiting := false
	offerHosting := open != nil
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(delay):
		}
		now := time.Now()
		if err := s.window(now); err != nil {
			if s.background {
				return err
			}
			ongoing, err := w.reopenTrial(ctx, root, s, now)
			if err == errTrialWaiting {
				if !waiting {
					fmt.Println(errTrialWaiting)
				}
				waiting, delay = true, 5*time.Minute
				continue
			}
			if err == errExchange {
				fmt.Fprintln(os.Stderr, err)
				delay = 5 * time.Minute
				continue
			}
			if err != nil {
				return err
			}
			waiting = false
			offerHosting = offerHosting || ongoing
			nextMode = time.Time{}
		}
		if s.quiet(now) {
			delay = 30 * time.Second
			continue
		}
		if offerHosting && !now.Before(nextMode) {
			ongoing, err := w.checkHosting(ctx, root, s)
			if ongoing {
				return offerService(root)
			}
			if err != nil && nextMode.IsZero() {
				return err
			}
			if err == errStopped {
				return err
			}
			nextMode = now.Add(5 * time.Minute)
		}
		due := max(s.LastPoll+60000, s.LastCheck+300000)
		if due > now.UnixMilli() {
			delay = time.Until(time.UnixMilli(due))
			continue
		}
		err := w.step(ctx, root, s)
		if ctx.Err() != nil {
			return nil
		}
		switch err {
		case errStopped:
			s.Ended = true
			if e := s.save(root); e != nil {
				return e
			}
			return err
		case errLimit:
			if !s.background {
				return err
			}
			delay = time.Until(time.UnixMilli(s.Start).Add(day))
			continue
		case errJob, errExchange:
			fmt.Fprintln(os.Stderr, err)
		case nil:
		default:
			return err
		}
		delay = time.Until(time.UnixMilli(max(s.LastPoll+60000, s.LastCheck+300000))) + time.Duration(rand.IntN(5)+1)*time.Second
	}
}
