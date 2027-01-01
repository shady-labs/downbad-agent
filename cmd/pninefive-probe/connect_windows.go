package main

import (
	"os"
	"runtime"

	"golang.org/x/sys/windows"
)

const customerBetaSupported = runtime.GOARCH == "amd64"

func interactive() bool {
	var mode uint32
	return runtime.GOARCH == "amd64" && os.Getenv("SSH_CONNECTION") == "" && os.Getenv("SSH_TTY") == "" &&
		windows.GetConsoleMode(windows.Handle(os.Stdout.Fd()), &mode) == nil &&
		windows.GetConsoleMode(windows.Handle(os.Stdin.Fd()), &mode) == nil
}

func customerReviewInteractive() bool { return interactive() }

// Open a fixed pilot page through the native shell API without command arguments.
func openPairing(locator string) error {
	return openPilotPage(pairPage, locator)
}

func openCustomerReview(claim string) error {
	return openPilotPage(reviewPage, claim)
}

func openPilotPage(page, value string) error {
	if decode(value, 32) == nil {
		return errBrowser
	}
	target, err := windows.UTF16PtrFromString(page + value)
	if err != nil {
		return errBrowser
	}
	if windows.ShellExecute(0, nil, target, nil, nil, windows.SW_SHOWNORMAL) != nil {
		return errBrowser
	}
	return nil
}

// Keep a fixed, actionable message visible even when Explorer closes the console.
func showFailure(err error) {
	if !interactive() {
		return
	}
	title, _ := windows.UTF16PtrFromString("pninefive · Delhi probe stopped")
	message, _ := windows.UTF16PtrFromString(err.Error())
	windows.MessageBox(0, message, title, windows.MB_ICONERROR|windows.MB_SETFOREGROUND)
}

func headlessInteractive() bool    { return false }
func headlessPairing(string) error { return errDesktop }
