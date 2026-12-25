# down bad agent handoff

## Release notes

Save a GitHub draft and publish it using `go run ./cmd/release-notes -publish vX.Y.Z` from master. See README for asset requirements. Run without -publish for preview. The template is rendered by Go. The GitHub UI does not apply it automatically. The previous Actions preview was blocked by the organization billing lock, so this branch removes that workflow.

The local v1.1.1 preview matched all eight URLs. Simulated API tests cover custom and generated notes, publishing a draft in one update, partial assets, incomplete uploads, concurrent edits and rejection of published releases. The Go suite, vet, installer syntax, Windows test compilation and six target builds passed locally. No public test release was created. Confirm the first real draft publication and links when cutting the next version.

## History import

Imported seven client changes and four merge commits with authorship and times preserved. HISTORY.md maps the rewritten hashes to their originals. Verified every imported blob against its source and checked the Git object graph. The two historical tags refer to the corresponding filtered trees. Keep existing downloads on the API repository. No changes to installed hosts, enrollment, services or endpoint URLs.

## Standalone packaging

[v1.1.1](https://github.com/shady-labs/downbad-agent/releases/tag/v1.1.1) is published and pinned in the production API. The exported Linux installer matches the pilot byte for byte. The dashboard retains its existing desktop URLs and checksums. No host upgrade is needed. Roll back the API deployment if installer delivery regresses.

Go vet and race tests passed on macOS ARM64. Linux tests passed in Docker and both old and new images sent authenticated metrics to an isolated receiver. Built amd64 and arm64 for Linux, Windows and macOS. Compiled the Windows tests without running a native Windows service or reboot test. Keep that check on the desktop adoption checklist.
