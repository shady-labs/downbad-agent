# down bad agent

## Sprint delivery

[Sprint epics](https://github.com/orgs/shady-labs/projects/1/views/1) · [All issues](https://github.com/orgs/shady-labs/projects/1/views/2)

1. For a sprint request, filter both views by the Sprint field (for example `sprint:4.5`). Read every epic, its native sub-issues across repositories, acceptance criteria, blocking links and open PRs. Match milestones by title because numbers differ by repository. Flag missing cards or mismatched scope. Leave Later work unscheduled. A single issue request stays scoped to that issue.
2. List outcomes, owners, release order and blockers. Group compatible epics into one delivery plan. Work on independent tasks in parallel where authorized. Give each contributor a separate branch or worktree and avoid overlapping edits. Agree on shared contracts and fixtures first. Continue unblocked work when a prerequisite is pending.
3. Prefer one integrated PR per affected repository per sprint. Separate changes that require independent rollback, publication or review. Link the epic and each covered issue with fully qualified references. Include evidence against each criterion, skipped checks, launch order and rollback instructions. Use plain references for work that needs post-merge verification.
4. Run each repository's checks and a shared end-to-end scenario using disposable data. Refresh README, HANDOFF and Unreleased before pushing. A sprint request does not override release permissions, current checks, existing protections or publication rules. Ship compatible API changes before dependent clients. Verify each rollout before proceeding and stop dependent releases on regressions.
5. Move active cards to In Progress. After authorized delivery, record evidence on each completed issue, close it and verify Done on the board. Keep partial work open with an owner and next step. Close the epic only when all children and the integrated outcome are verified. Report PRs, deployed revisions and outstanding work across repositories.

Test old and new client compatibility with the API and rehearse rollback without re-enrollment. Keep VERSION unchanged unless a release is explicitly authorized. Verify all six artifacts and checksums before downstream projects adopt a new pin.

## CI policy

Wait for the current PR checks before merging. Keep tests read-only on GitHub, pin actions by commit and use disposable data. Never pass production credentials to test jobs. Native Go tests run on Linux, Windows and macOS. Linux also rehearses the six builds and release notes. Bump `VERSION` to a new stable `vX.Y.Z` in a PR to publish automatically after the master checks. The first baseline addition does not publish. For a manual run choose **Actions → CI and release → Run workflow** on master. Leave dry run enabled to rehearse. Disable it to publish the version in `VERSION`. The publisher verifies the current master SHA, verifies uploaded checksums and publishes formatted notes. Ordinary merges and PRs never publish. Existing installs and API and dashboard pins stay unchanged.

Keep clients in `cmd/downbad-agent`, the exported Linux bundle in the root installer package and the one-line build files in `installers/linux`. Preserve the five-file allowlist. Keep external calls out of package initialization. Never embed repository directories or credentials.

Use Go 1.26+. Run the README checks and `sh scripts/build-desktop-agents.sh <fresh-directory>`. Build Linux amd64 and arm64 and compile the Windows tests for both architectures. For installer changes run the Linux package tests and a container report test with a disposable receiver. Record any missing native OS coverage. Verify the tagged archive with a clean module download before API adoption. Do not change published tags or replace legacy assets.

Release formatting lives in `cmd/release-notes`. Use `-dry-run` for full build rehearsals. Only change VERSION or use `-release` or `-publish` for explicitly authorized publications. Run `bash scripts/test-release-plan.sh` when changing the automation. Preview existing releases without flags and test partial assets and custom notes. Do not create a test release on the public repository.

Follow the version and compatibility instructions in README.md and HISTORY.md.

This repository owns the native Go agent and installer packaging. The Go API owns registration, claims and report ingestion. Coordinate protocol changes with the API before releasing clients. Preserve deployed paths, service IDs, environment names, token formats and on-disk settings. Never commit credentials, installer codes, private targets or personal samples.

Use a short-lived branch from master and a pull request. Keep master protected against direct pushes, deletion and force pushes. Update README.md, HANDOFF.md and CHANGELOG.md before each push. Record tests, release status and follow-up. Use synthetic local fixtures and keep actual monitoring off production during tests. Run go vet and race tests and cross-build supported systems. Publish immutable release assets and preserve old downloads. This repository has no Vercel or database deployment.
