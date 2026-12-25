// Command agentctl performs offline, explicit maintenance on an enrolled host.
// It never claims credentials, starts a reporter, or sends a plan to a server.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"

	"github.com/shady-labs/downbad-agent/internal/agentrelease"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("Verified. No reporter started and no enrollment changed.")
}

func run(args []string) error {
	usage := errors.New("usage: agentctl apply | verify | update | rollback [options]")
	if len(args) == 0 {
		return usage
	}
	fs := flag.NewFlagSet("agentctl "+args[0], flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	dir := fs.String("dir", "", "protected agent directory")
	plan := fs.String("plan", "", "host plan")
	mount := fs.Bool("docker-mount", false, "Linux UID 65534 reads checks through a private bind mount")
	tag := fs.String("version", "", "pinned vX.Y.Z")
	key := fs.String("key", "", "trusted public key (base64)")
	from := fs.String("from", "", "staging directory")
	stopped := fs.Bool("stopped", false, "confirm service is stopped")
	if err := fs.Parse(args[1:]); err != nil || fs.NArg() != 0 {
		return usage
	}
	switch args[0] {
	case "verify", "update":
		if *from == "" || *tag == "" || *key == "" {
			return errors.New("provide -from, -version and -key")
		}
		m, err := readManifest(*from, *key, *tag)
		if err != nil {
			return err
		}
		if args[0] == "verify" {
			for _, name := range agentrelease.Files() {
				if _, err := verified(*from, m, name); err != nil {
					return err
				}
			}
			return nil
		}
		binary, err := verified(*from, m, agentrelease.Binary(runtime.GOOS, runtime.GOARCH))
		if err != nil {
			return err
		}
		return withLock(*dir, func() error { return replaceBinary(*dir, *stopped, binary) })
	case "rollback":
		return withLock(*dir, func() error { return replaceBinary(*dir, *stopped, nil) })
	case "apply":
		if *plan == "" {
			return errors.New("provide -plan")
		}
		return withLock(*dir, func() error { return apply(*dir, *plan, *mount) })
	default:
		return usage
	}
}

func withLock(dir string, fn func() error) error {
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || (runtime.GOOS != "windows" && info.Mode().Perm()&0022 != 0) {
		return errors.New("provide a protected -dir")
	}
	lock := filepath.Join(dir, ".agentctl.lock")
	f, err := os.OpenFile(lock, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return errors.New("maintenance already in progress or directory not writable")
	}
	f.Close()
	defer os.Remove(lock)
	return fn()
}

func readFile(path string, limit int64) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, errors.New("expected a bounded regular file")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || int64(len(data)) > limit {
		return nil, errors.New("cannot read file")
	}
	return data, nil
}

// Stage on the same volume. Never remove the active file to make room.
func replace(path string, data []byte, mode os.FileMode) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".agentctl-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if err == nil {
		err = f.Chmod(mode)
	}
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
