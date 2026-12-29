# pninefive agent handoff

## Current priorities and pending decisions

**29 Dec 2026 UTC**

[Interface #157](https://github.com/shady-labs/downbad-interface/issues/157) · See [test selection](README.md#testing) and [contract ownership](ai/README.md). Target parsing moved to `internal/monitortarget`. The hosted install now has a dedicated test file. Probe CI covers module changes. The release plan creates two unsigned test commits in a temporary repo, avoiding local signing prompts.

Darwin ARM64 passed short and normal suites, vet, race, packaging dry run, Windows agent and probe test cross-compiles and probe build. A temporary report test regression failed and the original passed. Review all hosted checks before merge. Published migration remains opt-in. No VERSION, installer payload, pin or signing policy change. Revert the PR to roll back. Windows reboot remains open in [#16](https://github.com/shady-labs/downbad-agent/issues/16).

Keep [v1.6.1](https://github.com/shady-labs/downbad-agent/releases/tag/v1.6.1) as the published baseline. The release owner checks hosted Windows, macOS and Linux installation, packaging and Windows probe service results. This change goes to master only and needs no host update. Keep the [skills enrollment exercise](https://github.com/shady-labs/downbad-skills/blob/master/tests/onboarding.md) aligned with both test packages.

[Live board](https://github.com/orgs/shady-labs/projects/1/views/2) · [Prior handoff and release evidence](https://github.com/shady-labs/downbad-agent/blob/c32d009195af59ce48c3e8b85aacf6297bbc10f1/HANDOFF.md)
