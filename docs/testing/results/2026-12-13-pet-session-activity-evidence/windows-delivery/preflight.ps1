$ErrorActionPreference='Stop'
$r=Join-Path $env:USERPROFILE 'asd-pet-activity-delivery-20261213'
if(Test-Path $r){throw 'Fresh delivery directory required'}
New-Item -ItemType Directory $r|Out-Null
$d=Join-Path $env:USERPROFILE 'asd-v2-status-20261213'
$alpha=Join-Path $d 'alpha.json'
$a=Get-Content -Raw $alpha|ConvertFrom-Json
$probeRaw=& (Join-Path $d 'asd-launch.exe') update probe
if($LASTEXITCODE){throw 'Original launcher probe failed'}
$probe=$probeRaw|ConvertFrom-Json
$apps=@(Get-CimInstance Win32_Process|Where-Object{$_.ExecutablePath -and (Split-Path $_.ExecutablePath -Parent) -ieq $d})
$state=@{utc=[DateTime]::UtcNow.ToString('o');alpha_sha256=(Get-FileHash $alpha -Algorithm SHA256).Hash.ToLowerInvariant();namespace=$a.namespace;entrypoint=$a.entrypoint;revision=$probe.revision;compatibility=$probe.compatibility;open_app_processes=$apps.Count}
$state|ConvertTo-Json -Depth 8|Set-Content (Join-Path $r 'demo-before.json')
$state|ConvertTo-Json -Depth 8
