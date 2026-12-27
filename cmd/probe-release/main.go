// Sign only the fixed Windows probe artifact in the protected release job.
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
	seed, err := base64.StdEncoding.DecodeString(os.Getenv("AGENT_SIGNING_SEED"))
	if err != nil || len(seed) != ed25519.SeedSize || os.Unsetenv("AGENT_SIGNING_SEED") != nil {
		log.Fatal("protected signing key unavailable")
	}
	key := ed25519.NewKeyFromSeed(seed)
	clear(seed)
	if os.Getenv("AGENT_VERIFY_KEY") != proberelease.PublicKey || os.Getenv("TAG") != proberelease.Current {
		log.Fatal("wrong release configuration")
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
