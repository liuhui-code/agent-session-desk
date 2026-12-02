# Helpers extracted unchanged from windows-resources.ps1; caller owns scope.
function Write-Event {
    param([string]$Kind, [object]$Data)
    [ordered]@{ event = $Kind; utc = [DateTime]::UtcNow.ToString('o'); elapsed_ms = $clock.Elapsed.TotalMilliseconds; data = $Data } |
        ConvertTo-Json -Depth 20 -Compress | Add-Content -Encoding utf8 (Join-Path $evidence 'events.jsonl')
}

function Start-RecordedProcess {
    param([string]$Executable, [string[]]$ArgumentList, [hashtable]$Environment = @{}, [switch]$DiscardOutput)
    $info = [Diagnostics.ProcessStartInfo]::new()
    $info.FileName = $Executable
    $info.WorkingDirectory = $experiment
    $info.UseShellExecute = $false
    $info.CreateNoWindow = $true
    $info.RedirectStandardInput = $true
    $info.RedirectStandardOutput = $true
    $info.RedirectStandardError = $true
    foreach ($value in $ArgumentList) { $info.ArgumentList.Add($value) }
    foreach ($key in @($info.Environment.Keys)) {
        if ($key -like 'PSMUX_*' -or $key -in @('TMUX', 'TMUX_PANE', 'TMUX_TMPDIR') -or $key -like 'ASD_FIXTURE_*') {
            [void]$info.Environment.Remove($key)
        }
    }
    foreach ($key in $Environment.Keys) { $info.Environment[$key] = $Environment[$key] }
    $process = [Diagnostics.Process]::new()
    $process.StartInfo = $info
    if (-not $process.Start()) { throw "Could not start $Executable" }
    if ($DiscardOutput) {
        $stdout = [AsdResourcePipeDrainer]::Drain($process.StandardOutput.BaseStream)
        $stderr = [AsdResourcePipeDrainer]::Drain($process.StandardError.BaseStream)
    } else {
        $stdout = $process.StandardOutput.ReadToEndAsync()
        $stderr = $process.StandardError.ReadToEndAsync()
    }
    return [pscustomobject]@{ process = $process; stdout = $stdout; stderr = $stderr }
}

function Get-MuxEnvironment {
    param([string]$DataDirectory, [string]$Config)
    return @{ PSMUX_DATA_DIR = $DataDirectory; PSMUX_CONFIG_FILE = $Config; PSMUX_NO_WARM = '1'; PSMUX_ALLOW_NESTING = '1'; TERM = 'xterm-256color' }
}

# Redirected anonymous pipes use synchronous handles on Windows. Drain each
# long-lived stream on a dedicated bounded reader instead of occupying the
# shared pool needed by other stream continuations. Reader errors remain tasks
# that Close-Case must join; never buffer or discard error results.
function Initialize-AsdResourcePipeDrainer {
    if ('AsdResourcePipeDrainer' -as [type]) { return }
    Add-Type -TypeDefinition @'
using System.IO;
using System.Threading;
using System.Threading.Tasks;
public static class AsdResourcePipeDrainer {
    public static Task Drain(Stream input) {
        return Task.Factory.StartNew(() => input.CopyTo(Stream.Null),
            CancellationToken.None, TaskCreationOptions.LongRunning, TaskScheduler.Default);
    }
}
'@
}
