# pninefive agent handoff

## Setup clarity · 29 Dec 2026 UTC

[Interface #150](https://github.com/shady-labs/downbad-interface/issues/150) · v1.6.1 candidate changes Windows recovery text only. Keep service identity and enrollment unchanged. Local vet, race tests, release planning and a six-target dry run passed. Release owner checks all three native jobs before merge and protected signing. Verify the published files before API and web pin updates. Roll forward for installed hosts. Windows reboot testing remains tracked in #16.

## Signed upgrade verification · 29 Dec 2026 UTC

[Agent v1.6.0](https://github.com/shady-labs/downbad-agent/releases/tag/v1.6.0) is published. Verified the six binaries, Linux installer, signature and manifest against the release commit. The first local continuity run caught a stale v1.5.2 mock. The test now serves the signed migration target for all three supported origins. This test-only follow-up promotes the fixture without changing VERSION. Release owner checks each native PublishedMigration log before merging, then confirms both installer pins. Actual Windows sign-out and reboot remain open under [#16](https://github.com/shady-labs/downbad-agent/issues/16).

## Monitoring polish · 29 Dec 2026

[Agent #15](https://github.com/shady-labs/downbad-agent/issues/15) and [#16](https://github.com/shady-labs/downbad-agent/issues/16) · v1.6.0 candidate. [Setup and diagnostics](README.md#interface-traffic--v160). Keep the five-file Linux bundle and existing aggregate bytes/s. A successful report advertising `Pninefive-Interfaces: 1` enables the next sample’s optional numbered slots in bits/s. An old API gets the baseline payload. A mid-session schema rejection falls back on the next scheduled sample. File removal disables selected reporting. Credentials, names of adapters and private targets stay local.

Local macOS arm64 vet, race suite, release plan, dry-run signing and installer checks passed. All six binaries and test packages cross-compiled. An isolated Linux arm64 Docker receiver accepted the extracted five-file reporter’s first aggregate sample, then active and missing slots after negotiation. No customer host or credential was used.

Release owner should check the three disposable native jobs, API deployment and master CI before approving the protected release. Verify all nine assets, then coordinate API and web pins. The Windows job checks automatic startup configuration, session zero, SCM stop and restart, and recovery after a 503. Actual interactive sign-out and reboot remain separate evidence for #16. On a disposable Windows VM with an independent fixture receiver, confirm reports continue after sign-out, resume after reboot before login, recover from network loss and stop after service removal. Preserve enrollment and check for a single service. Keep #16 open until verified.

For rollback, remove the local selection or stop advertising the header. Retain v1.5.2 and previously signed downloads. Do not overwrite a tag or change a customer installation during verification.

## Ongoing Windows probes · 27 Dec 2026

[Web #132](https://github.com/shady-labs/downbad-interface/issues/132) and [worker #50](https://github.com/shady-labs/downbad-agent/issues/50). The API must support signed mode and migration 031. The [guide](docs/probe.md) covers a 24-hour foreground trial, Skip trial, accepted promotion and local removal. Only the host can approve ongoing access and Windows installation. The normal monitoring agent is independent.

Release owner checks Windows service lifecycle, signed replacement and fallback, all PR checks and master CI before dispatching the protected probe-v0.3.0 job. Verify four assets against the reviewed commit before changing the web pin. No live invitation or real-device trial in CI. Check the PR for deployment evidence. The first hosted service test timed out while entering the Go runtime during package initialization. The fixture now starts from TestMain and runs before packaging. Revoke dispatch before rollback, keep prior downloads and ask the host to remove the service locally.

## Origin continuity · 27 Dec 2026

[Agent #49](https://github.com/shady-labs/downbad-agent/issues/49) under [web #125](https://github.com/shady-labs/downbad-interface/issues/125). [Compatibility matrix and recovery](docs/compatibility.md). Retain signed v1.5.2, the publisher and stored origins. No host changes or new release.

Local vet, race, release plan, installer syntax, six builds and six test compilations passed. Verified the signed v1.5.2 manifest and all seven payloads. Before merge inspect the three hosted PublishedMigration jobs, including Docker restart and both mounted directories. ARM service installation, custom systemd and customer history continuity remain unverified. Keep the old origins for offline hosts. Revert the test and docs if the fixture fails, leaving release tags and credentials untouched.

## Guided Delhi pilot · 27 Dec 2026

[Worker #50](https://github.com/shady-labs/downbad-agent/issues/50) · [web #132](https://github.com/shady-labs/downbad-interface/issues/132). Windows x64 hosts open the private invitation, accept the terms, verify and double-click the portable [probe](docs/probe.md). Confirmation requires matching eight characters on the PC and the default browser. Keep the program open and check for an accepted reading. The signed result reports the transfer budget reserved and its configured limit. The old CLI remains available. Existing monitoring agents stay on v1.5.2.

Local Go vet and race suites, deterministic pairing scenarios, release-plan checks, workflow syntax, six cross-builds of both programs, Windows test compilation and two matching Windows x64 probe builds passed. Release owner should verify the API, hosted Windows rehearsal, approved manual `probe-v0.2.0` prerelease and download before promoting the guided web flow. See the PR for live evidence. No invitations or real PC activity in these tests. Confirm retention, consent, costs and cutoff before issuing a link. The coordinator still owns real Windows browser launch, resource use, coexistence and removal. If needed, stop dispatch, revoke the pairing and stop the foreground program. Preserve earlier signed downloads.

## Invite-only Delhi pilot · 27 Dec 2026

[Worker #50](https://github.com/shady-labs/downbad-agent/issues/50) under [web #132](https://github.com/shady-labs/downbad-interface/issues/132). The [standalone probe](docs/probe.md) requires an approved public device ID, private browser consent and an explicit foreground launch. Keep managed v1.5.2 and its installer pins intact. No host has been enrolled by this change.

Local Go vet and race tests passed, with six cross-builds of both executables, probe test compilation and two identical Windows x64 builds. Synthetic lifecycle and transport checks use disposable state. The release owner should verify hosted Windows tests and green master, then publish probe-v0.1.0 through the separate manual workflow and verify the downloaded bundle. See the PR for current release evidence. Keep invitations closed pending operator approval, the [baseline](https://github.com/shady-labs/downbad-interface/issues/133) and review of [pilot controls](https://github.com/shady-labs/downbad-infra/issues/162). The pilot coordinator owns real Windows resource and removal checks. To withdraw, halt assignments, revoke access and remove the separate probe.

## Distribution · 27 Dec 2026

[Agent v1.5.2](https://github.com/shady-labs/downbad-agent/releases/tag/v1.5.2) is signed and published. The upgrade check takes one disposable enrollment from v1.3.2 through v1.5.1 to v1.5.2 using the previous helper.

All nine downloads matched the signed manifest or GitHub digests. Check the three native logs for both updates, original service credentials, a running scheduler and fresh reports before advancing downstream pins. No additional release is triggered.

## Distribution · 27 Dec 2026

Agent v1.5.2 opens [pninefive enrollment](https://pninefive.xyz/connect) and keeps the existing service, enrollment and update keys. An existing host can update in place. No second enrollment is needed.

See [#116](https://github.com/shady-labs/downbad-interface/issues/116). The version bump triggers protected signing only after native CI and packaging. Verify all nine downloads, then exercise the signed upgrade on clean hosts before promoting pins. Keep v1.5.1 available for compatibility. Pause updates locally if necessary.

## pninefive rollout · 27 Dec 2026

[Epic #116](https://github.com/shady-labs/downbad-interface/issues/116) · New builds open [pninefive.xyz/connect](https://pninefive.xyz/connect) and bind the local approval exchange to that exact origin. The [signed v1.5.1 downloads](https://pninefive.xyz/source/agent/releases/tag/v1.5.1) still open the original approval host. Keep the original browser tab for that installation. Changing hosts mid-approval breaks the local confirmation.

Go vet, race tests, release rehearsal checks, installer syntax, six cross-builds and both Windows test builds passed. Keep signed v1.5.1 downloads intact.

[API #148](https://github.com/shady-labs/downbad-infra/pull/148), [web #117](https://github.com/shady-labs/downbad-interface/pull/117) and [web #118](https://github.com/shady-labs/downbad-interface/pull/118) are live. All six installer pins match the published v1.5.1 checksums. The original and new sign-in pages both serve the existing passkey identity. See the epic for the remaining native release checks. Preserve previous hosts, published downloads, updater paths, migration guards and the single scheduler. Revert the affected PR or restore the last working deployment if needed.

## Current priorities and pending decisions

**29 Dec 2026** · [Signed upgrade evidence](#signed-upgrade-verification--29-dec-2026-utc) supersedes the older release candidates. Keep #16 open for real Windows sign-out and reboot.

**27 Dec 2026 · v1.5.1 candidate** — Audit E5 and E6. After a failed install, inspect local state and give a fixed, redacted next step. A failed status notification after disabling updates no longer looks like a confirmed dashboard sync. No new installer authority, remote action or protocol. Local vet, race, six builds, release plan, Windows test compilation and dry run passed. Master-only signing and lakgarg review confirmed. Windows CI classified a file used as a parent directory as missing. The unknown-state test now uses a path invalid on every supported OS. Recheck all native jobs. Release owner must check current native CI, master signing, published manifest and all assets before the API and web pins move. See the [shared UX plan](https://github.com/shady-labs/downbad-interface/blob/master/IDEAS.md). Keep v1.5.0 pins on failure. Publish a signed corrective patch for already-upgraded machines.

**Documentation reminder · 26 Dec 2026.** The [PR workflow](.github/workflows/docs.yml) reads changed filenames and addition counts without checking out code. Opening, reopening and new commits trigger it. Editing the handoff in the PR description does not rerun it. Check the latest summary after pushing. An incomplete file list calls for manual review. Verify meaningful edits, per-push freshness and any shared roadmap change during review. See the workflow PR for fixture tests and rollout evidence. No branch rules change.

**Parallel work · 26 Dec 2026.** Read the [open PRs](https://github.com/shady-labs/downbad-agent/pulls) alongside the board for changes since this snapshot. Keep the [PR handoff](.github/pull_request_template.md) current on every push. This docs-only change follows the [coordination rules](AGENTS.md#keep-parallel-work-visible). Check its PR for test and merge evidence. The regional monitoring decision remains open.

**Snapshot · 26 Dec 2026.** Follow [Team updates](AGENTS.md#team-updates) and refresh the [live board](https://github.com/orgs/shady-labs/projects/1/views/2) before briefing a teammate. At review, no cards were In Progress. Older rollout notes below describe their own release dates.

- **Shipped** — Sprint 4.9 linked server and endpoint setup with [agent v1.5.0](https://github.com/shady-labs/downbad-agent/releases/tag/v1.5.0). Sprint 4.10 added verified email alerts, audited admin controls and branded messages ([web](https://github.com/shady-labs/downbad-interface/pull/91), [API](https://github.com/shady-labs/downbad-infra/pull/124), [setup guidance](https://github.com/shady-labs/downbad-skills/pull/30)). Provider acceptance was confirmed. Gmail rendering still needs recipient feedback.
- **P1 decision** — [Explain slow HTTP 200 checks and choose an India probe](https://github.com/shady-labs/downbad-infra/issues/125) was Todo / Later. A US East check took 567 ms against a 500 ms limit. Explain the warning first. Decide whether to trial a hosted Mumbai probe or a team-only Delhi test with the host owner’s permission, who owns it, the budget ceiling and how regional failures affect alerts. No provider, spend or sprint is approved.
- **Next numbered milestone** — Sprint 5 covers [asset inventory and findings](https://github.com/shady-labs/downbad-infra/issues/80) and the [security dashboard](https://github.com/shady-labs/downbad-interface/issues/54). The [roadmap](https://github.com/shady-labs/downbad-interface/blob/master/IDEAS.md#proposed-roadmap) keeps performance work conditional on measurements.
- **In this repo** — Local private checks do not provide a shared public probe. Keep any future private location opt-in. [Native Linux and optional Docker](https://github.com/shady-labs/downbad-agent/issues/39) remains deferred. This briefing changes no agent version or installer pins.

**Briefing verification** — Go vet, race tests, six platform builds and both Windows test builds passed locally. Check the docs PR for hosted results. This update requires no release.

## Sprint 4.9 · Connect and monitor

[Combined setup](README.md#server-metrics-and-uptime-together) accepts an optional reviewed public HTTP(S) or TCP endpoint. During `enroll`, consume and unset `DOWNBAD_MONITOR_TARGET` before preflight, then send `monitorTarget` in machine authorization start. Require the exact echo. No fallback to host-only when the target is supplied. The API and browser own approval, first-report processing and link status. The agent verifies service health and a first report independently of availability. A working reporter needs no re-enrollment.

## v1.5.0 · Release and distribution

The matching [API #120](https://github.com/shady-labs/downbad-infra/pull/120), migration 018 and [web #87](https://github.com/shady-labs/downbad-interface/pull/87) are deployed. [Agent #36](https://github.com/shady-labs/downbad-agent/pull/36) introduced prefill. [Release run](https://github.com/shady-labs/downbad-agent/actions/runs/51954521189) published v1.5.0 from a804831212a3b8fa9fc237d9862c654484b64b58 after native checks and protected approval. Verified the tag, signature, nine asset digests, clean Go module, installer and all six executables. The published migration test pins the SHA256SUMS digest `7052c4f476d39b27c2c59bd63da06b10e5f28b9e9c84ffae721167279d16883e`. Use a test/published-migration branch to verify a signed v1.3.2 reporter can enable updates and keep reporting as v1.5.0 on each hosted OS. The signed v1.4.0 build still supports browser entry.

Check the [release](https://github.com/shady-labs/downbad-agent/releases/tag/v1.5.0) tag against the reviewed merge, verify the signature and all nine GitHub digests, then compare a clean module download, generated installer and six reproducible executables. Deploy the API installer before the browser pins and setup guide. Managed clients follow the stable feed separately under their existing policy. Never re-enroll a reporting machine to add a monitor. Roll back installer pins independently and publish a higher signed version for installed clients if needed.

## Sprint 4.8 · Target-aware onboarding

See [target selection](README.md#choose-the-target-first). The scripts are optional local checks from a trusted checkout. They do not prove provider identity. Keep VERSION and installer pins at v1.4.0. The current binary already supports SSH approval with a private terminal. Do not request a release for these source-only changes. Deploy signed-in monitor links on the API and web before promoting those instructions.

Independent review caught a stale browser hostname. Both desktop instructions now use the passkey host selected by `approvalOrigin` in `cmd/downbad-agent/enroll.go`. Keep the pending request in its original tab and never share the fragment. The reporting origin and v1.4.0 downloads are unchanged.

Synthetic Go tests cover SSH approval, refusal, redirected output, plus Linux and macOS preflights using local fixtures. Local Go 1.27.5 vet, race suite, release plan, desktop builds, Linux cross-builds and Windows test compilation passed. The embedded installer matched the published bytes. Hosted Windows runs the PowerShell preflight. Require all three disposable native enrollment and rollback checks and packaging before merge. No real cloud account or customer service is involved. Revert this change for a documentation or script regression. Keep installed reporters intact.

## Published migration verification

Use the [hosted release check](README.md#verify-the-published-migration) to rehearse the v1.3.2 → v1.4.0 transition. Confirm the subtest ran and passed on all three hosted operating systems. The old binary runs in the existing disposable supervisor with its original synthetic credential. Only accepted reports set the receiver's version and timestamp. For another release pair, independently verify both signed bundles and update the pinned manifest hashes and expected metadata in `cmd/downbad-agent/published_migration_test.go`. Leave production and published tags untouched.

## Agent lifecycle · v1.4.0

Deploy the compatible API with migration 016 first. Confirm inventory and policy compatibility with headerless clients. Run the [host update guide](README.md#agent-updates) on supported layouts. The scheduled helper and monitoring service use the existing enrollment. The five-file Linux build only reports. Keep browser authorization, tokens, checks and offline agentctl separate. The Windows scheduled task needs a protected directory. Docker maintenance runs under the original operator. Only the original installer layout and the documented custom native unit are supported.

The independent source review found cleanup, native ownership and policy timing issues. These were corrected and rechecked. Disposable Docker receivers accepted both headerless and versioned samples. Local vet, race, cross-builds and release plan checks passed. The release gate includes vet, race, cross-builds, manifest and POSIX bootstrap tamper tests, disposable native activation and forced health rejection, and an independent review. Require all current hosted jobs and protected publication approval. Verify the tag, all nine uploaded files, manifest signature and clean module before pinning downstream. Forward Downbad-Agent on reports before enabling dashboard migration. Verify v1.4.0 downloads with both dashboard themes. For regressions pause automatic updates, keep healthy agents reporting, revert distribution pins together and ship a higher signed fix. Never repoint a published tag. Older agents stay unmanaged until the local command runs.

## Go maintenance · v1.3.2 candidate

Go 1.27.5 is pinned in go.mod and both Docker builders. CI reads go.mod. The official Alpine image index includes Linux amd64 and arm64. No protocol, reporting, service or dependency changes. Existing deployments stay on their installed build.

On macOS arm64 the module check, vet, race suite, installer syntax, six builds, Windows amd64 and arm64 test compilation, release planner and dry-run signing passed. Docker reported to an isolated receiver using the same synthetic identity through v1.3.1, the root build, the embedded installer build and a rollback to v1.3.1. Native Windows, Linux and Intel macOS installs run in hosted PR checks. No interactive physical device or production enrollment was used.

The master-only agent-release environment listed lakgarg as required reviewer before the VERSION bump. After checks, merge and review publication for the exact master SHA. Verify all nine assets, the tag, signature, clean module and installer bytes before promoting API and web pins. For rollback restore the v1.3.1 distribution pins and preserve existing identity. Never replace release files.

## Sprint 4.7 · v1.3.1 release

[Agent reliability](https://github.com/shady-labs/downbad-agent/issues/28) covers bounded polling and confirmed unclaimed recovery. [Monitoring reliability](https://github.com/shady-labs/downbad-infra/issues/99) consumes the additive service quality fields in testdata. Deploy compatible ingestion and recovery first. CI must verify clean native installs and Windows minimized refusal followed by a successful retry. The original Windows failure remains unexplained. No local Windows desktop was used. Local Go 1.26 vet, race, six builds and two Windows test cross-compiles passed on macOS arm64 with loopback fixtures. The initial CI receiver could not decode the unexported embedded quality pointer. The new round-trip test reproduces it, and the exported field keeps wire keys unchanged. Recheck current PR checks before merging.

Master’s version change requests publication. Signing still requires environment review by lakgarg. Verify all nine assets before updating API and web pins. Roll back distribution to v1.3.0 without changing installed credentials. Do not silently reinstall, reclaim by hostname or replace an active reporter.

## Historical release context

The first v1.3.0 run was stopped before publication. At that release, workspace sessions redirected to the original pilot host. Use that exact HTTPS origin for the browser link and local proof. Check both sites’ data-app-origin before changing domains. Repeat clean native jobs and publish from the corrected master via the manual workflow.

## Sprint 4.6 · v1.3.0

Deploy the API and interface before promoting the new agent. The browser opens /connect with a request ID fragment. A desktop start offers an ephemeral IPv4 loopback port and SHA-256 challenge. Only an explicit desktop response enables proof retrieval. The proof binds a browser to a pending request and never replaces signed-in workspace approval. Use the verifier for polling and send running after checking the local service. An install error reports failed. Check for a real first sample before claiming success.

SSH and headless installs retain the terminal code. Windows displays proper line breaks and supports C to copy while approval is pending. Test the physical keyboard and clipboard separately from automated checks. Keep codes out of redirected output. Interactive older API fallback retries the original start only after HTTP 400. No changes to service credentials, installation paths, Docker or MCP.

On each disposable hosted OS inspect the browser visit count, proof verification, service health, first report, duplicate guard and cleanup. The test uses a local synthetic API and browser JS. Record any macOS manual Chrome fallback separately. Check the signed manifest and all nine assets before updating download pins. For rollback restore the v1.2.1 guide pins and keep manual approval supported. No action is needed on already enrolled machines.

## Browser launch · v1.2.1

The first Linux virtual display passed service and report checks without a page request. The desktop test now provisions xdg-open and a separate Chrome profile. The second Linux run also reported zero requests. Configure the test browser as the default HTTP handler as well as BROWSER. Windows confirmed a browser request under Restricted PowerShell. The configured Linux browser and Windows both reached the page. A Mac on Apple silicon opened the default browser. Allow a fresh desktop twelve pending polls before checking the manual link separately in Chrome on the Mac runner. Record default and manual outcomes separately. Check automatic launch, headless fallback, visible progress and redirected input refusal. Only the fixed origin and validated request ID may reach a browser. The private code stays in the terminal. CI uses disposable runners with synthetic approval and local service reports. Inspect browser page request counts separately from install success. Verify the signed manifest, all nine assets and the tag before updating downstream pins. Revert guide pins to v1.2.0 for rollback. No service update or re-enrollment for existing hosts.

Mac diagnosis — The login job could start without reporting because its PATH omitted /usr/sbin/netstat. System paths now come first. The clean Mac job requires real host counters and a received sample. Temporary log capture was removed.

## Native enrollment · v1.2.0

The agent-release environment is restricted to master with lakgarg review. This version bump requests publication after hosted checks and a separate release decision. Verify all nine assets, signature, tag and clean module download before changing the interface pins. Keep the previously published assets intact. Restore prior download pins for rollback, never re-enroll existing machines.

Go vet, race tests, desktop builds, both Windows test cross-builds and release planning passed locally. Hosted jobs run TestHostedMachine only on disposable runners. They install an actual Windows service under Restricted PowerShell, a macOS LaunchAgent and a Linux Docker reporter. Only the API origin changes at link time, with synthetic browser approval, a single claim and a real sample at a local receiver. Confirm each job before merge. Keep personal devices out of this test. The initial hosted Mac claimed a ticket without reporting. The second run showed a running job but no inbound report. Check the login domain, explicit user home, launch state and report attempts before publication.

**Signing boundary** — Keep agent-release limited to master with required reviewer approval. Store the release seed and matching public verification variable only in this environment. Check the branch policy and reviewer before every version bump. Distribute the public key independently.

## Sprint 4.5 · Signed updates and local host plans

For [verified installation](https://github.com/shady-labs/downbad-infra/issues/78), the signing rehearsal and all six builds passed with a disposable key. Verified vet, race tests, installer syntax, release-plan tests, desktop builds and Windows test cross-compilation. Tests reject tampered assets, modified manifests, tag substitution and missing approval. Native binary rollback keeps the same service, token and checks. Container upgrades remain operator-managed. Verify hosted jobs before merge. No real Windows service restart or production publication was tested.

For [host configuration](https://github.com/shady-labs/downbad-infra/issues/79), a disposable macOS arm64 enrollment used the Sprint 4.5 CLI export twice, applied the same host plan twice, then ran the v1.1.1 reporter, a locally signed update and the restored original sequentially. The loopback receiver saw one report from each with no private target in the payload and unchanged credentials. No production hosts were contacted. Use [host plans](README.md#apply-an-approved-host-plan) for operator approval and rollback. Keep edited targets local.

## Sprint 4.4 · Release safeguards

Enrollment and reporting checks now cover single-use contention, expiration, revoked and replacement identities, cross-host isolation, redirect rejection and bounded requests. Claim tests run on Windows and macOS. All native targets test reporting. These use a synthetic receiver. The API owns database enforcement. See [rotation and recovery](README.md#rotate-a-reporting-credential-or-recover-enrollment).

On macOS arm64, vet, race tests, ten repeated lifecycle runs, Windows test compilation, release-plan checks and the six-target release rehearsal passed. Both Docker builds passed with network disabled during compilation. The previous Go 1.25 image rejected the module’s Go 1.26 minimum. A disposable Linux arm64 container built from the five embedded inputs sent reports to a loopback receiver that returned 204 then 401. No real enrollment or host service was modified.

Check native CI on the standard Intel macOS pool, Windows and Linux. A successful CI run verifies this revision only. No VERSION bump, publication or API pin change. Existing installations need no action. Adoption of the client changes requires a separately authorized release and pin updates.

## Sprint handoff

Follow [team updates](AGENTS.md#team-updates). Lead with the goal and one line per epic across repos. Flag decisions and blockers up front. Keep detailed verification and rollout evidence below the summary or in linked PRs.

Go vet, race tests, four desktop builds, two Linux builds and Windows test compilation passed. Native suites run in CI. VERSION is unchanged. Check the current PR and master runs for final results.

[Sprint epics](https://github.com/orgs/shady-labs/projects/1/views/1) · [All issues](https://github.com/orgs/shady-labs/projects/1/views/2) · [Delivery procedure](AGENTS.md#sprint-delivery)

The roadmap groups existing issues under cross-repository epics. The two performance epics belong to Sprint 5.5. Start with [Sprint 4.4](https://github.com/orgs/shady-labs/projects/1/views/3) for hardening and [Sprint 4.5](https://github.com/orgs/shady-labs/projects/1/views/4) for onboarding. The independent release decision in shady-labs/downbad-infra#25 gates browser authorization. Check live blockers before starting.

At each handoff record the sprint, epics, active PRs and owners, verified revisions, checks run or skipped, remaining dependencies and the next safe release step.

Test old and new client compatibility with the API and rehearse rollback without re-enrollment. Keep VERSION unchanged unless a release is explicitly authorized. Verify all six artifacts and checksums before downstream projects adopt a new pin.

## GitHub Actions

[GitHub Actions](.github/workflows/ci.yml) runs on pull requests to master, pushes to master and manual runs. The initial VERSION tracks the existing v1.1.1 release. Keep publication limited to trusted master after all tests. Use a manual dry run to check the workflow. If publication fails, inspect drafts and tags before retrying. Test a real release only when authorized. Check the current PR and master runs on GitHub. Branch protection remains unchanged.

## One-command releases

Run `go run ./cmd/release-notes -release vX.Y.Z` on clean current master to test, build all six targets, render install.sh, generate checksums, create the draft, verify GitHub digests and publish the formatted page. Use `-dry-run` for a local rehearsal. Reserve `-publish` for manually verified existing drafts. See README for recovery. The command uses the current gh login and no Actions workflow.

Verified vet, race tests, six executable formats, both Windows test compilations, installer syntax, all seven manifest entries and eight download links. An isolated simulated GitHub CLI exercised the full publish command. No public test release or native Windows service test ran. Verify the first real publication and clean module download before pinning it in the API. The desktop UI pins stay independent.

## History import

Imported seven client changes and four merge commits with authorship and times preserved. HISTORY.md maps the rewritten hashes to their originals. Verified every imported blob against its source and checked the Git object graph. The two historical tags refer to the corresponding filtered trees. Keep existing downloads on the API repository. No changes to installed hosts, enrollment, services or endpoint URLs.

## Standalone packaging

[v1.1.1](https://github.com/shady-labs/downbad-agent/releases/tag/v1.1.1) is published and pinned in the production API. The exported Linux installer matches the pilot byte for byte. The dashboard retains its existing desktop URLs and checksums. No host upgrade is needed. Roll back the API deployment if installer delivery regresses.

Go vet and race tests passed on macOS ARM64. Linux tests passed in Docker and both old and new images sent authenticated metrics to an isolated receiver. Built amd64 and arm64 for Linux, Windows and macOS. Compiled the Windows tests without running a native Windows service or reboot test. Keep that check on the desktop adoption checklist.
