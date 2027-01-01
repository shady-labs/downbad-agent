# pninefive Delhi probe for macOS

This probe supports public trials when Community Probes enrollment is open. It starts with the fixed pninefive health check. Customer checks require a separate scope decision by the host and explicit workspace and monitor opt-in. The probe is independent of the infrastructure monitoring agent.

| Mac | Binary |
|---|---|
| Apple silicon (`arm64`) | `pninefive-probe-darwin-arm64` |
| Intel (`x86_64`) | `pninefive-probe-darwin-amd64` |

## Verify your download

Use the approved macOS probe release. Download the matching binary, its `.sigstore.json` bundle and `SHA256SUMS` into the same folder. Use a trusted installation of [Cosign](https://docs.sigstore.dev/cosign/system_config/installation/) v3. This checks the GitHub publisher. Follow any macOS or organization policy that applies and stop if macOS blocks execution.

```sh
# Change arm64 to amd64 on an Intel Mac.
asset=pninefive-probe-darwin-arm64
actual=$(shasum -a 256 "$asset")
grep -Fqx "$actual" SHA256SUMS &&
  cosign verify-blob --bundle "$asset.sigstore.json" \
    --certificate-identity 'https://github.com/shady-labs/downbad-agent/.github/workflows/probe-macos.yml@refs/heads/master' \
    --certificate-oidc-issuer 'https://token.actions.githubusercontent.com' "$asset" &&
  chmod 700 "$asset"
```

Stop if any command fails, the signature or checksum differs, or the release bundle is missing.

## Connect your Mac

1. Accept the private invitation in your trusted browser and review the terms. Run `./pninefive-probe-darwin-arm64 connect` in Terminal, changing `arm64` to `amd64` for Intel. Use `connect --headless` if the browser is elsewhere.
2. Compare the eight-character code with your own Terminal and confirm the Mac in your browser. Keep the terminal open for a trial. Ctrl+C stops it.
3. For ongoing hosting, accept the ongoing terms and answer `yes` to install the login agent for the current Mac account. It runs while that account is logged in. Check the pilot page for an accepted reading.

Use `status`, `pause`, `resume` or `remove` with the verified binary. Delete the server pairing separately from the pilot page.

macOS updates are manual. After verifying the new binary, run `pause` with the existing copy, then run `upgrade` and `resume` with the new copy from your signed-in Mac account. This keeps the existing pairing. Use the [probe guide](probe.md#macos-setup) for local controls.
