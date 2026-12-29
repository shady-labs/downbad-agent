package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// Exercise real process startup, replacement, stdin shutdown, failed candidate
// recovery and restart from the pinned cache on a disposable Windows machine.
func TestWindowsUpdateSwap(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and launches a replacement Windows process")
	}
	dir := t.TempDir()
	build := func(label string) string {
		src := filepath.Join(dir, label+".go")
		exe := filepath.Join(dir, label+".exe")
		code := `package main
 import("fmt";"io";"os")
 func main(){
 if len(os.Args)!=2||os.Args[1]!="worker"{os.Exit(2)}
 f,e:=os.OpenFile(os.Getenv("P95_UPDATE_FIXTURE"),os.O_APPEND|os.O_CREATE|os.O_WRONLY,0600)
 if e!=nil{os.Exit(3)}
 fmt.Fprintln(f,"` + label + `");f.Close()
 fmt.Println("ready")
 io.Copy(io.Discard,os.Stdin)
 }`
		if e := os.WriteFile(src, []byte(code), 0600); e != nil {
			t.Fatal(e)
		}
		if b, e := exec.Command("go", "build", "-o", exe, src).CombinedOutput(); e != nil {
			t.Fatalf("%s %v", b, e)
		}
		return exe
	}
	baseline := build("old")
	newer, e := os.ReadFile(build("new"))
	if e != nil {
		t.Fatal(e)
	}
	for _, bad := range []bool{false, true} {
		data := t.TempDir()
		records := filepath.Join(data, "records")
		t.Setenv("P95_UPDATE_FIXTURE", records)
		body, want := newer, "old\nnew\n"
		if bad {
			body, want = []byte("not executable"), "old\nold\n"
		}
		key, get := updateFixture(t, body)
		ctx, cancel := context.WithTimeout(t.Context(), 40*time.Second)
		done := make(chan error, 1)
		go func() { done <- supervise(ctx, data, baseline, key, get, time.Millisecond, 100*time.Millisecond) }()
		for {
			b, _ := os.ReadFile(records)
			if string(b) == want {
				break
			}
			select {
			case e := <-done:
				cancel()
				t.Fatalf("premature exit %v (%q)", e, b)
			case <-time.After(100 * time.Millisecond):
			}
		}
		time.Sleep(500 * time.Millisecond)
		cancel()
		if e := <-done; e != nil {
			t.Fatal(e)
		}
		root, e := os.OpenRoot(data)
		if e != nil {
			t.Fatal(e)
		}
		selected, e := installed(root, baseline, key)
		root.Close()
		if e != nil || (selected.exe == baseline) != bad {
			t.Fatalf("activation failed %v %v", selected, e)
		}
	}
}
