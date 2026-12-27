package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"text/template"
)

func notes(t *testing.T) *template.Template {
	t.Helper()
	return template.Must(template.ParseFiles("../../.github/RELEASE_TEMPLATE.md"))
}

func TestPartialRelease(t *testing.T) {
	r := release{Tag: "v2.0.0", Body: "## Changes\n\nKeep {{.Tag}} and $(text) verbatim.", Assets: []asset{{"downbad-agent-windows-arm64.exe", "uploaded", "", 1}, {"downbad-agent-darwin-arm64", "starter", "", 2}, {"SHA256SUMS", "uploaded", "", 1}}}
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
	for _, name := range []string{"custom", "generated", "already live", "missing checksums", "upload in progress", "changed", "wrong tag", "unverified", "preview"} {
		t.Run(name, func(t *testing.T) {
			r := release{Draft: true, Tag: "v2", Target: "master", Body: "Keep this", Name: "Custom", Assets: []asset{{"downbad-agent-darwin-arm64", "uploaded", "", 1}, {"SHA256SUMS", "uploaded", "", 2}}}
			switch name {
			case "generated":
				r.Name = "v2"
				r.Body = ""
			case "already live":
				r.Draft = false
			case "missing checksums":
				r.Assets = r.Assets[:1]
			case "upload in progress":
				r.Assets[0].State = "starter"
			case "wrong tag":
				r.Tag = "v3"
			}
			reads, writes := 0, 0
			err := formatRelease(42, "v2", name != "preview", notes(t), func(method, path string, input, out any) error {
				if method != "POST" && path != api+"/42" {
					t.Fatal(path)
				}
				switch method {
				case "GET":
					reads++
					if reads == 2 && name == "changed" {
						r.Body = "Edited"
					}
					*out.(*release) = r
				case "POST":
					if path != api+"/generate-notes" || name != "generated" {
						t.Fatal(path)
					}
					return json.Unmarshal([]byte(`{"body":"Generated changes"}`), out)
				case "PATCH":
					writes++
					patch := input.(map[string]any)
					body := patch["body"].(string)
					if patch["draft"] != false || reads != 2 {
						t.Fatal(patch)
					}
					if name == "custom" && (len(patch) != 2 || !strings.Contains(body, r.Body)) {
						t.Fatal(patch)
					}
					if name == "generated" && (patch["name"] != "pninefive agent v2" || !strings.Contains(body, "Generated changes")) {
						t.Fatal(patch)
					}
					*out.(*release) = release{Tag: "v2", Body: body}
				default:
					t.Fatal(method)
				}
				return nil
			}, func(r release) error {
				if name == "unverified" {
					return os.ErrInvalid
				}
				return nil
			})
			wantWrite := name == "custom" || name == "generated"
			if (err == nil) != (wantWrite || name == "preview") || (writes == 1) != wantWrite || writes > 1 {
				t.Fatalf("writes=%d err=%v", writes, err)
			}
		})
	}
}
