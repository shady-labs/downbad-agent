// Command release-notes formats published agent releases. Preview is the default.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"slices"
	"strings"
	"text/template"
)

const repo = "shady-labs/downbad-agent"
const api = "repos/" + repo + "/releases"
const marker = "<!-- downbad-agent:release-notes:v1 -->"

type asset struct{ Name, State string }
type release struct {
	Tag        string `json:"tag_name"`
	Body, Name string
	Draft      bool
	Assets     []asset
}
type row struct{ Platform, Anchor, Intel, ARM string }
type example struct{ Label, Shell, Command string }
type page struct {
	Changes, Readme, Installer, Sums string
	Rows                             []row
	Examples                         []example
}

func render(t *template.Template, r release) (string, error) {
	base := "https://github.com/" + repo
	tag := url.PathEscape(r.Tag)
	files := map[string]string{}
	for _, a := range r.Assets {
		if a.State == "uploaded" {
			files[a.Name] = base + "/releases/download/" + tag + "/" + url.PathEscape(a.Name)
		}
	}
	p := page{Changes: r.Body, Readme: base + "/blob/" + tag + "/README.md", Installer: files["install.sh"], Sums: files["SHA256SUMS"]}
	for _, platform := range []struct{ os, name, anchor, x64, arm, ext, shell, cmd string }{
		{"darwin", "macOS", "macos-login-agent", "Intel Mac", "Apple silicon", "", "sh", "shasum -a 256 "},
		{"windows", "Windows", "windows-service", "Windows x64", "Windows ARM64", ".exe", "powershell", "Get-FileHash .\\%s -Algorithm SHA256"},
		{"linux", "Linux", "native-linux", "Linux x64", "Linux ARM64", "", "sh", "sha256sum "},
	} {
		sample := ""
		link := func(arch, label string) string {
			name := "downbad-agent-" + platform.os + "-" + arch + platform.ext
			if files[name] == "" {
				return "—"
			}
			sample = name
			return "[" + label + "](" + files[name] + ")"
		}
		item := row{platform.name, platform.anchor, link("amd64", platform.x64), link("arm64", platform.arm)}
		if sample == "" {
			continue
		}
		p.Rows = append(p.Rows, item)
		cmd := platform.cmd + sample
		if platform.os == "windows" {
			cmd = fmt.Sprintf(platform.cmd, sample)
		}
		p.Examples = append(p.Examples, example{platform.name, platform.shell, cmd})
	}
	var b bytes.Buffer
	if err := t.Execute(&b, p); err != nil {
		return "", err
	}
	return strings.TrimSpace(b.String()) + "\n\n" + marker, nil
}

// Only fixed API paths and numeric release IDs enter the command line.
func github(method, path string, input, output any) error {
	cmd := exec.Command("gh", "api", "--method", method, path)
	if input != nil {
		data, err := json.Marshal(input)
		if err != nil {
			return err
		}
		cmd.Args = append(cmd.Args, "--input", "-")
		cmd.Stdin = bytes.NewReader(data)
	}
	cmd.Stderr = os.Stderr
	data, err := cmd.Output()
	if err != nil {
		return err
	}
	return json.Unmarshal(data, output)
}

type request func(string, string, any, any) error

func run(id int64, apply bool, t *template.Template, call request) error {
	if id <= 0 {
		return errors.New("supply a positive release ID")
	}
	path := fmt.Sprintf("%s/%d", api, id)
	var r release
	if err := call("GET", path, nil, &r); err != nil {
		return err
	}
	if r.Draft || r.Tag == "" {
		return errors.New("expected a published release")
	}
	if strings.Contains(r.Body, marker) {
		return nil
	}
	// A manually formatted release predating automation is already complete.
	formatted := r.Tag == "v1.1.1" && strings.Contains(r.Body, "## Connect a server") && strings.Contains(r.Body, "## Manual downloads")
	if formatted && apply {
		return nil
	}
	original := r
	if formatted {
		_, changes, ok := strings.Cut(r.Body, "## What changed")
		if ok {
			r.Body, _, _ = strings.Cut(changes, "## Connect a server")
			r.Body = strings.TrimSpace(r.Body)
		}
	}
	if strings.TrimSpace(r.Body) == "" {
		var generated struct{ Body string }
		if err := call("POST", api+"/generate-notes", map[string]string{"tag_name": r.Tag}, &generated); err != nil {
			return err
		}
		r.Body = generated.Body
		if strings.TrimSpace(r.Body) == "" {
			r.Body = "See the attached files for this release."
		}
	}
	body, err := render(t, r)
	if err != nil {
		return err
	}
	if !apply {
		fmt.Println(body)
		return nil
	}
	patch := map[string]string{"body": body}
	if r.Name == "" || r.Name == r.Tag {
		patch["name"] = "down bad agent " + r.Tag
	}
	var current release
	if err := call("GET", path, nil, &current); err != nil {
		return err
	}
	if current.Body != original.Body || current.Name != original.Name || current.Tag != original.Tag || !slices.Equal(current.Assets, original.Assets) || current.Draft {
		return errors.New("release changed during formatting")
	}
	var updated release
	if err := call("PATCH", path, patch, &updated); err != nil {
		return err
	}
	if updated.Body != body {
		return errors.New("published notes differ from preview")
	}
	return nil
}

func main() {
	id := flag.Int64("id", 0, "GitHub release ID")
	apply := flag.Bool("apply", false, "update release notes")
	flag.Parse()
	t, err := template.ParseFiles(".github/RELEASE_TEMPLATE.md")
	if err == nil {
		err = run(*id, *apply, t, github)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
