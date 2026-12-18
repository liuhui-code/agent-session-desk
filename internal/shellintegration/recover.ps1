# Restore the pre-initialization reader after a partial import. An imported
# PSConsoleHostReadLine can survive a failed bridge and return without reading.
Get-Module PSReadLine | Remove-Module -Force -ErrorAction SilentlyContinue
foreach ($previousModule in $previousModules) {
    try {
        Import-Module -ModuleInfo $previousModule -Force -Global -ErrorAction Stop
    } catch {
        # The original function can still reference its already loaded assembly.
    }
}
if ($null -ne $previousReader) {
    Set-Item -Path Function:global:PSConsoleHostReadLine -Value $previousReader -ErrorAction Stop
} else {
    Remove-Item Function:PSConsoleHostReadLine -ErrorAction SilentlyContinue
}
Write-Warning 'Packaged line editor unavailable; using the original shell input.'
