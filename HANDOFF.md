# pninefive agent handoff

## Linux Delhi support · 30 Dec 2026

Linux x64/ARM64 now have terminal and explicit SSH pairing (`connect --headless`), owner-only state, reproducible source builds and a systemd user service for ongoing hosting. Installation needs a fresh signed ongoing grant and local terminal confirmation. Tests cover missing consent, failed installation rollback, existing units, escaping and pause/resume/removal without rotating identity. Service startup rechecks ongoing authority. Linux updates are manual; the Windows publisher and update feed are unchanged. No API/schema migration or public signed Linux release.

The companion interface selects the actual target independently of browser OS and explains Linux ongoing terms and controls. Native Linux x64 probe tests, macOS complete/race suites, vet, Linux x64/ARM64 builds and Windows cross-compilation passed. The Linux service sandbox was verified with a no-network disposable command. Native ARM64 and Windows service coverage remain CI responsibilities; the disposable API fixture is not configured locally. Live pairing and a fresh accepted measurement remain pending. Project board read failed (missing read:project scope); accessible issues/open PRs were checked. Owner: PR author; next: CI review, interface deployment and coordinator enrollment. Rollback disables/removes the Linux user unit before reverting source/UI and preserves the identity if reverting only the binary.

## Current priorities and pending decisions

**29 Dec 2026 UTC**

[Interface #157](https://github.com/shady-labs/downbad-interface/issues/157) · The second pass split browser enrollment into request, polling, approval and installation. Managed updates now separate command dispatch from file replacement and rollback. See the [source map](README.md#source-map-and-release-boundary) for entry points and focused tests. No protocol, service identity, installer or pin change.

On Apple silicon, short and full suites, vet, race, release plan, six-target dry run and desktop builds passed. Windows and Linux agent tests and Windows probe tests cross-compiled. New tests cover manual retry, check-only behavior and disabling automatic updates during staging. The local run skipped the hosted install, Windows target check and optional isolated probe API.

The PR owner checks hosted Linux, macOS and Windows results before merge. Revert this PR to roll back source. Keep [v1.6.1](https://github.com/shady-labs/downbad-agent/releases/tag/v1.6.1) published until a separately approved release. Existing hosts stay unchanged. Windows reboot remains open in [#16](https://github.com/shady-labs/downbad-agent/issues/16).

[Live board](https://github.com/orgs/shady-labs/projects/1/views/2) · [Prior handoff and release evidence](https://github.com/shady-labs/downbad-agent/blob/c32d009195af59ce48c3e8b85aacf6297bbc10f1/HANDOFF.md)
