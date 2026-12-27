//go:build darwin || linux

package main

func interactive() bool        { return false }
func openPairing(string) error { return errDesktop }
func showFailure(error)        {}
