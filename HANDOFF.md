# down bad agent handoff

## History import

Imported seven client changes and four merge commits with authorship and times preserved. HISTORY.md maps the rewritten hashes to their originals. Verified every imported blob against its source and checked the Git object graph. The two historical tags refer to the corresponding filtered trees. Keep existing downloads on the API repository. No changes to installed hosts, enrollment, services or endpoint URLs.

## Standalone packaging

After merge publish v1.1.1 from master, then pin it in the API split PR. The exported Linux installer matches the pilot byte for byte. The dashboard retains its existing desktop URLs and checksums. No host upgrade is needed. Roll back the API deployment if installer delivery regresses.

Go vet and race tests passed on macOS ARM64. Linux tests passed in Docker and both old and new images sent authenticated metrics to an isolated receiver. Built amd64 and arm64 for Linux, Windows and macOS. Compiled the Windows tests without running a native Windows service or reboot test. Keep that check on the desktop adoption checklist.
