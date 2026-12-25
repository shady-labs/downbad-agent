<!-- Title: down bad agent {{tag}} · {{short headline}}
Replace every placeholder. Remove missing assets and irrelevant commands.
Use the exact tag in every URL. Confirm upgrade steps, dashboard pins, signing
and native test coverage for this release. Add breaking changes and recovery
steps above setup when needed. Remove this comment before publishing. -->

> [!NOTE]
> **{{upgrade}}** {{impact}}

## What changed

{{changes}}

## Connect a server

Open [down bad](https://overline-pilot.vercel.app/app) and choose **Infrastructure → Add server**. Select the server’s operating system and run the one-time command on that machine. Keep the enrollment code private.

{{dashboard}}

## Manual downloads

| Platform | Intel / AMD (x64) | ARM64 |
| :-- | :-- | :-- |
| [macOS](https://github.com/shady-labs/downbad-agent/blob/{{tag}}/README.md#macos-login-agent) | [Intel Mac](https://github.com/shady-labs/downbad-agent/releases/download/{{tag}}/downbad-agent-darwin-amd64) | [Apple silicon](https://github.com/shady-labs/downbad-agent/releases/download/{{tag}}/downbad-agent-darwin-arm64) |
| [Windows](https://github.com/shady-labs/downbad-agent/blob/{{tag}}/README.md#windows-service) | [Windows x64](https://github.com/shady-labs/downbad-agent/releases/download/{{tag}}/downbad-agent-windows-amd64.exe) | [Windows ARM64](https://github.com/shady-labs/downbad-agent/releases/download/{{tag}}/downbad-agent-windows-arm64.exe) |
| [Linux](https://github.com/shady-labs/downbad-agent/blob/{{tag}}/README.md#native-linux) | [Linux x64](https://github.com/shady-labs/downbad-agent/releases/download/{{tag}}/downbad-agent-linux-amd64) | [Linux ARM64](https://github.com/shady-labs/downbad-agent/releases/download/{{tag}}/downbad-agent-linux-arm64) |

[Linux Docker installer](https://github.com/shady-labs/downbad-agent/releases/download/{{tag}}/install.sh) · [SHA-256 checksums](https://github.com/shady-labs/downbad-agent/releases/download/{{tag}}/SHA256SUMS)

{{signing}} Compare your download’s hash with the matching filename in **SHA256SUMS** before running it.

<details>
<summary>How to check your download</summary>

Run the command for your platform in the downloads folder. Substitute your exact filename if you chose a different architecture.

**macOS · Terminal**
```sh
shasum -a 256 downbad-agent-darwin-arm64
```

**Windows · PowerShell**
```powershell
Get-FileHash .\downbad-agent-windows-amd64.exe -Algorithm SHA256
```

**Linux · Shell**
```sh
sha256sum downbad-agent-linux-amd64
```

If the hashes differ, stop and [report the issue](https://github.com/shady-labs/downbad-agent/issues).

</details>

{{coverage}}
