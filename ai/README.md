# pninefive agent reference

Use the [source map](../README.md#source-map-and-release-boundary) and [test guide](../README.md#testing). The API owns registration, claims and ingestion. This repo has no Vercel or database deployment. Confirm protocol compatibility with old and new clients and rehearse rollback without re-enrollment. Check [release history](../HISTORY.md) and [existing installs](../docs/compatibility.md) before touching identifiers.

## Contracts and test ownership

- `internal/monitortarget` consumes the optional target. Keep URL rules aligned with the API. Test rejection there and authorization responses in `cmd/downbad-agent`. `hosted_machine_test.go` exercises the real host separately from ordinary enrollment tests.
- This repo owns the three [report examples](../testdata). The API keeps small [offline copies](https://github.com/shady-labs/downbad-infra/tree/master/internal/agents/testdata) for `TestObservationContract`. Compare them when the contract changes. Run `TestReportFixtureRoundTrip` here and check old and new ingestion before changing either side. The five-file Linux installer embeds none of the examples.
- Keep shell and PowerShell target checks separate for native host behavior. Keep desktop and probe builds separate for their different pins. The release plan and its disposable test cover publishing intent. Only the hosted Windows runner may run the probe service script. Keep generated assets and scratch scripts in temporary directories.

## Community probes

Keep the trial foreground only. Require signed device-specific ongoing consent and a separate local installation decision on the intended account before installing a service. Keep macOS hosting scoped to the signed-in user and verify updates manually. Keep the short-lived customer review claim out of process arguments, redirected output and logs. Test with synthetic identities and disposable hosts. Exercise restart, pause, removal, tampered downloads, fallback and version checks. Keep signed update manifests separate from coordinator assignments and stable agent releases. Linux manifests must also bind the architecture and use their own release feed. Preserve local opt-out and identity across worker replacement. Require a protected reviewer, current green master and explicit publication approval. Never use a live volunteer for a release test.

## Managed agent lifecycle

A stable release now reaches opted-in hosts. Keep the helper separate from reporting privileges. Use only the fixed upstream and pinned verification key. Never accept remote actions, authentication material in update commands or a downgrade. Preserve the local disable path. Rehearse scheduler setup, a rejected activation, restoration, a healthy activation and removal on each disposable hosted OS. Verify a fresh accepted report and unchanged identity. Roll back distribution pins separately from host recovery. Resolve regressions with a new immutable signed release.

## Signed releases and host plans

Keep signing keys out of PRs and test fixtures. Rehearse with ephemeral keys only. Publication needs the dedicated AGENT_SIGNING_SEED secret, a matching AGENT_VERIFY_KEY and separate authorization. Verify all nine assets. Keep the offline agentctl tool independent from reporting. Exercise replay, a rejected change and rollback with a disposable enrollment. Never transmit bindings.json or private targets.

## Packaging

Keep clients in `cmd/downbad-agent`, the exported Linux bundle in the root installer package and the one-line build files in `installers/linux`. Preserve the five-file allowlist. Keep external calls out of package initialization. Never embed repository directories or credentials.

Use Go 1.27.5 or newer. When upgrading Go, match the full go.mod patch in both Linux builder tags. Verify the identical pinned official image index covers Linux amd64 and arm64, then exercise both images against a disposable report receiver. Run the README checks and `sh scripts/build-desktop-agents.sh <fresh-directory>`. Build Linux amd64 and arm64 and compile the Windows tests for both architectures. For installer changes run the Linux package tests and a container report test with a disposable receiver. Record any missing native OS coverage. Verify the tagged archive with a clean module download before API adoption. Do not change published tags or replace legacy assets.

Release formatting lives in `cmd/release-notes`. Use `-dry-run` for full build rehearsals. Only change VERSION or use `-release` or `-publish` for explicitly authorized publications. Run `bash scripts/test-release-plan.sh` when changing the automation. Preview existing releases without flags and test partial assets and custom notes. Do not create a test release on the public repository.

Follow the version and compatibility instructions in README.md and HISTORY.md.

## Target verification

Resolve the intended host before an installation. Require an existing authorized session and independent host evidence for remote machines. Keep the optional source preflights read-only. Exercise hostname mismatch, existing service, missing prerequisites, SSH consent and denial, redirected output refusal and an authenticated report. A monitor is not evidence of an enrolled machine. Keep links and alert settings in the dashboard.

## Browser enrollment

For combined setup keep `DOWNBAD_MONITOR_TARGET` enrollment-only. Validate it and remove it from the process environment before OS checks or browser launch. Send the exact target only to machine authorization start and require an exact acknowledgment. Never silently retry as host-only. Never include it in diagnostics, the approval URL, polling, service settings or updater state. Require browser approval and verify host telemetry separately from the first uptime result. Keep validation aligned with API coverage_target.go. Exercise refusal, changed or missing acknowledgments and the legacy host-only path.

Keep monitoring independent of MCP authorization. Require explicit browser approval for the chosen workspace even after a valid local proof. Bind a short-lived listener only to 127.0.0.1 on an OS-assigned port. Validate Host, Origin, request ID, method and custom header. Keep codes, proofs, verifiers and tickets out of URLs, redirected output and logs. Preserve the interactive fallback for SSH and older servers.

Run the disposable hosted install checks on all three operating systems. Require browser proof, local service health and a first report. Keep the test receiver isolated from production. Record automatic launch and manual link verification separately.
