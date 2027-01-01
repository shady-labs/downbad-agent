package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"

	"golang.org/x/sys/unix"
)

func terminal(fd uintptr) bool {
	_, err := unix.IoctlGetTermios(int(fd), unix.TCGETS)
	return err == nil
}

func headlessInteractive() bool {
	return (runtime.GOARCH == "amd64" || runtime.GOARCH == "arm64") &&
		terminal(os.Stdin.Fd()) && terminal(os.Stdout.Fd())
}

func interactive() bool {
	return headlessInteractive() && os.Getenv("SSH_CONNECTION") == "" && os.Getenv("SSH_TTY") == ""
}

const customerBetaSupported = false

func openCustomerReview(string) error { return errDesktop }

func openPairing(locator string) error {
	if !interactive() || decode(locator, 32) == nil {
		return errDesktop
	}
	// Pass the fixed HTTPS URL as one argument, without a shell or BROWSER command.
	return exec.Command("xdg-open", pairPage+locator).Run()
}

func writePairingLink(out io.Writer, locator string) error {
	if decode(locator, 32) == nil {
		return errBrowser
	}
	_, err := fmt.Fprintln(out, "Open this address in the trusted browser where you accepted the invitation.\nCompare the code with this SSH terminal before confirming the Linux computer.\nKeep the address private; do not put it in logs or messages.\n"+pairPage+locator)
	return err
}

func headlessPairing(locator string) error {
	if !headlessInteractive() {
		return errDesktop
	}
	return writePairingLink(os.Stdout, locator)
}

func showFailure(error) {}
