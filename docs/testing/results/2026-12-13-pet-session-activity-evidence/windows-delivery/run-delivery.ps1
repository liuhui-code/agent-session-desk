$ErrorActionPreference='Stop'
$p=Join-Path $env:USERPROFILE 'asd-acceptance-20261122/pwsh7/pwsh.exe'
& $p -NoLogo -NoProfile -NonInteractive -File (Join-Path $env:USERPROFILE 'asd-pet-activity-delivery-20261213/deliver-demo.ps1')
exit $LASTEXITCODE
