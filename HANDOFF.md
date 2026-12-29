# pninefive agent handoff

## Current priorities and pending decisions

**29 Dec 2026 UTC**

[Interface #157](https://github.com/shady-labs/downbad-interface/issues/157) · The second pass split browser enrollment into request, polling, approval and installation. Managed updates now separate command dispatch from file replacement and rollback. See the [source map](README.md#source-map-and-release-boundary) for entry points and focused tests. No protocol, service identity, installer or pin change.

On Apple silicon, short and full suites, vet, race, release plan, six-target dry run and desktop builds passed. Windows and Linux agent tests and Windows probe tests cross-compiled. New tests cover manual retry, check-only behavior and disabling automatic updates during staging. The local run skipped the hosted install, Windows target check and optional isolated probe API.

The PR owner checks hosted Linux, macOS and Windows results before merge. Revert this PR to roll back source. Keep [v1.6.1](https://github.com/shady-labs/downbad-agent/releases/tag/v1.6.1) published until a separately approved release. Existing hosts stay unchanged. Windows reboot remains open in [#16](https://github.com/shady-labs/downbad-agent/issues/16).

[Live board](https://github.com/orgs/shady-labs/projects/1/views/2) · [Prior handoff and release evidence](https://github.com/shady-labs/downbad-agent/blob/c32d009195af59ce48c3e8b85aacf6297bbc10f1/HANDOFF.md)
