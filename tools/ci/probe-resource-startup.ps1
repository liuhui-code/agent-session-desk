[CmdletBinding()]
param(
    [Parameter(Mandatory)][string]$PsmuxBinary,
    [Parameter(Mandatory)][string]$TerminalBinary,
    [string]$ProductBinary = 'build/asd-windows-native.exe'
)
Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'
$evidence = [IO.Path]::GetFullPath('build/gate-probe')
$experiment = Join-Path $evidence 'runtime'
New-Item -ItemType Directory -Force $experiment | Out-Null
. (Join-Path $PSScriptRoot 'windows-resource-process.ps1')
. (Join-Path $PSScriptRoot 'windows-resource-ui.ps1')
$mux = (Resolve-Path $PsmuxBinary).Path
$product = (Resolve-Path $ProductBinary).Path
$terminal = (Resolve-Path $TerminalBinary).Path
$token = [Guid]::NewGuid().ToString('N')
$namespace = 'asd-gate-' + $token.Substring(0, 12)
$config = Join-Path $experiment 'driver.conf'
"set -g status off`nset -g warm off`nset -g allow-set-title on`nset -g set-titles off`nset -g set-titles-string `"#{pane_title}`"`nset-window-option -g remain-on-exit on`n" | Set-Content -Encoding utf8 $config
$environment = Get-MuxEnvironment $experiment $config
$records = [Collections.Generic.List[object]]::new()
function Mux {
    param([string[]]$Values)
    $p = Start-RecordedProcess $mux (@('-L', $namespace, '-f', $config) + $Values) $environment
    try {
        if (-not $p.process.WaitForExit(5000)) { throw 'Probe control timeout' }
        $out = $p.stdout.GetAwaiter().GetResult()
        $err = $p.stderr.GetAwaiter().GetResult()
        $records.Add(@{ args = $Values; stdout = $out; stderr = $err; code = $p.process.ExitCode })
        if ($p.process.ExitCode -ne 0) { throw "Probe control failed: $err" }
        return $out
    } finally { $p.process.Dispose() }
}
$launch = @('--window', 'new', 'new-tab', '--profile', '{a81a7af0-f002-4a1e-982a-202611280002}', '--title', "ASD Workbench $token", '--useApplicationTitle', '--', $mux, '-L', $namespace, '-f', $config, 'new-session', '-s', 'ui', '-x', '120', '-y', '32', '--', $product, '--backend', $mux, '--runtime-dir', (Join-Path $experiment 'backend'), '--namespace', $namespace, '--inside-terminal', '--window-token', $token)
$child = Start-RecordedProcess $terminal $launch $environment
$failure = $null
try {
    $clock = [Diagnostics.Stopwatch]::StartNew()
    $relayed = $false
    do {
        try { $title = (Mux @('display-message', '-t', 'ui', '-p', '#{pane_title}')).Trim() } catch { $title = '' }
        if ($title -eq 'Agent Session Desk' -and -not $relayed) {
            $null = Mux @('set-option', '-g', 'set-titles', 'on')
            $relayed = $true
        }
        try { $screen = Mux @('capture-pane', '-t', 'ui', '-p') } catch { $screen = '' }
        if ($relayed -and (Test-AsdResourceUIReady $screen 0)) { break }
        Start-Sleep -Milliseconds 100
    } while ($clock.Elapsed.TotalSeconds -lt 25)
    $screen | Set-Content -Encoding utf8 (Join-Path $evidence 'screen.txt')
    if (-not $relayed -or -not (Test-AsdResourceUIReady $screen 0)) { throw 'Real workspace was not ready in owned Terminal' }
    $null = Mux @('send-keys', '-t', 'ui', '-l', 'q')
    Start-Sleep -Milliseconds 500
} catch { $failure = $_.Exception.Message }
finally {
    Get-CimInstance Win32_Process | Where-Object { $_.ExecutablePath -in @($mux, $product, $terminal) } | Select-Object ProcessId, ParentProcessId, CreationDate, ExecutablePath, CommandLine | ConvertTo-Json -Depth 8 | Set-Content -Encoding utf8 (Join-Path $evidence 'identities.json')
    $records.ToArray() | ConvertTo-Json -Depth 10 | Set-Content -Encoding utf8 (Join-Path $evidence 'controls.json')
    try { $null = Mux @('kill-server') } catch { }
    if ($child.process.HasExited) {
        @{ code = $child.process.ExitCode; stdout = $child.stdout.GetAwaiter().GetResult(); stderr = $child.stderr.GetAwaiter().GetResult() } | ConvertTo-Json | Set-Content -Encoding utf8 (Join-Path $evidence 'host-exit.json')
    }
    $child.process.Dispose()
    @{ failure = $failure; title_relayed = $relayed; scope = 'Isolated runner only; real product/Terminal, no user sessions' } | ConvertTo-Json | Set-Content -Encoding utf8 (Join-Path $evidence 'result.json')
}
if ($null -ne $failure) { throw $failure }
