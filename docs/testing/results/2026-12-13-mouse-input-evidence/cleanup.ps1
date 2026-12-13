$ErrorActionPreference='Stop'
$r=Join-Path $env:USERPROFILE 'asd-mouse-input-20261213'
$names=@('AsdMouseInputNative20261213','AsdMouseInputNative220261213','AsdMouseInputNative320261213','AsdMouseInputNative420261213','AsdMouseInputNative520261213','AsdMouseInputNative620261213','AsdMouseInputNativeBaseline20261213')
foreach($name in $names){
$t=Get-ScheduledTask -TaskName $name -ErrorAction SilentlyContinue
if($t -and [string]$t.State -eq 'Running'){throw 'Owned test still running'}
if($t){Unregister-ScheduledTask -TaskName $name -Confirm:$false}
}
$base=Join-Path $env:USERPROFILE 'asd-status-chain-20261213'
$images=@(Get-CimInstance Win32_Process|Where-Object{$_.ExecutablePath -and ($_.ExecutablePath.StartsWith($r+'\',[StringComparison]::OrdinalIgnoreCase) -or $_.ExecutablePath.StartsWith((Join-Path $base 'runtime')+'\',[StringComparison]::OrdinalIgnoreCase))})
$receipt=@{remaining_tasks=@($names|Where-Object{Get-ScheduledTask -TaskName $_ -ErrorAction SilentlyContinue}).Count;test_image_count=$images.Count;clipboard_apis_used=$false;forced_stops=2;forced_stops_scope='private child only in failed native2/native3; final run separately'}
$receipt|ConvertTo-Json|Set-Content (Join-Path $r 'cleanup.json')
$receipt|ConvertTo-Json
if($images.Count){exit 1}
