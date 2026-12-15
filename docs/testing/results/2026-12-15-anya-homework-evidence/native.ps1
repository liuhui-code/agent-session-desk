$ErrorActionPreference='Stop';$ProgressPreference='SilentlyContinue'
$r=Join-Path $env:USERPROFILE 'asd-anya-homework-20261216'
$exe=Join-Path $r 'pet.test.exe'
if((Get-FileHash $exe -Algorithm SHA256).Hash.ToLowerInvariant() -cne '4c1d66749ce879c5e78b39faa794e78663609a28b6124664185e6f94a14bb6ce'){throw 'Test executable changed'}
$temp=Join-Path $r 'native-temp';New-Item -ItemType Directory -ErrorAction Stop $temp|Out-Null
$env:TEMP=$temp;$env:TMP=$temp;$env:XDG_CONFIG_HOME=$temp;$env:XDG_STATE_HOME=$temp
$env:ASD_NATIVE_PET_INTERACTIVE='1'
$pattern='^(TestRunningPhaseLoopsAndKeepsNativeBlink|TestRunningPhaseSurvivesObservationsAndResetsOnStateChange|TestAnyaRunningUsesFourWritingFramesAndStableDesk|TestCatDoesNotRetainAnyaWritingCache|TestOnlyAnyaRunningUsesWritingCadence|TestWindowsAnyaRunningPaintsAllWritingPhases|TestWindowsPetSwitchesCharacterWithoutChangingAttentionOrSurface|TestWindowsNativePetGDISurfacesReleaseOriginalObjects|TestPetAggregatesSessionActivityWithHumanAttentionFirst)$'
& $exe '-test.v' '-test.timeout=2m' ('-test.run='+$pattern) 1> (Join-Path $r 'native.log') 2> (Join-Path $r 'native.stderr')
$code=$LASTEXITCODE
@{exit=$code;utc=[DateTime]::UtcNow.ToString('o');windows=[Environment]::OSVersion.VersionString;interactive=$true;test_sha256=(Get-FileHash $exe -Algorithm SHA256).Hash.ToLowerInvariant()}|ConvertTo-Json|Set-Content (Join-Path $r 'native-result.json')
exit $code
