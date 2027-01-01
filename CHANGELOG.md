# Changelog

## Unreleased

- Reopen a completed public probe trial on the existing pairing for a confirmed
  retest or approved ongoing grant, with a signed response from the coordinator.
- Document the verified platform command for reviewing a Delhi offer on an
  existing pairing, including Linux hosts with an older supervisor.
- Document public Community Probes enrollment using the existing signed worker. Public grants cover first-party pninefive health checks and keep the original Delhi pairing available.

- Publish the signed Windows v0.4.0, Linux v0.2.0 and macOS v0.1.0 Delhi probe prereleases. The macOS gate checks installation, a synthetic first-party result, pause, replacement, resume and removal through launchd.

- Build the Delhi probe for Windows x64, Linux x64 and ARM64, and macOS Intel and Apple silicon. Add a macOS login agent and enable paired-device scope review on Linux and macOS. Preserve the existing Windows and Linux releases and update feeds.

- Add a paired-device Windows review command and restricted customer health
  checks for the opt-in New Delhi beta. Existing first-party pairing and
  ongoing service continue through the legacy protocol.

- Document [planned Linux and Docker intrusion detection](https://github.com/shady-labs/downbad-agent/issues/17) and the checks required before a pilot. This changes no agent behavior.

- Add signed automatic Linux probe worker updates with separate architecture-bound manifests, daily checks, local opt-in/out, cache verification and process rollback. Add independent downloaded-bundle verification without private signing material. Keep existing manual installations opted out until locally enabled; preserve Windows and monitoring-agent release channels.

- Add Linux x64/ARM64 Delhi trials and explicitly approved systemd user services, interactive SSH pairing and reviewed source-build packaging. Preserve signed jobs, consent, identity and budget rules; Linux updates are manual.

- Separate browser approval from installation and update commands from rollback. Reuse origin, token and maintenance window checks. Cover automatic update deferral during staging and manual retries after rollback.

- Split target validation and hosted installation tests from ordinary enrollment. Document fast and focused checks, require named passes for hosted rehearsals and include Go module changes in Windows probe CI.

- Use the Windows Services display name in install recovery. PowerShell and upgrades continue to use `DownBadAgent`.

- Exercise the published v1.3.2 → v1.5.2 → v1.6.0 upgrade on disposable hosts using pinned manifests.

- Publish v1.6.0 with optional numbered interface rates and known capacities. Preserve aggregate traffic and compatibility with older receivers. Add redacted reporting diagnostics and disposable reconnect checks, including Windows service stop and restart.

- Offer Windows volunteers a background probe after explicit ongoing consent. Verify signed worker updates separately from monitoring releases. Move the Windows service rehearsal after Go initialization.

- Document installed origins and recovery. Exercise unavailable origins, redirects and a Docker restart with both mounts retained during the signed upgrade rehearsal.

- Guide invited Windows x64 hosts through browser pairing in the standalone Delhi probe. Open the verified program, confirm a matching code and keep it open to contribute. The first accepted result includes the local transfer reservation and limit. The regular agent stays unchanged.

- Add the [invite-only Delhi probe](docs/probe.md) as a separate foreground program with a fixed target, browser consent, local limits and independently signed Windows x64 prerelease workflow. Existing monitoring installations do not change.

- [Agent v1.5.2](https://github.com/shady-labs/downbad-agent/releases/tag/v1.5.2) is signed and published. The upgrade check takes one disposable enrollment from v1.3.2 through v1.5.1 to v1.5.2 using the previous helper.

- Agent v1.5.2 opens [pninefive enrollment](https://pninefive.xyz/connect) and keeps the existing service, enrollment and update keys. An existing host can update in place. No second enrollment is needed.

- New builds open [pninefive.xyz/connect](https://pninefive.xyz/connect) and bind the local approval exchange to that exact origin. The [signed v1.5.1 downloads](https://pninefive.xyz/source/agent/releases/tag/v1.5.1) still open the original approval host. Keep the original browser tab for that installation. Changing hosts mid-approval breaks the local confirmation.

- Use pninefive in enrollment, service descriptions, recovery messages and future release notes. [Epic #116](https://github.com/shady-labs/downbad-interface/issues/116).

- Cover an unverifiable installation path consistently on Windows, Linux and macOS.
- Align enrollment instructions with the server and public check choices.

## v1.5.1

- Explain whether a failed installation left local files or a service. Keep platform errors private.
- Warn when disabling automatic updates succeeded locally but dashboard sync could not be confirmed.

- On opening, reopening or pushing to a PR, warn when the handoff, README or changelog lacks an update.

- Add a shared PR handoff for ongoing work, pending checks and decisions across repos.

- Link the team briefing to the live delivery board and flag the pending India probe decision.

- Exercise upgrades from the published v1.3.2 agent to signed v1.5.0 on disposable Windows, macOS and Linux hosts.

## v1.5.0

- On Windows, macOS and Linux, review one public endpoint and host together using **Connect & monitor**. An existing reporter can add uptime coverage from Infrastructure without another enrollment.

- Prefill one public uptime target during browser enrollment using an optional process variable. Stop if the API cannot acknowledge the same endpoint. Preserve host-only enrollment and keep the target out of the installed service.

- Correct the desktop setup guide to show the passkey host opened by the agent.

- Check the expected hostname, prerequisites and existing agent before installation using optional source scripts. Cover remote browser fallback, refusal and first report confirmation without changing v1.4.0 downloads.

- Add an opt-in hosted check for migrating signed v1.3.2 reporters to v1.4.0 without re-enrollment.
- Require both Docker builders to match the exact Go patch and a pinned image digest.

## v1.4.0

- Enable signed stable updates for new installations and a one-time local upgrade for enrolled machines. Keep the existing service, token, private checks and identity.
- Report the installed build with accepted samples. Respect manual mode, version pins and UTC windows. Spread automatic restarts over 24 hours and restore the previous build when activation or fresh reporting fails.
- Exercise the separate scheduler, rollback, reactivation and removal on disposable hosts. Keep the Docker socket outside the reporter.

## v1.3.2

- Build all six native downloads and both Docker paths with Go 1.27.5. Existing agents keep their configuration and credentials. Use the verified update procedure to adopt the new build.

- Verify new and legacy report fixtures round-trip through the native enrollment receiver.

## v1.3.1

- Retry transient enrollment polls, stop safely after a lost ticket and confirm both the running service and first report. Windows shows a bounded foreground error and saves a sanitized summary.
- Report incomplete private checks and Docker snapshot age, limits and permissions. Existing installations do not need to re-enroll.

## v1.3.0

- Open the passkey sign-in host directly for local desktop verification.

- Connect a desktop through the default browser without copying a code. Confirm the machine and workspace before installation. Existing installations keep running.
- Check the running service and first report separately. Keep fallback codes private on SSH and headless machines.

- Display the enrollment code and fallback link on separate lines. In the interactive Windows console press C to copy just the eight characters while approval is pending.

## v1.2.1

- Request the default browser during interactive enrollment, retain a manual link for headless hosts and keep errors visible until Enter. Reject redirected enrollment before sending host data. Exercise Linux desktop launch with xdg-open and a fresh Chrome profile registered as the HTTP handler on the disposable runner. Distinguish automatic visits from manual link checks on clean Macs.

## Earlier releases

- Add native browser enrollment for Windows, macOS and Linux. Retain the Docker reporter and existing manual installations.

- Sign all six binaries and the Linux installer through a version-bound checksum manifest. Require release key provisioning before the next publication.
- Add offline agentctl verification, opt-in native updates, rollback and host-side plan resolution for existing agents.

- Test enrollment races and reporting isolation, keep transport diagnostics free of response details and document credential replacement.
- Use the standard Intel macOS CI pool and retain Apple silicon builds. Match both Linux builders to the Go 1.26 module requirement with a pinned image digest.

- Summarize sprint progress by epic and expand individual tasks on request or when they need attention.

- Document [sprint delivery](AGENTS.md#sprint-delivery) with cross-repository epics, dependencies and verification before closing issues.

- Restore GitHub Actions checks on pull requests and master. Publish verified agent releases on a version bump or explicit manual run.

- Build six binaries and the Linux installer, generate checksums and publish a verified GitHub release with one command.

- Publish a GitHub draft with formatted notes and platform download links in one command.

- Add a reusable GitHub release template with upgrade guidance, platform downloads and checksum instructions.
- Refresh agent dependencies in the maintenance update.

## [v1.1.1](https://github.com/shady-labs/downbad-agent/releases/tag/v1.1.1)

- Package the standalone client in `cmd/downbad-agent`. Publish a pinned Go installer package for the API. Preserve the Linux installer output and existing desktop download links.

- Import the native agent and desktop packaging history into downbad-agent.
