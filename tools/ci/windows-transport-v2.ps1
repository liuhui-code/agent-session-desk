# Explicit isolated candidate contract test; never updates an installation.
param(
    [Parameter(Mandatory = $true)][string]$PsmuxBinary,
    [Parameter(Mandatory = $true)][ValidatePattern('^[0-9a-fA-F]{64}$')][string]$PsmuxSHA256,
    [Parameter(Mandatory = $true)][string]$FixtureBinary,
    [Parameter(Mandatory = $true)][string]$ShellBinary,
    [Parameter(Mandatory = $true)][ValidatePattern('^[0-9a-f]{40}$')][string]$ExpectedRevision,
    [ValidateSet('10s', '30m', '8h')][string]$IdleDuration = '8h',
    [string]$EvidenceDirectory = 'build/transport-v2-native',
    [string]$RuntimeDirectory = ''
)
$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest
if (-not $IsWindows) { throw 'Native Windows required; cross compilation is not execution' }
if ((& git rev-parse HEAD).Trim() -cne $ExpectedRevision) { throw 'Different source revision' }
if (@(& git status --porcelain).Count -ne 0) { throw 'Clean source required' }
$evidence = [IO.Path]::GetFullPath($EvidenceDirectory)
if (Test-Path -LiteralPath $evidence) { throw 'Fresh evidence directory required' }
$backend = (Resolve-Path -LiteralPath $PsmuxBinary).Path
$fixture = (Resolve-Path -LiteralPath $FixtureBinary).Path
$shell = (Resolve-Path -LiteralPath $ShellBinary).Path
if ([IO.Path]::GetFileName($backend) -cne 'psmux.exe') { throw 'Original psmux.exe basename required' }
$actual = (Get-FileHash -LiteralPath $backend -Algorithm SHA256).Hash.ToLowerInvariant()
if ($actual -cne $PsmuxSHA256.ToLowerInvariant()) { throw 'Candidate SHA256 mismatch' }
$bundle = ''
if ($RuntimeDirectory) {
    $bundle = (Resolve-Path -LiteralPath $RuntimeDirectory).Path
    if ([IO.Path]::GetFullPath((Join-Path $bundle 'psmux.exe')) -ine $backend) { throw 'Runtime bundle differs from selected binary' }
}
New-Item -ItemType Directory -Path $evidence | Out-Null
$names = @('ASD_PSMUX_TEST_BINARY', 'ASD_PSMUX_TEST_SHA256', 'ASD_FIXTURE_TEST_BINARY',
    'ASD_SHELL_TEST_BINARY', 'ASD_NATIVE_EVIDENCE_DIR', 'ASD_V2_WINDOWS_CANDIDATE', 'ASD_V2_WINDOWS_IDLE', 'ASD_V2_WINDOWS_BUNDLE')
$old = @{}
foreach ($name in $names) { $old[$name] = [Environment]::GetEnvironmentVariable($name, 'Process') }
try {
    $env:ASD_PSMUX_TEST_BINARY = $backend
    $env:ASD_PSMUX_TEST_SHA256 = $actual
    $env:ASD_FIXTURE_TEST_BINARY = $fixture
    $env:ASD_SHELL_TEST_BINARY = $shell
    $env:ASD_NATIVE_EVIDENCE_DIR = Join-Path $evidence 'native'
    $env:ASD_V2_WINDOWS_CANDIDATE = '1'
    $env:ASD_V2_WINDOWS_IDLE = $IdleDuration
    $env:ASD_V2_WINDOWS_BUNDLE = $bundle
    $testArgs = @('test', '-tags', 'transportv2runtime', '-json', '-count=1', '-timeout=9h', '-run', '^TestWindowsTransportV2Candidate')
    $testArgs += './internal/backend'
    & go @testArgs 2>&1 |
        Out-File -LiteralPath (Join-Path $evidence 'test.jsonl') -Encoding utf8
    $exit = $LASTEXITCODE
    $events = @(Get-Content -LiteralPath (Join-Path $evidence 'test.jsonl') | ForEach-Object {
        try { $_ | ConvertFrom-Json } catch { $null }
    } | Where-Object { $null -ne $_ -and $_.PSObject.Properties.Name -contains 'Test' })
    $passes = @($events | Where-Object { $_.Action -eq 'pass' -and $_.Test -eq 'TestWindowsTransportV2CandidateOrdinaryShellIdleAndOriginalRun' })
    $skips = @($events | Where-Object { $_.Action -eq 'skip' })
    $summary = @{
        revision = $ExpectedRevision; candidate_sha256 = $actual; exit_code = $exit
        idle_duration = $IdleDuration; passes = $passes.Count; skips = $skips.Count
        native_executed = ($exit -eq 0 -and $passes.Count -eq 1 -and $skips.Count -eq 0); windows_terminal_desktop = $false
        ordinary_open_terminal = $true; production_default_enabled = $false
        fixed_runtime_bundle = [bool]$bundle
        full_bundle_8h_gate = ($exit -eq 0 -and $passes.Count -eq 1 -and $skips.Count -eq 0 -and $IdleDuration -eq '8h' -and [bool]$bundle)
        idle_8h_gate = ($exit -eq 0 -and $passes.Count -eq 1 -and $skips.Count -eq 0 -and $IdleDuration -eq '8h')
        full_8h_gate = ($exit -eq 0 -and $passes.Count -eq 1 -and $skips.Count -eq 0 -and $IdleDuration -eq '8h' -and [bool]$bundle)
    }
    $summary | ConvertTo-Json | Set-Content -LiteralPath (Join-Path $evidence 'summary.json') -Encoding utf8
    if ($exit -ne 0 -or $passes.Count -ne 1 -or $skips.Count -ne 0) { throw 'Native candidate test failed or skipped; evidence retained' }
} finally {
    foreach ($name in $names) { [Environment]::SetEnvironmentVariable($name, $old[$name], 'Process') }
}
