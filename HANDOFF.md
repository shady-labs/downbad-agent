# down bad agent handoff

## Release notes

The publication workflow uses cmd/release-notes and .github/RELEASE_TEMPLATE.md from master. Only the formatting job requests contents write. PR previews read v1.1.1. Keep all asset uploads before publication, preserve author notes and avoid inferred upgrade, signing or testing claims. See README for retry instructions.

Passed local vet, race tests, installer syntax, six target builds and Windows test compilation. Previewed all eight v1.1.1 download links without editing the release. The write path was tested with simulated API responses. Confirm the next genuine publication in Actions. No new agent build or API deployment is needed for these docs and tooling.

## History import

Imported seven client changes and four merge commits with authorship and times preserved. HISTORY.md maps the rewritten hashes to their originals. Verified every imported blob against its source and checked the Git object graph. The two historical tags refer to the corresponding filtered trees. Keep existing downloads on the API repository. No changes to installed hosts, enrollment, services or endpoint URLs.

## Standalone packaging

[v1.1.1](https://github.com/shady-labs/downbad-agent/releases/tag/v1.1.1) is published and pinned in the production API. The exported Linux installer matches the pilot byte for byte. The dashboard retains its existing desktop URLs and checksums. No host upgrade is needed. Roll back the API deployment if installer delivery regresses.

Go vet and race tests passed on macOS ARM64. Linux tests passed in Docker and both old and new images sent authenticated metrics to an isolated receiver. Built amd64 and arm64 for Linux, Windows and macOS. Compiled the Windows tests without running a native Windows service or reboot test. Keep that check on the desktop adoption checklist.
