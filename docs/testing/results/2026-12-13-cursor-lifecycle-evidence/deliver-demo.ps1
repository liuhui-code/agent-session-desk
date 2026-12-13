$ErrorActionPreference='Stop';$ProgressPreference='SilentlyContinue'
$homeBase=$env:USERPROFILE;$test=Join-Path $homeBase 'asd-cursor-lifecycle-20261213';$root=Join-Path $homeBase 'asd-v2-status-20261213'
$target='asd-cursor-lifecycle-2cd8e6dd.exe';$expected='7a705c3c49b20784d518d155f5a85f7714f08da4073e4a306b1de529bf6d729e';$revision='2cd8e6dd6543ab0b2d2a1dac06759f85f944fedc'
function Hash($p){return (Get-FileHash -LiteralPath $p -Algorithm SHA256).Hash.ToLowerInvariant()}
function NoUI{if(@(Get-CimInstance Win32_Process|Where-Object{$_.ExecutablePath -and (Split-Path $_.ExecutablePath -Parent) -ieq $root}).Count){throw 'Demo workbench reopened; no switch'}}
function RuntimeIdentity{return @(Get-Process|Where-Object {$_.Path -ieq (Join-Path $root 'terminal-runtime\psmux.exe')}|ForEach-Object {($_.Id.ToString()+':'+$_.StartTime.ToUniversalTime().ToFileTimeUtc().ToString())}|Sort-Object)}
$native=@(Get-Content -Raw (Join-Path $test 'native-final3-result.json')|ConvertFrom-Json)
if($native.Count -ne 1 -or @($native|Where-Object{$_.exit -ne 0}).Count){throw 'Native suites have not passed'}
$cleanup=Get-Content -Raw (Join-Path $test 'cleanup.json')|ConvertFrom-Json
if($cleanup.remaining_tasks -ne 0 -or $cleanup.test_image_count -ne 0){throw 'Native cleanup has not passed'}
$shortcut=Join-Path ([Environment]::GetFolderPath('Desktop')) 'Agent Session Desk v2 Status Test.lnk'
if(!(Test-Path $shortcut)){throw 'Expected demo shortcut missing'}
$shortcutHash=Hash $shortcut
NoUI;$before=RuntimeIdentity
$alpha=Join-Path $root 'alpha.json';$beforeHash=Hash $alpha
$review=Get-Content -Raw (Join-Path $test 'demo-before.json')|ConvertFrom-Json;if($beforeHash -cne $review.alpha_sha256){throw 'Demo manifest changed since review'}
$old=Get-Content -Raw $alpha|ConvertFrom-Json
if($old.namespace -cne 'asd-v2-status-20261213' -or $old.entrypoint -cne 'asd-scroll-cursor-a80dbcb8.exe' -or $old.asd_update){throw 'Unexpected demo manifest'}
$oldProbeRaw=& (Join-Path $root 'asd-launch.exe') update probe;if($LASTEXITCODE){throw 'Existing launcher validation failed'};$oldProbe=$oldProbeRaw|ConvertFrom-Json
$newExe=Join-Path $root $target;if((Test-Path $newExe) -and (Hash $newExe) -cne $expected){throw 'Staged fix differs; inspect before retry'}
$source=Join-Path $test 'asd-cursor-lifecycle-2cd8e6dd.exe';if((Hash $source) -cne $expected){throw 'Tested binary changed'}
if(!(Test-Path $newExe)){[IO.File]::Copy($source,$newExe,$false)}
$newProbeRaw=& $newExe update probe;if($LASTEXITCODE){throw 'New binary probe failed'};$newProbe=$newProbeRaw|ConvertFrom-Json
if($newProbe.dirty -or $newProbe.revision -cne $revision){throw 'New source identity mismatch'}
if(($oldProbe.compatibility|ConvertTo-Json -Depth 5 -Compress) -cne ($newProbe.compatibility|ConvertTo-Json -Depth 5 -Compress)){throw 'State/runtime contract differs'}
$lockPath=Join-Path $root '.asd-update\lock';$lock=[IO.File]::Open($lockPath,[IO.FileMode]::Open,[IO.FileAccess]::ReadWrite,[IO.FileShare]::ReadWrite)
$locked=$false;$backup=Join-Path $root 'alpha.before-cursor-lifecycle-2cd8e6dd.json';$tmp=Join-Path $root 'alpha.cursor-lifecycle-2cd8e6dd.tmp'
try{
$lock.Lock(0,1);$locked=$true
NoUI
foreach($n in @('pending.json','intent.json')){if(Test-Path (Join-Path $root ('.asd-update\'+$n))){throw 'Updater transaction exists'}}
if((Hash $alpha) -cne $beforeHash -or (Test-Path $backup) -or (Test-Path $tmp)){throw 'Manifest/backup precondition changed'}
if((Hash $newExe) -cne $expected){throw 'New binary changed'}
$licenseHash='8a77c755a1d1fbdc932e86f0449549121820b6f4cc1234b12fcfc8d38013c1de'
if((Hash (Join-Path $root 'ultraviolet-LICENSE.txt')) -cne $licenseHash){throw 'Existing UV license differs'}
$old.entrypoint=$target;$old.ui_source_commit=$revision;$old.version='v0.1.0-v2-cursor-lifecycle.20261213';$old.files|Add-Member -NotePropertyName $target -NotePropertyValue $expected
[IO.File]::WriteAllText($tmp,($old|ConvertTo-Json -Depth 10),[Text.UTF8Encoding]::new($false))
[IO.File]::Replace($tmp,$alpha,$backup,$false)
}finally{if($locked){$lock.Unlock(0,1)};$lock.Dispose()}
$resolvedRaw=& (Join-Path $root 'asd-launch.exe') update probe;if($LASTEXITCODE){throw 'Installed launcher resolution failed'};$resolved=$resolvedRaw|ConvertFrom-Json
if($resolved.dirty -or $resolved.revision -cne $revision -or (Hash $newExe) -cne $expected){throw 'Installed identity differs'}
$after=RuntimeIdentity;$identical=($before.Count -eq $after.Count -and (($before -join ',') -ceq ($after -join ',')))
if(!$identical){throw 'Background runtime identity changed during delivery; inspect'}
if((Hash $shortcut) -cne $shortcutHash){throw 'Original shortcut changed'}
$receipt=@{result='delivered';uv_license_sha256=$licenseHash;shortcut_sha256=$shortcutHash;utc=[DateTime]::UtcNow.ToString('o');revision=$revision;program_sha256=$expected;entrypoint=$target;namespace_unchanged=$true;shortcut_unchanged=$true;old_program_retained=$true;manifest_backup_sha256=(Hash $backup);new_manifest_sha256=(Hash $alpha);launcher_resolves_revision=$resolved.revision;runtime_contract_unchanged=$true;background_runtime_count_before=$before.Count;background_runtime_count_after=$after.Count;background_runtime_identities_unchanged=$identical;data_files_read=0;data_files_written=0;workbenches_started=0}
[IO.File]::WriteAllText((Join-Path $test 'demo-delivery.json'),($receipt|ConvertTo-Json -Depth 5),[Text.UTF8Encoding]::new($false));$receipt|ConvertTo-Json -Depth 5
