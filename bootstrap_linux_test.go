package installer

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Exercise the POSIX bootstrap offline. Only the test copy trusts this ephemeral key.
func TestHostBootstrap(t *testing.T) {
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	script, err := Linux()
	if err != nil {
		t.Fatal(err)
	}
	script, _, ok := strings.Cut(script, "install_overline() {")
	if !ok || !strings.Contains(script, "tag='"+Version()+"'") || strings.Contains(script, "@AGENT_VERSION@") {
		t.Fatal("unversioned bootstrap")
	}
	start, end := strings.Index(script, "-----BEGIN PUBLIC KEY"), strings.Index(script, "\nDOWNBAD_PUBLIC")
	if start < 0 || end <= start {
		t.Fatal("missing release key")
	}
	script = script[:start] + strings.TrimSpace(string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))) + script[end:] +
		`
uname() { echo x86_64; }
curl() { return 0; }
scratch=$PWD
setup_host_updates
`
	bin := []byte("#!/bin/sh\n[ \"$*\" = 'updates setup' ] && touch ran\n")
	name := "downbad-agent-linux-amd64"
	sums := fmt.Sprintf("%x  %s\n", sha256.Sum256(bin), name)
	for _, scenario := range []string{"ok", "bytes", "tag", "signature"} {
		t.Run(scenario, func(t *testing.T) {
			dir := t.TempDir()
			tag := Version()
			if scenario == "tag" {
				tag = "v0.0.0"
			}
			sig := ed25519.Sign(key, []byte("downbad-agent\n"+tag+"\n"+sums))
			if scenario == "signature" {
				sig[1] ^= 1
			}
			data := string(bin)
			if scenario == "bytes" {
				data += "\n"
			}
			for path, content := range map[string]string{name: data, "SHA256SUMS": sums, "SHA256SUMS.sig": base64.StdEncoding.EncodeToString(sig) + "\n"} {
				if e := os.WriteFile(filepath.Join(dir, path), []byte(content), 0600); e != nil {
					t.Fatal(e)
				}
			}
			c := exec.Command("sh", "-c", script)
			c.Dir = dir
			log, e := c.CombinedOutput()
			_, stat := os.Stat(filepath.Join(dir, "ran"))
			if (e == nil) != (scenario == "ok") || (stat == nil) != (scenario == "ok") {
				t.Fatalf("verification error %v, execution %v, %s", e, stat, log)
			}
		})
	}
}
