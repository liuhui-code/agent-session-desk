$root = $env:ASD_SHELL_TEST_ROOT
if ($Error.Count -gt 0) { Write-Output ('ASD_FIXTURE_ERROR=' + $Error[0].Exception.Message) }
Set-PSReadLineOption -HistorySavePath (Join-Path $root 'history.txt') -HistorySaveStyle SaveNothing
function global:ASDCompletionAlpha { Add-Content -LiteralPath (Join-Path $env:ASD_SHELL_TEST_ROOT 'completed.txt') -Value 'alpha' }
function global:ASDCompletionBeta { Add-Content -LiteralPath (Join-Path $env:ASD_SHELL_TEST_ROOT 'completed.txt') -Value 'beta' }
function global:prompt { 'ASD_PS> ' }
$configuration = @{
    Version = (Get-Module PSReadLine).Version.ToString()
    Source = (Get-PSReadLineOption).PredictionSource.ToString()
    View = (Get-PSReadLineOption).PredictionViewStyle.ToString()
    InlineColor = (Get-PSReadLineOption).InlinePredictionColor
    Tab = (Get-PSReadLineKeyHandler -Chord Tab).Function
}
Write-Output ('ASD_CONFIG=' + ($configuration | ConvertTo-Json -Compress))
Write-Output 'ASD_READY'
