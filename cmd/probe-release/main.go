// Sign only fixed, platform-separated probe artifacts in protected release jobs.
package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
	"github.com/shady-labs/downbad-agent/internal/proberelease"
	"log"
	"os"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "-public" {
		fmt.Println(proberelease.PublicKey)
		return
	}
	linux := len(os.Args) == 2 && os.Args[1] == "-linux"
	if len(os.Args) > 1 && !linux {
		log.Fatal("usage: probe-release [-public|-linux]")
	}
	expected := proberelease.Current
	if linux {
		expected = proberelease.LinuxCurrent
	}
	seed, err := base64.StdEncoding.DecodeString(os.Getenv("AGENT_SIGNING_SEED"))
	if err != nil || len(seed) != ed25519.SeedSize || os.Unsetenv("AGENT_SIGNING_SEED") != nil {
		log.Fatal("protected signing key unavailable")
	}
	key := ed25519.NewKeyFromSeed(seed)
	clear(seed)
	if os.Getenv("AGENT_VERIFY_KEY") != proberelease.PublicKey || os.Getenv("TAG") != expected {
		log.Fatal("wrong release configuration")
	}
	defer clear(key)
	if linux {
		for _, arch := range []string{"amd64", "arm64"} {
			data, e := os.ReadFile("dist-linux-probe/" + proberelease.LinuxBinary(arch))
			if e != nil || len(data) == 0 || len(data) > 12<<20 {
				log.Fatal("invalid Linux probe executable")
			}
			raw, e := proberelease.SignLinux(key, arch, expected, data)
			if e != nil {
				log.Fatal(e)
			}
			tag, digest, e := proberelease.VerifyLinux(proberelease.PublicKey, arch, raw)
			if e != nil || tag != expected || !proberelease.Matches(digest, data) {
				log.Fatal("Linux release signature mismatch")
			}
			if e = os.WriteFile("dist-linux-probe/"+proberelease.LinuxManifest(arch), raw, 0644); e != nil {
				log.Fatal(e)
			}
		}
		log.Print("Verified architecture-bound Linux probe manifests for ", expected)
		return
	}
	data, err := os.ReadFile("dist-probe/" + proberelease.Binary)
	if err != nil || len(data) > 12<<20 {
		log.Fatal("invalid probe executable")
	}
	raw, err := proberelease.Sign(key, proberelease.Current, data)
	clear(key)
	if err != nil {
		log.Fatal(err)
	}
	tag, hash, err := proberelease.Verify(proberelease.PublicKey, raw)
	if err != nil || tag != proberelease.Current || !proberelease.Matches(hash, data) {
		log.Fatal("release signature mismatch")
	}
	if err = os.WriteFile("dist-probe/"+proberelease.Manifest, raw, 0644); err != nil {
		log.Fatal(err)
	}
	log.Print("Verified signed probe manifest for ", tag)
}
