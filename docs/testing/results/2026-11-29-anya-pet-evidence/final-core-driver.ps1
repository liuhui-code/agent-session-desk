$ErrorActionPreference='Stop';$ProgressPreference='SilentlyContinue';$d=Join-Path $env:USERPROFILE 'asd-anya-20261129/lean'
$r=@{result='started';tests=@();resources=@();source='a9c1e2a1a3fdaa56cc804e9f2c55d0c000726f65';clipboard_apis=0;forced_products=0;os=(Get-CimInstance Win32_OperatingSystem).Version;controller=$PSVersionTable.PSVersion.ToString()}
function Save{[IO.File]::WriteAllText((Join-Path $d 'result-lean.json'),($r|ConvertTo-Json -Depth 12),[Text.UTF8Encoding]::new($false))}
try{
Add-Type @'
using System;using System.Runtime.InteropServices;
public static class PetProcessEvidence {
 [DllImport("kernel32.dll")] static extern IntPtr GetCurrentProcess();
 [DllImport("kernel32.dll",SetLastError=true)] static extern bool DuplicateHandle(IntPtr s,IntPtr h,IntPtr t,out IntPtr duplicate,uint access,bool inherit,uint options);
 [DllImport("kernel32.dll",SetLastError=true)] static extern bool GetExitCodeProcess(IntPtr h,out uint code);
 [DllImport("kernel32.dll")] static extern uint WaitForSingleObject(IntPtr h,uint ms);
 [DllImport("kernel32.dll")] public static extern bool CloseHandle(IntPtr h);
 public static IntPtr Retain(IntPtr h){IntPtr result;if(!DuplicateHandle(GetCurrentProcess(),h,GetCurrentProcess(),out result,0,false,2))throw new Exception("retain original process failed");return result;}
 public static uint Finish(IntPtr h){if(WaitForSingleObject(h,60000)!=0)throw new Exception("original process still running");uint code;if(!GetExitCodeProcess(h,out code))throw new Exception("original exit unavailable");return code;}
}
'@
$hashes=ConvertFrom-Json -InputObject ([IO.File]::ReadAllText((Join-Path $d 'hashes.json')));foreach($v in $hashes.PSObject.Properties){if((Get-FileHash (Join-Path $d $v.Name)).Hash.ToLowerInvariant() -cne $v.Value){throw 'Transferred test bytes differ'}}
[Environment]::SetEnvironmentVariable('PSModulePath',$null,'Process');$env:ASD_NATIVE_PET_INTERACTIVE='1';$env:ASD_NATIVE_MESSAGING_BUNDLE=Join-Path $d 'terminal-runtime';$env:ASD_NATIVE_MESSAGING_FIXTURE=Join-Path $d 'asd-fixture.exe';$env:ASD_NATIVE_REPLY_CLI=Join-Path $d 'asd.exe';Save
function Run-Test($label,$binary,$pattern){$stdout=Join-Path $d ($label+'.stdout');$stderr=Join-Path $d ($label+'.stderr');$p=Start-Process -FilePath (Join-Path $d $binary) -ArgumentList @('-test.v',('-test.run='+$pattern),'-test.timeout=40s') -NoNewWindow -PassThru -RedirectStandardOutput $stdout -RedirectStandardError $stderr;$null=$p.Handle;if(!$p.WaitForExit(50000)){throw 'Original test process timed out; no force'};$entry=@{name=$label;exit=$p.ExitCode;stdout=[IO.File]::ReadAllText($stdout);stderr=[IO.File]::ReadAllText($stderr)};$r.tests+=,$entry;Save;if($p.ExitCode -ne 0 -or $entry.stdout -match '(?m)--- SKIP:'){throw ('Native test failed/skipped: '+$label)}}
Run-Test 'pet-core' 'pet.test.exe' 'TestDemo|TestIdlePet|TestBlinkKeeps|TestIdleSprites|TestSprite|TestUnknownPet|TestPetStyle|TestAnya|TestWindowsNativePet|TestWindowsPetSwitches|TestWindowsTrayRestoreHint'
Run-Test 'cli' 'cli.test.exe' '^TestPet'
foreach($style in @('anya','cat')){
$report=Join-Path $d ($style+'-resource-lean.json');$p=Start-Process -FilePath (Join-Path $d 'asd.exe') -ArgumentList @('pet-demo','--style',$style,'--duration','12s','--report',('"'+$report+'"')) -RedirectStandardOutput (Join-Path $d ($style+'-resource-lean.stdout')) -RedirectStandardError (Join-Path $d ($style+'-resource-lean.stderr')) -NoNewWindow -PassThru;$ownedProcess=[PetProcessEvidence]::Retain($p.Handle);$v=@{style=$style;pid=$p.Id;filetime=$p.StartTime.ToUniversalTime().ToFileTimeUtc().ToString();image=$p.Path;samples=@()};$r.resources+=,$v;Save;Start-Sleep -Milliseconds 1000
for($i=0;$i -lt 12;$i++){if($p.HasExited){throw 'Original resource process ended early'};$p.Refresh();$v.samples+=@{at=[DateTime]::UtcNow.ToString('o');private_bytes=$p.PrivateMemorySize64;working_set=$p.WorkingSet64};Save;Start-Sleep -Milliseconds 700}
$v.exit=[PetProcessEvidence]::Finish($ownedProcess);$v.dotnet_exit=$p.ExitCode;[PetProcessEvidence]::CloseHandle($ownedProcess)|Out-Null;Save;if($v.exit -ne 0){throw 'Native original exit was nonzero'};$v.report=ConvertFrom-Json -InputObject ([IO.File]::ReadAllText($report));if($v.report.style -cne $style -or !$v.report.demo){throw 'Resource character differs'};Save
}

Run-Test 'pet-window' 'pet.test.exe' 'TestWindowsPetCharacterCommandsKeepWindowAndLiveIdleState|TestWindowsIdleBlinkStillPaintsOpenAndClosedFrames'
$r.private_images=@(Get-CimInstance Win32_Process|Where-Object{$_.ExecutablePath -and $_.ExecutablePath.StartsWith($d+[IO.Path]::DirectorySeparatorChar,[StringComparison]::OrdinalIgnoreCase)}).Count;if($r.private_images -ne 0){throw 'Private test image remains'};$r.result='passed'
}catch{$r.result='failed';$r.error=$_.Exception.Message;$r.stack=$_.ScriptStackTrace}finally{Save}
