# down bad agent

## CI policy

Wait for the current PR checks before merging. Keep tests read-only on GitHub, pin actions by commit and use disposable data. Never pass production credentials to test jobs. Native Go tests run on Linux, Windows and macOS. Linux also rehearses the six builds and release notes. Bump `VERSION` to a new stable `vX.Y.Z` in a PR to publish automatically after the master checks. The first baseline addition does not publish. For a manual run choose **Actions → CI and release → Run workflow** on master. Leave dry run enabled to rehearse. Disable it to publish the version in `VERSION`. The publisher verifies the current master SHA, verifies uploaded checksums and publishes formatted notes. Ordinary merges and PRs never publish. Existing installs and API and dashboard pins stay unchanged.

Keep clients in `cmd/downbad-agent`, the exported Linux bundle in the root installer package and the one-line build files in `installers/linux`. Preserve the five-file allowlist. Keep external calls out of package initialization. Never embed repository directories or credentials.

Use Go 1.26+. Run the README checks and `sh scripts/build-desktop-agents.sh <fresh-directory>`. Build Linux amd64 and arm64 and compile the Windows tests for both architectures. For installer changes run the Linux package tests and a container report test with a disposable receiver. Record any missing native OS coverage. Verify the tagged archive with a clean module download before API adoption. Do not change published tags or replace legacy assets.

Release formatting lives in `cmd/release-notes`. Use `-dry-run` for full build rehearsals. Only change VERSION or use `-release` or `-publish` for explicitly authorized publications. Run `bash scripts/test-release-plan.sh` when changing the automation. Preview existing releases without flags and test partial assets and custom notes. Do not create a test release on the public repository.

Follow the version and compatibility instructions in README.md and HISTORY.md.

This repository owns the native Go agent and installer packaging. The Go API owns registration, claims and report ingestion. Coordinate protocol changes with the API before releasing clients. Preserve deployed paths, service IDs, environment names, token formats and on-disk settings. Never commit credentials, installer codes, private targets or personal samples.

Use a short-lived branch from master and a pull request. Keep master protected against direct pushes, deletion and force pushes. Update README.md, HANDOFF.md and CHANGELOG.md before each push. Record tests, release status and follow-up. Use synthetic local fixtures and keep actual monitoring off production during tests. Run go vet and race tests and cross-build supported systems. Publish immutable release assets and preserve old downloads. This repository has no Vercel or database deployment.
