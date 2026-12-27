$ErrorActionPreference = 'Stop'
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted' -or $env:RUNNER_OS -ne 'Windows') {
    throw 'The pninefive service rehearsal requires a clean GitHub-hosted Windows runner.'
}
$env:P95_DISPOSABLE_WINDOWS = '1'
try {
    go test -timeout 3m -count=1 -v -run '^TestHostedWindowsService$' ./cmd/pninefive-probe
    if ($LASTEXITCODE -ne 0) { throw 'The Windows service rehearsal failed.' }
} finally {
    Remove-Item Env:P95_DISPOSABLE_WINDOWS
}
