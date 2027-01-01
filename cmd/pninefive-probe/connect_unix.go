//go:build darwin

package main

import "os"

func interactive() bool        { return false }
func openPairing(string) error { return errDesktop }
func showFailure(error)        {}

func hostCommand([]string) (bool, error) { return false, nil }
func offerService(*os.Root) error        { return errDesktop }

func headlessInteractive() bool    { return false }
func headlessPairing(string) error { return errDesktop }

const customerBetaSupported = false

func openCustomerReview(string) error { return errDesktop }
