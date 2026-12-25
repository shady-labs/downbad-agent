// Command installer emits the complete Linux installer for release checks.
package main

import (
	"fmt"
	"github.com/shady-labs/downbad-agent"
	"log"
)

func main() {
	script, err := installer.Linux()
	if err != nil {
		log.Fatal(err)
	}
	if _, err = fmt.Print(script); err != nil {
		log.Fatal(err)
	}
}
