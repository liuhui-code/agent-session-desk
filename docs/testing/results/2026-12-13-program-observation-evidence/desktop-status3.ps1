$ErrorActionPreference='Stop';$ProgressPreference='SilentlyContinue'
$base=Join-Path $env:USERPROFILE 'asd-status-chain-20261213';$root=Join-Path $base 'package3';$out=Join-Path $base 'desktop3'
if(Test-Path $out){throw 'Fresh desktop evidence required'};New-Item -ItemType Directory $out|Out-Null
$privateProfile=Join-Path $base 'desktop-profile3';New-Item -ItemType Directory $privateProfile|Out-Null
$r=@{result='started';events=@();clicks=0;keys=0;texts=0;captures=0;clipboard_apis_used=$false;managers=@();shells=@();stops=@();point_sources=@()};$rows=@();$nativeHandles=@();$shellHandles=@();$script:w=[IntPtr]::Zero;$oldDpi=[IntPtr]::Zero
function Save{[IO.File]::WriteAllText((Join-Path $out 'progress.json'),($r|ConvertTo-Json -Depth 10),[Text.UTF8Encoding]::new($false))}
function Receipt($name){$r.events+=@{name=$name;utc=[DateTime]::UtcNow.ToString('o')};Save}
function WaitFor($name,[scriptblock]$check){$end=[DateTime]::UtcNow.AddSeconds(25);do{if(& $check){Receipt $name;return};Start-Sleep -Milliseconds 100}while([DateTime]::UtcNow -lt $end);throw ('Timeout: '+$name)}
function Call([string[]]$a){$raw=& (Join-Path $root 'asd.exe') @a 2>&1;if($LASTEXITCODE -ne 0){throw ('Scoped CLI failed '+$a[0]+'; no mutation retry')};return ($raw -join "`n")}
function Live{return @(ConvertFrom-Json -InputObject (Call @('list','--json')))}
try{
. (Join-Path $base 'desktop-api2.ps1');Add-Type -AssemblyName System.Drawing
Add-Type @'
using System;using System.Runtime.InteropServices;
public static class LayoutVerify {
[DllImport("user32.dll",CharSet=CharSet.Unicode)]static extern IntPtr GetProp(IntPtr w,string n);
[DllImport("user32.dll",CharSet=CharSet.Unicode)]static extern IntPtr FindWindowEx(IntPtr p,IntPtr a,string c,string n);
[DllImport("user32.dll")]static extern uint GetWindowThreadProcessId(IntPtr w,out uint p);
[DllImport("user32.dll")]public static extern bool ShowWindowAsync(IntPtr w,int c);
[DllImport("user32.dll")]public static extern bool SetWindowPos(IntPtr w,IntPtr a,int x,int y,int width,int height,uint f);
[DllImport("kernel32.dll",SetLastError=true)]public static extern IntPtr OpenProcess(uint a,bool i,uint p);
[DllImport("kernel32.dll")]public static extern uint WaitForSingleObject(IntPtr h,uint ms);
[DllImport("kernel32.dll")]public static extern bool GetExitCodeProcess(IntPtr h,out uint c);
[DllImport("kernel32.dll")]public static extern bool CloseHandle(IntPtr h);

public static int Owner(IntPtr target){IntPtr w=IntPtr.Zero;int count=0,id=0;while((w=FindWindowEx(new IntPtr(-3),w,null,null))!=IntPtr.Zero){if(GetProp(w,"ASD.Workbench.Target.v1")==target){uint p;GetWindowThreadProcessId(w,out p);id=(int)p;count++;}}return count==1?id:0;}
}
'@
$oldDpi=[DeskFlow]::SetThreadDpiAwarenessContext([IntPtr](-4))
foreach($n in @('XDG_CONFIG_HOME','XDG_STATE_HOME')){[Environment]::SetEnvironmentVariable($n,$privateProfile,'Process')}
$env:ASD_LAYOUT_PROFILE=$privateProfile;$env:ASD_LAYOUT_COUNTS=Join-Path $privateProfile 'output-counts.txt'
$env:PSMUX_DATA_DIR=Join-Path $base 'registry2';$env:PSMUX_NO_WARM='1'
function Guard{if([DeskFlow]::GetForegroundWindow() -ne $script:w -or [LayoutVerify]::Owner($script:w) -ne $script:manager.Id -or $script:manager.HasExited){throw 'Original owned foreground/manager guard'};foreach($k in @(1,2,4,16,17,18,91,92)){if(([DeskFlow]::GetAsyncKeyState($k) -band 32768) -ne 0){throw 'Held user input'}}}
function Text([string]$s){Guard;if([DeskFlow]::Text($s) -ne $s.Length*2){throw 'Native text incomplete'};$r.texts++;Receipt 'native-text'}
function Key([int]$k){Guard;if([DeskFlow]::Key($k) -ne 2){throw 'Native key incomplete'};$r.keys++;Receipt ('native-key-'+$k)}
function Element{return [Windows.Automation.AutomationElement]::FromHandle($script:w)}
function TerminalElement{$items=(Element).FindAll([Windows.Automation.TreeScope]::Descendants,[Windows.Automation.Condition]::TrueCondition);$found=@();foreach($x in $items){if($x.Current.ClassName -ceq 'TermControl' -and $x.Current.IsKeyboardFocusable){$p=$null;if($x.TryGetCurrentPattern([Windows.Automation.TextPattern]::Pattern,[ref]$p)){$found+=,$x}}};if($found.Count -ne 1){throw 'Owned terminal provider not unique'};return $found[0]}
function Pattern{return (TerminalElement).GetCurrentPattern([Windows.Automation.TextPattern]::Pattern)}
function Doc{for($attempt=0;$attempt -lt 20;$attempt++){try{return (Pattern).DocumentRange.GetText(65536)}catch{$r.read_retries=[int]$r.read_retries+1;if($attempt -eq 19){throw};Start-Sleep -Milliseconds 50}}}
function DividerColumn{$lines=(Doc) -split '\r?\n';$d=@();foreach($line in $lines){$n=$line.IndexOf([char]0x2502);if($n -ge 15){$d+=,$n}};if(!$d.Count){return -1};return @($d|Sort-Object|Group-Object|Sort-Object Count -Descending)[0].Name -as [int]}
function PointFor([string]$name){$lines=(Doc) -split '\r?\n';$d=DividerColumn;if($d -lt 15){throw 'Divider unavailable before click'};$matches=@();$column=0;for($i=0;$i -lt $lines.Count;$i++){$c=$lines[$i].IndexOf($name,[StringComparison]::Ordinal);if($c -ge 0 -and $c -lt $d){$matches+=,$i;$column=$c}};if($matches.Count -ne 1){throw 'Original sidebar label not unique'};$b=(TerminalElement).Current.BoundingRectangle;$cols=($lines|ForEach-Object{$_.Length}|Measure-Object -Maximum).Maximum;$x=[int]($b.X+($column+2)*$b.Width/$cols);$y=[int]($b.Y+($matches[0]+0.5)*$b.Height/$lines.Count);$r.point_sources+=@{text=$name;source='observed sidebar grid';row=$matches[0];column=$column;divider=$d;x=$x;y=$y};return @($x,$y)}
function Click([int]$x,[int]$y){Guard;$bounds=[DeskFlow+R]::new();$null=[DeskFlow]::GetWindowRect($script:w,[ref]$bounds);if($x -lt $bounds.Left -or $x -ge $bounds.Right -or $y -lt $bounds.Top -or $y -ge $bounds.Bottom){throw 'Click outside owned window'};$saved=[DeskFlow+P]::new();$null=[DeskFlow]::GetCursorPos([ref]$saved);try{if([DeskFlow]::Move($x,$y) -ne 1){throw 'Native move incomplete'};Guard;if([DeskFlow]::Click() -ne 2){throw 'Native click incomplete'};$r.clicks++;Receipt 'native-click'}finally{$null=[DeskFlow]::Move($saved.X,$saved.Y)}}
function LabelClick([string]$name,[bool]$double){$p=PointFor $name;Click $p[0] $p[1];if($double){Start-Sleep -Milliseconds 90;$p=PointFor $name;Click $p[0] $p[1]}}
function Capture([string]$name){Guard;$b=[DeskFlow+R]::new();$null=[DeskFlow]::GetWindowRect($script:w,[ref]$b);$image=[Drawing.Bitmap]::new($b.Right-$b.Left-16,$b.Bottom-$b.Top-16);$g=[Drawing.Graphics]::FromImage($image);try{$g.CopyFromScreen($b.Left+8,$b.Top+8,0,0,$image.Size);$image.Save((Join-Path $out ($name+'.png')),[Drawing.Imaging.ImageFormat]::Png)}finally{$g.Dispose();$image.Dispose()};[IO.File]::WriteAllText((Join-Path $out ($name+'.txt')),(Doc),[Text.UTF8Encoding]::new($false));$r.captures++;Receipt ('capture-'+$name)}
function OpenUI{
$null=Start-Process -FilePath (Join-Path $root 'Start.cmd') -WorkingDirectory $root -PassThru
WaitFor 'owned product and host' {$windows=@([DeskFlow]::HostWindows((Join-Path $root 'terminal-host\WindowsTerminal.exe')));if($windows.Count -ne 1){return $false};$script:w=$windows[0];$owner=[LayoutVerify]::Owner($script:w);if(!$owner){return $false};$script:manager=Get-Process -Id $owner;return $script:manager.Path -ieq (Join-Path $root 'asd.exe')}
$null=$script:manager.Handle;$script:managerHandle=[LayoutVerify]::OpenProcess(0x101000,$false,[uint32]$script:manager.Id);if($script:managerHandle -eq [IntPtr]::Zero){throw 'Native manager handle unavailable'};$script:nativeHandles+=,$script:managerHandle
$r.managers+=@{pid=$script:manager.Id;filetime=$script:manager.StartTime.ToUniversalTime().ToFileTimeUtc().ToString();image=$script:manager.Path}
$null=[LayoutVerify]::ShowWindowAsync($script:w,9);$null=[LayoutVerify]::SetWindowPos($script:w,[IntPtr]::Zero,40,40,1100,720,0);$null=[DeskFlow]::SetForegroundWindow($script:w);try{(TerminalElement).SetFocus()}catch{}
WaitFor 'owned foreground' {[DeskFlow]::GetForegroundWindow() -eq $script:w};Guard
}
function QuitUI{Key 117;WaitFor 'management focus' {(Doc).Contains('Navigation:')};Text 'q';if([LayoutVerify]::WaitForSingleObject($script:managerHandle,10000) -ne 0){throw 'Original manager did not exit'};$code=[uint32]999;if(![LayoutVerify]::GetExitCodeProcess($script:managerHandle,[ref]$code) -or $code -ne 0){throw 'Manager exit not zero'};Receipt 'original UI normal exit'}
function TerminalLabel([string]$name){$d=DividerColumn;if($d -lt 15){return $false};foreach($line in ((Doc) -split '\r?\n')){if($line.IndexOf($name,[StringComparison]::Ordinal) -gt $d){return $true}};return $false}
function Phase([string]$name,[int]$n){[IO.File]::WriteAllText((Join-Path $base ('shell3-'+$name+'/phase.txt')),[string]$n);Receipt ('phase-'+$name+'-'+$n)}
function RowState([string]$name,[string]$status,[bool]$waiting){$d=DividerColumn;if($d -lt 15){return $false};$lines=(Doc) -split '\r?\n';for($i=0;$i -lt $lines.Count;$i++){$c=$lines[$i].IndexOf($name,[StringComparison]::Ordinal);if($c -lt 0 -or $c -ge $d){continue};$line=$lines[$i].Substring(0,[Math]::Min($d,$lines[$i].Length));if($line.Contains('!') -ne $waiting){return $false};if($status -eq 'waiting'){return $waiting};if($status -eq 'idle'){return $line.Contains([string][char]0x25CF)};if($status -eq 'working'){return $line.IndexOfAny([char[]]'⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏') -ge 0}};return $false}
$input=[DeskFlow]::OpenInputDesktop(0,$false,0x100);if($input -eq [IntPtr]::Zero){throw 'Desktop unavailable before any input'};$null=[DeskFlow]::CloseDesktop($input)
$fixture=[IO.File]::ReadAllText((Join-Path $base 'program-desktop.ps1'));$encoded=[Convert]::ToBase64String([Text.Encoding]::Unicode.GetBytes($fixture))
foreach($name in @('StatusOne','StatusTwo')){
 $dir=Join-Path $base ('shell3-'+$name);New-Item -ItemType Directory $dir|Out-Null
 $null=Call @('start','--name',$name,'--cwd',$dir,'--env',('ASD_PROGRAM_TEST_ROOT='+$dir),'--env',('ASD_PROGRAM_LABEL='+$name),'--',(Join-Path $env:SystemRoot 'System32/WindowsPowerShell/v1.0/powershell.exe'),'-NoLogo','-NoProfile','-EncodedCommand',$encoded)
 WaitFor ('independent identity '+$name) {Test-Path (Join-Path $dir 'identity.json')};$id=Get-Content -Raw (Join-Path $dir 'identity.json')|ConvertFrom-Json;$p=Get-Process -Id $id.pid
 if($p.StartTime.ToUniversalTime().ToFileTimeUtc().ToString() -cne $id.filetime){throw 'Original shell time differs'};$null=$p.Handle;$shellHandles+=,$p;$r.shells+=@{name=$name;pid=$p.Id;filetime=$id.filetime};Phase $name 6
}
$rows=Live;if($rows.Count -ne 2){throw 'Isolated two shell discovery expected'}
OpenUI;WaitFor 'two idle native states' {(RowState 'StatusOne' 'idle' $false) -and (RowState 'StatusTwo' 'idle' $false)};Capture '01-idle'
LabelClick 'StatusOne' $true;WaitFor 'clicked first original terminal' {(TerminalLabel 'StatusOne') -and (Doc).Contains('SAME')}
# Phase values must increase; this desktop fixture offsets its counters per cycle.
Phase 'StatusOne' 11;Phase 'StatusTwo' 13
WaitFor 'foreground working background waiting' {(RowState 'StatusOne' 'working' $false) -and (RowState 'StatusTwo' 'waiting' $true)};Capture '02-background-waiting'
Start-Sleep -Seconds 16
if(!(RowState 'StatusOne' 'working' $false)){throw 'Quiet confirmed work became idle'};Receipt 'quiet working retained beyond freshness'
LabelClick 'StatusTwo' $true;WaitFor 'real click retained waiting state' {(RowState 'StatusTwo' 'waiting' $true) -and (TerminalLabel 'StatusTwo')};Capture '03-clicked-waiting'
Phase 'StatusTwo' 14;WaitFor 'duplicate waiting remains' {RowState 'StatusTwo' 'waiting' $true}
Phase 'StatusTwo' 15;WaitFor 'resumed second program' {(RowState 'StatusTwo' 'working' $false)};Capture '04-resumed'
Phase 'StatusOne' 16;Phase 'StatusTwo' 16;WaitFor 'both explicit idle after resume' {(RowState 'StatusOne' 'idle' $false) -and (RowState 'StatusTwo' 'idle' $false)}
QuitUI
foreach($p in $shellHandles){if($p.HasExited){throw 'Closing view stopped original program'}}
OpenUI;WaitFor 'reopen preserves native idle' {(RowState 'StatusOne' 'idle' $false) -and (RowState 'StatusTwo' 'idle' $false)};Capture '05-reopened-idle';QuitUI
foreach($name in @('StatusOne','StatusTwo')){Phase $name 18}
foreach($p in $shellHandles){if(!$p.WaitForExit(10000) -or $p.ExitCode -ne 0){throw 'Original fixture did not end normally'}}
$r.result='passed'
}catch{$r.result='failed';$r.error=$_.Exception.Message;$r.stack=$_.ScriptStackTrace;Save;try{Capture 'failure-observed'}catch{}}
finally{
if($script:manager -and !$script:manager.HasExited){try{QuitUI}catch{$r.ui_cleanup_error=$_.Exception.Message;$r.result='failed'}}
foreach($row in $rows){try{$current=@(Live|Where-Object{$_.session_id -ceq $row.session_id -and $_.run_id -ceq $row.run_id});if($current.Count -eq 1){$null=Call @('stop',$row.session_id);$r.stops+=@{session=$row.session_id;run=$row.run_id}}}catch{$r.cleanup_error=$_.Exception.Message}}
foreach($h in $nativeHandles){$null=[LayoutVerify]::CloseHandle($h)}
if($oldDpi -ne [IntPtr]::Zero){$null=[DeskFlow]::SetThreadDpiAwarenessContext($oldDpi)}
[IO.File]::WriteAllText((Join-Path $out 'result.json'),($r|ConvertTo-Json -Depth 10),[Text.UTF8Encoding]::new($false))
}
