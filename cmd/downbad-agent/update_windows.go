package main

import (
	"bytes"
	"encoding/csv"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
)

const desktopKind = "windows"

func makeUpdateDir(dir string) error {
	sid, _, _, err := windows.LookupSID("", `NT SERVICE\`+serviceName)
	if err != nil {
		return err
	}
	return createServiceDirectory(dir, sid)
}

func checkDesktopRoot(dir string) error {
	invalid := errors.New("use an elevated terminal and an administrator-owned DownBadAgent installation")
	if !windows.GetCurrentProcessToken().IsElevated() {
		return invalid
	}
	ptr, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return invalid
	}
	attr, err := windows.GetFileAttributes(ptr)
	if err != nil || attr&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 || attr&windows.FILE_ATTRIBUTE_DIRECTORY == 0 {
		return invalid
	}
	sd, err := windows.GetNamedSecurityInfo(dir, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return invalid
	}
	admin := func(sid *windows.SID) bool {
		return sid != nil && (sid.IsWellKnown(windows.WinBuiltinAdministratorsSid) || sid.IsWellKnown(windows.WinLocalSystemSid))
	}
	owner, _, err := sd.Owner()
	if err != nil || !admin(owner) {
		return invalid
	}
	acl, _, err := sd.DACL()
	if err != nil || acl == nil {
		return invalid
	}
	for i := uint32(0); i < uint32(acl.AceCount); i++ {
		var a *windows.ACCESS_ALLOWED_ACE
		if windows.GetAce(acl, i, &a) != nil || a.Header.AceType != windows.ACCESS_ALLOWED_ACE_TYPE {
			return invalid
		}
		if !admin((*windows.SID)(unsafe.Pointer(&a.SidStart))) && uint32(a.Mask) & ^uint32(windows.FILE_GENERIC_READ|windows.FILE_GENERIC_EXECUTE|windows.GENERIC_READ|windows.GENERIC_EXECUTE) != 0 {
			return invalid
		}
	}
	return nil
}

func lockUpdates(path string) (func(), error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0600)
	if err != nil {
		return nil, err
	}
	if err = windows.LockFileEx(windows.Handle(f.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &windows.Overlapped{}); err != nil {
		f.Close()
		return nil, err
	}
	return func() { f.Close() }, nil
}
func updateStop(dir string) error {
	m, err := connectManager()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	service, err := openService(m, dir)
	if err != nil {
		return err
	}
	defer service.Close()
	status, err := service.Query()
	if err != nil {
		return err
	}
	if status.State == svc.Stopped {
		return nil
	}
	if status.State != svc.StopPending {
		if _, err = service.Control(svc.Stop); err != nil && !errors.Is(err, windows.ERROR_SERVICE_NOT_ACTIVE) {
			return err
		}
	}
	return waitService(service, svc.Stopped, 0)
}
func runScheduler(args ...string) error {
	sys, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	return exec.Command(filepath.Join(sys, "schtasks.exe"), args...).Run()
}

const updateTask = "DownBadAgentUpdates"

func scheduleUpdate(_ updateHost, path string) error {
	if strings.ContainsAny(path, "\r\n%\"") {
		return errors.New("invalid task path")
	}
	return runScheduler("/Create", "/F", "/TN", updateTask, "/SC", "MINUTE", "/MO", "5", "/RU", "SYSTEM", "/TR", `"`+path+`" updates run`)
}
func unscheduleUpdate(_ updateHost) error {
	err := runScheduler("/Delete", "/TN", updateTask, "/F")
	if err == nil {
		return nil
	}
	// A user may already have removed the task. Only treat removal as
	// successful if a separate complete listing confirms its absence.
	sys, e := windows.GetSystemDirectory()
	if e != nil {
		return err
	}
	out, e := exec.Command(filepath.Join(sys, "schtasks.exe"), "/Query", "/FO", "CSV", "/NH").Output()
	if e != nil {
		return err
	}
	rows, e := csv.NewReader(bytes.NewReader(out)).ReadAll()
	if e != nil || len(rows) == 0 {
		return err
	}
	for _, row := range rows {
		if len(row) < 1 || strings.EqualFold(strings.TrimPrefix(row[0], `\`), updateTask) {
			return err
		}
	}
	return nil
}
