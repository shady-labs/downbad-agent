> [!NOTE]
> **Upgrading an existing server?** Review the changes below before updating. Publishing a release does not upgrade installed agents.

## What changed

{{.Changes}}

## Connect a server

Open [down bad](https://overline-pilot.vercel.app/app) and choose **Infrastructure → Add server**. Select the server’s operating system and run the one-time command on that machine. Keep the enrollment code private.

The dashboard may install a different version. {{if or .Rows .Installer}}For this exact release, use the files attached below.{{end}}
{{if .Rows}}
## Manual downloads

| Platform | Intel / AMD (x64) | ARM64 |
| :-- | :-- | :-- |
{{range .Rows -}}
| [{{.Platform}}]({{$.Readme}}#{{.Anchor}}) | {{.Intel}} | {{.ARM}} |
{{end}}{{end}}
{{if .Installer}}[Linux Docker installer]({{.Installer}}){{end}}
{{if .Signature}}[Ed25519 signature]({{.Signature}}) · [Verify the release with your trusted public key]({{.Readme}}#verified-agent-updates) before using the files.{{end}}
{{if .Sums}}
[SHA-256 checksums]({{.Sums}}) · Compare the hash of your download with its entry in **SHA256SUMS** before running it.
{{if .Examples}}
<details>
<summary>How to check your download</summary>

Run the command for your platform in the downloads folder. Substitute the exact filename you downloaded.
{{range .Examples}}
**{{.Label}}**
```{{.Shell}}
{{.Command}}
```
{{end}}
If the hashes differ, stop and [report the issue](https://github.com/shady-labs/downbad-agent/issues).

</details>
{{end}}{{end}}