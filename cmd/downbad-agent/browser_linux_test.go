package main

import "testing"

func TestNoLinuxDesktop(t *testing.T) {
	t.Setenv("DISPLAY", "")
	t.Setenv("WAYLAND_DISPLAY", "")
	if openBrowser("http://127.0.0.1/") == nil {
		t.Fatal("headless launch should request a manual link")
	}
	t.Setenv("DISPLAY", ":1")
	t.Setenv("SSH_CONNECTION", "fixture")
	if openBrowser("http://127.0.0.1/") == nil {
		t.Fatal("remote sessions should use manual approval")
	}
}
