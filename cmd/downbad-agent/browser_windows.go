package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

func terminal(f *os.File) bool {
	var mode uint32
	return windows.GetConsoleMode(windows.Handle(f.Fd()), &mode) == nil
}

func desktopAvailable() bool {
	return os.Getenv("SSH_CONNECTION") == "" && os.Getenv("SSH_TTY") == ""
}

func openBrowser(link string) error {
	target, err := windows.UTF16PtrFromString(link)
	if err != nil {
		return err
	}
	return windows.ShellExecute(0, nil, target, nil, nil, windows.SW_SHOWNORMAL)
}

var readInput = windows.NewLazySystemDLL("kernel32.dll").NewProc("ReadConsoleInputW")

// Console INPUT_RECORD is 20 bytes. Only interpret KEY_EVENT records and
// only while the interactive enrollment console is waiting for approval.
type inputRecord struct {
	kind                    uint16
	_                       uint16
	down                    int32
	repeat, key, scan, char uint16
	modifiers               uint32
}

func copyRequested() bool {
	h := windows.Handle(os.Stdin.Fd())
	var pending uint32
	if windows.GetNumberOfConsoleInputEvents(h, &pending) != nil || pending == 0 {
		return false
	}
	var records [32]inputRecord
	var n uint32
	ok, _, _ := readInput.Call(uintptr(h), uintptr(unsafe.Pointer(&records[0])), uintptr(min(pending, 32)), uintptr(unsafe.Pointer(&n)))
	if ok == 0 {
		return false
	}
	for _, r := range records[:n] {
		// Ignore held keys, modifier combinations, mouse and focus events.
		if r.kind == 1 && r.down != 0 && r.repeat == 1 && r.modifiers&0x0f == 0 && (r.char == 'c' || r.char == 'C') {
			return true
		}
	}
	return false
}

func copyCode(code string) error {
	dir, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	// Pipe the exact eight ASCII characters. Never pass the code as an argument.
	cmd := exec.CommandContext(ctx, filepath.Join(dir, "clip.exe"))
	cmd.Stdin = strings.NewReader(code)
	return cmd.Run()
}
