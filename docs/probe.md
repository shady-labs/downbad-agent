# Delhi volunteer probe

[Volunteer instructions](probe-release.md) · [Pilot scope](https://github.com/shady-labs/downbad-interface/issues/132) · [Worker #50](https://github.com/shady-labs/downbad-agent/issues/50)

Only the invited Windows x64 host is in scope. Run the signed executable as a standard user. There is no service, open port, Docker requirement, workspace login, MCP connection, auto-start or automatic upgrade. Never provide administrator or cloud credentials. The packet source IP is visible to the service and network providers. The current consent notice controls retention and access. Decline if these arrangements do not work for you.

## Guided setup

The [quick test](https://pninefive.xyz/delhi) is optional and cannot sign you up. Use the private invitation in your default Windows browser and profile. Review the terms with the coordinator, including costs, data handling and an agreed stop time. Follow the [verification instructions](probe-release.md). Only then double-click the verified Windows x64 program. No arguments are needed.

In the new tab, compare all eight characters with the program on this PC. They are case-sensitive. If they match, choose **Confirm this PC**. Never confirm a code someone sent you. The signed probe now polls for work. Check [the pilot page](https://pninefive.xyz/delhi/pilot) for an accepted measurement. A new connection may need to wait for its first assignment. A paused trial, quiet hours or the global five-minute allowance can delay it.

Keep the program open. Ctrl+C stops it. If the wrong browser profile opens, stop the program and use the default browser profile where the invite was accepted. Relaunch within the invitation window. A failed attempt does not reset usage or create a new identity. If the invite has expired or is inaccessible, ask the coordinator for a replacement. Never forward the link or share the match code. When returning during an active trial, launch the same verified probe again. The existing identity remains paired. Use the pilot page to review activity or withdraw.

## Local controls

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

- Outbound HTTPS to pninefive.xyz only. No proxy settings, redirects, custom target, inbound listener or remote commands. Every connection checks all DNS answers before dialing a pinned public address with the original TLS hostname. The host OS and its trusted root store are part of the trust boundary.
- The signed poll includes the public device ID, timestamp, version and random nonce. Only a signed, unexpired 45-second job for this key, the `delhi-1` policy and `p95-health` may trigger a fixed GET of `https://pninefive.xyz/health`. The response is read only up to 4 KiB plus one byte to detect overflow. Eight seconds maximum.
- The signed observation carries the device and job IDs, sample timestamp, HTTP status, first byte and total milliseconds coarse failure category, reserved KiB and configured limit in MiB. The last accepted reading carries an estimate, which can lag new reservations. No bodies, headers, host metrics or addresses. A missing reading cannot declare a service outage. The operator can quarantine the device. Pause, revoke or global shutdown can reject a result already in flight.
- Idle polling waits at least a minute with jitter. The local budget charges 64 KiB per TLS connection in advance, including pairing, polling, measurement and submission, even on failures. The maximum reservation is 128 MiB over this single trial. DNS, TCP/IP framing, retransmissions and software downloads are outside that estimate. Use a network-level cap if required.

## Maintainers

Build from the reviewed release commit using the Go version pinned in go.mod. Run `go vet ./...`, `go test -race ./...` and `bash scripts/build-probe.sh`. Compare SHA256SUMS with a second clean build. The script embeds only the coordinator public key from `cmd/pninefive-probe/coordinator.pub`. A direct build without the pin refuses network mode. Coordinate a new signed version before rotating that key.

The [manual probe workflow](../.github/workflows/probe.yml) signs only an approved `probe-v0.2.0` Windows x64 prerelease from green master. Check the exact build, package, signature and checksums before sharing. The managed agent VERSION, signing environment, installer pins and update feeds stay separate. Never mark this pilot as latest. A new pilot release requires a reviewed workflow and new tag. On rollback stop issuing work, revoke pairings, stop local processes and withdraw distribution. Never silently replace signed files.

### Verification scope

The synthetic tests cover signed pairing, code display, browser failure, wrong responses, withdrawal, five-minute expiration, retries, offline identity creation, reopening without rotation, local pause, removal alongside unrelated state, signature and policy checks, clock and budget limits, disconnects, stale and rejected jobs, a redirect, oversize body and local cancellation. `TestFixtureAPI` is an optional disposable loopback exchange using synthetic Ed25519 keys and an in-memory measurement. No volunteer traffic is generated by tests.

A macOS ARM64 rehearsal measured about 9.7 MiB peak RSS for the offline status command and 10.2 MiB for a test process with one synthetic success. Both used less than the 0.01-second CPU display resolution. These are development measurements. Confirm idle and active CPU, memory, transfer size and removal on the consenting Windows host before any further rollout. Linux, macOS and Windows ARM64 builds are for development only.
