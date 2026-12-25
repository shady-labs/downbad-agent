package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/shady-labs/downbad-agent/internal/agentrelease"
)

func put(t *testing.T, dir, name, body string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}
func get(t *testing.T, dir, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
func host(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestOfflineUpdate(t *testing.T) {
	dir, from := host(t), host(t)
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	const tag = "v2.0.1"
	var sums strings.Builder
	for _, name := range agentrelease.Files() {
		put(t, from, name, name)
		fmt.Fprintf(&sums, "%x  %s\n", sha256.Sum256([]byte(name)), name)
	}
	put(t, from, "SHA256SUMS", sums.String())
	signature := agentrelease.Sign(key, tag, []byte(sums.String()))
	put(t, from, "SHA256SUMS.sig", signature)
	args := []string{"verify", "-from", from, "-key", base64.StdEncoding.EncodeToString(pub), "-version", tag}
	if err := run(args); err != nil {
		t.Fatal(err)
	}
	for _, name := range agentrelease.Files() {
		put(t, from, name, "corrupt")
		if run(args) == nil {
			t.Fatal("accepted modified", name)
		}
		put(t, from, name, name)
	}
	binary := installedName()
	path := put(t, dir, binary, "original")
	if err := os.Chmod(path, 0700); err != nil {
		t.Fatal(err)
	}
	put(t, dir, "agent.json", "preserved")
	args[0] = "update"
	args = append(args, "-dir", dir)
	if run(args) == nil {
		t.Fatal("updated without stop confirmation")
	}
	args = append(args, "-stopped")
	reject := func() {
		t.Helper()
		if run(args) == nil || get(t, dir, binary) != "original" {
			t.Fatal("invalid update modified active binary")
		}
	}
	args[6] = "v2.0.2"
	reject()
	args[6] = tag
	put(t, from, "SHA256SUMS.sig", "corrupt")
	reject()
	put(t, from, "SHA256SUMS.sig", signature)
	put(t, from, "SHA256SUMS", sums.String()+" ")
	reject()
	put(t, from, "SHA256SUMS", sums.String())
	name := agentrelease.Binary(runtime.GOOS, runtime.GOARCH)
	put(t, from, name, "bad")
	reject()
	put(t, from, name, name)
	if err := withLock(dir, func() error { reject(); return nil }); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := run(args); err != nil || get(t, dir, binary) != name {
			t.Fatal("update failed", err)
		}
	}
	rollback := []string{"rollback", "-dir", dir, "-stopped"}
	for i := 0; i < 2; i++ {
		if err := run(rollback); err != nil || get(t, dir, binary) != "original" || get(t, dir, "agent.json") != "preserved" {
			t.Fatal("rollback failed", err)
		}
	}
	put(t, dir, binary+".previous", strings.Repeat("x", 512))
	if run(rollback) == nil || get(t, dir, binary) != "original" {
		t.Fatal("restored corrupt backup")
	}
}

const samplePlan = `{"version":1,"server":"one","revision":1,"checks":[{"ref":"cache","protocol":"tcp"}],"docker":false}`
const local = `{"server":"one","targets":{"cache":"tcp://127.0.0.1:3333"},"docker":true}`

func TestOfflinePlan(t *testing.T) {
	dir := host(t)
	put(t, dir, "bindings.json", local)
	legacy := "# local\nold http://localhost\n"
	put(t, dir, "checks", legacy)
	path := put(t, dir, "plan.json", samplePlan)
	args := []string{"apply", "-dir", dir, "-plan", path}
	for i := 0; i < 2; i++ {
		if err := run(args); err != nil {
			t.Fatal(err)
		}
	}
	applied := get(t, dir, "checks")
	if !strings.Contains(applied, legacy+"cache tcp://127.0.0.1:3333\n") {
		t.Fatal("legacy lost or duplicate check")
	}
	reject := func(plan string) {
		t.Helper()
		put(t, dir, "plan.json", plan)
		err := run(args)
		if err == nil || strings.Contains(err.Error(), "127.0.0.1") || get(t, dir, "checks") != applied {
			t.Fatal("rejected plan changed checks or exposed local data")
		}
	}
	v2 := strings.Replace(samplePlan, `"revision":1`, `"revision":2`, 1)
	for _, pair := range [][2]string{{"one", "two"}, {"cache", "unknown"}, {"tcp", "http"}, {"tcp", "udp"}, {"cache", "a.b"}, {`"version":1`, `"version":2`}, {`"version":1`, `"version":2,"version":1`}, {`"checks"`, `"target":"secret","checks"`}, {`"revision":2`, `"revision":0`}} {
		reject(strings.Replace(v2, pair[0], pair[1], 1))
	}
	for _, target := range []string{"tcp://example.com:1", "http://8.8.8.8", "tcp://user@localhost:1", "tcp://localhost", "tcp://localhost:9?secret", "tcp://localhost:3\nother http://localhost"} {
		put(t, dir, "bindings.json", strings.Replace(local, "tcp://127.0.0.1:3333", target, 1))
		reject(v2)
	}
	put(t, dir, "bindings.json", strings.Replace(local, "3333", "4444", 1))
	reject(samplePlan)
	put(t, dir, "plan.json", v2)
	if err := run(args); err != nil {
		t.Fatal(err)
	}
	applied = get(t, dir, "checks")
	if !strings.Contains(applied, ":4444") {
		t.Fatal("update ignored")
	}
	reject(samplePlan)
	// Roll back the local target with a new revision, never a stale plan.
	put(t, dir, "bindings.json", local)
	put(t, dir, "plan.json", strings.Replace(v2, `"revision":2`, `"revision":3`, 1))
	if err := run(args); err != nil || !strings.Contains(get(t, dir, "checks"), ":3333") {
		t.Fatal("failed rollback", err)
	}
}

func TestDockerPrerequisites(t *testing.T) {
	dir := host(t)
	path := put(t, dir, "plan.json", strings.Replace(samplePlan, "false", "true", 1))
	args := []string{"apply", "-dir", dir, "-plan", path}
	put(t, dir, "bindings.json", local)
	if run(args) == nil {
		t.Fatal("accepted missing snapshot")
	}
	put(t, dir, "bindings.json", strings.Replace(local, "true", "false", 1))
	snapshot := put(t, dir, "docker", "cache\trunning\tUp\n")
	if run(args) == nil {
		t.Fatal("accepted missing permission")
	}
	put(t, dir, "bindings.json", local)
	stale := time.Now().Add(-3 * time.Minute)
	if err := os.Chtimes(snapshot, stale, stale); err != nil {
		t.Fatal(err)
	}
	if run(args) == nil {
		t.Fatal("accepted stale snapshot")
	}
	current := time.Now().Add(-time.Second)
	if err := os.Chtimes(snapshot, current, current); err != nil {
		t.Fatal(err)
	}
	if err := run(args); (err == nil) != (runtime.GOOS != "windows") {
		t.Fatal("unexpected Docker support", err)
	}
}
