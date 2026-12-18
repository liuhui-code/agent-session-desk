# Session-local native editing. Never changes a profile or history policy.
if (!(Test-Path Function:PSConsoleHostReadLine)) { return }
$activeModule = @(Get-Module PSReadLine)
if ($activeModule.Count -ne 1) { return }
$commands = $activeModule[0].ExportedCommands
$keyHandler = $commands['Set-PSReadLineKeyHandler']
if ($null -eq $keyHandler) { return }

foreach ($completion in @('MenuComplete', 'TabCompleteNext')) {
    try {
        & $keyHandler -Key Tab -Function $completion -ErrorAction Stop
        break
    } catch {
        # Older readers can support native cycling without a menu.
    }
}

try {
    $option = $commands['Set-PSReadLineOption']
    if ($null -eq $option -or !$option.Parameters.ContainsKey('PredictionSource')) { return }
    & $option -PredictionSource History -ErrorAction Stop
    if ($option.Parameters.ContainsKey('PredictionViewStyle')) {
        & $option -PredictionViewStyle InlineView -ErrorAction Stop
    }
    & $keyHandler -Key RightArrow -Function ForwardChar -ErrorAction Stop
    & $keyHandler -Key Ctrl+r -Function ReverseSearchHistory -ErrorAction Stop
    & $keyHandler -Key UpArrow -Function HistorySearchBackward -ErrorAction Stop
    & $keyHandler -Key DownArrow -Function HistorySearchForward -ErrorAction Stop
} catch {
    Write-Warning 'Shell suggestions unavailable; native shell editing remains available.'
}
