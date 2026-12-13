$ErrorActionPreference='Stop'
$r=Join-Path $env:USERPROFILE 'asd-v2-status-20261213'
$apps=@(Get-CimInstance Win32_Process|Where-Object{$_.ExecutablePath -and (Split-Path $_.ExecutablePath -Parent) -ieq $r})
$license=Join-Path $r 'licenses/ultraviolet/LICENSE'
@{open_app_processes=$apps.Count;alpha_sha256=(Get-FileHash (Join-Path $r 'alpha.json') -Algorithm SHA256).Hash.ToLowerInvariant();uv_license_exists=(Test-Path $license);uv_license_sha256=$(if(Test-Path $license){(Get-FileHash $license -Algorithm SHA256).Hash.ToLowerInvariant()}else{$null})}|ConvertTo-Json
