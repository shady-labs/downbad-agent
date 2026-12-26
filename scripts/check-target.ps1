# Optional preflight. Use only where local policy permits PowerShell scripts.
param([string]$ExpectedHostName)
$ErrorActionPreference = 'Stop'
if (-not $ExpectedHostName -or [Environment]::MachineName -ine $ExpectedHostName) {
    Write-Output 'Target mismatch. Stop and verify the session.'
    exit 2
}
$cpu = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
if ($cpu -notin @('AMD64','ARM64')) {
    Write-Output 'Unsupported machine architecture.'
    exit 4
}
try {
    $path = Join-Path ([Environment]::GetFolderPath('CommonApplicationData')) 'DownBadAgent'
    $service = Get-Service -Name DownBadAgent -ErrorAction SilentlyContinue -ErrorVariable lookup
    if ($service -or (Test-Path -LiteralPath $path -ErrorAction Stop)) {
        Write-Output 'Existing agent or installation files. Check Infrastructure and the last report before continuing.'
        exit 3
    }
    if ($lookup.Count -ne 1 -or $lookup[0].FullyQualifiedErrorId -notlike 'NoServiceFoundForGivenName,*') {
        throw 'Service status unknown'
    }
} catch {
    Write-Output 'Cannot verify the local service. Check Windows Services.'
    exit 4
}
Write-Output "Hostname matched. Windows $cpu. No standard agent detected. Check the workspace before installing."
exit 0
