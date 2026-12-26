package installer

import (
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

func TestLinuxInstaller(t *testing.T) {
	script, err := Linux()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(script, "# BUILD_INPUTS") || strings.Count(script, "<<'OVERLINE_EOF'") != 5 {
		t.Fatal("unexpected build context")
	}
	for _, name := range []string{"Dockerfile", "go.mod", "main.go", "services.go", "report.go"} {
		if strings.Count(script, "cat > \"$build/"+name+"\"") != 1 {
			t.Fatal(name)
		}
	}
	for _, part := range []string{"OVERLINE_CODE", "/v1/agent/claim", "v1/agent/report", "--cap-drop ALL", "--read-only", "--restart unless-stopped"} {
		if !strings.Contains(script, part) {
			t.Fatal("missing", part)
		}
	}
	if sh, err := exec.LookPath("sh"); err == nil {
		cmd := exec.Command(sh, "-n")
		cmd.Stdin = strings.NewReader(script)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
}

func TestLinuxBuilderMatchesModule(t *testing.T) {
	mod, err := inputs.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	version := regexp.MustCompile("(?m)^go ([0-9]+[.][0-9]+[.][0-9]+)$").FindSubmatch(mod)
	if version == nil {
		t.Fatal("missing module Go version")
	}
	root, err := os.ReadFile("Dockerfile")
	if err != nil {
		t.Fatal(err)
	}
	embedded, err := inputs.ReadFile("installers/linux/Dockerfile")
	if err != nil {
		t.Fatal(err)
	}
	source, _, _ := strings.Cut(string(root), "\n")
	builder := regexp.MustCompile("^FROM golang:" + regexp.QuoteMeta(string(version[1])) + "-alpine@sha256:[0-9a-f]{64} AS build$")
	if !builder.MatchString(source) || !strings.HasPrefix(string(embedded), source+"\n") {
		t.Fatal("both Linux builders must use the same pinned Go image matching go.mod")
	}
}
