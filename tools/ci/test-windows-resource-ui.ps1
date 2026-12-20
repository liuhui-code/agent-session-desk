[CmdletBinding()]
param()
# Pure command-routing regression; real Tab/ConPTY/resource evidence is separate.
Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot 'windows-resource-ui.ps1')
$script:sent = [Collections.Generic.List[string]]::new()
$script:childInput = [Collections.Generic.List[string]]::new()
$script:focus = 'terminal'
$script:help = $false
$script:ignoreF6 = $false
$empty = Get-Content -Raw (Join-Path $PSScriptRoot 'testdata/resource-empty-workspace.txt')
$process = [pscustomobject]@{ exited = $false; ExitCode = 0 }
$process | Add-Member -MemberType ScriptMethod -Name WaitForExit -Value { param($Milliseconds) return $this.exited }
$script:held = @{ '42:100' = [pscustomobject]@{ process = $process } }
$case = [pscustomobject]@{ id = 'managed-1'; ui_target = 'ui1:.%0'; ui_name = 'ui1'; ui_identity = [pscustomobject]@{ process_id = 42; creation_filetime = '100' }; count = 1; ui_focus = 'terminal'; ui_window = [pscustomobject]@{ identity = @{ hwnd = '7' } } }
function Invoke-Mux {
    param($Case, [string[]]$ArgumentList, [switch]$Driver)
    if (-not $Driver) { throw 'UI control escaped its measurement driver.' }
    if ($ArgumentList[0] -eq 'capture-pane') {
        if ($script:help) { return "│ Quick start │`n│ F6 Return to navigation/terminal focus │`n│ Tab All shortcuts │ Esc Close │" }
        if ($Case.count -eq 0) { return $empty }
        return "session-00`nfixture data"
    }
    if ($ArgumentList[0] -eq 'send-keys') {
        $key = $ArgumentList[-1]; $script:sent.Add($key)
        if ($key -eq 'F6') {
            if (-not $script:ignoreF6) { $script:focus = 'management' }
        }
        elseif ($script:focus -eq 'terminal') { $script:childInput.Add($key) }
        elseif ($key -eq '?') { $script:help = $true }
        elseif ($key -eq 'Escape') { $script:help = $false }
        elseif ($key -eq 'q' -and -not $script:help) { $script:held['42:100'].process.exited = $true }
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
if (($script:sent -join ',') -ne 'F6,?,Escape,q' -or $script:childInput.Count -ne 0) { throw 'Exit keys reached the child terminal or skipped confirmed management focus.' }
$script:sent.Clear(); $script:childInput.Clear(); $script:focus = 'management'
$process.exited = $false; $case.ui_focus = 'management'; $case.count = 0; $case.ui_target = 'ui2:.%0'; $case.ui_name = 'ui2'
Stop-Manager $case
if (($script:sent -join ',') -ne 'q') { throw 'Management focus was toggled back into terminal before exit.' }
$script:sent.Clear(); $script:focus = 'unknown'; $case.ui_focus = $null; $case.count = 1; $case.ui_target = 'ui3:.%0'
$rejected = $false
try { Stop-Manager $case } catch { $rejected = $_.Exception.Message -eq 'Resource UI focus is unknown; no exit text was sent.' }
if (-not $rejected -or $script:sent.Count -ne 0) { throw 'Unknown focus allowed exit input.' }
if ((Get-AsdResourceUIFocus "session-00`nfixture data" 'terminal') -ne 'terminal') { throw 'Confirmed fixture terminal was not recognized.' }
$rejected = $false
try { $null = Get-AsdResourceUIFocus "session-00`nfixture data" } catch { $rejected = $true }
if (-not $rejected) { throw 'Text without a fixture ACK was mistaken for terminal ownership.' }
$rejected = $false
try { $null = Get-AsdResourceUIFocus "Navigation: q Quit in child output`nunknown owner" } catch { $rejected = $true }
if (-not $rejected) { throw 'A mode word in child output was mistaken for the UI footer.' }
$script:sent.Clear(); $script:childInput.Clear(); $script:ignoreF6 = $true
$script:focus = 'terminal'; $case.ui_focus = 'terminal'; $case.ui_target = 'ignored-f6:.%0'
$rejected = $false
try { Stop-Manager $case } catch { $rejected = $_.Exception.Message -match 'did not confirm management focus' }
if (-not $rejected -or ($script:sent -join ',') -ne 'F6,?' -or ($script:childInput -join ',') -ne '?') { throw 'Unconfirmed F6 delivered a quit key or retried a probe.' }
$script:ignoreF6 = $false
$legacy = Join-Path $PSScriptRoot '../../docs/testing/results/2026-11-23-tab-resource-host-evidence/sources/windows-resource-ui.ps1'
# This archived helper is byte-identical to f88ed46 (recorded SHA256 in ADR).
. $legacy
$legacyAccepted = Test-AsdResourceUIReady $empty 0
. (Join-Path $PSScriptRoot 'windows-resource-ui.ps1')
if ($legacyAccepted) { throw 'The fixed legacy characterization changed unexpectedly.' }
if (-not (Test-AsdResourceUIReady $empty 0)) { throw 'Actual current empty workspace was not accepted.' }
foreach ($errorText in @('Connecting to the original terminal…', 'Terminal not interactive: stream failed', 'Reconnecting · read-only last observed screen', 'Read-only last observed screen', 'Terminal disconnected: stale')) {
    if (Test-AsdResourceUIReady "session-00`n$errorText" 1) { throw 'A disconnected or connecting Tab was accepted.' }
}
if (Test-AsdResourceUIReady "  session-00      Read-only  `r`nfixture data" 1) { throw 'A compact read-only Tab was accepted.' }
if (Test-AsdResourceUIReady "Read-only`nsession-00`nfixture data" 1) { throw 'A standalone read-only label was accepted.' }
if (-not (Test-AsdResourceUIReady "session-00`nfixture data" 1)) { throw 'Preliminary normal Tab screen was not recognized.' }
if (Test-AsdResourceUIReady "No open views`nunknown owner" 0) { throw 'Unknown empty workspace was accepted.' }
if (-not (Test-AsdResourceUIReady ($empty -replace '\r?\n', "`r`n") 0)) { throw 'The current Windows line endings were not accepted.' }
if (Test-AsdResourceUIReady ($empty.Replace('WORKSPACE', 'Other output')) 0) { throw 'The empty-state message without WORKSPACE was accepted.' }
if (Test-AsdResourceUIReady ($empty.Replace('Navigation', 'Terminal')) 0) { throw 'The empty-state message without the Navigation badge was accepted.' }
if (Test-AsdResourceUIReady "$empty`nOther output" 0) { throw 'An earlier Navigation line was mistaken for the bottom badge.' }
'Resource UI routing/ready guards passed. Unit substitutes only; original HWND and fixture ACK are independently required by native resource execution.'

# Nonzero exits retain an owned-pane diagnostic and keep the original gate.
$evidence = Join-Path ([IO.Path]::GetTempPath()) ('asd-resource-exit-test-' + [Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $evidence | Out-Null
try {
    $script:focus = 'terminal'; $case.ui_focus = 'terminal'; $case.ui_target = 'ui-fail:.%0'; $case.ui_name = 'ui-fail'
    $process.exited = $false; $process.ExitCode = 1; $rejected = $false
    try { Stop-Manager $case } catch { $rejected = $_.Exception.Message -eq 'TUI exited with a failure status.' }
    $diagnostic = Join-Path $evidence 'managed-1-ui-fail-exit-failed.txt'
    if (-not $rejected -or -not (Test-Path -LiteralPath $diagnostic) -or (Get-Content -Raw $diagnostic) -notmatch 'fixture data') { throw 'Nonzero exit gate or owned diagnostic was lost.' }
} finally { Remove-Item -LiteralPath $evidence -Recurse -Force }
