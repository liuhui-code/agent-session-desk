$ErrorActionPreference='Stop';$ProgressPreference='SilentlyContinue'
$r=Join-Path $env:USERPROFILE 'asd-anya-homework-20261216'
$name='AsdAnyaHomework20261216'
if(Get-ScheduledTask -TaskName $name -ErrorAction SilentlyContinue){throw 'Task already exists'}
$p=Join-Path $env:USERPROFILE 'asd-acceptance-20261122/pwsh7/pwsh.exe'
$a=New-ScheduledTaskAction -Execute $p -Argument ('-NoLogo -NoProfile -NonInteractive -WindowStyle Hidden -File "'+(Join-Path $r 'native.ps1')+'"') -WorkingDirectory $r
$principal=New-ScheduledTaskPrincipal -UserId ([Security.Principal.WindowsIdentity]::GetCurrent().Name) -LogonType Interactive -RunLevel Limited
Register-ScheduledTask -TaskName $name -Action $a -Principal $principal -Settings (New-ScheduledTaskSettingsSet -ExecutionTimeLimit (New-TimeSpan -Minutes 3))|Out-Null
Start-ScheduledTask -TaskName $name
'owned interactive native checks started'
