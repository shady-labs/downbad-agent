$ErrorActionPreference = 'Stop'
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted' -or $env:RUNNER_OS -ne 'Windows') {
    throw 'The pninefive service rehearsal requires a clean GitHub-hosted Windows runner.'
}
$env:P95_DISPOSABLE_WINDOWS = '1'
try {
    go test -timeout 3m -count=1 -v -run '^TestHostedWindowsService$' ./cmd/pninefive-probe | Tee-Object -Variable result
    if ($LASTEXITCODE -ne 0 -or -not ($result -match '^--- PASS: TestHostedWindowsService ')) {
        throw 'TestHostedWindowsService failed, was skipped or did not run.'
    }
} finally {
    Remove-Item Env:P95_DISPOSABLE_WINDOWS
}
