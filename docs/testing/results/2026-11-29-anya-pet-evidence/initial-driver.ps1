$ErrorActionPreference='Stop';$ProgressPreference='SilentlyContinue';$d=Join-Path $env:USERPROFILE 'asd-anya-20261129'
$r=@{result='started';tests=@();resources=@();source='20665946456b930756c776f157f8f7e2e1da9968';clipboard_apis=0;forced_products=0;os=(Get-CimInstance Win32_OperatingSystem).Version;controller=$PSVersionTable.PSVersion.ToString()}
function Save{[IO.File]::WriteAllText((Join-Path $d 'result.json'),($r|ConvertTo-Json -Depth 12),[Text.UTF8Encoding]::new($false))}
try{
$hashes=ConvertFrom-Json -InputObject ([IO.File]::ReadAllText((Join-Path $d 'hashes.json')));foreach($v in $hashes.PSObject.Properties){if((Get-FileHash (Join-Path $d $v.Name)).Hash.ToLowerInvariant() -cne $v.Value){throw 'Transferred test bytes differ'}}
[Environment]::SetEnvironmentVariable('PSModulePath',$null,'Process');$env:ASD_NATIVE_PET_INTERACTIVE='1';$env:ASD_NATIVE_MESSAGING_BUNDLE=Join-Path $d 'terminal-runtime';$env:ASD_NATIVE_MESSAGING_FIXTURE=Join-Path $d 'asd-fixture.exe';$env:ASD_NATIVE_REPLY_CLI=Join-Path $d 'asd.exe';Save
function Run-Test($label,$binary,$pattern){$stdout=Join-Path $d ($label+'.stdout');$stderr=Join-Path $d ($label+'.stderr');$p=Start-Process -FilePath (Join-Path $d $binary) -ArgumentList @('-test.v',('-test.run='+$pattern),'-test.timeout=130s') -NoNewWindow -PassThru -RedirectStandardOutput $stdout -RedirectStandardError $stderr;$null=$p.Handle;if(!$p.WaitForExit(140000)){throw 'Original test process timed out; no force'};$entry=@{name=$label;exit=$p.ExitCode;stdout=[IO.File]::ReadAllText($stdout);stderr=[IO.File]::ReadAllText($stderr)};$r.tests+=,$entry;Save;if($p.ExitCode -ne 0 -or $entry.stdout -match '(?m)--- SKIP:'){throw ('Native test failed/skipped: '+$label)}}
Run-Test 'pet-core' 'pet.test.exe' 'TestDemo|TestIdlePet|TestBlinkKeeps|TestIdleSprites|TestSpriteBand|TestUnknownPet|TestPetStyle|TestAnya|TestWindowsNativePet|TestWindowsPetSwitches'
Run-Test 'cli' 'cli.test.exe' '^TestPet'
foreach($style in @('cat','anya')){$env:ASD_NATIVE_PET_STYLE=$style;Run-Test ('live-'+$style) 'pet.test.exe' '^TestWindowsLivePetExistingBlockingForm$'}
Run-Test 'pet-window' 'pet.test.exe' 'TestWindowsPetCharacterCommandsKeepWindowAndLiveIdleState|TestWindowsIdleBlinkStillPaintsOpenAndClosedFrames'
foreach($style in @('cat','anya')){
$report=Join-Path $d ($style+'-resource.json');$p=Start-Process -FilePath (Join-Path $d 'asd-pet-demo.exe') -ArgumentList @('--style',$style,'--duration','12s','--report',$report) -PassThru;$null=$p.Handle;$v=@{style=$style;pid=$p.Id;filetime=$p.StartTime.ToUniversalTime().ToFileTimeUtc().ToString();image=$p.Path;samples=@()};Start-Sleep -Milliseconds 1000
for($i=0;$i -lt 12;$i++){if($p.HasExited){throw 'Original resource process ended early'};$p.Refresh();$v.samples+=@{at=[DateTime]::UtcNow.ToString('o');private_bytes=$p.PrivateMemorySize64;working_set=$p.WorkingSet64};Start-Sleep -Milliseconds 700}
if(!$p.WaitForExit(18000) -or $p.ExitCode -ne 0){throw 'Original resource pet did not exit normally'};$v.report=ConvertFrom-Json -InputObject ([IO.File]::ReadAllText($report));if($v.report.style -cne $style -or !$v.report.demo){throw 'Resource character differs'};$v.exit=$p.ExitCode;$r.resources+=,$v;Save
}
$r.private_images=@(Get-CimInstance Win32_Process|Where-Object{$_.ExecutablePath -and $_.ExecutablePath.StartsWith($d+[IO.Path]::DirectorySeparatorChar,[StringComparison]::OrdinalIgnoreCase)}).Count;if($r.private_images -ne 0){throw 'Private test image remains'};$r.result='passed'
}catch{$r.result='failed';$r.error=$_.Exception.Message;$r.stack=$_.ScriptStackTrace}finally{Save}
