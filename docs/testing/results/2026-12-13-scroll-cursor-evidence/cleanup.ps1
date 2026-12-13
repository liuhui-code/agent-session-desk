$ErrorActionPreference='Stop'
$r=Join-Path $env:USERPROFILE 'asd-scroll-cursor-20261213'
$names=@('AsdScrollCursorDiagnostic20261213','AsdScrollCursorRed20261213','AsdScrollCursorGreen20261213','AsdScrollCursorTarget20261213','AsdScrollCursorFinal20261213')
foreach($name in $names){
$t=Get-ScheduledTask -TaskName $name -ErrorAction SilentlyContinue
if($t -and [string]$t.State -eq 'Running'){throw 'Owned test still running'}
if($t){Unregister-ScheduledTask -TaskName $name -Confirm:$false}
}
$base=Join-Path $env:USERPROFILE 'asd-status-chain-20261213'
$images=@(Get-CimInstance Win32_Process|Where-Object{$_.ExecutablePath -and ($_.ExecutablePath.StartsWith($r+'\',[StringComparison]::OrdinalIgnoreCase) -or $_.ExecutablePath.StartsWith((Join-Path $base 'runtime')+'\',[StringComparison]::OrdinalIgnoreCase))})
$receipt=@{remaining_tasks=@($names|Where-Object{Get-ScheduledTask -TaskName $_ -ErrorAction SilentlyContinue}).Count;test_image_count=$images.Count;clipboard_apis_used=$false;forced_stops=0}
$receipt|ConvertTo-Json|Set-Content (Join-Path $r 'cleanup.json')
$receipt|ConvertTo-Json
if($images.Count){exit 1}
