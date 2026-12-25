package installer

import (
	"os/exec"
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
