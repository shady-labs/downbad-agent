# pninefive volunteer probe

[Windows verification](probe-release.md) · [Linux verification](probe-linux-release.md) · [macOS verification](probe-macos-release.md) · [Pilot scope](https://github.com/shady-labs/downbad-interface/issues/132)

## Apply to contribute

When [Community Probes applications](https://pninefive.xyz/community-probes) open:

1. Choose the machine's platform and verify the download using the links above. Launch the worker as a standard user.
2. In your signed-in browser, match all eight case-sensitive characters displayed by the worker and confirm your machine. The address carries a lookup code in a fragment visible to your local browser. Existing signed workers open the Delhi pairing address, which routes public applications to Community Probes and preserves private invitations.
3. Keep the window open for the foreground trial. The server ends assignments 24 hours after verified pairing. The dashboard shows accepted pninefive health checks while the trial is running and **Awaiting review** afterward. Press Ctrl+C to stop the local worker, or use the dashboard to pause assignments or remove the pairing.

For a local Windows x64 desktop, double-click the verified executable. On Linux or macOS, mark the verified file executable and run it with `connect` in a terminal. Use `connect --headless` over SSH with a TTY, and open the displayed address yourself. Keep the match code and address private.

Choose whether to keep hosting during setup. After the trial, a maintainer
reviews the results. The current signed probe keeps the same pairing while
waiting. Reopen it from the paired account if you closed it. A confirmed retest
resumes first-party checks. An approved ongoing grant can prompt to install a
background service on the paired machine. Approve that installation locally.
Removing a pairing stops server assignments. Use the local `remove` command to
erase local state and uninstall an existing service.

Contributors allow outbound HTTPS to pninefive. The public program checks the pninefive health endpoint only. The service and network providers can see the request's source IP. Customer checks stay off.

## Private Delhi pilot

The original invitation remains available to Delhi pilot hosts. The setup below covers that private flow, including legacy host controls and scope review.

## Windows setup

The [quick test](https://pninefive.xyz/delhi) is optional and cannot sign you up. Use the private invitation in your default Windows browser and profile. Review the terms with the coordinator, including costs, data handling and an agreed stop time. Follow the [verification instructions](probe-release.md). Only then double-click the verified Windows x64 program. No arguments are needed.

In the new tab, compare all eight characters with the program on this PC. They are case-sensitive. If they match, choose **Confirm this PC**. Never confirm a code someone sent you. The signed probe now polls for work. Check [the pilot page](https://pninefive.xyz/delhi/pilot) for an accepted measurement. A new connection may need to wait for its first assignment. A paused trial, quiet hours or the global five-minute allowance can delay it.

During a trial keep the program open. Ctrl+C stops it. If the wrong browser profile opens, stop the program and use the default browser profile where the invite was accepted. Relaunch within the invitation window. A failed attempt does not reset usage or create a new identity. If the invite has expired or is inaccessible, ask the coordinator for a replacement. Never forward the link or share the match code. When returning during an active trial, launch the same verified probe again. The existing identity remains paired. Use the pilot page to review activity or withdraw.

## Linux setup

Select Linux x64 or Linux ARM64 on the pilot page, even if your browser is on another computer. A trial stays in the foreground with a local 24-hour maximum. For an ongoing invitation, a fresh signed mode response and the local terminal answer `yes` install a systemd user service. No root access. New service installations enable signed worker updates after the local installation decision; existing manual installations must opt in. Trials keep their original cutoff across restarts; ongoing services renew the same 288-check/128 MiB daily budget while preserving cadence and quiet hours.

Use a coordinator-reviewed source checkout with the Go version in go.mod. Run `bash scripts/build-probe.sh /tmp/pninefive-probe linux` from the repo root with a fresh output directory. It embeds the fixed coordinator public key and outputs `pninefive-probe-linux-amd64`, `pninefive-probe-linux-arm64` and `SHA256SUMS`. This is a source build, not a published signed release. Transfer the matching binary and checksums over your trusted channel and independently compare the checksum before launching. `uname -m` reports `x86_64` for amd64 or `aarch64` for arm64. No root access is needed.

On the Linux computer, run `sha256sum -c SHA256SUMS` with both binaries present (or verify the matching line if only one was transferred), then `chmod 700 ./pninefive-probe-linux-amd64`. Use the arm64 filename on ARM64. After accepting the invitation in your trusted browser:

```sh
./pninefive-probe-linux-amd64 connect --headless
```

Both stdin and stdout must be terminals. This explicit mode supports SSH with a PTY, for example `ssh -t legion`. Open the displayed fixed pninefive.xyz address in the browser where you accepted the invitation. Match all eight characters against your own authenticated terminal and confirm that computer. Never pipe, record or share pairing output. The locator is public lookup material, expires with the pairing attempt and cannot authorize a device without browser consent and signed proof. No private key or request nonce is displayed. A local desktop can use `connect` to launch `xdg-open` instead.

The identity lives in `$XDG_CONFIG_HOME/pninefive-delhi-probe` or `~/.config/pninefive-delhi-probe`, in owner-only files and a private directory. Unlike Windows DPAPI, Linux file contents are not encrypted at rest; protect the user account and disk. Use `status`, `pause`, `resume`, `quiet`, `limit`, `remove` and `run` with the same executable. After pairing, `run` resumes polling with the existing identity. Ctrl+C stops it. Withdrawal still requires server-side revoke/delete separately. For ongoing hosting, the service copies the reviewed worker into the private configuration directory, writes `pninefive-delhi-probe.service` under your systemd user configuration and enables it. Installation verifies a fresh device-bound coordinator statement and preserves the existing identity. A failed install removes its new files and preserves identity. Existing unrelated units are never overwritten. Service startup verifies a fresh signed ongoing grant before polling for measurements; paused or revoked identities cannot restart checks. The unit uses NoNewPrivileges, a read-only home/system view and write access only to its private state directory.

The service runs while the systemd user manager is active. Boot without login requires independently configured lingering (`loginctl enable-linger USER`) and may need administrator approval. No system-wide unit or root account is used. `status`, `pause`, `resume` and `remove` control the existing user service. Pause survives reboot. Removal disables and stops the unit before erasing its local worker and identity; server-side deletion remains separate. Do not confuse a running process with an accepted measurement.

### Linux automatic updates

The fixed supervisor checks the separate `probe-linux-v*` release feed at most once every 24 hours. Checks reserve their attempt before any network I/O, even if offline, restarted or the clock moves backward. Discovery and the architecture-specific manifest use up to 1 MiB; a worker download is limited to 12 MiB. This traffic is separate from the probe budget. GitHub sees the connection IP. Only the fixed upstream, pinned release key and Linux architecture-bound signature can authorize a candidate. Windows probe signatures, stable-agent signatures and coordinator jobs cannot authorize one.

The supervisor stages mode-0700 workers, verifies their digest, starts them with the same user/sandbox and waits for readiness and a grace period. Failed downloads keep the current process running. Failed startup, early or later crashes and a failed cached restart restore the previous worker without replacing identity, cadence or budget files. Failed versions are recorded to prevent repeated activation. Cached signatures and hashes are verified again after reboot; unverified cache contents fail closed. At most the current and previous versioned workers are retained.

New installations disclose update traffic and enable updates after local confirmation. An existing manual service stays opted out when its supervisor is upgraded. Stop it, verify the new coordinator-provided supervisor and CLI, atomically replace only those executables, then run `updates-on` and `resume`. Keep the existing local identity and service unit; never reenroll just to upgrade. `updates-off` cancels a pending download and prevents future automatic activation while the current worker continues. Pause stops the whole service. Removing the service removes its update metadata and versioned workers. The immutable supervisor and its trust policy still require a separately reviewed local upgrade.

[Linux release and verification instructions](probe-linux-release.md) cover the separate protected publisher. Publication requires current green master, immutable assets and approval from the existing `agent-release` reviewer. No protected settings, private signing keys or Windows feed identifiers change.


## macOS setup

Use a verified macOS build for the invited computer. `uname -m` reports `arm64` on Apple silicon and `x86_64` on Intel. Open the private invitation in your trusted browser, then run the matching binary from Terminal with `connect`. For a remote terminal use `connect --headless` with both input and output attached to the terminal. Only confirm a code you can see on the invited computer. Use `status` and the pilot page to confirm a fresh reading.

A trial runs in the foreground until you exit or the approved window ends. An ongoing grant and local `yes` install a per-user LaunchAgent that starts when that user logs in. It runs as that user, uses the account's private application support directory and needs no `sudo`. Use `pause`, `resume` or `remove` to manage it. Removing a local installation and deleting its server pairing are separate actions. [Verify the matching download before setup or upgrade.](probe-macos-release.md)

## Windows ongoing hosting

An administrator can choose **Skip trial** when issuing a private invitation or **Offer ongoing hosting** during a trial. Check the mode in the browser. Declining an offer keeps the current trial cutoff. To continue, accept the ongoing terms on the paired PC. Only a fresh signed response for this device can unlock the installation prompt. Open the verified v0.4.0 program again if necessary. Approve installation and the Windows prompt with the same Windows account. Do not run the initial download elevated.

The separate **pninefive Community Probe** service starts at boot under LocalService with its own service SID and private state. No terminal needs to stay open. Open the verified download again to manage the service. Pause prevents automatic restart until you resume. Removing the service and deleting the server record are separate actions. Browser access expires after 48 hours. If unavailable, stop or uninstall locally and ask the coordinator to revoke and delete.

Signed worker updates are on by default. At most once per 24 hours the service contacts GitHub, which sees the connection IP. Allow up to 1 MiB of response data for discovery and the manifest and up to 12 MiB for a new binary, separate from check traffic. Run the verified program with `updates-off` or `updates-on` to change this. Newer signed workers run with the same restricted permissions. The supervisor remains fixed. A failed download leaves the current worker running. A failed startup restores the previous worker. A supervisor upgrade requires a fresh local install.

## Local controls

For an installed service use `pause`, `resume` or `remove` and approve the Windows prompt. Configure local limits before installation. The following table describes foreground controls.

In an ordinary PowerShell window use `.\pninefive-probe-windows-amd64.exe` followed by one command. You can use a second window for status or pause.

| Command | Effect |
|---|---|
| `connect` | Same as double-click. Reuse the local identity or generate one once. Requires the Windows x64 desktop and an interactive console. |
| `init` | Legacy device-bound flow only. Create a local Ed25519 identity offline or show its existing public ID. Windows protects the local state under LocalAppData with user DPAPI. |
| `run` | Start foreground polling after approval. Keep the window open. Ctrl+C exits. |
| `status` | Show local pause, check count, transfer reservations and up to six recent outcomes. An accepted HTTP failure is still a failure. |
| `pause` | Set a persistent local stop marker. An active process checks it every second and cancels its request. |
| `resume` | After the process exits, clear local pause. Use `run` again manually. A separate browser pause must be lifted in the browser. |
| `quiet 23 7` | While stopped, suspend polling from 23:00 to 07:00 in the device’s time zone. Use `quiet off` to clear. Browser scheduling uses India time. |
| `limit 32` | While stopped, set a total transfer allowance in MiB, 1–128. Previous reservations still count. |
| `remove` | While stopped, erase the local identity and history. The empty lock file may remain. Delete the pairing separately. |

The trial ends at the agreed stop time, with a local maximum of 24 hours from the first pairing request or poll. Stop manually at the agreed time. Up to 288 checks, at least five minutes apart, no catch-up. The server may stop work sooner. If access ends, stop and ask the coordinator. A reboot or local resume cannot restore revoked access. The trial requires an accurate clock. If offline or blocked by DNS, TLS or network policy, keep validation on and stop if problems persist.

## Data flow and safety

- Each guided connection uses an in-memory 16-byte random nonce. The worker signs `pair` requests with the local identity and sends them by HTTPS POST at most once every five seconds for up to five minutes. Both reservations and retry spacing survive restart. The browser receives a public lookup hash in the fragment of a fixed page. Private keys, signatures, nonces and invitation credentials never pass to the browser from the worker. Pairing requires the consenting browser session and matching signed device. Only a signed assignment authorizes a measurement.

- First-party measurements and coordinator requests use outbound HTTPS to pninefive.xyz. There are no proxy settings, redirects, inbound listeners or remote commands. Every connection checks all DNS answers before dialing a pinned public address with the original TLS hostname. The host OS and its trusted root store are part of the trust boundary.
- The signed poll includes the public device ID, timestamp, version and random nonce. Only a signed, unexpired 45-second job for this key, the `delhi-1` policy and `p95-health` may trigger a fixed GET of `https://pninefive.xyz/health`. The response is read only up to 4 KiB plus one byte to detect overflow. Eight seconds maximum.
- The signed observation carries the device and job IDs, sample timestamp, HTTP status, first byte and total milliseconds coarse failure category, reserved KiB and configured limit in MiB. The last accepted reading carries an estimate, which can lag new reservations. No bodies, headers, host metrics or addresses. A missing reading cannot declare a service outage. The operator can quarantine the device. Pause, revoke or global shutdown can reject a result already in flight.
- Idle polling waits at least a minute with jitter. The local budget charges 64 KiB per TLS connection in advance, including pairing, polling, measurement and submission, even on failures. The maximum reservation is 128 MiB for a trial or per 24-hour period for an ongoing probe. DNS, TCP/IP framing, retransmissions and software downloads are outside that estimate. Use a network-level cap if required.

## Customer-check scope

The coordinator can offer expanded scope on an existing ongoing pairing. Open
[pilot controls](https://pninefive.xyz/delhi/pilot) and choose the paired
machine's operating system and architecture. Run the command it shows in an
interactive terminal in the account that paired the probe. It verifies a copy
of the signed release before running `review-customer-scope`. The older Linux
`probe-worker` supervisor can keep running while a newer versioned worker
handles review. Windows opens the fixed review page in your browser.
Linux and macOS display a short-lived private link in your terminal. Open it
only in your trusted browser and keep it out of transcripts and messages. You
can review after the original browser session expires. The service keeps its
identity and can continue running during review. Check the workload, hours and
network visibility before accepting. Withdraw the expanded scope at any time in
the pilot controls.

Only a compatible installed ongoing worker polls for signed beta jobs. Each job is
bound to this device and expires after 45 seconds. Only allowlisted public
HTTPS health paths can be checked, with normal TLS verification, a fresh DNS
check and a pinned public connection on port 443. Beta jobs use a single GET.
The worker neither reads nor stores the body. It sends timing, status, leaf
certificate expiry, negotiated TLS version, selected header-presence flags
and a scoped DNS fingerprint. Header values, raw addresses and credentials
are never included in the result. The local device can see the approved
destination. Each request keeps the existing eight-second and 64 KiB wire
limits, quiet hours and five-minute local check interval.

The coordinator retains the first-party policy when expanded scope is absent.
If an older API has no beta polling route, the worker can resume first-party
checks through the same identity. The local budget reserves both connections.
Customer results are diagnostic and carry community provenance. During
rollback, close customer dispatch before restoring the compatible worker. Keep
the paired identity and existing service.

## Maintainers

Build from the reviewed release commit using the Go version pinned in go.mod. Run `go vet ./...`, `go test -race ./...` and `bash scripts/build-probe.sh /tmp/pninefive-probe all`. Compare SHA256SUMS with a second clean build. The script embeds a separate update verification key and the coordinator public key from `cmd/pninefive-probe/coordinator.pub`. A direct build without the pin refuses network mode. Coordinate a new signed version before rotating that key.

The [manual probe workflow](../.github/workflows/probe.yml) signs only an approved `probe-v0.5.0` Windows x64 prerelease from green master. Check the exact build, package, signature and checksums before sharing. The protected agent-release environment signs a distinct domain-separated probe-update.txt manifest binding the tag and binary digest. Sigstore also verifies the executable. The monitoring agent VERSION, pins and feed stay separate. Bump internal/proberelease.Current and the manual workflow tag together. Never mark this pilot as latest. A new pilot release requires a reviewed workflow and new tag. On rollback stop issuing work, revoke pairings, stop local processes and withdraw distribution. Never silently replace signed files.

### Verification scope

The synthetic tests cover signed pairing, code display, browser failure, wrong responses, withdrawal, five-minute expiration, retries, offline identity creation, reopening without rotation, local pause, removal alongside unrelated state, signature and policy checks, clock and budget limits, disconnects, stale and rejected jobs, a redirect, oversize body and local cancellation. `TestFixtureAPI` is an optional disposable loopback exchange using synthetic Ed25519 keys and an in-memory measurement. No volunteer traffic is generated by tests.

A macOS ARM64 rehearsal measured about 9.7 MiB peak RSS for the offline status command and 10.2 MiB for a test process with one synthetic success. Both used less than the 0.01-second CPU display resolution. These are development measurements. Confirm idle and active CPU, memory, transfer size and removal on each consenting host before rollout. Windows ARM64 is outside this build matrix. Cross-builds establish packaging coverage. Verify the installed service separately on each supported operating system.
