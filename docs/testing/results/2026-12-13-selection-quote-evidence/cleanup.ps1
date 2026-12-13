$ErrorActionPreference='Stop'
$r=Join-Path $env:USERPROFILE 'asd-selection-quote-20261213'
$names=@('AsdSelectionQuoteNative20261213','AsdSelectionQuoteNativeRun220261213','AsdSelectionQuoteNativeRun320261213','AsdSelectionQuoteNativeRun420261213','AsdSelectionQuoteNativeRun520261213')
$results=@()
foreach($n in $names){$t=Get-ScheduledTask -TaskName $n -ErrorAction SilentlyContinue;if($t){if($t.State -eq 'Running'){throw 'Exact native task still running'};$i=Get-ScheduledTaskInfo -TaskName $n;$results+=@{task=$n;last_result=$i.LastTaskResult};Unregister-ScheduledTask -TaskName $n -Confirm:$false}}
$left=@(Get-CimInstance Win32_Process|Where-Object{$_.ExecutablePath -and $_.ExecutablePath.StartsWith($r+'\',[StringComparison]::OrdinalIgnoreCase)})
if($left.Count){throw 'Staged test images remain; inspect without broad process kills'}
$receipt=@{tasks=$results;remaining_tasks=@($names|Where-Object{Get-ScheduledTask -TaskName $_ -ErrorAction SilentlyContinue}).Count;staging_image_count=$left.Count;forced_process_ends=0;clipboard_api_calls=0;utc=[DateTime]::UtcNow.ToString('o')}
$receipt|ConvertTo-Json -Depth 6|Set-Content (Join-Path $r 'cleanup.json');$receipt|ConvertTo-Json -Depth 6
