**Invite-only Delhi pilot · Windows x64**

Existing monitoring users need no update. This foreground program checks only [pninefive health](https://pninefive.xyz/health). It does not enroll your computer in a workspace. The [manual test](https://pninefive.xyz/delhi) remains available without installation. A download alone does not authorize a trial.

### Verify first

Use an ordinary PowerShell window. Download the EXE, its matching Sigstore bundle and SHA256SUMS from this release into one folder. Use a trusted installation of [Cosign](https://docs.sigstore.dev/cosign/system_config/installation/) v3. Stop if verification fails or you cannot verify the publisher. Do not bypass Windows protections.

```powershell
$probe = "pninefive-probe-windows-amd64.exe"
$hash = (Get-FileHash -Algorithm SHA256 $probe).Hash.ToLowerInvariant()
if ((Get-Content SHA256SUMS -Raw).Trim() -cne "$hash  $probe") { throw "Checksum mismatch" }
cosign verify-blob --bundle "$probe.sigstore.json" --certificate-identity "https://github.com/shady-labs/downbad-agent/.github/workflows/probe.yml@refs/heads/master" --certificate-oidc-issuer "https://token.actions.githubusercontent.com" $probe
if ($LASTEXITCODE -ne 0) { throw "Publisher verification failed" }
```

The bundle covers the executable. This is a GitHub workflow signature, not a Windows Authenticode certificate.

### For the invited volunteer

1. Agree on permission to test this connection, operating hours, data budget and stop time with the coordinator.
2. Run `.\pninefive-probe-windows-amd64.exe init` offline. Share only the displayed **public device ID** privately with the coordinator.
3. Open [the Delhi pilot](https://pninefive.xyz/delhi/pilot) yourself. Enter the private invitation there, confirm the same device ID, review the policy and choose whether to consent. Keep invite codes, keys and cookies out of chat and screenshots.
4. Only after approval, run `.\pninefive-probe-windows-amd64.exe run` and keep the window open. Wait for an accepted reading and check the pilot page. Pairing alone does not confirm a reading.
5. Press Ctrl+C to stop. Revoke and delete the pairing in the browser, then run `.\pninefive-probe-windows-amd64.exe remove` and delete the executable. If browser access is lost, ask the coordinator for server-side deletion.

[Local controls, budgets and troubleshooting](https://github.com/shady-labs/downbad-agent/blob/probe-v0.1.0/docs/probe.md)
