$ErrorActionPreference='Stop';$ProgressPreference='SilentlyContinue'
$r=Join-Path $env:USERPROFILE 'asd-reader-fix-20261215-680b5b1f'
$root=Join-Path $env:USERPROFILE 'asd-v2-status-20261213'
function Hash($p){(Get-FileHash -LiteralPath $p -Algorithm SHA256).Hash.ToLowerInvariant()}
$expected=Get-Content -Raw (Join-Path $r 'artifact-sha256.json')|ConvertFrom-Json
foreach($f in $expected.PSObject.Properties){if((Hash (Join-Path $r $f.Name)) -cne $f.Value){throw ('Artifact mismatch: '+$f.Name)}}
$newRaw=& (Join-Path $r 'asd-reader-680b5b1f.exe') update probe
if($LASTEXITCODE){throw 'Candidate probe failed'}
$new=$newRaw|ConvertFrom-Json
$oldRaw=& (Join-Path $root 'asd-launch.exe') update probe
if($LASTEXITCODE){throw 'Original launcher probe failed'}
$old=$oldRaw|ConvertFrom-Json
if($new.dirty -or $new.revision -cne '680b5b1f0ae647b7fb4a765590a58412e01f1bbe'){throw 'Candidate source mismatch'}
if(($new.compatibility|ConvertTo-Json -Depth 5 -Compress) -cne ($old.compatibility|ConvertTo-Json -Depth 5 -Compress)){throw 'State or runtime contract mismatch'}
$alpha=Join-Path $root 'alpha.json';$a=Get-Content -Raw $alpha|ConvertFrom-Json
@{alpha_sha256=(Hash $alpha);entrypoint=$a.entrypoint;namespace=$a.namespace;revision=$old.revision}|ConvertTo-Json|Set-Content (Join-Path $r 'review.json')
$temp=Join-Path $r 'test-temp';if(Test-Path $temp){throw 'Fresh test directory required'}
New-Item -ItemType Directory $temp|Out-Null
$env:TEMP=$temp;$env:TMP=$temp;$env:XDG_CONFIG_HOME=$temp;$env:XDG_STATE_HOME=$temp
$env:ASD_TEST_PWSH=Join-Path $env:USERPROFILE 'asd-acceptance-20261122/pwsh7/pwsh.exe'
$rows=@()
foreach($name in @('shell','ui')){
 $pattern='^TestReader(InitializationFailure|ModuleRecovery)$'
 if($name -eq 'ui'){$pattern='^(TestNewSessionConfirmationRepeatDoesNotBecomeTerminalInput|TestNewSessionIdleRefreshAndReconnectDoNotReplayInput|TestConfirmationGuardPreservesNativeEnterAndFreshPressWithoutRelease)$'}
 & (Join-Path $r ($name+'.test.exe')) '-test.v' '-test.timeout=2m' ('-test.run='+$pattern) 1> (Join-Path $r ($name+'.log')) 2> (Join-Path $r ($name+'.stderr'))
 $code=$LASTEXITCODE;$rows+=@{package=$name;exit=$code;utc=[DateTime]::UtcNow.ToString('o')}
 $rows|ConvertTo-Json|Set-Content (Join-Path $r 'test-results.json')
 if($code){throw ('Test failed: '+$name)}
}
@{result='verified';revision=$new.revision;dirty=$new.dirty;artifacts_verified=$expected.PSObject.Properties.Name.Count;compatibility_equal=$true;windows=[Environment]::OSVersion.VersionString;powershell=(Get-Item $env:ASD_TEST_PWSH).VersionInfo.ProductVersion;utc=[DateTime]::UtcNow.ToString('o')}|ConvertTo-Json|Set-Content (Join-Path $r 'verified.json')
Get-Content -Raw (Join-Path $r 'verified.json')
