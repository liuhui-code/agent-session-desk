$ErrorActionPreference='Stop'
$r=Join-Path $env:USERPROFILE 'asd-mouse-input-20261213';$name='AsdMouseInputNativeBaseline20261213'
if(Get-ScheduledTask -TaskName $name -ErrorAction SilentlyContinue){throw 'Task already exists'}
$p=Join-Path $env:USERPROFILE 'asd-acceptance-20261122/pwsh7/pwsh.exe'
$a=New-ScheduledTaskAction -Execute $p -Argument ('-NoLogo -NoProfile -NonInteractive -WindowStyle Hidden -File "'+(Join-Path $r 'native-baseline.ps1')+'"') -WorkingDirectory $r
$principal=New-ScheduledTaskPrincipal -UserId ([Security.Principal.WindowsIdentity]::GetCurrent().Name) -LogonType Interactive -RunLevel Limited
Register-ScheduledTask -TaskName $name -Action $a -Principal $principal -Settings (New-ScheduledTaskSettingsSet -ExecutionTimeLimit (New-TimeSpan -Minutes 12))|Out-Null
Start-ScheduledTask -TaskName $name;'isolated Windows native tests started'
