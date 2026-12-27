> [!NOTE]
> **Upgrading an existing server?** For agents before v1.4.0, open **Infrastructure → your server → Agent updates** and run the enable command once. This keeps the same machine and credentials. New installations from v1.4.0 schedule signed stable updates by default. Choose manual updates, a version pin or a UTC window on the server. [Review the update and rollback guide]({{.Readme}}#agent-updates).

## What changed

{{.Changes}}

## About the name

pninefive is the new name for down bad. New enrollments open [pninefive.xyz](https://pninefive.xyz/connect). Existing service names, installation paths and the `downbad-agent` executable stay compatible. Keep your current installation and credentials.

## Connect a server

{{if and .Signature (eq (len .Rows) 3)}}For host metrics and uptime together, see [combined enrollment]({{.Readme}}#server-metrics-and-uptime-together). From v1.5.0, the installer can prefill a public URL or TCP endpoint. Confirm the machine, workspace and endpoint with **Connect & monitor**. Check the first host report and the uptime result separately. Existing servers can add coverage in Infrastructure without reinstalling.

For a new machine, use [Set up with AI](https://pninefive.xyz/#ai) or download and verify the executable for your OS and CPU below. Run it with the **enroll** argument in a private terminal. Confirm the machine and workspace in your browser within five minutes. The desktop check normally needs no code. On a headless host or if no tab opens, open the displayed link on a trusted device. Enter the private terminal code only if asked. Wait for service health and the first report. No MCP connection is needed.

Windows needs Administrator permission and runs the executable directly. No PowerShell script is required. On macOS use the signed-in account. Linux uses local Docker and curl. The release manifest is signed by the project. The binaries do not carry Microsoft or Apple signatures.

Prefer manual enrollment or need private checks? {{end}}Open [pninefive](https://pninefive.xyz/app) and choose **Infrastructure → Add server**. Select the server’s operating system and run the one-time command on that machine. Keep the enrollment code private.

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