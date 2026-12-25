# down bad agent handoff

## Release notes

Use [.github/RELEASE_TEMPLATE.md](.github/RELEASE_TEMPLATE.md) manually for future GitHub releases. This documentation PR refreshes the v1.1.1 write-up without rebuilding published assets or moving its tag. Check the live title, the eight download links and the setup links against the tagged README. Current master includes later dependency updates, so verify v1.1.1 against its published checksums.

Local checks passed for Go module verification, vet, race tests, installer syntax, six target builds and cross-compilation of both Windows test binaries. The draft links match all eight release assets and the tagged installation guide. No runtime deployment is needed.

## History import

Imported seven client changes and four merge commits with authorship and times preserved. HISTORY.md maps the rewritten hashes to their originals. Verified every imported blob against its source and checked the Git object graph. The two historical tags refer to the corresponding filtered trees. Keep existing downloads on the API repository. No changes to installed hosts, enrollment, services or endpoint URLs.

## Standalone packaging

[v1.1.1](https://github.com/shady-labs/downbad-agent/releases/tag/v1.1.1) is published and pinned in the production API. The exported Linux installer matches the pilot byte for byte. The dashboard retains its existing desktop URLs and checksums. No host upgrade is needed. Roll back the API deployment if installer delivery regresses.

Go vet and race tests passed on macOS ARM64. Linux tests passed in Docker and both old and new images sent authenticated metrics to an isolated receiver. Built amd64 and arm64 for Linux, Windows and macOS. Compiled the Windows tests without running a native Windows service or reboot test. Keep that check on the desktop adoption checklist.
