# down bad agent handoff

## Sprint handoff

Follow [team updates](AGENTS.md#team-updates). Lead with the goal and one line per epic across repos. Flag decisions and blockers up front. Keep detailed verification and rollout evidence below the summary or in linked PRs.

Go vet, race tests, four desktop builds, two Linux builds and Windows test compilation passed. Native suites run in CI. VERSION is unchanged. Check the current PR and master runs for final results.

[Sprint epics](https://github.com/orgs/shady-labs/projects/1/views/1) · [All issues](https://github.com/orgs/shady-labs/projects/1/views/2) · [Delivery procedure](AGENTS.md#sprint-delivery)

The roadmap groups existing issues under cross-repository epics. The two performance epics belong to Sprint 5.5. Start with [Sprint 4.4](https://github.com/orgs/shady-labs/projects/1/views/3) for hardening and [Sprint 4.5](https://github.com/orgs/shady-labs/projects/1/views/4) for onboarding. The independent release decision in shady-labs/downbad-infra#25 gates browser authorization. Check live blockers before starting.

At each handoff record the sprint, epics, active PRs and owners, verified revisions, checks run or skipped, remaining dependencies and the next safe release step. This change only documents coordination. No sprint features or releases are included.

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
