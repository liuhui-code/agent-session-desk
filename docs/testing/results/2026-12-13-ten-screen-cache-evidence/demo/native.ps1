$ErrorActionPreference='Stop';$ProgressPreference='SilentlyContinue'
$r=Join-Path $env:USERPROFILE 'asd-ten-screen-demo-20261213'
$h=Get-Content -Raw (Join-Path $r 'artifact-sha256.json')|ConvertFrom-Json
foreach($entry in $h.PSObject.Properties){if((Get-FileHash -LiteralPath (Join-Path $r $entry.Name) -Algorithm SHA256).Hash.ToLowerInvariant() -cne $entry.Value){throw 'Staged artifact differs'}}
$temp=Join-Path $r 'temp-native';if(Test-Path $temp){throw 'Fresh run required'}
[IO.Directory]::CreateDirectory($temp)|Out-Null
foreach($n in @('TEMP','TMP','XDG_CONFIG_HOME','XDG_STATE_HOME')){[Environment]::SetEnvironmentVariable($n,$temp,'Process')}
$filter='^(TestElevenSessionCycleKeepsTenInactiveScreens|TestWorkspaceTenScreenRetentionEvictsLeastRecent|TestFiveSessionCycleKeepsTargetScreenBeforeSavingOutgoing|TestWorkspaceSnapshotBudgetAndIdentity|TestWorkspaceReturnShowsItsOwnLastScreenWhileRevalidating)$'
& (Join-Path $r 'ui-ten-screen.test.exe') '-test.v' '-test.timeout=90s' ('-test.run='+$filter) 1> (Join-Path $r 'native.log') 2> (Join-Path $r 'native.stderr')
$code=$LASTEXITCODE
$lines=Get-Content (Join-Path $r 'native.log')
$passed=@($lines|Where-Object {$_ -match '^--- PASS:'}).Count
$failed=@($lines|Where-Object {$_ -match '^--- FAIL:'}).Count
$skipped=@($lines|Where-Object {$_ -match '^--- SKIP:'}).Count
$result=@{exit=$code;passed=$passed;failed=$failed;skipped=$skipped;scope='Windows model tests; no real backend/desktop';utc=[DateTime]::UtcNow.ToString('o')}
$result|ConvertTo-Json|Set-Content (Join-Path $r 'native-result.json')
$result|ConvertTo-Json
if($code -or $passed -ne 5 -or $failed -or $skipped){throw 'Targeted tests incomplete or failed'}
$raw=& (Join-Path $r 'asd-ten-screen-95c53f89.exe') update probe
if($LASTEXITCODE){throw 'New program probe failed'}
$p=$raw|ConvertFrom-Json
$old=Get-Content -Raw (Join-Path $r 'demo-before.json')|ConvertFrom-Json
if($p.dirty -or $p.revision -cne '95c53f89646c9dcfe3d64c6b9586cc50127fcca8'){throw 'New source identity differs'}
if(($p.compatibility|ConvertTo-Json -Depth 8 -Compress) -cne ($old.compatibility|ConvertTo-Json -Depth 8 -Compress)){throw 'Compatibility contract differs'}
$p|ConvertTo-Json -Depth 8|Set-Content (Join-Path $r 'candidate-probe.json')
'Candidate validated; no UI started'
