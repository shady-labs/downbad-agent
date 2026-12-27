package main

import (
	"os"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

func dialog(title, msg string, flags uint32) int32 {
	heading, _ := windows.UTF16PtrFromString(title)
	text, _ := windows.UTF16PtrFromString(msg)
	choice, _ := windows.MessageBox(0, text, heading, flags|windows.MB_SETFOREGROUND)
	return choice
}

const yes = 6
const no = 7

func manageChoice(running bool) string {
	action := "resume"
	if running {
		action = "pause"
	}
	answer := dialog("Manage background probe", "Yes — "+action+" hosting\nNo — uninstall the probe\nCancel — keep current settings", windows.MB_YESNOCANCEL|windows.MB_DEFBUTTON3)
	switch answer {
	case yes:
		return action
	case no:
		if dialog("Remove background probe?", "Stop the service and remove local probe data? You can also delete your records on the pilot page.", windows.MB_YESNO|windows.MB_DEFBUTTON2) == yes {
			return "remove"
		}
	}
	return ""
}

func offerService(root *os.Root) error {
	if !interactive() {
		return errDesktop
	}
	if dialog("Install background probe?", "Run the pninefive community probe at startup, including while signed out? It checks pninefive.xyz/health and installs signed probe updates. Reopen this download anytime to pause or uninstall.\n\nChoose Yes, then approve Windows with this same account. Choose No to stop.", windows.MB_YESNO|windows.MB_DEFBUTTON2) != yes {
		return nil
	}
	if paused(root) {
		return errPaused
	}
	if err := elevate("install"); err != nil {
		return errInstall
	}
	// Only this unelevated process may remove the original user's record.
	if err := remove(root); err != nil {
		return err
	}
	dialog("Background probe installed", "Check your first reading in the browser. Reopen this download to pause, resume or uninstall.", windows.MB_OK)
	return nil
}

// ShellExecuteEx with the runas verb keeps the Windows approval prompt,
// returns a process handle, and avoids shell parsing entirely.
type shellExecuteInfo struct {
	Size, Mask                        uint32
	Window                            windows.Handle
	Verb, File, Parameters, Directory *uint16
	Show                              int32
	Instance                          windows.Handle
	IDList                            uintptr
	Class                             *uint16
	Key                               windows.Handle
	Hotkey                            uint32
	Icon, Process                     windows.Handle
}

func elevate(action string) error {
	switch action {
	case "install", "pause", "resume", "remove", "updates-on", "updates-off":
	default:
		return errControl
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	dir, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	info := shellExecuteInfo{Mask: 0x40 | 0x100, Show: windows.SW_HIDE} // NOCLOSEPROCESS, NOASYNC
	info.Size = uint32(unsafe.Sizeof(info))
	info.File, err = windows.UTF16PtrFromString(exe)
	if err != nil {
		return err
	}
	info.Verb, _ = windows.UTF16PtrFromString("runas")
	info.Parameters, _ = windows.UTF16PtrFromString(action)
	info.Directory, _ = windows.UTF16PtrFromString(dir)
	shell := windows.NewLazySystemDLL("shell32.dll").NewProc("ShellExecuteExW")
	ok, _, _ := shell.Call(uintptr(unsafe.Pointer(&info)))
	if ok == 0 || info.Process == 0 {
		return errControl
	}
	defer windows.CloseHandle(info.Process)
	result, err := windows.WaitForSingleObject(info.Process, windows.INFINITE)
	if err != nil || result != windows.WAIT_OBJECT_0 {
		return errControl
	}
	var code uint32
	if windows.GetExitCodeProcess(info.Process, &code) != nil || code != 0 {
		return errControl
	}
	return nil
}
