[CmdletBinding()]
param()
# Pure command-routing regression; real Tab/ConPTY/resource evidence is separate.
Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot 'windows-resource-ui.ps1')
$script:sent = [Collections.Generic.List[string]]::new()
$script:childInput = [Collections.Generic.List[string]]::new()
$script:focus = 'terminal'
$process = [pscustomobject]@{ exited = $false; ExitCode = 0 }
$process | Add-Member -MemberType ScriptMethod -Name WaitForExit -Value { param($Milliseconds) return $this.exited }
$script:held = @{ '42:100' = [pscustomobject]@{ process = $process } }
$case = [pscustomobject]@{ id = 'managed-1'; ui_target = 'ui1:.%0'; ui_name = 'ui1'; ui_identity = [pscustomobject]@{ process_id = 42; creation_filetime = '100' }; ui_focus = 'terminal'; ui_window = [pscustomobject]@{ identity = @{ hwnd = '7' } } }
function Invoke-Mux {
    param($Case, [string[]]$ArgumentList, [switch]$Driver)
    if (-not $Driver) { throw 'UI control escaped its measurement driver.' }
    if ($ArgumentList[0] -eq 'capture-pane') {
        $footer = switch ($script:focus) { 'terminal' { '' } 'management' { 'Navigation: n New F6 Terminal ? Help q Quit' } default { 'unknown owner' } }
        return "session-00`nfixture data`n$footer"
    }
    if ($ArgumentList[0] -eq 'send-keys') {
        $key = $ArgumentList[-1]; $script:sent.Add($key)
        if ($key -eq 'F6') { $script:focus = 'management' }
        elseif ($script:focus -eq 'terminal') { $script:childInput.Add($key) }
        elseif ($key -eq 'q') { $script:held['42:100'].process.exited = $true }
        return ''
    }
    if ($ArgumentList[0] -eq 'kill-session') { return '' }
    throw 'Unexpected driver operation.'
}
function Write-Event { param($Kind, $Data) }
function Assert-AsdResourceWindow {
    param($Window, $Bindings = 1)
    if ($null -eq $Window -or ($Bindings -eq 0 -and -not $process.exited)) { throw 'Window released before normal product exit.' }
}
function Wait-AsdResourceWindowClosed { param($Window) }
Stop-Manager $case
if (($script:sent -join ',') -ne 'F6,q' -or $script:childInput.Count -ne 0) { throw 'Exit keys reached the child terminal or skipped confirmed management focus.' }
$script:sent.Clear(); $script:childInput.Clear(); $script:focus = 'management'
$process.exited = $false; $case.ui_focus = 'management'; $case.ui_target = 'ui2:.%0'; $case.ui_name = 'ui2'
Stop-Manager $case
if (($script:sent -join ',') -ne 'q') { throw 'Management focus was toggled back into terminal before exit.' }
$script:sent.Clear(); $script:focus = 'unknown'; $case.ui_focus = $null; $case.ui_target = 'ui3:.%0'
$rejected = $false
try { Stop-Manager $case } catch { $rejected = $_.Exception.Message -eq 'Resource UI focus is unknown; no exit text was sent.' }
if (-not $rejected -or $script:sent.Count -ne 0) { throw 'Unknown focus allowed exit input.' }
if ((Get-AsdResourceUIFocus "session-00`nfixture data" $true) -ne 'terminal') { throw 'Confirmed fixture terminal was not recognized.' }
$rejected = $false
try { $null = Get-AsdResourceUIFocus "session-00`nfixture data" } catch { $rejected = $true }
if (-not $rejected) { throw 'Text without a fixture ACK was mistaken for terminal ownership.' }
$rejected = $false
try { $null = Get-AsdResourceUIFocus "Navigation: q Quit in child output`nunknown owner" } catch { $rejected = $true }
if (-not $rejected) { throw 'A mode word in child output was mistaken for the UI footer.' }
$empty = Get-Content -Raw (Join-Path $PSScriptRoot 'testdata/resource-empty-workspace.txt')
$legacy = Join-Path $PSScriptRoot '../../docs/testing/results/2026-11-23-tab-resource-host-evidence/sources/windows-resource-ui.ps1'
# This archived helper is byte-identical to f88ed46 (recorded SHA256 in ADR).
. $legacy
$legacyAccepted = Test-AsdResourceUIReady $empty 0
. (Join-Path $PSScriptRoot 'windows-resource-ui.ps1')
if ($legacyAccepted) { throw 'The fixed legacy characterization changed unexpectedly.' }
if (-not (Test-AsdResourceUIReady $empty 0)) { throw 'Actual current empty workspace was not accepted.' }
foreach ($errorText in @('Connecting to the original terminal…', 'Terminal not interactive: stream failed', 'Reconnecting · read-only last observed screen')) {
    if (Test-AsdResourceUIReady "session-00`n$errorText" 1) { throw 'A disconnected or connecting Tab was accepted.' }
}
if (-not (Test-AsdResourceUIReady "session-00`nfixture data" 1)) { throw 'Preliminary normal Tab screen was not recognized.' }
if (Test-AsdResourceUIReady "No open views`nunknown owner" 0) { throw 'Unknown empty workspace was accepted.' }
'Resource UI routing/ready guards passed. Unit substitutes only; original HWND and fixture ACK are independently required by native resource execution.'

# Nonzero exits retain an owned-pane diagnostic and keep the original gate.
$evidence = Join-Path ([IO.Path]::GetTempPath()) ('asd-resource-exit-test-' + [Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $evidence | Out-Null
try {
    $script:focus = 'management'; $case.ui_focus = 'management'; $case.ui_target = 'ui-fail:.%0'; $case.ui_name = 'ui-fail'
    $process.exited = $false; $process.ExitCode = 1; $rejected = $false
    try { Stop-Manager $case } catch { $rejected = $_.Exception.Message -eq 'TUI exited with a failure status.' }
    $diagnostic = Join-Path $evidence 'managed-1-ui-fail-exit-failed.txt'
    if (-not $rejected -or -not (Test-Path -LiteralPath $diagnostic) -or (Get-Content -Raw $diagnostic) -notmatch 'fixture data') { throw 'Nonzero exit gate or owned diagnostic was lost.' }
} finally { Remove-Item -LiteralPath $evidence -Recurse -Force }
