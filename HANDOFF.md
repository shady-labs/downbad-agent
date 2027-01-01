# pninefive agent handoff

## Public 24-hour probe trials · 1 Jan 2027 UTC

[Infra #223](https://github.com/shady-labs/downbad-infra/issues/223) starts the
first-party trial after verified public pairing. An expired foreground probe
checks the signed `trial-reopen` response at bounded intervals, preserving
the original identity and local measurement cadence. It can continue a retest
or request local background installation after ongoing approval. Deploy the
compatible API and verify signed Windows v0.5.0, Linux v0.3.0 and macOS v0.2.0
before updating the web pins. Public intake and customer checks stay off.

## Delhi probe offer review · 1 Jan 2027 UTC

Review recovery uses the pinned signed Windows, Linux or macOS release from
[pilot controls](https://pninefive.xyz/delhi/pilot). The command verifies the
download and uses the existing paired account. Linux updates can activate a
versioned worker while the original `probe-worker` supervisor stays in place.
No probe build is needed for this documentation update. Customer dispatch stays
closed under [#209](https://github.com/shady-labs/downbad-infra/issues/209).

## Community Probes applications · 1 Jan 2027 UTC

[Community Probes #132](https://github.com/shady-labs/downbad-interface/issues/132) reuses the existing signed Windows v0.4.0, Linux v0.2.0 and macOS v0.1.0 downloads. The API owns account applications, matching, review and signed grants. The web app owns the approval and status screens. The existing worker opens the fixed Delhi pairing address, and the web app routes public applications while preserving private invitations.

- Keep the trial in the foreground. Its local clock starts at the first pairing attempt. Ongoing hosting needs a reviewed, device-bound signed grant and a separate installation decision on the host. Existing update feeds and customer dispatch stay as configured. Public applications get only the first-party health check.
- No new binary, tag or updater change in this PR. Five release hashes and workflow signatures reverified against the now-published assets. Local race tests passed for signed pairing, hosting mode, job validation, connectivity limits and beta rollback, plus a synthetic pending-to-approved first-party worker exchange. No new native service install was exercised.
- The rollout owner verifies the API and web deploys. Keep public intake closed pending [matched measurements #164](https://github.com/shady-labs/downbad-infra/issues/164) and [limited cohort safeguards #165](https://github.com/shady-labs/downbad-infra/issues/165). Keep [customer dispatch #209](https://github.com/shady-labs/downbad-infra/issues/209) off.

## Signed Delhi probe releases · 1 Jan 2027 UTC

The protected workflows published five binaries from `4499b0a` for [agent #64](https://github.com/shady-labs/downbad-agent/issues/64). The signed update manifests for Windows and Linux verified with the pinned publisher key. All five binaries matched an independent rebuild and their workflow signatures and checksums verified. [Windows v0.4.0](https://github.com/shady-labs/downbad-agent/releases/tag/probe-v0.4.0) · [Linux v0.2.0](https://github.com/shady-labs/downbad-agent/releases/tag/probe-linux-v0.2.0) · [macOS v0.1.0](https://github.com/shady-labs/downbad-agent/releases/tag/probe-macos-v0.1.0)

The Intel macOS release gate passed installation, first accepted result, pause, replacement, resume and removal with real launchd and a synthetic coordinator on a disposable runner. Apple silicon passed local fixture tests. The [web guide update](https://github.com/shady-labs/downbad-interface/pull/207) uses the independently verified assets.

Customer dispatch remains off. The existing Delhi host keeps its pairing and first-party scope. [Rollout issue #209](https://github.com/shady-labs/downbad-infra/issues/209) tracks the real host's upgrade, expanded consent and the matched trial.

## Delhi probe build matrix · 1 Jan 2027 UTC

[Agent #64](https://github.com/shady-labs/downbad-agent/issues/64) now covers five builds across Windows x64, Linux x64 and ARM64, and macOS Intel and Apple silicon. Linux and macOS offer paired-user customer-scope review. macOS supports a foreground trial or an approved login agent with manual verified upgrades. The platform build script produces one checksum file and CI compares independent builds. The monitoring agent version and existing updater feeds are unchanged.

- The operator keeps customer dispatch off. Pairing still stays with the same device and account. A host must explicitly review expanded scope. [Matched measurements and host acceptance](https://github.com/shady-labs/downbad-infra/issues/209) remain rollout gates.
- Maintainers prepare new immutable releases only after publication approval and protected review. Verify all binaries and their signed release assets, then update the Delhi guide downloads and platform-specific instructions. Current published builds remain the download defaults until verification. A macOS login agent is active only within the user session. Use `pause` before replacing the worker with an independently verified build.
- Local vet, race tests and release-plan checks passed on Apple silicon. Linux probe suites passed for x64 and ARM64 in disconnected disposable containers. Two clean packages matched all five checksums. The macOS lifecycle fixture mocks launchctl and validates the plist with plutil. Live Mac login-service installation is still pending. The real volunteer's CPU, bandwidth, stop and removal evidence stays on the pilot validation issue.

## New Delhi customer beta · 1 Jan 2027 UTC

[Agent #64](https://github.com/shady-labs/downbad-agent/issues/64) adds a
device-signed customer-scope review from the original paired Windows account
and bounds beta assignments to verified public HTTPS health endpoints. The
installed probe can accept the new jobs and continue its first-party checks
through an older API. Per-request TLS and DNS facts stay source-scoped and
exclude bodies and raw addresses. The [probe guide](docs/probe.md#customer-check-scope)
covers review, scope withdrawal and rollback.

- Deploy the compatible [API #207](https://github.com/shady-labs/downbad-infra/issues/207)
  and [volunteer controls #198](https://github.com/shady-labs/downbad-interface/issues/198)
  before enabling customer dispatch. Mark launch evidence on
  [#209](https://github.com/shady-labs/downbad-infra/issues/209).
- The existing paired host decides whether to approve the expanded workload.
  Verify the protected publisher and obtain separate publication approval
  before signing and distributing any new probe release. Keep the current
  version, seed, supervisor and service identity. Linux keeps the v1
  workload and its existing public-locator browser handoff. Disable customer
  dispatch first on regression.
- Local full race tests and vet passed. The restricted target, signed review,
  rollback, DNS and disposable TLS fixtures passed. Windows x64 and both Linux
  architecture builds verified their checksums. The offline SCM fixture now
  validates the signed versioned poll before recording its budget rollover
  marker. Native hosted CI remains the Windows service gate.

## Planned Sprint 5.5 detection · 30 Dec 2026 UTC

[Agent #17](https://github.com/shady-labs/downbad-agent/issues/17) starts with Linux and Docker. Follow the [shared roadmap](https://github.com/shady-labs/downbad-interface/blob/master/IDEAS.md) and coordinate with [private dashboard #54](https://github.com/shady-labs/downbad-interface/issues/54). This is planning only. No release, collection or new privileges are authorized.

- API owners define [source consent, allowed fields and deletion](https://github.com/shady-labs/downbad-infra/issues/198) first. Agent maintainers then implement [opt-in controls](https://github.com/shady-labs/downbad-agent/issues/11) and bounded [host](https://github.com/shady-labs/downbad-agent/issues/12) and [container](https://github.com/shady-labs/downbad-agent/issues/13) summaries. Distinguish a captured event from a snapshot difference and a collection gap.
- Before a limited pilot, the release owner and independent security reviewer must verify [#201](https://github.com/shady-labs/downbad-infra/issues/201) on disposable hosts. Tests for resource overhead, ordinary report cadence, denied permissions, opt-out, deletion and rollback are pending. Keep any binary release subject to separate approval.

## Linux signed probe updates · 30 Dec 2026

Adds a fixed Linux supervisor with architecture-bound signed worker manifests, a separate `probe-linux-v*` feed, daily reserved checks, local `updates-on`/`updates-off`, cache re-verification and rollback after failed activation or later restart. Existing manual installs stay opted out until a local upgrade and explicit enable. Identity and budget files are untouched by replacement. The Windows channel and stable VERSION remain unchanged.

Synthetic native Linux tests cover healthy and cached activation, wrong keys, tampering, downgrade refusal, offline checks, failed executables, early/later crashes, restart fallback and cancellation after disabling updates. macOS full race/vet and web checks pass. Two clean Linux builds match. The read-only `probe-release -verify-linux DIRECTORY` command independently checks downloaded architecture-bound signatures, versions and digests; ephemeral bundle tests pass. Hosted Linux race, Windows compatibility, release publication and operational migration remain pending. The signing environment was read: only master is allowed and lakgarg is the required reviewer. No environment setting or signing material was changed. Publishing the first Linux prerelease needs explicit authorization and protected reviewer approval; tests never use a volunteer or production signing keys.

Owner: PR author. Next: hosted checks, review/merge with the companion web terms, then protected release and upgrade the already-consenting host in place. Rollback uses the retained previous worker or a local supervisor binary restore; preserve enrollment. Project board access remains unavailable (missing read:project); current relevant PRs were checked and none overlapped at start.

## Initial Linux Delhi support · 30 Dec 2026

Linux x64/ARM64 now have terminal and explicit SSH pairing (`connect --headless`), owner-only state, reproducible source builds and a systemd user service for ongoing hosting. Installation needs a fresh signed ongoing grant and local terminal confirmation. Tests cover missing consent, failed installation rollback, existing units, escaping and pause/resume/removal without rotating identity. Service startup rechecks ongoing authority. The initial rollout used manual Linux updates; the signed-update work above supersedes that behavior. The Windows publisher and update feed are unchanged. No API/schema migration or public signed Linux release.

The companion interface selects the actual target independently of browser OS and explains Linux ongoing terms and controls. Native Linux x64 probe tests, macOS complete/race suites, vet, Linux x64/ARM64 builds and Windows cross-compilation passed. The Linux service sandbox was verified with a no-network disposable command. Native ARM64 and Windows service coverage remain CI responsibilities; the disposable API fixture is not configured locally. Live pairing and a fresh accepted measurement remain pending. Project board read failed (missing read:project scope); accessible issues/open PRs were checked. Owner: PR author; next: CI review, interface deployment and coordinator enrollment. Rollback disables/removes the Linux user unit before reverting source/UI and preserves the identity if reverting only the binary.

## Current priorities and pending decisions

**29 Dec 2026 UTC**

[Interface #157](https://github.com/shady-labs/downbad-interface/issues/157) · The second pass split browser enrollment into request, polling, approval and installation. Managed updates now separate command dispatch from file replacement and rollback. See the [source map](README.md#source-map-and-release-boundary) for entry points and focused tests. No protocol, service identity, installer or pin change.

On Apple silicon, short and full suites, vet, race, release plan, six-target dry run and desktop builds passed. Windows and Linux agent tests and Windows probe tests cross-compiled. New tests cover manual retry, check-only behavior and disabling automatic updates during staging. The local run skipped the hosted install, Windows target check and optional isolated probe API.

The PR owner checks hosted Linux, macOS and Windows results before merge. Revert this PR to roll back source. Keep [v1.6.1](https://github.com/shady-labs/downbad-agent/releases/tag/v1.6.1) published until a separately approved release. Existing hosts stay unchanged. Windows reboot remains open in [#16](https://github.com/shady-labs/downbad-agent/issues/16).

[Live board](https://github.com/orgs/shady-labs/projects/1/views/2) · [Prior handoff and release evidence](https://github.com/shady-labs/downbad-agent/blob/c32d009195af59ce48c3e8b85aacf6297bbc10f1/HANDOFF.md)
