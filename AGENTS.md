# pninefive agent

**Signing boundary** — Keep agent-release limited to master with required reviewer approval. Store the release seed and matching public verification variable only in this environment. Check the branch policy and reviewer before every version bump. Distribute the public key independently.

Use lowercase **pninefive** in customer copy. Keep existing commands, package IDs, service names, signed release paths and sign-in origins compatible. Follow [the rename plan](https://github.com/shady-labs/downbad-interface/issues/116) before changing compatibility paths. Use `https://pninefive.xyz` for new customer links. Preserve signed source identifiers, operational settings and changelog history.

## Community probes

Keep the trial foreground only. Require signed device-specific ongoing consent and local Windows approval before installing a separate service. Test with synthetic identities on a disposable Windows runner. Exercise restart, pause, removal, tampered downloads, fallback and version checks. Keep signed update manifests separate from coordinator assignments and stable agent releases. Require a protected reviewer, current green master and explicit publication approval. Never use a live volunteer for a release test.

## Team updates

When asked what's happening with pninefive, what needs attention or what to build next, start with a **live, read-only** check.

1. Read both [Sprint epics](https://github.com/orgs/shady-labs/projects/1/views/1) and [All issues](https://github.com/orgs/shady-labs/projects/1/views/2) on private GitHub Project 1. Use the GitHub connector or authenticated CLI. For a CLI read, run `gh project item-list 1 --owner shady-labs --limit 500 --format json` and compare the item count with `totalCount`. Fetch any remaining pages before claiming full coverage. Check In Progress, blockers and open P1 work, including standalone issues under Later.
2. Cross-check relevant issues, dependencies, comments and open PRs across downbad-interface, downbad-infra, downbad-agent and downbad-skills. Read the Parallel work section of open PRs for unmerged updates and work missing from the board. Verify merges on master and, where applicable, deployment or release evidence before calling work live.
3. Use the [dated handoff](HANDOFF.md#current-priorities-and-pending-decisions) and [roadmap](https://github.com/shady-labs/downbad-interface/blob/master/IDEAS.md) for context. Recheck [regional monitoring](https://github.com/shady-labs/downbad-infra/issues/125) while open. Priority alone does not schedule a sprint. Flag stale or conflicting records. If board access fails, say so, use accessible GitHub evidence and date any fallback. Never infer an empty backlog from a failed or partial read.
4. Brief the teammate on what shipped, what needs attention and the next decision. Group by outcome, link each relevant epic once and call out standalone decisions, blockers and failed or skipped checks. For roadmap questions, lead with the next relevant sprint and its goal. Keep detailed issue lists for explicit requests. Answer narrow questions directly. A status request authorizes no changes.

Keep acceptance evidence in issues and PRs. Brief summaries never reduce the verification required for delivery.

## Keep parallel work visible

The [documentation reminder](.github/workflows/docs.yml) warns on missing additions to the three root docs across the whole PR. Inspect the latest check summary. Review relevance and roadmap impact manually even when green.

- **Before starting**, check the live board, linked issue and open PRs across the four repos for overlapping work. Read the latest PR handoff and compare your branch with current master. Coordinate shared files and contracts. Preserve teammates’ edits when reconciling changes.
- **Before every push**, update this repo’s [handoff](HANDOFF.md), [README](README.md) and [Unreleased notes](CHANGELOG.md#unreleased) with the relevant changes. Date the handoff and record scope, checks, release state, pending decisions and next step. Refresh the top snapshot if priorities changed. Keep setup and component guidance accurate. Avoid duplicate entries or timestamp-only edits.
- **On every push**, keep one current “Parallel work” section in the PR description. Open a draft on the first authorized PR push if work is unfinished. Update that section in place, preserve other authors’ text and link the issue and companion PRs. Include scope, current evidence, blockers, next owner and any merge order. Mark pending checks honestly and update their outcome. Never copy secrets, customer targets or private board content into public updates.
- **Before merging**, reconcile new master and sibling changes. Keep the [shared roadmap](https://github.com/shady-labs/downbad-interface/blob/master/IDEAS.md) current when priorities, scope, decisions or delivery change. Coordinate one web edit per outcome and link it from sibling PRs. Distinguish proposed, merged and verified live work.
- **After merge**, verify deployment or release where applicable. Record evidence and remaining work on the PR or linked issue and reconcile the board. Keep an epic open until its full scope is verified. If a write is outside authorization or access fails, report the outstanding update. These instructions grant no additional permissions.

## Sprint delivery

[Sprint epics](https://github.com/orgs/shady-labs/projects/1/views/1) · [All issues](https://github.com/orgs/shady-labs/projects/1/views/2)

1. For a sprint request, filter both views by the Sprint field (for example `sprint:4.5`). Read every epic, its native sub-issues across repositories, acceptance criteria, blocking links and open PRs. Match milestones by title because numbers differ by repository. Flag missing cards or mismatched scope. Leave Later work unscheduled. A single issue request stays scoped to that issue.
2. Track outcomes, owners, release order and blockers in the delivery plan. Group compatible epics into one delivery plan. Work on independent tasks in parallel where authorized. Give each contributor a separate branch or worktree and avoid overlapping edits. Agree on shared contracts and fixtures first. Continue unblocked work when a prerequisite is pending.
3. Prefer one integrated PR per affected repository per sprint. Separate changes that require independent rollback, publication or review. Link the epic and each covered issue with fully qualified references. Include evidence against each criterion, skipped checks, launch order and rollback instructions. Use plain references for work that needs post-merge verification.
4. Run each repository's checks and a shared end-to-end scenario using disposable data. Refresh README, HANDOFF and Unreleased before pushing. A sprint request does not override release permissions, current checks, existing protections or publication rules. Ship compatible API changes before dependent clients. Verify each rollout before proceeding and stop dependent releases on regressions.
5. Move active cards to In Progress. After authorized delivery, record evidence on each completed issue, close it and verify Done on the board. Keep partial work open with an owner and next step. Close the epic only when all children and the integrated outcome are verified. Report PRs, deployed revisions and outstanding work across repositories.

Test old and new client compatibility with the API and rehearse rollback without re-enrollment. Keep VERSION unchanged unless a release is explicitly authorized. Verify all six artifacts and checksums before downstream projects adopt a new pin.

## Managed agent lifecycle

A stable release now reaches opted-in hosts. Keep the helper separate from reporting privileges. Use only the fixed upstream and pinned verification key. Never accept remote actions, authentication material in update commands or a downgrade. Preserve the local disable path. Rehearse scheduler setup, a rejected activation, restoration, a healthy activation and removal on each disposable hosted OS. Verify a fresh accepted report and unchanged identity. Roll back distribution pins separately from host recovery. Resolve regressions with a new immutable signed release.

## Signed releases and host plans

Keep signing keys out of PRs and test fixtures. Rehearse with ephemeral keys only. Publication needs the dedicated AGENT_SIGNING_SEED secret, a matching AGENT_VERIFY_KEY and separate authorization. Verify all nine assets. Keep the offline agentctl tool independent from reporting. Exercise replay, a rejected change and rollback with a disposable enrollment. Never transmit bindings.json or private targets.

## CI policy

Wait for the current PR checks before merging. Keep tests read-only on GitHub, pin actions by commit and use disposable data. Never pass production credentials to test jobs. Native tests run on Linux, Windows and [standard Intel macOS](https://docs.github.com/en/actions/reference/runners/github-hosted-runners) (`macos-26-intel`) to avoid the hosted Apple silicon queue. Linux also rehearses the six builds, including Darwin arm64, and release notes. A cross-build does not exercise a native Apple silicon runtime. Bump `VERSION` to a new stable `vX.Y.Z` in a PR to publish automatically after the master checks. The first baseline addition does not publish. For a manual run choose **Actions → CI and release → Run workflow** on master. Leave dry run enabled to rehearse. Disable it to publish the version in `VERSION`. The publisher verifies the current master SHA, verifies uploaded checksums and publishes formatted notes. Ordinary merges and PRs never publish. Managed hosts check for signed stable releases. Earlier installations need a local opt-in. The API and dashboard distribute separately pinned downloads.

Keep clients in `cmd/downbad-agent`, the exported Linux bundle in the root installer package and the one-line build files in `installers/linux`. Preserve the five-file allowlist. Keep external calls out of package initialization. Never embed repository directories or credentials.

Use Go 1.27.5 or newer. When upgrading Go, match the full go.mod patch in both Linux builder tags. Verify the identical pinned official image index covers Linux amd64 and arm64, then exercise both images against a disposable report receiver. Run the README checks and `sh scripts/build-desktop-agents.sh <fresh-directory>`. Build Linux amd64 and arm64 and compile the Windows tests for both architectures. For installer changes run the Linux package tests and a container report test with a disposable receiver. Record any missing native OS coverage. Verify the tagged archive with a clean module download before API adoption. Do not change published tags or replace legacy assets.

Release formatting lives in `cmd/release-notes`. Use `-dry-run` for full build rehearsals. Only change VERSION or use `-release` or `-publish` for explicitly authorized publications. Run `bash scripts/test-release-plan.sh` when changing the automation. Preview existing releases without flags and test partial assets and custom notes. Do not create a test release on the public repository.

Follow the version and compatibility instructions in README.md and HISTORY.md.

This repository owns the native Go agent and installer packaging. The Go API owns registration, claims and report ingestion. Coordinate protocol changes with the API before releasing clients. Preserve deployed paths, service IDs, environment names, token formats and on-disk settings. Never commit credentials, installer codes, private targets or personal samples.

Use a short-lived branch from master and a pull request. Keep master protected against direct pushes, deletion and force pushes. Follow [Keep parallel work visible](#keep-parallel-work-visible) on each push. Use synthetic local fixtures and keep actual monitoring off production during tests. Run go vet and race tests and cross-build supported systems. Publish immutable release assets and preserve old downloads. This repository has no Vercel or database deployment.

## Target verification

Resolve the intended host before an installation. Require an existing authorized session and independent host evidence for remote machines. Keep the optional source preflights read-only. Exercise hostname mismatch, existing service, missing prerequisites, SSH consent and denial, redirected output refusal and an authenticated report. A monitor is not evidence of an enrolled machine. Keep links and alert settings in the dashboard.

## Browser enrollment

For combined setup keep `DOWNBAD_MONITOR_TARGET` enrollment-only. Validate it and remove it from the process environment before OS checks or browser launch. Send the exact target only to machine authorization start and require an exact acknowledgment. Never silently retry as host-only. Never include it in diagnostics, the approval URL, polling, service settings or updater state. Require browser approval and verify host telemetry separately from the first uptime result. Keep validation aligned with API coverage_target.go. Exercise refusal, changed or missing acknowledgments and the legacy host-only path.

Keep monitoring independent of MCP authorization. Require explicit browser approval for the chosen workspace even after a valid local proof. Bind a short-lived listener only to 127.0.0.1 on an OS-assigned port. Validate Host, Origin, request ID, method and custom header. Keep codes, proofs, verifiers and tickets out of URLs, redirected output and logs. Preserve the interactive fallback for SSH and older servers.

Run the disposable hosted install checks on all three operating systems. Require browser proof, local service health and a first report. Keep the test receiver isolated from production. Record automatic launch and manual link verification separately.
