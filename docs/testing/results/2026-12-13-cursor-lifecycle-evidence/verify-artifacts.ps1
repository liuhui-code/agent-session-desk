$ErrorActionPreference='Stop'
$r=Join-Path $env:USERPROFILE 'asd-cursor-lifecycle-20261213'
$h=Get-Content -Raw (Join-Path $r 'artifact-sha256.json')|ConvertFrom-Json
foreach($entry in $h.PSObject.Properties){$actual=(Get-FileHash -LiteralPath (Join-Path $r $entry.Name) -Algorithm SHA256).Hash.ToLowerInvariant();if($actual -cne $entry.Value){throw ('Artifact changed: '+$entry.Name)}}
@{artifacts_verified=$h.PSObject.Properties.Name.Count;utc=[DateTime]::UtcNow.ToString('o')}|ConvertTo-Json|Set-Content (Join-Path $r 'verified-artifacts.json')
Get-Content -Raw (Join-Path $r 'verified-artifacts.json')
$probeRaw=& (Join-Path $r 'asd-cursor-lifecycle-2cd8e6dd.exe') update probe
if($LASTEXITCODE){throw 'Candidate probe failed'}
$probe=$probeRaw|ConvertFrom-Json
$before=Get-Content -Raw (Join-Path $r 'demo-before.json')|ConvertFrom-Json
if($probe.dirty -or $probe.revision -cne '2cd8e6dd6543ab0b2d2a1dac06759f85f944fedc'){throw 'Candidate source identity differs'}
if(($before.compatibility|ConvertTo-Json -Depth 5 -Compress) -cne ($probe.compatibility|ConvertTo-Json -Depth 5 -Compress)){throw 'Candidate changes the demo compatibility contract'}
$probe|ConvertTo-Json -Depth 8|Set-Content (Join-Path $r 'candidate-probe.json')
'Candidate source/runtime contract verified without starting UI'
