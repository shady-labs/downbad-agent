//go:build darwin || linux

package main

import "os"

func interactive() bool        { return false }
func openPairing(string) error { return errDesktop }
func showFailure(error)        {}

func hostCommand([]string) (bool, error) { return false, nil }
func offerService(*os.Root) error        { return errDesktop }
