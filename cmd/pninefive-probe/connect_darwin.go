package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"time"

	"golang.org/x/sys/unix"
)

const customerBetaSupported = runtime.GOARCH == "amd64" || runtime.GOARCH == "arm64"

func headlessInteractive() bool {
	if !customerBetaSupported {
		return false
	}
	_, inputErr := unix.IoctlGetTermios(int(os.Stdin.Fd()), unix.TIOCGETA)
	_, outputErr := unix.IoctlGetTermios(int(os.Stdout.Fd()), unix.TIOCGETA)
	return inputErr == nil && outputErr == nil
}

func interactive() bool {
	return headlessInteractive() && os.Getenv("SSH_CONNECTION") == "" && os.Getenv("SSH_TTY") == ""
}

func customerReviewInteractive() bool {
	if !headlessInteractive() {
		return false
	}
	in, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	out, err := os.Stdout.Stat()
	return err == nil && os.SameFile(in, out)
}

func openPairing(locator string) error {
	if !interactive() || decode(locator, 32) == nil {
		return errDesktop
	}
	// Pairing exposes only a public lookup value and requires confirmation in the browser.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, "/usr/bin/open", pairPage+locator).Run()
}

func headlessPairing(locator string) error {
	if !headlessInteractive() || decode(locator, 32) == nil {
		return errDesktop
	}
	_, err := fmt.Fprintf(os.Stdout, "Open this address in the trusted browser where you accepted the invitation. Compare the code before confirming.\n%s%s\n", pairPage, locator)
	return err
}

func openCustomerReview(claim string) error {
	if !customerReviewInteractive() {
		return errDesktop
	}
	// The claim itself grants short-lived review access. Never send it to open(1) or a shell.
	return writeCustomerReviewLink(os.Stdout, claim)
}

func showFailure(error) {}
