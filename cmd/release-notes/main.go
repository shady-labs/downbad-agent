// Command release-notes previews and publishes agent drafts. Preview is the default.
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
	"reflect"
	"strings"
	"text/template"
)

const repo = "shady-labs/downbad-agent"
const api = "repos/" + repo + "/releases"
const marker = "<!-- downbad-agent:release-notes:v1 -->"

type asset struct {
	Name, State, Digest string
	ID                  int64
}
type release struct {
	Tag               string `json:"tag_name"`
	Body, Name        string
	Draft, Prerelease bool
	Target            string `json:"target_commitish"`
	Assets            []asset
}
type row struct{ Platform, Anchor, Intel, ARM string }
type example struct{ Label, Shell, Command string }
type page struct {
	Changes, Readme, Installer, Sums, Signature string
	Rows                                        []row
	Examples                                    []example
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
	p := page{Changes: r.Body, Readme: base + "/blob/" + tag + "/README.md", Installer: files["install.sh"], Sums: files["SHA256SUMS"], Signature: files["SHA256SUMS.sig"]}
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

// Pass request bodies as JSON on stdin, including release text.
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

func formatRelease(id int64, tag string, publish bool, t *template.Template, call request, verify func(release) error) error {
	if id <= 0 {
		return errors.New("supply a positive release ID")
	}
	path := fmt.Sprintf("%s/%d", api, id)
	var r release
	if err := call("GET", path, nil, &r); err != nil {
		return err
	}
	if r.Tag == "" || r.Tag != tag {
		return errors.New("release tag mismatch")
	}
	if publish {
		if !r.Draft {
			return errors.New("already published, refusing to edit this release")
		}
		sums, download := false, false
		for _, a := range r.Assets {
			if a.State != "uploaded" {
				return fmt.Errorf("incomplete upload: %s", a.Name)
			}
			if a.Name == "SHA256SUMS" {
				sums = true
			}
			if a.Name == "install.sh" || strings.HasPrefix(a.Name, "downbad-agent-") {
				download = true
			}
		}
		if verify == nil {
			return errors.New("signature verification required before publication")
		}
		if !sums || !download {
			return errors.New("attach the agent downloads and SHA256SUMS to the draft first")
		}
	}
	if strings.Contains(r.Body, marker) {
		return errors.New("release already formatted")
	}
	// A manually formatted release predating automation is already complete.
	formatted := r.Tag == "v1.1.1" && strings.Contains(r.Body, "## Connect a server") && strings.Contains(r.Body, "## Manual downloads")
	if formatted && publish {
		return errors.New("reserved historical release")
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
		if err := call("POST", api+"/generate-notes", map[string]string{"tag_name": r.Tag, "target_commitish": r.Target}, &generated); err != nil {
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
	if !publish {
		fmt.Println(body)
		return nil
	}
	patch := map[string]any{"body": body, "draft": false}
	if r.Name == "" || r.Name == r.Tag {
		patch["name"] = "pninefive agent " + r.Tag
	}
	var current release
	if err := call("GET", path, nil, &current); err != nil {
		return err
	}
	if !reflect.DeepEqual(current, original) {
		return errors.New("draft changed during formatting, review it before retrying")
	}
	if verify != nil {
		if err := verify(current); err != nil {
			return err
		}
	}
	var updated release
	if err := call("PATCH", path, patch, &updated); err != nil {
		return err
	}
	if updated.Body != body || updated.Draft || updated.Tag != tag {
		return errors.New("check the published release on GitHub, unexpected response")
	}
	fmt.Println("Published https://github.com/" + repo + "/releases/tag/" + url.PathEscape(tag))
	return nil
}

func execute() error {
	full := flag.Bool("release", false, "build and publish a new stable version")
	dry := flag.Bool("dry-run", false, "build and preview locally without GitHub")
	publish := flag.Bool("publish", false, "format and publish the specified GitHub draft")
	flag.Parse()
	if (*publish && *full) || (*dry && (*publish || *full)) || flag.NArg() != 1 || !strings.HasPrefix(flag.Arg(0), "v") {
		return errors.New("usage: go run ./cmd/release-notes [-dry-run|-release|-publish] vX.Y.Z")
	}
	tag := flag.Arg(0)
	t, err := template.ParseFiles(".github/RELEASE_TEMPLATE.md")
	if err != nil {
		return err
	}
	if *full || *dry {
		return fullRelease(tag, *dry, t)
	}
	id, err := lookupID(tag)
	if err != nil {
		return err
	}
	return formatRelease(id, tag, *publish, t, github, verifyDraft)
}

func lookupID(tag string) (int64, error) {
	cmd := exec.Command("gh", "release", "view", tag, "--repo", repo, "--json", "databaseId")
	cmd.Stderr = os.Stderr
	data, err := cmd.Output()
	if err != nil {
		return 0, err
	}
	var lookup struct{ DatabaseID int64 }
	if err = json.Unmarshal(data, &lookup); err != nil {
		return 0, err
	}
	return lookup.DatabaseID, nil
}

func main() {
	if err := execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
