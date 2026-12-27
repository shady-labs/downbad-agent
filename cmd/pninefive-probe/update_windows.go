package main

import (
	"bufio"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The immutable service supervisor never executes an update as administrator.
// The child inherits the same restricted service account and service SID.
type probeProcess struct {
	job   windows.Handle
	input io.WriteCloser
	done  chan struct{}
	err   error
}

func (p *probeProcess) stop() {
	_ = p.input.Close()
	select {
	case <-p.done:
	case <-time.After(12 * time.Second):
	}
	windows.CloseHandle(p.job)
	<-p.done
}

func startProbeWorker(ctx context.Context, exe string) (*probeProcess, error) {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return nil, err
	}
	var limits windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	limits.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	_, err = windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&limits)), uint32(unsafe.Sizeof(limits)))
	if err != nil {
		windows.CloseHandle(job)
		return nil, err
	}
	cmd := exec.Command(exe, "worker")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
	in, err := cmd.StdinPipe()
	if err != nil {
		windows.CloseHandle(job)
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		in.Close()
		windows.CloseHandle(job)
		return nil, err
	}
	if err = cmd.Start(); err != nil {
		in.Close()
		out.Close()
		windows.CloseHandle(job)
		return nil, err
	}
	proc, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(cmd.Process.Pid))
	if err == nil {
		err = windows.AssignProcessToJobObject(job, proc)
		windows.CloseHandle(proc)
	}
	if err != nil {
		in.Close()
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		windows.CloseHandle(job)
		return nil, err
	}
	p := &probeProcess{job: job, input: in, done: make(chan struct{})}
	ready := make(chan bool, 1)
	go func() {
		rd := bufio.NewReader(out)
		line, prefix, e := rd.ReadLine()
		ready <- e == nil && !prefix && string(line) == "ready"
		_, _ = io.Copy(io.Discard, rd)
		p.err = cmd.Wait()
		close(p.done)
	}()
	select {
	case ok := <-ready:
		if ok {
			return p, nil
		}
	case <-ctx.Done():
	case <-time.After(20 * time.Second):
	}
	p.stop()
	return nil, errors.New("background probe failed its startup check")
}

// Do not interrupt checks for network errors. Switch only after verifying the
// signed bytes. A failed launch restores the previous executable with the
// same local identity and meter. Only a healthy child changes the active pin.
func probeChild(ctx context.Context, dataDir string) error {
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	return supervise(ctx, dataDir, exe, probeReleaseKey, fetchUpdate, 30*time.Second, 10*time.Second)
}
func supervise(ctx context.Context, dataDir, exe, pin string, get updateFetch, initial, grace time.Duration) error {
	root, e := os.OpenRoot(dataDir)
	if e != nil {
		return e
	}
	defer root.Close()
	current, e := installed(root, exe, pin)
	if e != nil {
		return e
	}
	p, e := startProbeWorker(ctx, current.exe)
	if e != nil {
		return e
	}
	defer func() {
		if p != nil {
			p.stop()
		}
	}()
	timer := time.NewTimer(time.Second * 30)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-p.done:
			return p.err
		case <-timer.C:
		}
		timer.Reset(time.Hour)
		fetchCtx, cancel := context.WithCancel(ctx)
		type prepared struct {
			build probeBuild
			err   error
		}
		result := make(chan prepared, 1)
		go func(tag string) {
			next, err := stageProbe(fetchCtx, root, tag, pin, time.Now(), get)
			result <- prepared{next, err}
		}(current.tag)
		var candidate prepared
		select {
		case <-ctx.Done():
			cancel()
			<-result
			return nil
		case <-p.done:
			cancel()
			<-result
			return p.err
		case candidate = <-result:
			cancel()
		}
		next := candidate.build
		if candidate.err != nil || next.tag == "" || !enabled(root) || ctx.Err() != nil {
			continue
		}
		select {
		case <-p.done:
			return p.err
		default:
		}
		p.stop()
		p = nil
		if ctx.Err() != nil {
			return nil
		}
		p, e = startProbeWorker(ctx, next.exe)
		if e == nil {
			// Reject an early crash before committing the new version.
			select {
			case <-ctx.Done():
				return nil
			case <-p.done:
				if p.err == nil {
					return nil
				}
				e = p.err
			case <-time.After(grace):
				e = saveUpdate(root, activeManifest, next.manifest)
			}
		}
		if e != nil {
			if p != nil {
				p.stop()
			}
			p, e = startProbeWorker(ctx, current.exe)
			if e != nil {
				return e
			}
			_ = root.Remove(next.tag + ".exe")
			continue
		}
		if current.manifest != nil {
			_ = root.Remove(current.tag + ".exe")
		}
		current = next
	}
}
