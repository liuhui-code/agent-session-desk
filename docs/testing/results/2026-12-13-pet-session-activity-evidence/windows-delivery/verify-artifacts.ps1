$ErrorActionPreference='Stop'
$r=Join-Path $env:USERPROFILE 'asd-pet-activity-delivery-20261213'
$h=Get-Content -Raw (Join-Path $r 'artifact-sha256.json')|ConvertFrom-Json
foreach($entry in $h.PSObject.Properties){$actual=(Get-FileHash -LiteralPath (Join-Path $r $entry.Name) -Algorithm SHA256).Hash.ToLowerInvariant();if($actual -cne $entry.Value){throw ('Artifact changed: '+$entry.Name)}}
@{artifacts_verified=$h.PSObject.Properties.Name.Count;utc=[DateTime]::UtcNow.ToString('o')}|ConvertTo-Json|Set-Content (Join-Path $r 'verified-artifacts.json')
Get-Content -Raw (Join-Path $r 'verified-artifacts.json')
