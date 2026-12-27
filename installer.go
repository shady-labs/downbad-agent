// Package installer provides the self-contained Linux installer for pninefive.
// The API pins a release of this module and serves it without network or disk reads.
package installer

import (
	"embed"
	"fmt"
	"strings"
)

//go:embed VERSION
var releaseVersion string

// Version is shared by the native builds and the embedded Linux installer.
func Version() string { return strings.TrimSpace(releaseVersion) }

//go:embed installers/linux/install.sh installers/linux/Dockerfile go.mod
//go:embed cmd/downbad-agent/main.go cmd/downbad-agent/report.go cmd/downbad-agent/services.go
var inputs embed.FS

// Linux assembles the five allowlisted files in the dashboard's Docker build context.
func Linux() (string, error) {
	template, err := inputs.ReadFile("installers/linux/install.sh")
	if err != nil {
		return "", err
	}
	const marker = "# BUILD_INPUTS"
	if strings.Count(string(template), marker) != 1 {
		return "", fmt.Errorf("expected one installer marker")
	}
	var parts []string
	for _, path := range []string{"installers/linux/Dockerfile", "go.mod", "cmd/downbad-agent/report.go", "cmd/downbad-agent/services.go", "cmd/downbad-agent/main.go"} {
		data, err := inputs.ReadFile(path)
		if err != nil {
			return "", err
		}
		source := string(data)
		if path == "cmd/downbad-agent/report.go" {
			source = strings.Replace(source, `var agentVersion = "dev"`, `var agentVersion = "`+Version()+`"`, 1)
		}
		name := path[strings.LastIndexByte(path, '/')+1:]
		// Keep the standalone Docker context byte-compatible with the original
		// installer. Only this ephemeral, offline build uses the legacy module ID.
		if name == "go.mod" {
			source = strings.Replace(source, "module github.com/shady-labs/downbad-agent\n", "module overline/agent\n", 1)
		}
		if strings.Contains("\n"+source+"\n", "\nOVERLINE_EOF\n") {
			return "", fmt.Errorf("unexpected delimiter in %s", path)
		}
		parts = append(parts, fmt.Sprintf("cat > \"$build/%s\" <<'OVERLINE_EOF'\n%s\nOVERLINE_EOF", name, source))
	}
	return strings.Replace(strings.ReplaceAll(string(template), "@AGENT_VERSION@", Version()), marker, strings.Join(parts, "\n"), 1), nil
}
