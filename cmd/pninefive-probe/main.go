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

var usage = errors.New("usage: pninefive-probe init | run | status | pause | resume | quiet START_HOUR END_HOUR | quiet off | limit MIB | remove")

func main() {
	if elevated() {
		fmt.Fprintln(os.Stderr, "Use a regular account without administrator privileges.")
		os.Exit(1)
	}
	base, err := configBase()
	if err != nil {
		fmt.Fprintln(os.Stderr, errLocal)
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := command(ctx, base, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func command(ctx context.Context, base string, args []string) error {
	if len(args) == 0 || len(args) > 1 && args[0] != "quiet" && args[0] != "limit" {
		return usage
	}
	action := args[0]
	root, err := openStore(base, action == "init")
	if err != nil {
		return err
	}
	defer root.Close()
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
	case "init":
		s, err := initialize(root)
		if err != nil {
			return err
		}
		_, id := s.identity()
		fmt.Println("pninefive Delhi · public device ID")
		fmt.Println(id)
		fmt.Println("Share only this ID privately with the coordinator. After browser approval, use run.")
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
		pin := decode(coordinatorKey, ed25519.PublicKeySize)
		if pin == nil {
			return errors.New("missing approved publisher configuration")
		}
		key, device := s.identity()
		return run(ctx, root, &s, worker{device, key, pin, client()})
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
	j, err := w.assignment(ctx)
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
		_, err = w.post(ctx, "result", r)
	}
	h := history{r.At, r.Status, r.Total, r.Error, err == nil}
	s.Recent = append([]history{h}, s.Recent[:min(len(s.Recent), 5)]...)
	if e := s.save(root); e != nil {
		return e
	}
	fmt.Printf("HTTP %03d · %d ms · accepted %t\n", r.Status, r.Total, h.Accepted)
	return err
}

func run(parent context.Context, root *os.Root, s *state, w worker) error {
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
	fmt.Println("pninefive Delhi · foreground only · Ctrl+C to stop. Waiting for a signed assignment.")
	var delay time.Duration
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(delay):
		}
		now := time.Now()
		if s.Ended || now.UnixMilli() < max(s.LastPoll, s.LastCheck) || s.Start > 0 && now.Sub(time.UnixMilli(s.Start)) >= day {
			return errEnded
		}
		if s.quiet(now) {
			delay = 30 * time.Second
			continue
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
		case errJob, errExchange:
			fmt.Fprintln(os.Stderr, err)
		case nil:
		default:
			return err
		}
		delay = time.Until(time.UnixMilli(max(s.LastPoll+60000, s.LastCheck+300000))) + time.Duration(rand.IntN(5)+1)*time.Second
	}
}
