$ErrorActionPreference='Stop';$ProgressPreference='SilentlyContinue'
$r=Join-Path $env:USERPROFILE 'asd-anya-homework-20261216'
$root=Join-Path $env:USERPROFILE 'asd-v2-status-20261213'
$target='asd-anya-homework-aa0ee27d.exe';$revision='aa0ee27d0ed8787ad6d83edce3475f77876ddc32'
$hashes=Get-Content -Raw (Join-Path $r 'artifact-sha256.json')|ConvertFrom-Json
if((Get-FileHash (Join-Path $r $target) -Algorithm SHA256).Hash.ToLowerInvariant() -cne $hashes.$target){throw 'Candidate hash mismatch'}
$newRaw=& (Join-Path $r $target) update probe;if($LASTEXITCODE){throw 'Candidate probe failed'};$new=$newRaw|ConvertFrom-Json
$oldRaw=& (Join-Path $root 'asd-launch.exe') update probe;if($LASTEXITCODE){throw 'Original launcher probe failed'};$old=$oldRaw|ConvertFrom-Json
if($new.dirty -or $new.revision -cne $revision -or ($new.compatibility|ConvertTo-Json -Depth 5 -Compress) -cne ($old.compatibility|ConvertTo-Json -Depth 5 -Compress)){throw 'Candidate source or compatibility mismatch'}
$a=Get-Content -Raw (Join-Path $root 'alpha.json')|ConvertFrom-Json
@{alpha_sha256=(Get-FileHash (Join-Path $root 'alpha.json') -Algorithm SHA256).Hash.ToLowerInvariant();entrypoint=$a.entrypoint;namespace=$a.namespace;revision=$old.revision}|ConvertTo-Json|Set-Content (Join-Path $r 'review.json')
@{result='verified';revision=$revision;dirty=$new.dirty;program_sha256=$hashes.$target;compatibility_equal=$true;utc=[DateTime]::UtcNow.ToString('o')}|ConvertTo-Json|Set-Content (Join-Path $r 'verified.json')
Get-Content -Raw (Join-Path $r 'verified.json')
