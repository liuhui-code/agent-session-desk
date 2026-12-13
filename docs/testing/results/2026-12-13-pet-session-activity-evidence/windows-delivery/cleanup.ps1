$ErrorActionPreference='Stop'
$r=Join-Path $env:USERPROFILE 'asd-pet-activity-delivery-20261213';$name='AsdPetActivityNative20261213'
$t=Get-ScheduledTask -TaskName $name -ErrorAction SilentlyContinue
if($t -and [string]$t.State -eq 'Running'){throw 'Owned test still running'}
if($t){Unregister-ScheduledTask -TaskName $name -Confirm:$false}
$base=Join-Path $env:USERPROFILE 'asd-status-chain-20261213'
$images=@(Get-CimInstance Win32_Process|Where-Object{$_.ExecutablePath -and ($_.ExecutablePath.StartsWith($r+'\',[StringComparison]::OrdinalIgnoreCase) -or $_.ExecutablePath.StartsWith((Join-Path $base 'runtime')+'\',[StringComparison]::OrdinalIgnoreCase))})
$receipt=@{remaining_task=[bool](Get-ScheduledTask -TaskName $name -ErrorAction SilentlyContinue);test_image_count=$images.Count;clipboard_apis_used=$false;forced_stops=0}
$receipt|ConvertTo-Json|Set-Content (Join-Path $r 'cleanup.json')
$receipt|ConvertTo-Json
if($images.Count){exit 1}
