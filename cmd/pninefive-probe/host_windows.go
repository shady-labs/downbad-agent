package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

const (
	serviceName  = "PninefiveProbe"
	localService = "NT AUTHORITY\\LocalService"
	executable   = "pninefive-probe.exe"
	dataName     = "pninefive-delhi-probe"
)

func installDir() (string, error) {
	base, err := windows.KnownFolderPath(windows.FOLDERID_ProgramFiles, 0)
	if err != nil || !filepath.IsAbs(base) || !realDir(base) {
		return "", errControl
	}
	return filepath.Join(base, serviceName), nil
}

func realDir(p string) bool {
	name, err := windows.UTF16PtrFromString(p)
	if err != nil {
		return false
	}
	attr, err := windows.GetFileAttributes(name)
	return err == nil && attr&(windows.FILE_ATTRIBUTE_DIRECTORY|windows.FILE_ATTRIBUTE_REPARSE_POINT) == windows.FILE_ATTRIBUTE_DIRECTORY
}

// Create both directories with protected ACLs in one operation each. Never
// adopt or repair an existing location. Only this service gets write access
// to state. Its executable and parent directory remain admin-controlled.
func privateDir(path, sid, permissions string) error {
	access := "(A;OICI;GRGX;;;" + sid + ")"
	if permissions == "data" {
		access = "(A;;GRGWGX;;;" + sid + ")(A;OICIIO;0x1301bf;;;" + sid + ")"
	}
	sd, err := windows.SecurityDescriptorFromString("O:BAD:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)" + access)
	if err != nil {
		return err
	}
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	sa := windows.SecurityAttributes{SecurityDescriptor: sd}
	sa.Length = uint32(unsafe.Sizeof(sa))
	return windows.CreateDirectory(name, &sa)
}

func serviceToken() bool {
	token := windows.GetCurrentProcessToken()
	user, err := token.GetTokenUser()
	if err != nil || !user.User.Sid.IsWellKnown(windows.WinLocalServiceSid) {
		return false
	}
	sid, _, _, err := windows.LookupSID("", "NT SERVICE\\"+serviceName)
	if err != nil {
		return false
	}
	groups, err := token.GetTokenGroups()
	if err != nil {
		return false
	}
	for _, g := range groups.AllGroups() {
		if g.Attributes&windows.SE_GROUP_ENABLED != 0 && sid.Equals(g.Sid) {
			return true
		}
	}
	return false
}

func runChild(dir string) error {
	root, err := openStore(dir, false)
	if err != nil {
		return err
	}
	defer root.Close()
	lease, err := acquire(root)
	if err != nil {
		return err
	}
	defer lease.Close()
	s, err := load(root)
	if err != nil {
		return err
	}
	s.background = true
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { _, _ = io.Copy(io.Discard, os.Stdin); cancel() }()
	err = run(ctx, root, &s, nil)
	if err == errStopped || s.Ended {
		return nil
	}
	return err
}

type probeService struct{ dir string }

func (h probeService) Execute(_ []string, requests <-chan svc.ChangeRequest, statuses chan<- svc.Status) (bool, uint32) {
	statuses <- svc.Status{State: svc.StartPending, WaitHint: 30000}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	finished := make(chan error, 1)
	go func() { finished <- probeChild(ctx, filepath.Join(h.dir, dataName)) }()
	running := svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
	statuses <- running
	for {
		select {
		case err := <-finished:
			if err != nil {
				return false, uint32(windows.ERROR_PROCESS_ABORTED)
			}
			return false, 0
		case req, ok := <-requests:
			if !ok || req.Cmd == svc.Stop || req.Cmd == svc.Shutdown {
				statuses <- svc.Status{State: svc.StopPending, WaitHint: 20000}
				cancel()
				<-finished
				return false, 0
			}
			if req.Cmd == svc.Interrogate {
				statuses <- running
			}
		}
	}
}

func installation(m *mgr.Mgr, dir string, s state) (err error) {
	path := filepath.Join(dir, executable)
	service, err := m.CreateService(serviceName, path, mgr.Config{
		DisplayName:      "pninefive Community Probe",
		Description:      "Contributes New Delhi measurements of pninefive.xyz/health. Stop this service to stop contributions.",
		ServiceStartName: localService, SidType: windows.SERVICE_SID_TYPE_UNRESTRICTED,
		StartType: mgr.StartDisabled, ErrorControl: mgr.ErrorNormal,
	}, "service")
	if err != nil {
		return err
	}
	defer service.Close()
	created := false
	defer func() {
		if err == nil {
			return
		}
		_ = stop(service)
		_ = service.Delete()
		if created {
			_ = os.RemoveAll(dir)
		}
	}()
	sid, _, _, err := windows.LookupSID("", "NT SERVICE\\"+serviceName)
	if err != nil {
		return err
	}
	if err = privateDir(dir, sid.String(), "GRGX"); err != nil {
		return err
	}
	created = true
	// Allow modify on descendants without giving the service delete access
	// on the data directory itself.
	if err = privateDir(filepath.Join(dir, dataName), sid.String(), "data"); err != nil {
		return err
	}
	if err = copySelf(path); err != nil {
		return err
	}
	if err = seedService(dir, s); err != nil {
		return err
	}
	if err = service.SetRecoveryActions([]mgr.RecoveryAction{
		{Type: mgr.ServiceRestart, Delay: time.Minute},
		{Type: mgr.ServiceRestart, Delay: 5 * time.Minute},
		{Type: mgr.NoAction},
	}, 86400); err != nil {
		return err
	}
	return start(service)
}

func copySelf(path string) error {
	src, err := os.Executable()
	if err != nil {
		return err
	}
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	dst, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, err = io.Copy(dst, f)
	return errors.Join(err, dst.Sync(), dst.Close())
}

func seedService(dir string, s state) error {
	root, err := openStore(dir, false)
	if err != nil {
		return err
	}
	defer root.Close()
	s.Approval = nil
	s.background = true
	return s.save(root)
}

func setStart(s *mgr.Service, mode uint32) error {
	return windows.ChangeServiceConfig(s.Handle, windows.SERVICE_NO_CHANGE, mode, windows.SERVICE_NO_CHANGE, nil, nil, nil, nil, nil, nil, nil)
}
func waitFor(s *mgr.Service, target svc.State) error {
	deadline := time.Now().Add(25 * time.Second)
	for time.Now().Before(deadline) {
		status, err := s.Query()
		if err != nil {
			return err
		}
		if status.State == target {
			return nil
		}
		time.Sleep(150 * time.Millisecond)
	}
	return errControl
}
func stop(s *mgr.Service) error {
	if err := setStart(s, mgr.StartDisabled); err != nil {
		return err
	}
	_, err := s.Control(svc.Stop)
	if err != nil && !errors.Is(err, windows.ERROR_SERVICE_NOT_ACTIVE) {
		return err
	}
	return waitFor(s, svc.Stopped)
}
func start(s *mgr.Service) error {
	if err := setStart(s, mgr.StartAutomatic); err != nil {
		return err
	}
	if err := s.Start(); err != nil && !errors.Is(err, windows.ERROR_SERVICE_ALREADY_RUNNING) {
		return err
	}
	return waitFor(s, svc.Running)
}

func configure(action string) error {
	if !elevated() {
		return errControl
	}
	dir, err := installDir()
	if err != nil {
		return err
	}
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	if action == "install" {
		// Same user, elevated. Do not read a path from the command line or
		// update any user-writable file from this privileged process.
		base, err := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0)
		if err != nil {
			return errInstall
		}
		root, err := openStore(base, false)
		if err != nil {
			return errInstall
		}
		defer root.Close()
		s, err := load(root)
		if err != nil || paused(root) || validateApproval(s, time.Now()) != nil {
			return errInstall
		}
		return installation(m, dir, s)
	}
	service, err := m.OpenService(serviceName)
	if err != nil {
		return err
	}
	defer service.Close()
	c, err := service.Config()
	if err != nil {
		return err
	}
	argv, err := windows.DecomposeCommandLine(c.BinaryPathName)
	if err != nil || len(argv) != 2 || !strings.EqualFold(argv[0], filepath.Join(dir, executable)) || argv[1] != "service" || !strings.EqualFold(c.ServiceStartName, localService) {
		return errControl
	}
	switch action {
	case "pause":
		return stop(service)
	case "resume":
		if !realDir(dir) || !realDir(filepath.Join(dir, dataName)) {
			return errControl
		}
		return start(service)
	case "remove":
		if err := stop(service); err != nil {
			return err
		}
		if !realDir(dir) {
			return errControl
		}
		if err := service.Delete(); err != nil {
			return err
		}
		return os.RemoveAll(dir)
	case "updates-on", "updates-off":
		if !realDir(dir) || !realDir(filepath.Join(dir, dataName)) {
			return errControl
		}
		root, err := openStore(dir, false)
		if err != nil {
			return err
		}
		defer root.Close()
		if action == "updates-on" {
			if err := root.Remove("updates-disabled"); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
			return nil
		}
		f, err := root.OpenFile("updates-disabled", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if errors.Is(err, os.ErrExist) {
			return nil
		}
		if err != nil {
			return err
		}
		return f.Close()
	}
	return errControl
}

func serviceStatus() (exists, running bool, err error) {
	scm, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return false, false, err
	}
	defer windows.CloseServiceHandle(scm)
	name, _ := windows.UTF16PtrFromString(serviceName)
	handle, err := windows.OpenService(scm, name, windows.SERVICE_QUERY_STATUS)
	if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		return false, false, nil
	}
	if err != nil {
		return false, false, err
	}
	defer windows.CloseServiceHandle(handle)
	s, err := (&mgr.Service{Name: serviceName, Handle: handle}).Query()
	return true, s.State == svc.Running, err
}

func hostCommand(args []string) (bool, error) {
	if len(args) == 1 {
		switch args[0] {
		case "review-customer-scope":
			return false, nil // handled in the original unprivileged user profile
		case "service", "worker":
			if !serviceToken() {
				return true, errControl
			}
			dir, err := installDir()
			if err != nil {
				return true, err
			}
			if args[0] == "service" {
				return true, svc.Run(serviceName, probeService{dir})
			}
			return true, runChild(dir)
		case "install":
			return true, configure("install")
		}
	}
	exists, running, err := serviceStatus()
	if err != nil {
		return true, errControl
	}
	if !exists {
		return false, nil
	}
	var action string
	switch len(args) {
	case 0:
		if !interactive() {
			return true, errDesktop
		}
		action = manageChoice(running)
		if action == "" {
			return true, nil
		}
	case 1:
		action = args[0]
	default:
		return true, errControl
	}
	switch action {
	case "pause", "resume", "remove", "updates-on", "updates-off":
		if elevated() {
			return true, configure(action)
		}
		if err := elevate(action); err != nil {
			return true, errControl
		}
		if len(args) == 0 {
			msg := "Change saved. Open the downloaded probe again to manage it."
			if action == "remove" {
				msg = "Background probe removed. Delete the pairing on the pilot page too."
			}
			dialog("pninefive", msg, windows.MB_OK)
		}
		return true, nil
	case "status":
		fmt.Printf("Community probe installed · running %t\n", running)
		return true, nil
	}
	return true, errControl
}
