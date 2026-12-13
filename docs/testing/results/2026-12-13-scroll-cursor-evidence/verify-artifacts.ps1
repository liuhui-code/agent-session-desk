$ErrorActionPreference='Stop'
$r=Join-Path $env:USERPROFILE 'asd-scroll-cursor-20261213'
$h=Get-Content -Raw (Join-Path $r 'artifact-sha256.json')|ConvertFrom-Json
foreach($entry in $h.PSObject.Properties){$actual=(Get-FileHash -LiteralPath (Join-Path $r $entry.Name) -Algorithm SHA256).Hash.ToLowerInvariant();if($actual -cne $entry.Value){throw ('Artifact changed: '+$entry.Name)}}
@{artifacts_verified=$h.PSObject.Properties.Name.Count;utc=[DateTime]::UtcNow.ToString('o')}|ConvertTo-Json|Set-Content (Join-Path $r 'verified-artifacts.json')
Get-Content -Raw (Join-Path $r 'verified-artifacts.json')
$probeRaw=& (Join-Path $r 'asd-scroll-cursor-a80dbcb8.exe') update probe
if($LASTEXITCODE){throw 'Candidate probe failed'}
$probe=$probeRaw|ConvertFrom-Json
$before=Get-Content -Raw (Join-Path $r 'demo-before.json')|ConvertFrom-Json
if($probe.dirty -or $probe.revision -cne 'a80dbcb8a538ecc90c7ead3f3f09130770fdb04d'){throw 'Candidate source identity differs'}
if(($before.compatibility|ConvertTo-Json -Depth 5 -Compress) -cne ($probe.compatibility|ConvertTo-Json -Depth 5 -Compress)){throw 'Candidate changes the demo compatibility contract'}
$probe|ConvertTo-Json -Depth 8|Set-Content (Join-Path $r 'candidate-probe.json')
'Candidate source/runtime contract verified without starting UI'
