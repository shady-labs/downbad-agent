**pninefive Community Probes · Windows x64**

Existing monitoring users need no update. This Windows probe checks only [pninefive health](https://pninefive.xyz/health). It does not enroll your computer in a workspace. The [manual test](https://pninefive.xyz/delhi) remains available without installation. A download alone does not authorize a trial. The worker supports the separate customer-scope review, with customer dispatch off for this release.

**Trial** · Close the window to stop. The default trial ends after 24 hours.

**Ongoing** · Only accept if you want this PC to keep contributing. Approve the local installation prompt and Windows elevation after pairing. The separate service starts at boot. Open the verified download again to pause, resume or uninstall. The service checks GitHub daily for signed worker updates. See the linked controls for bandwidth, opting out and removal. The protected publisher signs probe-update.txt for automatic verification.

### Verify first

Use an ordinary PowerShell window. Download the EXE, its matching Sigstore bundle and SHA256SUMS from this release into one folder. Use a trusted installation of [Cosign](https://docs.sigstore.dev/cosign/system_config/installation/) v3. Stop if verification fails or you cannot verify the publisher. Do not bypass Windows protections.

```powershell
$probe = "pninefive-probe-windows-amd64.exe"
$hash = (Get-FileHash -Algorithm SHA256 $probe).Hash.ToLowerInvariant()
if ((Get-Content SHA256SUMS -Raw).Trim() -cne "$hash  $probe") { throw "Checksum mismatch" }
cosign verify-blob --bundle "$probe.sigstore.json" --certificate-identity "https://github.com/shady-labs/downbad-agent/.github/workflows/probe.yml@refs/heads/master" --certificate-oidc-issuer "https://token.actions.githubusercontent.com" $probe
if ($LASTEXITCODE -ne 0) { throw "Publisher verification failed" }
```

The Sigstore bundle authenticates the binary and the GitHub release workflow. Windows may still show an unknown publisher because there is no Windows Authenticode certificate.

### For the invited volunteer

1. Agree on the connection, time window, resource budget and data handling with the coordinator. Open the private invitation in your default Windows browser and review the terms. The [quick test](https://pninefive.xyz/delhi) is optional.
2. Once you have accepted, verify the files above. Double-click the verified EXE without administrator rights. It opens a new tab in the same default browser.
3. Compare all eight characters on the screen with the program you just opened. Choose **Confirm this PC** within five minutes only if they match exactly and the invitation is still valid. Never forward links, keys, codes or screenshots. No device ID exchange is required.
4. Keep the window open during a trial. The probe starts automatically after confirmation. Check [pilot activity](https://pninefive.xyz/delhi/pilot) for a fresh accepted result. Pairing alone does not prove a check was received.
5. For trials press Ctrl+C at or before the agreed stop time. For ongoing hosting remove the service locally. Revoke and delete the pairing in the browser. From the verified folder run `.\pninefive-probe-windows-amd64.exe remove` in PowerShell and delete the executable. If browser access is lost, ask the coordinator for server-side deletion.

[Local controls, budgets and troubleshooting](https://github.com/shady-labs/downbad-agent/blob/probe-v0.5.0/docs/probe.md)
