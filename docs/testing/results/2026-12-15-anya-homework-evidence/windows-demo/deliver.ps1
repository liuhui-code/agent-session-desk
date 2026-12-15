$ErrorActionPreference='Stop';$ProgressPreference='SilentlyContinue'
$r=Join-Path $env:USERPROFILE 'asd-anya-homework-20261216'
$root=Join-Path $env:USERPROFILE 'asd-v2-status-20261213'
$target='asd-anya-homework-aa0ee27d.exe';$revision='aa0ee27d0ed8787ad6d83edce3475f77876ddc32'
function Hash($p){(Get-FileHash -LiteralPath $p -Algorithm SHA256).Hash.ToLowerInvariant()}
function NoUI{if(@(Get-CimInstance Win32_Process|Where-Object{$_.ExecutablePath -and (Split-Path $_.ExecutablePath -Parent) -ieq $root}).Count){throw 'Demo UI opened; no switch'}}
function RuntimeIdentity{@(Get-CimInstance Win32_Process -Filter "Name='psmux.exe'"|Where-Object{$_.ExecutablePath -ieq (Join-Path $root 'terminal-runtime\psmux.exe')}|ForEach-Object{$p=Get-Process -Id $_.ProcessId;($p.Id.ToString()+':'+$p.StartTime.ToUniversalTime().ToFileTimeUtc().ToString())}|Sort-Object)}
$verified=Get-Content -Raw (Join-Path $r 'verified.json')|ConvertFrom-Json
$native=Get-Content -Raw (Join-Path $r 'native-result.json')|ConvertFrom-Json
$cleanup=Get-Content -Raw (Join-Path $r 'cleanup.json')|ConvertFrom-Json
if($verified.result -cne 'verified' -or $verified.revision -cne $revision -or $native.exit -ne 0 -or !$cleanup.task_removed -or $cleanup.remaining_owned_images -ne 0){throw 'Native verification or cleanup not passed'}
$hashes=Get-Content -Raw (Join-Path $r 'artifact-sha256.json')|ConvertFrom-Json
$expected=$hashes.$target
$source=Join-Path $r $target;if((Hash $source) -cne $expected){throw 'Candidate changed'}
$alpha=Join-Path $root 'alpha.json';$review=Get-Content -Raw (Join-Path $r 'review.json')|ConvertFrom-Json
if((Hash $alpha) -cne $review.alpha_sha256){throw 'Manifest changed since review'}
$old=Get-Content -Raw $alpha|ConvertFrom-Json
if($old.entrypoint -cne $review.entrypoint -or $old.namespace -cne 'asd-v2-status-20261213' -or $old.asd_update){throw 'Unexpected demo manifest'}
$oldRaw=& (Join-Path $root 'asd-launch.exe') update probe;if($LASTEXITCODE){throw 'Original probe failed'};$oldProbe=$oldRaw|ConvertFrom-Json
foreach($f in $oldProbe.compatibility.runtime.PSObject.Properties){if((Hash (Join-Path $root ('terminal-runtime\'+$f.Name))) -cne $f.Value){throw 'Installed runtime mismatch'}}
$shortcut=Join-Path ([Environment]::GetFolderPath('Desktop')) 'Agent Session Desk v2 Status Test.lnk'
$shortcutHash=Hash $shortcut;NoUI;$before=RuntimeIdentity
$newExe=Join-Path $root $target
if(Test-Path $newExe){if((Hash $newExe) -cne $expected){throw 'Existing candidate differs'}}else{[IO.File]::Copy($source,$newExe,$false)}
$newRaw=& $newExe update probe;if($LASTEXITCODE){throw 'Candidate probe failed'};$new=$newRaw|ConvertFrom-Json
if($new.dirty -or $new.revision -cne $revision -or ($new.compatibility|ConvertTo-Json -Depth 5 -Compress) -cne ($oldProbe.compatibility|ConvertTo-Json -Depth 5 -Compress)){throw 'Candidate contract differs'}
$lock=[IO.File]::Open((Join-Path $root '.asd-update\lock'),[IO.FileMode]::Open,[IO.FileAccess]::ReadWrite,[IO.FileShare]::ReadWrite)
$locked=$false;$backup=Join-Path $root 'alpha.before-anya-homework-aa0ee27d.json';$tmp=Join-Path $root 'alpha.anya-homework-aa0ee27d.tmp'
try{
 $lock.Lock(0,1);$locked=$true;NoUI
 foreach($n in @('pending.json','intent.json')){if(Test-Path (Join-Path $root ('.asd-update\'+$n))){throw 'Updater transaction active'}}
 if((Hash $alpha) -cne $review.alpha_sha256 -or (Test-Path $backup) -or (Test-Path $tmp)){throw 'Manifest/backup precondition changed'}
 if((Hash $newExe) -cne $expected){throw 'Candidate changed before switch'}
 $old.entrypoint=$target;$old.ui_source_commit=$revision;$old.version='v0.1.0-demo.anya-homework.20261216'
 $old.files|Add-Member -NotePropertyName $target -NotePropertyValue $expected
 [IO.File]::WriteAllText($tmp,($old|ConvertTo-Json -Depth 10),[Text.UTF8Encoding]::new($false))
 [IO.File]::Replace($tmp,$alpha,$backup,$false)
}finally{if($locked){$lock.Unlock(0,1)};$lock.Dispose()}
$resolvedRaw=& (Join-Path $root 'asd-launch.exe') update probe;if($LASTEXITCODE){throw 'Installed launcher probe failed'};$resolved=$resolvedRaw|ConvertFrom-Json
if($resolved.dirty -or $resolved.revision -cne $revision -or (Hash $newExe) -cne $expected){throw 'Installed identity mismatch'}
$after=RuntimeIdentity;$same=($before.Count -eq $after.Count -and (($before -join ',') -ceq ($after -join ',')))
if(!$same){throw 'Background runtime identity changed; inspect'}
if((Hash $shortcut) -cne $shortcutHash){throw 'Shortcut changed'}
$receipt=@{result='delivered';revision=$revision;program_sha256=$expected;entrypoint=$target;previous_entrypoint=$review.entrypoint;old_program_retained=$true;namespace_unchanged=$true;shortcut_unchanged=$true;shortcut_sha256=$shortcutHash;manifest_backup_sha256=(Hash $backup);manifest_sha256=(Hash $alpha);launcher_resolves_revision=$resolved.revision;runtime_contract_unchanged=$true;background_runtime_count_before=$before.Count;background_runtime_count_after=$after.Count;background_runtime_identities_unchanged=$same;data_files_read=0;data_files_written=0;workbenches_started=0;utc=[DateTime]::UtcNow.ToString('o')}
[IO.File]::WriteAllText((Join-Path $r 'delivery.json'),($receipt|ConvertTo-Json -Depth 5),[Text.UTF8Encoding]::new($false))
$receipt|ConvertTo-Json -Depth 5
