//go:build darwin || linux

package main

import (
	"os"
	"syscall"
)

func lock(f *os.File) error       { return syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) }
func configBase() (string, error) { return os.UserConfigDir() }
func elevated() bool              { return os.Geteuid() == 0 }
func restricted(info os.FileInfo) bool {
	stat, ok := info.Sys().(*syscall.Stat_t)
	return ok && int(stat.Uid) == os.Geteuid() && info.Mode().Perm()&0077 == 0
}

// The local Unix identity is a private file restricted to its owner.
func protect(b []byte, _ bool) ([]byte, error) { return b, nil }

func seal(b []byte, _ bool) ([]byte, error) { return protect(b, true) }
