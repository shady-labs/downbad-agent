# pninefive agent

Monitor Linux, macOS and Windows machines with `downbad-agent`. [Start setup](https://pninefive.xyz/get-started.md) or choose **Infrastructure → Add server** in the dashboard. Pick the OS of the machine you want to monitor. Keep the one-use installer code private. It expires after 15 minutes.

- **Browser approval** · v1.5.2 and later open [pninefive.xyz/connect](https://pninefive.xyz/connect). The [signed v1.5.1 downloads](https://pninefive.xyz/source/agent/releases/tag/v1.5.1) use the original site. Stay on the exact origin the installer opens. Never transfer codes between hosts.
- **[Upgrades and recovery](docs/compatibility.md)** · Keep your enrollment, saved origin, service, paths and update keys. Earlier versions can display the [old name](https://github.com/shady-labs/downbad-interface/issues/116). [Legacy desktop downloads](https://github.com/shady-labs/downbad-infra/releases) remain available.
- **[Contributing](#testing)** · Run a focused check or rehearse a release. See the [history map](HISTORY.md) for the standalone import.

## Planned for Sprint 5.5

The [Linux and Docker detection plan](https://github.com/shady-labs/downbad-agent/issues/17) would let owners opt into security signals for [private review](https://github.com/shady-labs/downbad-interface/issues/54). Enrolling a server or enabling Docker metrics grants no such permission. This plan leaves installed agents and volunteer probes unchanged.

## [Community probes](docs/probe.md)

When applications open, use [Community Probes](https://pninefive.xyz/community-probes) to contribute pninefive health checks from your connection. Run the signed probe on the host, match its eight-character code in your signed-in browser, and keep the window open for review and a trial. The [Delhi quick test](https://pninefive.xyz/delhi) requires no installation. The probe is separate from the infrastructure monitoring agent.

For an existing [Delhi review offer](docs/probe.md#customer-check-scope), use the platform command from pilot controls to run a verified release with your existing pairing.

Signed downloads are available for [Windows x64](https://github.com/shady-labs/downbad-agent/releases/tag/probe-v0.4.0), [Linux x64 and ARM64](https://github.com/shady-labs/downbad-agent/releases/tag/probe-linux-v0.2.0), and [macOS Intel and Apple silicon](https://github.com/shady-labs/downbad-agent/releases/tag/probe-macos-v0.1.0).

Ongoing hosting requires a signed grant and local approval to install the Windows service, Linux systemd user service or macOS login agent. Windows and Linux have separate signed update channels. macOS upgrades use a verified download installed by the host. Maintainers can build all five unsigned candidates and their checksums with `bash scripts/build-probe.sh /tmp/pninefive-probe all`. Publication follows the protected platform workflows.

The macOS probe workflow verifies the login service with real launchd and a synthetic coordinator on a disposable standard-user runner before signing. It checks installation, the first accepted result, pause, manual replacement, resume and removal. Service controls verify the registered plist and worker paths, including macOS system path aliases.

The private Delhi pilot keeps its invitation and existing pairing. Public intake stays closed pending the [limited cohort review](https://github.com/shady-labs/downbad-infra/issues/165) and [matched measurements](https://github.com/shady-labs/downbad-infra/issues/164). Customer checks stay off.

## Interface traffic · v1.6.0

The default is still aggregate receive and transmit rates in bytes per second. To measure a particular link, add a local UTF-8 file called `interfaces` next to `checks` on the enrolled host. Use an administrator-controlled directory readable by the service.

| Installation | File |
| --- | --- |
| Windows service | `%ProgramData%\DownBadAgent\interfaces` |
| macOS login | `~/Library/Application Support/DownBadAgent/interfaces` |
| Linux Docker | `~/.overline/services/interfaces` on the host, readable by UID 65534 |
| Native Linux | `/overline/interfaces` |

Use one line per adapter. Enter a slot from 1 to 8, the capacity or `-` if unknown, then the exact local interface name. Example entries for different machines follow.

```text
1 1Gbps eth0
2 - en0
3 250Mbps Ethernet 2
```

Use positive whole numbers in decimal `bps`, `Kbps`, `Mbps`, `Gbps` or `Tbps`, up to 1,000 Tbps. Only set a known capacity. Unknown capacity gives traffic rates without a utilization claim. Keep slots and names unique. Empty lines and lines starting with `#` are ignored. A malformed, oversized (over 4 KiB), inaccessible or symbolic-link file disables per-interface reporting while aggregate reporting continues. Remove the file to opt out. Review it before enrolling another workspace.

The agent rereads the file every 30 seconds. After the API advertises support, each selected slot reports state, optional capacity and, when valid, receive and transmit bits per second. Adapter names, addresses and device IDs stay local. A new slot warms up. Missing devices, resets, changes of adapter or capacity and intervals over 60 seconds produce no rates until a fresh pair of readings is available. The next scheduled report drops the extension if the API stops advertising it or rejects the field.

## Troubleshooting agent reports

Start in **Infrastructure** with the installed version, latest accepted report and collector status. Check the Windows Application log under `DownBadAgent`, the Linux service journal or `docker logs overline-agent` locally. On macOS check the login service and dashboard. A local status line records transitions and repeats an ongoing fault every five minutes. The last success is the most recent HTTP 204 observed by this process at the time of the log entry. It starts as unknown after restart. For example, a reporting host may have a Docker permission problem.

```text
pninefive version=v1.6.0 last_success=2026-12-29T01:00:00Z report=ok docker=permission checks=ok interfaces=off
```

- **Offline or delayed** — Check power, service state, clock and outbound HTTPS. The reporter tries again at the next interval. A `connection` error means no response was received. For `http_401` or `http_403`, verify the enrollment and follow [credential recovery](#rotate-a-reporting-credential-or-recover-enrollment). Avoid duplicate enrollment.
- **Docker permission or stale** — Verify the snapshot owner can run `docker ps` under the scheduled environment. Check cron and the read-only snapshot mount. Avoid granting broad socket permissions. Windows service installs report Docker as off.
- **Private checks delayed or invalid** — Check the [local file](#docker-discovery-and-private-checks), service access and local reachability. Each attempt has a four-second timeout. A failed target differs from incomplete collection. Wait for a fresh report before treating a missing observation as recovery.
- **Interface missing or reset** — Verify the exact adapter name and slot, then wait for two consecutive healthy readings. For `invalid`, check file permissions, syntax and units.

Share only the status line if needed. Keep full logs, configuration, credentials and private targets local.

## Recovery after approval

If setup fails after approval, v1.5.1 checks for the local service or installation files. Check Infrastructure for unfinished registration when local cleanup is confirmed. If a service remains or cleanup is unknown, inspect **pninefive Agent** in Windows Services, the macOS login agent or the Linux Docker container before retrying. Never post an enrollment command, key or code.

Disabling updates locally takes effect even if the dashboard is unavailable. A sync warning means you should recheck Infrastructure → Agent updates once reconnected. Monitoring continues independently. An inaccessible or invalid service path means setup cannot confirm cleanup.

## Choose the target first

> Set up monitoring for me using https://pninefive.xyz/get-started.md

Choose a computer, a remote server or cloud VM, a website or API, or a project. A monitor checks a service. An enrolled server supplies metrics in **Infrastructure**. For both, review the exact endpoint and workspace with the machine and approve the plan once. A working URL check says nothing about whether a server is enrolled.

### Remote server or cloud VM

1. Confirm the intended environment and machine with the operator. For AWS, Google Cloud or Azure, match the account or project, region, and instance ID in trusted inventory. An instance label, public DNS name or host prompt alone can be ambiguous.
2. Open an existing authorized session on the target, for example SSH or Session Manager. Verify its OS, CPU architecture and hostname against trusted records. If the assistant runs in a sandbox or on your laptop, keep the install on the remote machine. Do not share keys or approval codes.
3. Inspect the service on that host and the matching workspace. If a reporter already exists, verify its last report or diagnose it in place. An entry only in Monitors does not justify rerunning an installer. Check the server ID and account, including other authorized workspaces, first.
4. For a new server, review what the [installer](#native-browser-enrollment) collects and the [updater](#agent-updates) permissions. After approval use the verified executable on the target. Keep the terminal private and interactive. Use the [headless fallback](#no-browser-ssh-or-blocked-local-check) from your trusted browser. New users can create an account. Returning users sign in with their passkey. Verify the expected **short** hostname, OS and workspace before approving.
5. Confirm the service and a fresh sample in Infrastructure. For combined setup check the linked monitor and its first result in the browser. For an existing server use **Infrastructure → your server → Linked monitors** without another installation. Review resource alerts separately.

### Optional read-only target check

Run from a trusted checkout on the target using an independently known OS hostname. Replace the example with the exact name, including any domain suffix the OS reports. Neither script installs anything, authenticates to a provider, opens a browser or reads agent credentials.

| Target | Command |
| --- | --- |
| Linux or macOS | `sh scripts/check-target.sh example-host` |
| Windows where policy permits scripts | `.\scripts\check-target.ps1 -ExpectedHostName example-host` |

Exit 0 means the hostname matched and the script found no standard local install. It does not establish cloud identity or permission to install. Exit 2 means a target mismatch, 3 signals an existing service or files, and 4 means prerequisites or local state need attention. Stop on any error. On Linux use the intended local Docker context and operator. The check looks only for the standard container, common installation files and the supported native layout. Custom service paths and other users' installations can be invisible. On a restricted Windows PC compare the computer name and check Windows Services for DownBadAgent yourself. Keep execution policy unchanged. These optional source scripts are separate from the signed v1.4.0 downloads.

## Agent updates

**Already connected?** Open [Infrastructure](https://pninefive.xyz/app#infrastructure), select the existing server, expand **Agent updates**, choose its OS and copy the enable command. Run it once on that machine. This upgrades the running agent now, preserves enrollment, checks and server history, and schedules future updates. Expect a brief reporting gap. Do not add another server or rerun enrollment. Machines without a version may be running a legacy client.

**New installations** from v1.4.0 schedule signed stable updates by default. To opt out locally, set `DOWNBAD_AUTO_UPDATE=0` in the install process environment. For Docker with a piped shell command set it on the receiving shell. Check Infrastructure after setup. A missing scheduler leaves monitoring running and requires local setup to enable updates.

| Target | Run as | Update schedule |
| --- | --- | --- |
| Windows | Administrator in PowerShell | DownBadAgentUpdates runs as SYSTEM. The reporting service stays on Local Service. |
| macOS | Signed-in desktop user without sudo | A separate LaunchAgent runs during your login session. |
| Linux with Docker | Original Docker operator with an owner-controlled home (no group or other write access) | User systemd timer during the user session or active cron fallback. The shell bootstrap needs curl and OpenSSL 3. The reporter has no Docker socket. |
| Custom Linux service | Root, only for downbad-agent.service running the root-owned /opt/downbad-agent/overline-agent (0755) with OVERLINE_URL and OVERLINE_TOKEN in its environment | System timer. Append `linux` after each updates subcommand. Other layouts require manual maintenance. |

The scheduler reads policy every five minutes while available. It normally checks GitHub every six hours. **Check now** requests an earlier check. Automatic application is spread across the next 24 hours after discovery and respects the optional UTC window, including overnight windows of at least five minutes. A sleeping or offline machine catches up when its scheduler runs again. Leave the pin blank for the latest stable release or choose the installed or a newer stable version. Manual mode keeps checking. Its local apply command performs an immediate update outside the automatic window.

The host accepts only a stable version from this repository, verifies the signed version and SHA-256 for its exact platform, stages the replacement, and waits for the running service and a fresh accepted report for that version. If startup or reporting fails, it attempts to restore the previous installation. Investigate a rollback or failure before retrying. An unavailable API or unverifiable download stops the update. A dashboard user cannot supply a shell command, download URL or signing key.

From a verified host executable, use `updates enable` for the one-time migration, `updates check` for inspection, `updates apply` for immediate application or `updates disable` to remove the local schedule. Windows and macOS uninstall also remove the schedule. For managed Docker installs run `"$HOME/.overline/updates/updater" updates disable` **before** removing the container. On managed native Linux run `/opt/downbad-agent/updates/updater updates disable linux` as root before removing the service. Avoid concurrent package maintenance.

## Go maintenance · v1.3.2

Windows, macOS and Linux builds use Go 1.27.5. Both Linux Docker builds pin the same multi-architecture Go image. You only need Go if building from source. Existing machines keep reporting on their installed version. To adopt the new build, use [verified updates](#verified-agent-updates) without enrolling again. Report fields, installation paths and credentials stay the same.

## Recovery and observation quality · v1.3.1

Existing installations keep their credentials. Browser approval polls retry transient errors with capped backoff and honor Retry-After within the original deadline. The installer never replays installation. Check **Infrastructure** and the local service after interruption. Confirm the name, ID and workspace before using recovery on an explicitly eligible expired, unclaimed server. Start a new enrollment only after confirming recovery. If claimed, already reporting, denied or uncertain, stop. A first report and a running service are both required.

Windows interactive failures display a foreground message for up to 30 seconds. A sanitized timestamp and fixed summary are saved as `%TEMP%\downbad-setup-*.txt` if writable. Check the newest entry locally. Do not share the console, link or private code.

Docker snapshots report age in seconds when known, completeness, the 50-container limit and collection problems. A fresh empty snapshot differs from a missing, inaccessible or stale snapshot. Private checks report completeness separately. Targets remain local. See [sample reports](testdata) for an older client, a complete empty inventory and incomplete observations. Older receivers explicitly rejecting the new fields get the legacy format starting with the next sample, with another capability check after ten minutes.

## Native browser enrollment

**Monitoring and AI access are separate.** The agent runs in the background after you close the browser. It sends private machine metrics to your workspace. This setup grants no dashboard access to assistants and installs no MCP client. You can use the dashboard directly, or connect your assistant separately through Integrations → Assistants.

For a new machine, [copy the short prompt](https://pninefive.xyz/#ai) or verify the matching executable from the [release](https://github.com/shady-labs/downbad-agent/releases) and run it with the argument `enroll`. Keep the original filename or rename it to downbad-agent. On Windows use `downbad-agent.exe enroll` from an Administrator command prompt. No PowerShell script or execution policy change is required. On macOS use `./downbad-agent enroll` in your signed-in desktop account. On Linux run the same command with local Docker and curl. Linux uses the embedded installer after approval. No Go toolchain, CLI login or MCP connection is required.

### Server metrics and uptime together

Review the proposed endpoint or choose **Server + public check** (previously **Both**) on the approval page. Supply a public service endpoint you control. Review the machine, workspace, exact endpoint and check settings before choosing **Connect & monitor**. On the first host report the API creates or reuses a matching monitor and links it privately. A missing endpoint result means the check is still unverified. Check Infrastructure before any retry and keep an enrolled server intact.

**New in [v1.5.0](https://github.com/shady-labs/downbad-agent/releases/tag/v1.5.0)** — Set `DOWNBAD_MONITOR_TARGET` for one enrollment to prefill the endpoint. Review it on the approval screen. Older installers use the browser field. Already reporting? Choose **Infrastructure → your server → Add uptime check** without reinstalling. Supply a lowercase public HTTP(S) URL with a simple path, or a public TCP host and port. Keep credentials, secrets, queries, fragments and private destinations out of the field. The endpoint goes to the enrollment API before approval so the browser can display it. The agent never contacts the endpoint.

Example for an updated, verified executable on macOS or Linux, using a placeholder service you should replace.

```sh
DOWNBAD_MONITOR_TARGET='https://api.example.com/healthz' ./downbad-agent enroll
```

On Windows, use a fresh Administrator PowerShell session on the confirmed host. Run the executable directly and clear the variable afterward.

```powershell
$env:DOWNBAD_MONITOR_TARGET = 'https://api.example.com/healthz'
try { & .\downbad-agent.exe enroll } finally { Remove-Item Env:DOWNBAD_MONITOR_TARGET }
```

Use the environment variable only for that launch. Verify the exact endpoint is visible in the browser. If it is missing, choose **Server + public check** (previously **Both**) and enter it before approval. Decline an unexpected target. If the backend refuses the combined plan, check deployment support before retrying. Normal OS installation permissions still apply. No alert rules or public pages are created. Existing workspace rules may apply. Private checks require separate setup.

### Connect from the same computer

1. Start enrollment while signed in to your desktop. Your hostname and operating system go to pninefive to begin approval. Linux desktops need xdg-open and a configured browser.
2. Check the HTTPS address opened by the verified installer before creating an account or signing in. Continue in the original tab so the pending request stays attached. The browser may ask to contact a local device. For this request, the site checks a temporary listener on 127.0.0.1. No code is needed when that check succeeds.
3. Verify the computer name and OS, choose the workspace and approve within five minutes. Deny any unfamiliar request. Only the initiating installer receives the installation ticket.
4. Wait for a running service and a first report. If interrupted, check Infrastructure before retrying. Existing installs need no action. For a new server requiring Docker discovery or custom private checks, use **Add server** instead of this flow. For an existing server review its current coverage before changing local settings. Follow device policy for applications without Apple or Microsoft code signing.

### No browser, SSH or blocked local check

Use a private interactive terminal. Set `DOWNBAD_NO_BROWSER=1` to skip browser launch. Open the displayed link on a trusted device and enter the eight-character fallback code only if asked. The link contains a request ID. Keep both the code and link out of chat. On Windows, focus the enrollment console and press **C**, then **Ctrl+V** in the approval field. Type the code instead if your clipboard is shared. On other platforms select the standalone code or type it directly.

When an assistant redirects input or output, desktop approval still works without typing into the terminal. No code or link is printed to redirected streams. If the browser cannot open or asks for a code, cancel that attempt and run `enroll` in a private interactive terminal. Check Infrastructure first if approval already happened.

**Signing boundary** — Keep agent-release limited to master with required reviewer approval. Store the release seed and matching public verification variable only in this environment. Check the branch policy and reviewer before every version bump. Distribute the public key independently.

## Working on a sprint

Ask your agent for the sprint goal and epic summaries. Ask for a breakdown of any epic when you need its tasks. See [team updates](AGENTS.md#team-updates).

[Sprint epics](https://github.com/orgs/shady-labs/projects/1/views/1) · [All issues](https://github.com/orgs/shady-labs/projects/1/views/2)

Choose an epic for a coordinated release or pick an unblocked child issue to contribute independently. Follow the [sprint delivery procedure](AGENTS.md#sprint-delivery) and link your PR to the relevant issues across repositories.

[Current priorities and pending decisions](HANDOFF.md#current-priorities-and-pending-decisions) · [Live delivery board](https://github.com/orgs/shady-labs/projects/1/views/2) · [Roadmap](https://github.com/shady-labs/downbad-interface/blob/master/ai/roadmap.md)

For work still on a branch, check the [open PRs](https://github.com/shady-labs/downbad-agent/pulls) and their [parallel work notes](AGENTS.md#keep-parallel-work-visible).

On PRs to master, **Check handoff and docs (advisory)** warns in the Checks tab if HANDOFF.md, README.md or CHANGELOG.md lacks added lines. Opening, reopening or pushing to the PR runs it. Description edits alone do not. The check reviews the cumulative diff and leaves merging available.

## Testing

Use Go 1.27.5 from `go.mod`, Git and Bash at the repo root. Allow loopback listeners for synthetic tests. The race detector needs a supported native C toolchain. Keep real credentials and release settings out of tests.

### Fast checks

`go test -short -count=1 ./...` skips live desktop counter sampling and the Windows process swap. Use `-v` to inspect skips. No database or installed service is needed.

### Focused checks

Run this Bash example for the report contract. Change the name and package together for another test, such as `TestEnrollmentTarget` in `./internal/monitortarget`.

```bash
(
  set -eo pipefail
  name=TestReportFixtureRoundTrip
  log=$(mktemp)
  trap 'rm -f "$log"' EXIT
  go test -v -count=1 -run "^$name$" ./cmd/downbad-agent | tee "$log"
  grep -q "^--- PASS: $name " "$log" || { echo "$name skipped or missing" >&2; exit 1; }
)
```

### Full checks

```bash
go test -count=1 ./...
bash scripts/test-release-plan.sh
go run ./cmd/release-notes -dry-run "$(cat VERSION)"
```

The dry run verifies modules, runs vet and race tests, builds six targets, checks installer syntax and rehearses signing with a temporary key. It publishes nothing. The release plan uses a disposable Git repository. For probe changes also run `bash scripts/build-probe.sh "$(mktemp -d)/probe"`. [Probe integration](docs/probe.md) skips `TestFixtureAPI` unless `P95_FIXTURE_API` points to an isolated loopback fixture.

### CI-only checks

Only disposable GitHub hosts run `TestHostedMachine` and, on relevant [Windows probe PRs](.github/workflows/probe.yml), `TestHostedWindowsService`. Each job requires its named pass. Module changes also trigger the probe job. Never set the host flags on a personal machine. The signed [migration rehearsal](#verify-the-published-migration) requires a separate named pass when requested.

## Continuous integration

[GitHub Actions](.github/workflows/ci.yml) runs on pull requests to master, pushes to master and manual runs. Native tests run on Linux, Windows and [standard Intel macOS](https://docs.github.com/en/actions/reference/runners/github-hosted-runners) (`macos-26-intel`) to avoid the hosted Apple silicon queue. Linux also rehearses the six builds, including Darwin arm64, and release notes. A cross-build does not exercise a native Apple silicon runtime. Bump `VERSION` to a new stable `vX.Y.Z` in a PR to publish automatically after the master checks. The first baseline addition does not publish. For a manual run choose **Actions → CI and release → Run workflow** on master. Leave dry run enabled to rehearse. Disable it to publish the version in `VERSION`. The publisher verifies the current master SHA, verifies uploaded checksums and publishes formatted notes. Ordinary merges and PRs never publish. Managed hosts check for signed stable releases. Earlier installations need a local opt-in. The API and dashboard distribute separately pinned downloads.

### Verify the published migration

Open a PR from a branch starting with `test/published-migration` to include the signed v1.3.2 → v1.5.2 → v1.6.0 migration in the disposable Windows, macOS and Linux jobs. A hosted job can also opt in with `DOWNBAD_VERIFY_PUBLISHED_MIGRATION=1` on the existing clean-host test step. Normal PRs skip these release downloads.

Look for `TestHostedMachine/PublishedMigration` in each native log. The check authenticates all three signed manifests and native binaries, disables the fixture schedule, restores the previous reporter in the existing service or Docker container layout and removes the fixture journal. It waits for a headerless sample, uses v1.5.2 to enable signed updates and apply v1.6.0, and requires each step to produce a fresh sample, matching executable, registered schedule and unchanged enrollment. The receiver runs on loopback. It never uses a customer account. This checks migration of an installed reporter and does not repeat the old installer or browser consent flow.

## Rotate a reporting credential or recover enrollment

A single-use install code expires after 15 minutes. Only the first successful claim receives a reporting token. Never paste commands, codes, tokens, container environment dumps or private check targets into issues. An interrupted claim can consume the code even when the response never arrives.

1. Verify the workspace and server. If a token may have leaked, revoke it immediately through **Infrastructure → Remove server**. This also deletes the old server history. Uninstalling locally alone leaves the token valid. A planned replacement also needs a new server entry. There is no in-place rotation. Follow your retention policy before removing the old entry.
2. Stop the old reporter and remove its credentials using the instructions below. Preserve only needed local check settings in protected storage. Do not copy the old token to another machine.
3. Remove the old entry if still present. In the correct workspace choose **Add server** and use a fresh command once on the intended host. Reconfigure alerts and checks, verify the first two fresh readings and confirm there is only one active reporter. Do not restore a revoked credential during rollback.
4. If enrollment succeeded but startup failed, retry startup with the existing local installation first. If the token was lost, the code expired or the receiver consistently returns HTTP 401, stop the reporter and repeat enrollment with a fresh entry. For transient failures check connectivity. Reports use one attempt per sample, normally every 30 seconds.

| Installation | Stop and recover |
| --- | --- |
| Linux Docker | For an enrolled container try `docker start overline-agent`. For replacement, stop it with `docker stop overline-agent`, then remove that stopped container with `docker rm overline-agent`. Review `~/.overline/services/checks` and the optional `# overline-docker` cron entry before reinstalling. Remove the snapshot and that cron entry if disabling Docker inventory. |
| Windows service | Use the elevated PowerShell commands below. The `uninstall` command stops the service and removes the local token. Delete only the old installation directory after the command exits. |
| macOS LaunchAgent | Use the original signed-in account. The `uninstall` command below unloads the login agent and removes the local token. Remove the old installation directory after exit and reinstall without sudo. |

## Windows service

For `agent-v1.1.0` and newer, run the Windows install command in PowerShell 5.1 or later opened as **Administrator** on x64 or ARM64. The command downloads the unsigned release executable and verifies its SHA-256 digest. Review your device policy before installing it.

The installer starts **pninefive Agent** in Windows Services. PowerShell still uses the service name `DownBadAgent`. Older installations may retain their earlier display name. It runs under Windows’ built-in **Local Service** account and starts automatically at boot. It continues when you sign out and runs without a console window. The machine must be awake and online to report. Open `services.msc` to see its state, startup type and account. In Event Viewer, open **Windows Logs → Application** and filter for source `DownBadAgent` to see start, stop and reporting errors.

The service sends CPU, memory, disk usage for the agent’s volume, aggregate network counters, OS and kernel version, CPU architecture and core count, and uptime to the dashboard over outbound HTTPS about every 30 seconds. Optional private checks also send check labels, protocol, results, latency and HTTP status. The targets stay in the local `checks` file and install command. The agent opens no inbound ports. A Windows install needs PowerShell and uses native counters. Docker discovery is available on Linux and macOS.

The program and its configuration live in `%ProgramData%\DownBadAgent`. Administrators and Windows SYSTEM can manage the folder. The service can read and execute files there. Keep `agent.json` private since it holds the reporting token. Edit the adjacent `checks` file from an administrator account to change local targets.

Use an elevated PowerShell window to manage the service. Run the commands individually as needed.

```powershell
Get-Service -Name DownBadAgent
Stop-Service -Name DownBadAgent
& "$env:ProgramData\DownBadAgent\downbad-agent.exe" start
& "$env:ProgramData\DownBadAgent\downbad-agent.exe" uninstall
```

Stopping the service pauses reports until you start it again or reboot. Use `start` to retry if enrollment succeeded and startup failed. Uninstall stops and unregisters the service and removes local credentials. Delete the installation folder after the command exits. Remove the server in Infrastructure to revoke its reporting token and erase its stored history.

### Switch from the Windows login agent

For `agent-v1.0.0`, sign in to the original Windows account and run `& "$env:LOCALAPPDATA\DownBadAgent\downbad-agent.exe" uninstall` in PowerShell. Delete that old folder after exit. Add a new Windows server in Infrastructure, install the service with its new command and confirm its first report. Keep the old entry if you still need its history. Removing that entry revokes its token and deletes its history.

## macOS login agent

Use Terminal as your regular user on Intel or Apple silicon. The command verifies the SHA-256 digest of the unsigned GitHub release. A per-user LaunchAgent at `~/Library/LaunchAgents/dev.shadylabs.downbad.plist` starts the agent upon sign-in. It reports about every 30 seconds while signed in and awake. The agent measures the volume holding `~/Library/Application Support/DownBadAgent`. Keep `agent.json` private and edit the adjacent `checks` file for local checks. For optional Docker inventory, make sure `docker ps` works in the installing account.

If enrollment succeeded but startup failed, run the installed executable with `start`. To remove the LaunchAgent and local credentials, run the following in Terminal.

```sh
"$HOME/Library/Application Support/DownBadAgent/downbad-agent" uninstall
```

After exit, delete the installation folder. Remove the server from Infrastructure to revoke the credential and erase its stored history.

## Source map and release boundary

```text
cmd/agentctl/            Offline host plans, signed updates and rollback
internal/monitortarget/  One-use enrollment target and validation tests
cmd/pninefive-probe/     Standalone community probe and platform services
internal/agentrelease/   Version-bound release manifest verification
cmd/downbad-agent/       Linux, macOS and Windows clients and platform tests
cmd/release-notes/       Build, verify and publish agent releases
cmd/installer/           Print the complete dashboard Linux installer
installer.go             Embed the allowlisted Linux source at Go build time
installers/linux/        Shell template and Dockerfile for the one-line install
Dockerfile               Build the Linux image directly from this checkout
scripts/                 Read-only target checks and desktop release builds
HISTORY.md               Original and filtered Git commit IDs
```

Within `cmd/downbad-agent`, start with [enroll.go](cmd/downbad-agent/enroll.go) for the browser request, polling and one-time install. Enrollment finishes only after the service runs and the API confirms its first report.

For managed updates, [update_command.go](cmd/downbad-agent/update_command.go) holds the host lock and dispatches commands. [lifecycle.go](cmd/downbad-agent/lifecycle.go) reads policy and reports progress. [update.go](cmd/downbad-agent/update.go) owns the journal, file swap and rollback. Run `go test -v -count=1 -run 'Test(Update|DeviceEnrollment|CombinedEnrollment|DesktopSession|TransientPollAndLostTicket)' ./cmd/downbad-agent` to check these paths with local fixtures.

The root and embedded Dockerfiles must use the same official Go image digest for both Linux architectures. Match the full patch version in go.mod. The root Go package exports `installer.Linux()`. The [API](https://github.com/shady-labs/downbad-infra) embeds the verified signed release script and serves it at `/install.sh`. The template needs build inputs and cannot run on its own. A client PR does not update a running agent or deploy the API. To promote a Linux change, verify the published signature and compare the signed installer with a build from the tagged module. Update the installer and verification fixtures in a separate API PR. Never fetch mutable source during enrollment.

The API owns `/v1/agent/claim`, `/v1/agent/report` and stored history. Keep the existing service identifiers, configuration paths and `OVERLINE_*` settings across updates. A repository move requires no new code or token on an enrolled host.

## Verified agent updates

**Release prerequisite** — Before each authorized version bump, verify the protected release environment and its dedicated Ed25519 signing configuration. The GitHub Actions secret `AGENT_SIGNING_SEED` holds a base64-encoded random 32-byte seed. Environment variable `AGENT_VERIFY_KEY` holds the matching raw 32-byte public key in standard base64. Distribute that public key independently to host operators. Keep the seed out of workstations, scripts, source control and PRs. Missing or mismatched settings stop publication before draft creation. Dry runs use a disposable key. Existing v1.1.1 files remain unsigned. A manifest signature is separate from Apple or Microsoft code signing.

A full release adds `SHA256SUMS.sig`, a base64 Ed25519 signature over the UTF-8 prefix `downbad-agent\n<TAG>\n` followed by the exact SHA256SUMS bytes. This binds all six binaries and install.sh to an explicit version. Build the offline maintenance tool from a trusted checkout with `go build -o agentctl ./cmd/agentctl` (use `agentctl.exe` on Windows). Keep it outside the installed service folder. Disable the local schedule before offline maintenance.

1. Pin a signed version, obtain the trusted public key through a separate channel and stage the nine matching files in a private directory. Run `./agentctl verify -from "$STAGE" -key "$PUBLIC_KEY" -version "$TAG"`. Stop on any mismatch. Never run install.sh again to upgrade an enrolled host.
2. For a native installation stop the one supervisor, then confirm it is stopped. On Windows use elevated PowerShell and `Stop-Service DownBadAgent`. On macOS use the signed-in account and `launchctl bootout "gui/$(id -u)/dev.shadylabs.downbad"`. On Linux stop your existing service unit. Use the protected installation directory containing downbad-agent.exe, downbad-agent or overline-agent respectively. Keep Windows' service ACL intact. On Unix run as the file owner.
3. Run `./agentctl update -dir "$INSTALL" -from "$STAGE" -key "$PUBLIC_KEY" -version "$TAG" -stopped`. This verifies the selected native executable again, saves the current binary with a checksum and replaces it using a staged file in the same directory. The stop flag is your confirmation. The tool never manages services or enrollment.
4. Restart the same service with `Start-Service DownBadAgent`, `launchctl bootstrap "gui/$(id -u)" "$HOME/Library/LaunchAgents/dev.shadylabs.downbad.plist"` or your Linux service manager. Confirm two fresh readings with only one reporter. If the update fails, stop it, run `./agentctl rollback -dir "$INSTALL" -stopped` and restart the same service. A stale `.agentctl.lock` after interruption requires confirming no maintenance process is active before removing that lock. Protect the adjacent .previous file as carefully as the executable.

Docker installations use an immutable image. Verify the bundle before building an image. Keep the original stopped container for rollback and preserve its environment, mounts and identity using your deployment manager. Start only one reporter. The binary swap command applies to native installs.

## Apply an approved host plan

The CLI exports a version 1 JSON plan from a version 2 downbad.yaml. Transfer only the reviewed plan to its enrolled host. Check that the server ID matches the host in Infrastructure. The host operator creates a private `bindings.json` beside the existing checks file, accessible only to the operator (Unix mode 0600 or the protected Windows service directory). This file is the local authority for the server ID, target mapping and permission to use existing Docker inventory. Use unique, opaque aliases safe to show on the dashboard. Never transfer this file to the CLI workstation, an assistant or GitHub.

```json
{"server":"one","targets":{"cache":"tcp://127.0.0.1:3333"},"docker":false}
```

From a trusted build run `./agentctl apply -dir "$SERVICES" -plan downbad-host-one-1.json`. For native clients use the existing checks directory. For Linux Docker add `-docker-mount` and use `$HOME/.overline/services` under a private parent (0700). This explicitly permits UID 65534 to read the checks file. The installer and reporting process require no changes. Live reporters pick up changes on the next sample.

- Up to eight unique checks including existing rows. TCP, HTTP and HTTPS must match approved private or loopback targets. The plan cannot supply a URL. Only the alias, protocol, outcome, latency and HTTP status appear for each check.
- Docker requires separate opt-in, Linux or macOS and a valid local snapshot no older than 150 seconds. It preserves existing Docker inventory reporting. A plan cannot enable socket access.
- Review the local mapping before applying. Existing aliases named in the plan are updated. Other rows remain intact. Unapproved entries, duplicate names and stale revisions fail before replacing checks. An identical revision is safe to repeat. Keep the revision comment at the top of checks. To roll back, restore the previous local mappings and export the desired plan with a higher revision. Explicitly remove any unwanted new rows locally. Never restore an old reporting credential.

## Release rehearsal

Use Go 1.27.5, Git, a POSIX shell and a host toolchain supporting Go race tests. Rehearse the current candidate with `go run ./cmd/release-notes -dry-run "$(cat VERSION)"`. This uses a temporary signing key and prints a preview without creating a draft or tag. If Actions is unavailable, wait for recovery. Keep the release signing seed in the protected environment.

The approved publication workflow runs these steps.

1. Check the source commit against GitHub master and reject existing tags.
2. Verify modules, run vet and race tests, then cross-build unsigned macOS, Linux and Windows binaries for amd64 and arm64. Render and syntax-check the Linux installer.
3. Generate SHA256SUMS for the seven files. Sign the versioned manifest with the protected release key and upload all nine files to a draft targeting that commit.
4. Render GitHub-generated changes and the platform links with the [template](.github/RELEASE_TEMPLATE.md). Check GitHub’s SHA-256 digests against every local file, including the manifest. Recheck the source and tag before publishing.

If publication fails, inspect [releases and drafts](https://github.com/shady-labs/downbad-agent/releases) before retrying. Never overwrite published assets. Check the target and all hashes before recovering a partial draft. The full command refuses to replace an existing draft. After a successful release, adopt the new version separately in the API and web repositories.

### Existing or custom drafts

For custom guidance, recover only a complete signed draft with all nine assets. Preview with `go run ./cmd/release-notes vX.Y.Z` and publish with `go run ./cmd/release-notes -publish vX.Y.Z`. This mode keeps author notes and titles. Supply the independently trusted AGENT_VERIFY_KEY. The command verifies the uploaded signature, version and GitHub digests. Verify the source commit separately before recovery. Direct publication in the GitHub UI bypasses formatting.

## Building desktop releases

Use Go 1.27.5 and `sh scripts/build-desktop-agents.sh /tmp/downbad-release` from the repository root with a fresh output path. Use these local builds for testing. Publish only complete signed bundles with the full release workflow. Pin the corresponding tag and checksums in the frontend installation module before releasing its UI. Never replace assets for an existing tag.

## Linux one-command installation

Open **Infrastructure → Add server**, enter a name, choose **Get install command**, then **Copy command**. Run it on the Linux host with curl and Docker access. The code is private, valid for 15 minutes and consumed once. The installer builds the image from embedded source, claims a reporting token and starts the container. If setup is interrupted, follow recovery below.

The installer measures the filesystem containing `~/.overline-disk`. Check `docker logs overline-agent` for the first report. The container restarts unless stopped. Docker administrators can inspect its environment. Removing the server from the dashboard revokes its token.

## Docker discovery and private checks

The new installer mounts `~/.overline/services` read-only at `/overline`. Keep the parent directory private and its services directory traversable by UID 65534. With Docker monitoring selected, the installer snapshots container names, state and status using the host Docker CLI. It adds a user cron entry marked `# overline-docker` to refresh the snapshot every minute. Enable cron and ensure its PATH includes Docker. The agent sees up to 50 containers. Delete the marked entry with `crontab -e` when retiring the agent.

The agent rereads `/overline/checks` every 30 seconds. For native operation put this file at that path. For Docker edit `~/.overline/services/checks` on the host and make the file readable by UID 65534. List up to eight distinct names and local URLs, one pair per line.

```text
api http://127.0.0.1:8080/health
database tcp://192.168.1.20:5432
```

Use only services you administer. The installer command contains reversible base64 targets. Never include credentials. The agent rejects public addresses, arbitrary hostnames, query strings and user info. It does not follow redirects. HTTP 2xx and 3xx pass. TCP only tests connection. Checks time out after four seconds. Only labels, protocol, results, HTTP status and latency are reported.

## Manual installation from source

For manual setup, use the workspace API to POST a name to `/v1/servers` without the install flag. Save the returned token as `OVERLINE_TOKEN` and the dashboard origin as `OVERLINE_URL` on that Linux host in a private file called `overline.env`. Set permissions to 600. Each token can send reports for one server. To revoke it and erase the history, remove the server in pninefive. Register again if you lose the token.

Set `OVERLINE_URL` to the reachable HTTPS origin of your deployment. HTTP is supported on loopback for local testing only. The URL copied from a localhost dashboard points to the machine running the agent. The agent opens outbound connections and requires no inbound port.

## Docker on Linux

Run these commands from the repository root with a private `overline.env`. Host networking provides the Linux host’s network counters. The empty read-only directory selects the filesystem to measure. Put it on the volume you want to monitor.

```sh
chmod 600 overline.env
mkdir -p .overline-disk
docker build -t overline-agent .
docker run -d --name overline-agent --restart unless-stopped \
  --network host --read-only --cap-drop ALL --env-file overline.env \
  -e OVERLINE_DISK_PATH=/disk -v "$PWD/.overline-disk:/disk:ro" overline-agent
```

Disable managed updates first as described in [Agent updates](#agent-updates). Stop and remove the container with `docker rm -f overline-agent` when decommissioning the server. Docker Desktop reports its Linux VM. For optional service monitoring add a read-only bind mount from the snapshot directory to `/overline`. Container state and health are available. CPU and memory are host-level.

## Native Linux

With Go 1.27.5 or newer, run `go build -o overline-agent ./cmd/downbad-agent`. Run the binary as an unprivileged user with `OVERLINE_URL` and `OVERLINE_TOKEN` from the configuration in its environment. A systemd service can use `EnvironmentFile=` with the absolute path to the configuration and `ExecStart=` with the absolute path to the binary. The default disk path is `/`. Set `OVERLINE_DISK_PATH` to a directory on a different filesystem if needed.

## Reading the dashboard

The first sample takes about one second. Subsequent reports arrive every 30 seconds. pninefive keeps the latest 60 reports per server, up to 20 servers per workspace. The dashboard refreshes every five seconds while visible. Numeric metrics are also aggregated for up to 90 days as described in the API README. Waiting means the first report is pending. Offline means more than 90 seconds have passed since the last report, including when the agent loses connectivity. High usage means CPU, RAM or disk usage has reached 90% in the latest report. Infrastructure alerts are opt-in. In Alerts, choose All servers to send webhook updates when problems change and an all-clear on recovery.

CPU excludes idle and I/O wait. RAM uses total minus available memory. Disk uses filesystem capacity minus free blocks. Network shows separate receive and transmit rates across non-loopback interfaces. Virtual bridges can count the same traffic on multiple interfaces. The network chart scales to the largest sample in the displayed history.
