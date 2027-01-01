# pninefive Delhi Linux probe v0.3.0

Public trial support for Linux x64 and ARM64. The Windows probe and monitoring agent use separate releases. This rollout continues the fixed pninefive health endpoint after browser consent and signed device pairing. Customer dispatch stays off.

Download the binary for your architecture (`uname -m`: x86_64 → amd64, aarch64 → arm64), its matching `.sigstore.json` bundle and `SHA256SUMS`. Verify the binary before running it, using a trusted Cosign v3 installation:

```sh
arch=amd64
asset=pninefive-probe-linux-$arch
sha256sum --ignore-missing -c SHA256SUMS
cosign verify-blob --bundle "$asset.sigstore.json" \
  --certificate-identity 'https://github.com/shady-labs/downbad-agent/.github/workflows/probe-linux.yml@refs/heads/master' \
  --certificate-oidc-issuer 'https://token.actions.githubusercontent.com' "$asset"
chmod 700 "$asset"
```

Stop on any missing file, checksum or signature error. The published architecture-bound update manifests use the independently pinned probe release key. Windows update manifests, stable agent releases and coordinator jobs cannot authorize Linux updates.

For a new invited host, accept the hosting terms in a trusted browser, then run `./pninefive-probe-linux-amd64 connect --headless` in an interactive Linux terminal (use the ARM64 filename on ARM64). Compare the code with your own terminal before confirming. A trial remains foreground-only. An ongoing grant plus local `yes` installs a systemd user service and enables signed worker updates. No root account is needed. Boot without login requires separately approved user lingering.

Existing manual Linux installations remain opted out until upgraded locally and `updates-on` is run. Upgrade only the worker/supervisor executable and CLI with the service stopped, preserve all identity and budget files, then resume. Do not reenroll. The fixed supervisor is upgraded locally; subsequent signed worker releases apply automatically.

Automatic checks run at most once per 24 hours, including failed attempts and restarts. Discovery and manifest responses use up to 1 MiB, and a binary download up to 12 MiB, separate from check traffic. GitHub sees the connection IP. A failed download leaves the worker running. Failed startup, early crash or failure on a later restart restores the previous worker. Failed versions are recorded so they cannot repeatedly replace the healthy worker. Cache signatures and digests are checked again after restart.

Use the same executable with `status`, `updates-off`, `updates-on`, `pause`, `resume` or `remove`. Disabling updates preserves the current verified worker. Pausing stops the service and update traffic. Local removal disables the unit and removes update files; server-side revoke/delete remains separate. See [the complete probe guide](probe.md).

Maintainers can independently verify both downloaded binary/manifests from this source version with `go run ./cmd/probe-release -verify-linux DIRECTORY`. It reads the two fixed architecture filenames, verifies the pinned release key, version and digests, and prints a verification result without executing a binary or using private signing material.
