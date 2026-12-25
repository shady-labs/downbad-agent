# down bad agent

## Working on a sprint

Ask your agent for the sprint goal and epic summaries. Ask for a breakdown of any epic when you need its tasks. See [team updates](AGENTS.md#team-updates).

[Sprint epics](https://github.com/orgs/shady-labs/projects/1/views/1) · [All issues](https://github.com/orgs/shady-labs/projects/1/views/2)

Choose an epic for a coordinated release or pick an unblocked child issue to contribute independently. Follow the [sprint delivery procedure](AGENTS.md#sprint-delivery) and link your PR to the relevant issues across repositories.

## Continuous integration

[GitHub Actions](.github/workflows/ci.yml) runs on pull requests to master, pushes to master and manual runs. Native tests run on Linux, Windows and [standard Intel macOS](https://docs.github.com/en/actions/reference/runners/github-hosted-runners) (`macos-26-intel`) to avoid the hosted Apple silicon queue. Linux also rehearses the six builds, including Darwin arm64, and release notes. A cross-build does not exercise a native Apple silicon runtime. Bump `VERSION` to a new stable `vX.Y.Z` in a PR to publish automatically after the master checks. The first baseline addition does not publish. For a manual run choose **Actions → CI and release → Run workflow** on master. Leave dry run enabled to rehearse. Disable it to publish the version in `VERSION`. The publisher verifies the current master SHA, verifies uploaded checksums and publishes formatted notes. Ordinary merges and PRs never publish. Existing installs and API and dashboard pins stay unchanged.

Native monitoring client for Linux, macOS and Windows. See the [history map](HISTORY.md) for the standalone import. Existing installs keep reporting with their original credentials. The [legacy desktop releases](https://github.com/shady-labs/cockblock-api/releases) stay available.

Choose **Infrastructure → Add server** on the dashboard. Select the operating system of the machine being monitored, even if you use a different machine to open the dashboard. The command includes a private, one-use code valid for 15 minutes. Never share it or post it in a ticket.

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

The installer registers **down bad Agent** (`DownBadAgent`) in Windows Services and starts it. It runs under Windows’ built-in **Local Service** account and starts automatically at boot. It continues when you sign out and runs without a console window. The machine must be awake and online to report. Open `services.msc` to see its state, startup type and account. In Event Viewer, open **Windows Logs → Application** and filter for source `DownBadAgent` to see start, stop and reporting errors.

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
cmd/downbad-agent/       Linux, macOS and Windows clients and platform tests
cmd/release-notes/       Build, verify and publish agent releases
cmd/installer/           Print the complete dashboard Linux installer
installer.go             Embed the allowlisted Linux source at Go build time
installers/linux/        Shell template and Dockerfile for the one-line install
Dockerfile               Build the Linux image directly from this checkout
scripts/                 Cross-build desktop release files and SHA256SUMS
HISTORY.md               Original and filtered Git commit IDs
```

Start with Go 1.26 or newer. Run these commands from the repository root.

```sh
go vet ./...
go test -race -count=1 ./...
go build -o downbad-agent ./cmd/downbad-agent
go run ./cmd/installer > /tmp/downbad-install.sh
sh -n /tmp/downbad-install.sh
```

The root Go package exports `installer.Linux()`. The [API](https://github.com/shady-labs/cockblock-api) pins an immutable module version and serves the assembled script at `/install.sh`. The template needs build inputs and cannot run on its own. A client PR does not update a running agent or deploy the API. To promote a Linux change, tag the tested module, update the dependency in a separate API PR and compare the resulting installer with the reviewed artifact. Never fetch mutable source during enrollment.

The API owns `/v1/agent/claim`, `/v1/agent/report` and stored history. Keep the existing service identifiers, configuration paths and `OVERLINE_*` settings across updates. A repository move requires no new code or token on an enrolled host.

## Local release fallback

Use this only if Actions is unavailable. From clean current master, use the version in VERSION after checking that no publication is running and no tag or draft exists. **This publishes a public release.**

```sh
go run ./cmd/release-notes -release "$(cat VERSION)"
```

Use Go 1.26+, Git, a POSIX shell, a host toolchain supporting Go race tests and GitHub CLI signed in with release access. Local publication uses your existing GitHub CLI login.

1. Check the source commit against GitHub master and reject existing tags.
2. Verify modules, run vet and race tests, then cross-build unsigned macOS, Linux and Windows binaries for amd64 and arm64. Render and syntax-check the Linux installer.
3. Generate SHA256SUMS for the seven files. Create a draft targeting that commit and upload all eight files.
4. Render GitHub-generated changes and the platform links with the [template](.github/RELEASE_TEMPLATE.md). Check GitHub’s SHA-256 digests against every local file, including the manifest. Recheck the source and tag before publishing.

For a local rehearsal use `go run ./cmd/release-notes -dry-run v1.1.2`. It runs the checks and builds, prints a preview with placeholder changes and removes temporary files. It does not create a draft or tag.

If publication fails, inspect [releases and drafts](https://github.com/shady-labs/downbad-agent/releases) before retrying. Never overwrite published assets. Check the target and all hashes before recovering a partial draft. The full command refuses to replace an existing draft. After a successful release, adopt the new version separately in the API and web repositories.

### Existing or custom drafts

For partial releases or custom guidance, save a draft with the files and checksums already attached. Preview with `go run ./cmd/release-notes vX.Y.Z` and publish with `go run ./cmd/release-notes -publish vX.Y.Z`. This mode keeps author notes and titles. Verify the files manually since it does not build or compare local artifacts. Direct publication in the GitHub UI bypasses formatting.

## Building desktop releases

Use Go 1.26 and `sh scripts/build-desktop-agents.sh /tmp/downbad-release` from the repository root with a fresh output path. Publish the desktop binaries and SHA256SUMS under a new version tag in [downbad-agent releases](https://github.com/shady-labs/downbad-agent/releases). For a Windows-only update, publish the two Windows binaries and a checksum file containing their hashes. Pin the corresponding tag and checksums in the frontend installation module before releasing its UI. Never replace assets for an existing tag.

## Linux one-command installation

Open **Infrastructure → Add server**, enter a name, choose **Get install command**, then **Copy command**. Run it on the Linux host with curl and Docker access. The code is private, valid for 15 minutes and consumed once. The installer builds the image from embedded source, claims a reporting token and starts the container. If a code expires or is lost, remove the waiting server and register again.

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

For manual setup, use the workspace API to POST a name to `/v1/servers` without the install flag. Save the returned token as `OVERLINE_TOKEN` and the dashboard origin as `OVERLINE_URL` on that Linux host in a private file called `overline.env`. Set permissions to 600. Each token can send reports for one server. To revoke it and erase the history, remove the server in down bad. Register again if you lose the token.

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

Stop and remove the container with `docker rm -f overline-agent` when decommissioning the server. Docker Desktop reports its Linux VM. For optional service monitoring add a read-only bind mount from the snapshot directory to `/overline`. Container state and health are available. CPU and memory are host-level.

## Native Linux

With Go 1.26 or newer, run `go build -o overline-agent ./cmd/downbad-agent`. Run the binary as an unprivileged user with `OVERLINE_URL` and `OVERLINE_TOKEN` from the configuration in its environment. A systemd service can use `EnvironmentFile=` with the absolute path to the configuration and `ExecStart=` with the absolute path to the binary. The default disk path is `/`. Set `OVERLINE_DISK_PATH` to a directory on a different filesystem if needed.

## Reading the dashboard

The first sample takes about one second. Subsequent reports arrive every 30 seconds. down bad keeps the latest 60 reports per server, up to 20 servers per workspace. The dashboard refreshes every five seconds while visible. Numeric metrics are also aggregated for up to 90 days as described in the API README. Waiting means the first report is pending. Offline means more than 90 seconds have passed since the last report, including when the agent loses connectivity. High usage means CPU, RAM or disk usage has reached 90% in the latest report. Infrastructure alerts are opt-in. In Alerts, choose All servers to send webhook updates when problems change and an all-clear on recovery.

CPU excludes idle and I/O wait. RAM uses total minus available memory. Disk uses filesystem capacity minus free blocks. Network shows separate receive and transmit rates across non-loopback interfaces. Virtual bridges can count the same traffic on multiple interfaces. The network chart scales to the largest sample in the displayed history.
