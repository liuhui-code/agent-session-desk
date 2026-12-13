$ErrorActionPreference='Stop'
$d=Join-Path $env:USERPROFILE 'asd-v2-status-20261213';$r=Join-Path $env:USERPROFILE 'asd-pet-activity-delivery-20261213'
$a=Get-Content -Raw (Join-Path $d 'alpha.json')|ConvertFrom-Json
@{entrypoint=$a.entrypoint;alpha_sha256=(Get-FileHash -LiteralPath (Join-Path $d 'alpha.json') -Algorithm SHA256).Hash.ToLowerInvariant();backup_exists=(Test-Path (Join-Path $d 'alpha.before-pet-2c88c26b.json'));new_exe_exists=(Test-Path (Join-Path $d 'asd-pet-activity-2c88c26b.exe'));receipt_exists=(Test-Path (Join-Path $r 'demo-delivery.json'))}|ConvertTo-Json
