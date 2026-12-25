package main

import (
	"encoding/json"
	"strings"
	"testing"
	"text/template"
)

func notes(t *testing.T) *template.Template {
	t.Helper()
	return template.Must(template.ParseFiles("../../.github/RELEASE_TEMPLATE.md"))
}

func TestPartialRelease(t *testing.T) {
	r := release{Tag: "v2.0.0", Body: "## Changes\n\nKeep {{.Tag}} and $(text) verbatim.", Assets: []asset{{"downbad-agent-windows-arm64.exe", "uploaded"}, {"downbad-agent-darwin-arm64", "starter"}, {"SHA256SUMS", "uploaded"}}}
	body, err := render(notes(t), r)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{r.Body, "/v2.0.0/downbad-agent-windows-arm64.exe", "Get-FileHash .\\downbad-agent-windows-arm64.exe", marker} {
		if !strings.Contains(body, want) {
			t.Error(want)
		}
	}
	for _, bad := range []string{"macOS", "Linux", "amd64", "install.sh"} {
		if strings.Contains(body, bad) {
			t.Error(bad)
		}
	}
	r.Assets = nil
	body, err = render(notes(t), r)
	if err != nil || strings.Contains(body, "Manual downloads") || strings.Contains(body, "SHA256SUMS") {
		t.Fatal("empty release has download instructions")
	}
}

func TestPublish(t *testing.T) {
	for _, tc := range []struct {
		name, body, title string
		draft, changed    bool
		want              string
	}{
		{"automatic", "", "v2", false, false, "GET POST GET PATCH "},
		{"custom", "A custom note", "My title", false, false, "GET GET PATCH "},
		{"repeat", marker, "", false, false, "GET "},
		{"manual", "## Connect a server\n## Manual downloads", "", false, false, "GET "},
		{"draft", "", "", true, false, "GET "},
		{"edited", "Before", "", false, true, "GET GET "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := ""
			r := release{Tag: "v2", Body: tc.body, Name: tc.title, Draft: tc.draft}
			if tc.name == "manual" {
				r.Tag = "v1.1.1"
			}
			err := run(42, true, notes(t), func(method, path string, input, out any) error {
				if method != "POST" && path != api+"/42" {
					t.Fatal(path)
				}
				switch method {
				case "GET":
					if calls != "" && tc.changed {
						r.Body = "Edited"
					}
					*out.(*release) = r
				case "POST":
					if path != api+"/generate-notes" {
						t.Fatal(path)
					}
					json.Unmarshal([]byte(`{"body":"Generated"}`), out)
				case "PATCH":
					patch := input.(map[string]string)
					if tc.title == "My title" && (len(patch) != 1 || !strings.Contains(patch["body"], tc.body)) {
						t.Fatal(patch)
					}
					if tc.title == "v2" && (patch["name"] != "down bad agent v2" || !strings.Contains(patch["body"], "Generated")) {
						t.Fatal(patch)
					}
					out.(*release).Body = patch["body"]
				}
				calls += method + " "
				return nil
			})
			if (err != nil) != (tc.draft || tc.changed) || calls != tc.want {
				t.Fatalf("%s %v", calls, err)
			}
		})
	}
}
