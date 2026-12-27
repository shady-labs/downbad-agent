# Existing installations on pninefive

Keep the current publisher, service names, trust key and saved server address. A new binary does not move a machine to a different reporting origin. Do not change a URL in a service file or reinstall to fix an outage.

## Routes by release

| Installation | New connection | After installation |
| --- | --- | --- |
| Original one-line installers | Use the dashboard command's trusted origin and the single-use `/v1/agent/claim` ticket. | Keep the original origin and token. Older reporters can omit version metadata. |
| v1.2.x | `cockblock.vercel.app` and its original `/app#developers` approval. | No automatic updater. |
| v1.3.x | API on `cockblock.vercel.app`, browser approval on `overline-pilot.vercel.app/connect` with a local proof or private fallback. | Retain the installed supervisor. Enabling signed updates requires a verified helper. |
| v1.4.0 through v1.5.1 | Same API and approval pair. v1.5.0 adds optional public check setup. | New installations default to managed updates unless opted out. |
| v1.5.2 | [pninefive](https://pninefive.xyz/connect) for API and approval. | Existing reporters and helpers continue using their saved origin after upgrade. |

Browser enrollment posts to `/v1/authorization/start` and `/v1/authorization/poll`. Keep the approval in the window opened by the known binary. Only the user confirms the workspace. Claim once, then require an accepted `POST /v1/agent/report`. Update policy reads and status posts use `/v1/agent/updates` and cannot substitute for reports. Never forward a ticket, token or private browser link to another host.

The publisher stays [shady-labs/downbad-agent](https://github.com/shady-labs/downbad-agent/releases). Resolve a stable tag via `releases/latest` or the operator's pin. Under `releases/download/<tag>/`, verify `SHA256SUMS.sig` over the version-bound `SHA256SUMS` using the built-in public key, then match `downbad-agent-<os>-<arch>` (Windows adds `.exe`). The manifest includes `install.sh`. No workspace credentials go to GitHub. Preserve previous tags and helper binaries. The Delhi probe has its own release channel.

## Continuity and recovery

| Mode | Keep in place | If reporting stops |
| --- | --- | --- |
| Windows | `DownBadAgent`, protected ProgramData configuration and `DownBadAgentUpdates` | Check service status and restart the original service from an administrator session. |
| macOS | `dev.shadylabs.downbad`, its separate updates LaunchAgent and the user's Application Support/DownBadAgent | Sign in as the original user and restart that LaunchAgent. |
| Linux Docker | `overline-agent`, user scheduler and both read-only mounts from `~/.overline/services` and `~/.overline-disk` | Restart the original container. Preserve private checks, snapshots, update directory and scheduler. |
| Custom Linux | Root-managed `downbad-agent.service`, `/opt/downbad-agent`, environment, updates and timer | Restore the existing service with its original owner and permissions. Do not switch it to Docker. |

If offline, wait for the configured origin to recover. A redirect, denial or bad signature is a failure. Stop at the first mismatch. Preserve the update lock, `lifecycle.json`, previous image or executable and current policy. Let the helper finish interrupted recovery before trying another version. Pause automatic updates using [the existing controls](../README.md#agent-updates) if needed. Confirm a newer accepted report in the same workspace, original server, linked monitors, history and private checks. Never remove the server as a repair step.

## Release evidence and decision

- The [previous hosted rehearsal](https://github.com/shady-labs/downbad-agent/actions/runs/52134437514) passed on Windows x64, Intel macOS and Ubuntu x64 with Docker. A fresh source build enrolls against loopback. The same supervisor runs the signed v1.3.2 reporter, v1.5.1 and v1.5.2 with one claim, restored identity and fresh reports. It does not repeat historical browser enrollment against production.
- [Run the rehearsal](../README.md#verify-the-published-migration) for current evidence. Linux additionally checks data markers on both mounts through replacement and a separate container restart. The local suite verifies denial, timeout, interruption, repeat install, unavailable origins, rejected redirects, manifest tampering, wrong binary digest and rollback. All three systems build for amd64 and arm64. Cross-builds do not prove native ARM installation or a custom systemd setup.
- On 27 Dec 2026 all six published v1.5.2 binaries and the installer matched the signed manifest. GitHub recorded 15 binary downloads across all six targets, including automated verification. This is not a machine count. Reports by version alone cannot identify the saved origin, offline hosts or inactive installations. No real workspace, history, monitor link or private check was modified to test migration.

Keep old origins available. If retirement becomes necessary, require a separate reviewed release, explicit operator choice, a verified destination and an independently issued credential. Retain the existing binding until a fresh report proves continuity on the same server. Allow opt-out, preserve offline machines and restore the old binding on failure. No credential transfer or migration is enabled here.
