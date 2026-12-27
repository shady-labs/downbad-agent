package main

import (
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

func lock(f *os.File) error {
	return windows.LockFileEx(windows.Handle(f.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &windows.Overlapped{})
}
func configBase() (string, error)      { return os.UserCacheDir() } // per-user LocalAppData, never roaming
func elevated() bool                   { return windows.GetCurrentProcessToken().IsElevated() }
func restricted(info os.FileInfo) bool { return info.Mode()&os.ModeSymlink == 0 }

// Bind the entire local record to the signed-in Windows user via DPAPI.
func protect(b []byte, seal bool) ([]byte, error) {
	return crypt(b, seal, windows.CRYPTPROTECT_UI_FORBIDDEN)
}

func seal(b []byte, service bool) ([]byte, error) {
	flags := uint32(windows.CRYPTPROTECT_UI_FORBIDDEN)
	if service {
		flags |= windows.CRYPTPROTECT_LOCAL_MACHINE
	}
	return crypt(b, true, flags)
}

func crypt(b []byte, seal bool, flags uint32) ([]byte, error) {
	if len(b) == 0 {
		return nil, errLocal
	}
	in := windows.DataBlob{Size: uint32(len(b)), Data: &b[0]}
	var out windows.DataBlob
	var err error
	if seal {
		err = windows.CryptProtectData(&in, nil, nil, 0, nil, flags, &out)
	} else {
		err = windows.CryptUnprotectData(&in, nil, nil, 0, nil, flags, &out)
	}
	if err != nil {
		return nil, errLocal
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	data := unsafe.Slice(out.Data, out.Size)
	defer clear(data)
	return append([]byte(nil), data...), nil
}
