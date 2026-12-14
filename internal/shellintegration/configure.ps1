# Session-local native editing. Never changes a profile or history policy.
try {
    $option = Get-Command Set-PSReadLineOption -ErrorAction Stop
    if ($option.Parameters.ContainsKey('PredictionSource')) {
        Set-PSReadLineOption -PredictionSource History -ErrorAction Stop
    } else {
        Write-Warning 'History suggestions unavailable; native shell editing remains available.'
        return
    }
    if ($option.Parameters.ContainsKey('PredictionViewStyle')) {
        Set-PSReadLineOption -PredictionViewStyle InlineView -ErrorAction Stop
    }
    Set-PSReadLineKeyHandler -Key Tab -Function MenuComplete -ErrorAction Stop
    Set-PSReadLineKeyHandler -Key RightArrow -Function ForwardChar -ErrorAction Stop
    Set-PSReadLineKeyHandler -Key Ctrl+r -Function ReverseSearchHistory -ErrorAction Stop
    Set-PSReadLineKeyHandler -Key UpArrow -Function HistorySearchBackward -ErrorAction Stop
    Set-PSReadLineKeyHandler -Key DownArrow -Function HistorySearchForward -ErrorAction Stop
} catch {
    Write-Warning 'Shell suggestions unavailable; native shell editing remains available.'
}
