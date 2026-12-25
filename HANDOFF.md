# down bad agent handoff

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
