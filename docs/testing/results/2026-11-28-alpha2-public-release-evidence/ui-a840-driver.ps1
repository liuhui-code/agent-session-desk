$ErrorActionPreference='Stop';$ProgressPreference='SilentlyContinue';$d=Join-Path $env:USERPROFILE 'asd-alpha2-release-20261128';$o=Join-Path $d 'desktop';$root=Join-Path $o 'package';$exe=Join-Path $root 'asd.exe';$hostExe=Join-Path $root 'terminal-host/WindowsTerminal.exe';$fixture=Join-Path $o 'asd-fixture.exe'
$r=@{managers=@();range_reads=@();result='started';events=@();calls=@();memory=@();tree=@();fixture_identities=@();original_runs=@();forced_products=0;forced_hosts=0;clipboard_apis=0;terminal_replays=0;cancel_cycles=0;controller=$PSVersionTable.PSVersion.ToString()};$handles=@();$priorDpi=[IntPtr]::Zero
function Save{[IO.File]::WriteAllText((Join-Path $o 'progress.json'),($r|ConvertTo-Json -Depth 12),[Text.UTF8Encoding]::new($false))}
function Receipt($name){$r.events+=@{name=$name;at=[DateTime]::UtcNow.ToString('o')};Save}
function WaitFor($name,[scriptblock]$check){$end=[DateTime]::UtcNow.AddSeconds(30);do{if(& $check){Receipt $name;return};Start-Sleep -Milliseconds 200}while([DateTime]::UtcNow -lt $end);throw ('Timeout: '+$name)}
function Call([string[]]$a){$old=$ErrorActionPreference;$ErrorActionPreference='Continue';try{$raw=& $exe @a 2>&1;$code=$LASTEXITCODE}finally{$ErrorActionPreference=$old};$s=($raw -join "`n");$r.calls+=@{args=$a;exit=$code;stdout=$s};Save;if($code -ne 0){throw 'Scoped CLI refused; no retry'};return $s}
function Journal($path){$fs=[IO.FileStream]::new($path,[IO.FileMode]::Open,[IO.FileAccess]::Read,([IO.FileShare]::ReadWrite -bor [IO.FileShare]::Delete));$sr=[IO.StreamReader]::new($fs,[Text.Encoding]::UTF8);try{$events=@();foreach($line in ($sr.ReadToEnd() -split "`n")){if($line.Trim().Length -gt 0){$events+=,(ConvertFrom-Json -InputObject $line)}};return $events}finally{$sr.Dispose();$fs.Dispose()}}
function Inputs($name){return @((Journal (Join-Path $o ($name+'.jsonl')))|Where-Object event -eq input)}
try{
if(Test-Path (Join-Path $o 'progress.json')){throw 'Fresh desktop run required; no replay'};Save
& ([ScriptBlock]::Create([IO.File]::ReadAllText((Join-Path $env:USERPROFILE 'asd-acceptance-20261122/desktop-api.ps1'))))
Add-Type @'
using System;using System.Diagnostics;using System.Runtime.InteropServices;
public static class VerifySnippet {
 [DllImport("user32.dll",CharSet=CharSet.Unicode)] static extern IntPtr GetProp(IntPtr w,string n);
 [DllImport("user32.dll")] public static extern bool PostMessage(IntPtr w,uint m,UIntPtr a,IntPtr b);
 [DllImport("user32.dll")] public static extern bool ShowWindowAsync(IntPtr w,int mode);
 [DllImport("user32.dll")] public static extern bool SetWindowPos(IntPtr w,IntPtr after,int x,int y,int width,int height,uint flags);
 [DllImport("user32.dll",CharSet=CharSet.Unicode)] static extern IntPtr FindWindowEx(IntPtr p,IntPtr after,string c,string n);
 [DllImport("user32.dll")] static extern uint GetWindowThreadProcessId(IntPtr w,out uint p);
 public static string Owner(IntPtr target){IntPtr w=IntPtr.Zero;int count=0,id=0;while((w=FindWindowEx(new IntPtr(-3),w,null,null))!=IntPtr.Zero){if(GetProp(w,"ASD.Workbench.Target.v1")==target){uint p;GetWindowThreadProcessId(w,out p);id=(int)p;count++;}}return count==1?id.ToString():"none";}
 public static string Read(int id){using(var p=Process.GetProcessById(id)){return p.Id+"|"+p.StartTime.ToUniversalTime().ToFileTimeUtc()+"|"+p.MainModule.FileName+"|"+p.PrivateMemorySize64+"|"+p.WorkingSet64;}}
 public static string Finish(Process p,int ms){return p.WaitForExit(ms)?p.ExitCode.ToString():"timeout";}
}
'@
$priorDpi=[DeskFlow]::SetThreadDpiAwarenessContext([IntPtr](-4));[Environment]::SetEnvironmentVariable('PSModulePath',$null,'Process')
function Guard{if([DeskFlow]::GetForegroundWindow() -ne $script:w){throw 'Foreground guard'};if([VerifySnippet]::Owner($script:w) -cne $script:owner){throw 'Original endpoint changed'};foreach($k in @(1,2,4,16,17,18,91,92)){if(([DeskFlow]::GetAsyncKeyState($k) -band 32768) -ne 0){throw 'Held user input'}}}
function Key([uint16]$key){Guard;if([DeskFlow]::Key($key) -ne 2){throw 'Native key incomplete'}}
function Text([string]$value){Guard;if([DeskFlow]::Text($value) -ne $value.Length*2){throw 'Unicode text incomplete'}}
function Doc{$el=[Windows.Automation.AutomationElement]::FromHandle($script:w);$items=$el.FindAll([Windows.Automation.TreeScope]::Descendants,[Windows.Automation.Condition]::TrueCondition);$s='';foreach($x in $items){$p=$null;if($x.TryGetCurrentPattern([Windows.Automation.TextPattern]::Pattern,[ref]$p)){$s+=$p.DocumentRange.GetText(65536)}};return $s}
function Click($x,$y){Guard;$rect=[DeskFlow+R]::new();$null=[DeskFlow]::GetWindowRect($script:w,[ref]$rect);$saved=[DeskFlow+P]::new();$null=[DeskFlow]::GetCursorPos([ref]$saved);try{$null=[DeskFlow]::Move(($rect.Left+[int](($rect.Right-$rect.Left)*$x)),($rect.Top+[int](($rect.Bottom-$rect.Top)*$y)));if([DeskFlow]::Click() -ne 2){throw 'Owned click incomplete'}}finally{$null=[DeskFlow]::Move($saved.X,$saved.Y)}}
function Memory($phase){$p=([VerifySnippet]::Read($r.manager.pid)).Split('|');if($p[1] -cne $r.manager.filetime -or $p[2] -cne $exe){throw 'Metric identity differs'};$private=[long]$p[3];$working=[long]$p[4];if($private -le 0 -or $working -le 0){throw 'Metric invalid'};$r.memory+=@{phase=$phase;private_bytes=$private;working_set=$working;at=[DateTime]::UtcNow.ToString('o')};Save}

function Focus-OwnedTerminal([IntPtr]$window){
$el=[Windows.Automation.AutomationElement]::FromHandle($window);$items=$el.FindAll([Windows.Automation.TreeScope]::Descendants,[Windows.Automation.Condition]::TrueCondition);$targets=@();foreach($x in $items){$p=$null;if($x.Current.IsKeyboardFocusable -and $x.TryGetCurrentPattern([Windows.Automation.TextPattern]::Pattern,[ref]$p)){$targets+=,$x}}
if($targets.Count -eq 1){try{$targets[0].SetFocus()}catch{}} # Semantic focus only; actual keys still require Guard.
}
function Close-PreviousEmptyTestWindow{
$legacy=Join-Path $env:USERPROFILE 'asd-alpha2-public-20261128/desktop';$prior=ConvertFrom-Json -InputObject ([IO.File]::ReadAllText((Join-Path $legacy 'result3.json')));$out=@{result='started';forced_manager=0;forced_host=0}
$p=Get-Process -Id $prior.manager.pid -ErrorAction SilentlyContinue;if(!$p){$out.result='original-ended';return $out};$null=$p.Handle
$identity=([VerifySnippet]::Read($p.Id)).Split('|');if($identity[1] -cne $prior.manager.filetime -or $identity[2] -cne $prior.manager.image){throw 'Previous UI identity differs'}
$app=$prior.manager.image;$raw=& $app list --json;if($LASTEXITCODE -ne 0 -or ($raw -join "`n").Trim() -cne '[]'){throw 'Previous test is not empty; no close attempted'}
$hp=Join-Path $legacy 'package/terminal-host/WindowsTerminal.exe';$windows=@([DeskFlow]::HostWindows($hp));if($windows.Count -ne 1 -or [VerifySnippet]::Owner($windows[0]) -cne $p.Id.ToString()){throw 'Previous test endpoint differs'};$w=$windows[0];[uint32]$hostID=0;$null=[DeskFlow]::GetWindowThreadProcessId($w,[ref]$hostID);$legacyHost=Get-Process -Id $hostID;$null=$legacyHost.Handle;$out.manager=$identity[0..2];$out.host=[VerifySnippet]::Read($legacyHost.Id)
Focus-OwnedTerminal $w
if([DeskFlow]::GetForegroundWindow() -eq $w){$el=[Windows.Automation.AutomationElement]::FromHandle($w);$items=$el.FindAll([Windows.Automation.TreeScope]::Descendants,[Windows.Automation.Condition]::TrueCondition);$doc='';foreach($x in $items){$tp=$null;if($x.TryGetCurrentPattern([Windows.Automation.TextPattern]::Pattern,[ref]$tp)){$doc+=$tp.DocumentRange.GetText(65536)}};$held=$false;foreach($k in @(1,2,4,16,17,18,91,92)){if(([DeskFlow]::GetAsyncKeyState($k) -band 32768) -ne 0){$held=$true}};if(!$held -and $doc.Contains('No open views') -and $doc.Contains('Navigation:') -and $doc.Contains('Quit')){$sent=[DeskFlow]::Text('q');if($sent -ne 2){throw 'Previous test quit incomplete'};$out.normal_q=$true}}
$out.manager_exit=[VerifySnippet]::Finish($p,10000)
if($out.manager_exit -ceq 'timeout'){$null=[VerifySnippet]::PostMessage($w,16,[UIntPtr]::Zero,[IntPtr]::Zero);$out.manager_exit=[VerifySnippet]::Finish($p,20000)}
if($out.manager_exit -ceq 'timeout'){throw 'Previous test UI remains; no force attempted'}
if(!$legacyHost.WaitForExit(15000)){$null=$legacyHost.CloseMainWindow();if(!$legacyHost.WaitForExit(10000)){throw 'Previous test host remains; no force attempted'}}
$out.result='closed';return $out
}
function OpenUI{
$null=Start-Process -FilePath (Join-Path $root 'Start.cmd') -WorkingDirectory $root -PassThru
WaitFor 'one owned endpoint' {$script:ws=@([DeskFlow]::HostWindows($hostExe));if($script:ws.Count -ne 1){return $false};$script:w=$script:ws[0];$script:owner=[VerifySnippet]::Owner($script:w);return $script:owner -ne 'none'}
$parts=([VerifySnippet]::Read([int]$script:owner)).Split('|');if($parts[2] -cne $exe){throw 'Endpoint image differs'};$r.manager=@{pid=[int]$parts[0];filetime=$parts[1];image=$parts[2]};$script:manager=Get-Process -Id $r.manager.pid;$null=$script:manager.Handle
[uint32]$hid=0;$null=[DeskFlow]::GetWindowThreadProcessId($script:w,[ref]$hid);$script:hostProcess=Get-Process -Id $hid;$null=$script:hostProcess.Handle
$desktop=[DeskFlow]::OpenInputDesktop(0,$false,0x100);if($desktop -eq [IntPtr]::Zero){throw 'Interactive desktop unavailable'};$null=[DeskFlow]::CloseDesktop($desktop)
$null=[VerifySnippet]::ShowWindowAsync($script:w,9);$null=[VerifySnippet]::SetWindowPos($script:w,[IntPtr]::Zero,40,40,1000,700,0);$r.foreground_request=[DeskFlow]::SetForegroundWindow($script:w);if([DeskFlow]::GetForegroundWindow() -ne $script:w){Focus-OwnedTerminal $script:w};WaitFor 'owned foreground' {[DeskFlow]::GetForegroundWindow() -eq $script:w}
$r.managers+=,$r.manager;Receipt 'original package endpoint opened'
$el=[Windows.Automation.AutomationElement]::FromHandle($script:w);$button=$el.FindFirst([Windows.Automation.TreeScope]::Descendants,[Windows.Automation.PropertyCondition]::new([Windows.Automation.AutomationElement]::AutomationIdProperty,'NewTabButton'));if(!$button -or $button.Current.Name -match '[\u4e00-\u9fff]'){throw 'Native controls not English'}
}
function QuitUI{
Click 0.06 0.70;WaitFor 'management quit available' {(Doc).Contains('Quit')};Text 'q';$code=[VerifySnippet]::Finish($script:manager,20000);if($code -cne '0'){throw 'Original manager normal exit not confirmed'};if(!$script:hostProcess.WaitForExit(15000)){throw 'Original Terminal host remains'};Receipt 'normal UI and host exit'
}
function Live{$parsed=ConvertFrom-Json -InputObject (Call @('list','--json'));foreach($row in $parsed){Write-Output $row}}
function Number([uint16]$digit){Guard;if([DeskFlow]::Chord(18,$digit) -ne 4){throw 'Native number chord incomplete'}}
$r.previous_empty_cleanup=Close-PreviousEmptyTestWindow;Save
$r.version=Call @('version');if($r.version -notlike '*a840ff8*' -or $r.version -like '*dirty*'){throw 'Final version differs'}
if(@(Live).Count -ne 0){throw 'Initial package not empty'};OpenUI;WaitFor 'English empty workspace' {(Doc).Contains('No open views')};$r.empty_footer=@((Doc)-split "`r?`n"|Where-Object{$_.Trim().StartsWith('Navigation:')})[-1];if(!$r.empty_footer -or $r.empty_footer -match '\b(Expand|Collapse)\b'){throw 'Final footer retained a fold hint'};Receipt 'footer fold hints absent';if(@(Live).Count -ne 0){throw 'First open created a sample'}
$sys=Join-Path $env:SystemRoot 'System32/WindowsPowerShell/v1.0/powershell.exe';$beforePs=@(Get-Process|Where-Object{$_.Path -ieq $sys}|ForEach-Object Id)
Text 'n';WaitFor 'one default terminal' {@(Live).Count -eq 1};$default=@(Live)[0];$r.default_session=$default;if([IO.Path]::GetFileName($default.command) -ine 'powershell.exe'){throw 'Default program differs'}
WaitFor 'one original default shell' {$script:newPs=@(Get-Process|Where-Object{$_.Path -ieq $sys -and $_.Id -notin $beforePs});return $script:newPs.Count -eq 1};$defaultPs=$script:newPs[0];$null=$defaultPs.Handle;$r.default_process=[VerifySnippet]::Read($defaultPs.Id);WaitFor 'ordinary PowerShell prompt' {(Doc).Contains('PS ')}
QuitUI;$null=Call @('stop',[string]$default.session_id);if(!$defaultPs.WaitForExit(10000)){throw 'Original default shell remains'};Receipt 'default shell stopped without input'
foreach($name in @('A','B')){$log=Join-Path $o ($name+'.jsonl');$row=ConvertFrom-Json -InputObject (Call @('start','--name',('Release '+$name),'--cwd',(Join-Path $o ('project'+$name)),'--env',('ASD_FIXTURE_REPORT_PATH='+$log),'--',$fixture,('RELEASE_'+$name+'_READY')));$r.original_runs+=,$row;WaitFor ('fixture '+$name) {Test-Path $log};$start=@((Journal $log)|Where-Object event -eq started);if($start.Count -ne 1){throw 'Original fixture receipt missing'};$p=Get-Process -Id $start[0].pid;$null=$p.Handle;if($p.Path -cne $fixture){throw 'Original fixture image differs'};$handles+=,$p;$r.fixture_identities+=@{pid=$p.Id;filetime=$p.StartTime.ToUniversalTime().ToFileTimeUtc().ToString();image=$p.Path}}
$r.before_ui=ConvertFrom-Json -InputObject (Call @('list','--json'));OpenUI
Click 0.85 0.8;WaitFor 'original A terminal' {(Doc).Contains('RELEASE_A_READY')};Memory 'two-fixtures-ready';Text 'RELEASE_DRAFT_A';WaitFor 'A draft' {(Doc).Contains('RELEASE_DRAFT_A')}
Number 50;WaitFor 'Alt2 original B' {(Doc).Contains('RELEASE_B_READY')};Text 'RELEASE_DRAFT_B';WaitFor 'B draft' {(Doc).Contains('RELEASE_DRAFT_B')}
Number 49;WaitFor 'Alt1 original A draft' {(Doc).Contains('RELEASE_A_READY') -and (Doc).Contains('RELEASE_DRAFT_A')};Number 57;Start-Sleep -Milliseconds 500;if(!(Doc).Contains('RELEASE_A_READY')){throw 'Missing number changed active view'}
if(@(Inputs 'A').Count -ne 0 -or @(Inputs 'B').Count -ne 0){throw 'Switch auto-submitted'};Key 13;WaitFor 'A exact submission once' {$x=@(Inputs 'A');return $x.Count -eq 1 -and $x[0].text -ceq 'RELEASE_DRAFT_A'}
Number 50;WaitFor 'B draft retained' {(Doc).Contains('RELEASE_B_READY') -and (Doc).Contains('RELEASE_DRAFT_B')};Key 13;WaitFor 'B exact submission once' {$x=@(Inputs 'B');return $x.Count -eq 1 -and $x[0].text -ceq 'RELEASE_DRAFT_B'}
Number 49;WaitFor 'A before project snippets' {(Doc).Contains('RELEASE_A_READY')};Start-Sleep -Milliseconds 600;Key 118;WaitFor 'F7 library' {(Doc).Contains('Instruction snippets') -and (Doc).Contains('Release check')};Text 'Release check';Key 13;WaitFor 'project snippet preview' {(Doc).Contains('RELEASE_SNIPPET')};Key 13;WaitFor 'snippet pasted draft' {!(Doc).Contains('Instruction snippets') -and (Doc).Contains('RELEASE_SNIPPET')};if(@(Inputs 'A').Count -ne 1){throw 'Snippet auto-submitted'};Key 13;WaitFor 'snippet explicit submission once' {$x=@(Inputs 'A');return $x.Count -eq 2 -and $x[1].text -ceq 'RELEASE_SNIPPET'};Memory 'after-number-and-snippets'
Start-Sleep -Milliseconds 600;$a=$r.original_runs[0];$first=ConvertFrom-Json -InputObject (Call @('read','--start-line','0','--end-line','31',[string]$a.session_id));$second=ConvertFrom-Json -InputObject (Call @('read','--start-line','0','--end-line','31',[string]$a.session_id));$r.range_reads=@($first,$second)
if($first.text -cne $second.text -or !$first.text.Contains('RELEASE_A_READY') -or $first.text.Contains('RELEASE_B_READY') -or $first.session_id -cne $a.session_id -or $first.run_id -cne $a.run_id -or $first.complete -or $first.requested_range.start_line -ne 0 -or $first.requested_range.end_line -ne 31){throw 'Final package range response differs'}
if(@(Inputs 'A').Count -ne 2 -or @(Inputs 'B').Count -ne 1){throw 'Read injected input'};Receipt 'range repeat preserved original content and input counts'
$r.after_actions=ConvertFrom-Json -InputObject (Call @('list','--json'));QuitUI;foreach($p in $handles){if($p.HasExited){throw 'Original fixture ended on UI close'}}
OpenUI;Click 0.85 0.8;Number 50;WaitFor 'reopened original B' {(Doc).Contains('RELEASE_B_READY')};$r.after_reopen=ConvertFrom-Json -InputObject (Call @('list','--json'));foreach($p in $handles){if($p.HasExited){throw 'Original fixture ended on reopen'}};Receipt 'original two Run and process identities retained'
Guard;$el=[Windows.Automation.AutomationElement]::FromHandle($script:w);$tc=[Windows.Automation.PropertyCondition]::new([Windows.Automation.AutomationElement]::ControlTypeProperty,[Windows.Automation.ControlType]::TabItem);$tabs=$el.FindAll([Windows.Automation.TreeScope]::Descendants,$tc);if($tabs.Count -ne 1){throw 'Unexpected original host tabs'};$original=$tabs[0].GetRuntimeId()-join ','
$button=$el.FindFirst([Windows.Automation.TreeScope]::Descendants,[Windows.Automation.PropertyCondition]::new([Windows.Automation.AutomationElement]::AutomationIdProperty,'NewTabButton'));$button.GetCurrentPattern([Windows.Automation.InvokePattern]::Pattern).Invoke()
WaitFor 'native plus ordinary Terminal' {$script:tabs=$el.FindAll([Windows.Automation.TreeScope]::Descendants,$tc);return $script:tabs.Count -eq 2 -and @($script:tabs|Where-Object{$_.Current.Name -ceq 'Terminal'}).Count -eq 1};$new=@($script:tabs|Where-Object{($_.GetRuntimeId()-join ',') -cne $original});if($new.Count -ne 1){throw 'New tab identity not unique'}
Guard;$close=$new[0].FindFirst([Windows.Automation.TreeScope]::Descendants,[Windows.Automation.PropertyCondition]::new([Windows.Automation.AutomationElement]::AutomationIdProperty,'CloseButton'));if(!$close){throw 'Owned tab close missing'};$close.GetCurrentPattern([Windows.Automation.InvokePattern]::Pattern).Invoke();WaitFor 'only original host tab remains' {$t=$el.FindAll([Windows.Automation.TreeScope]::Descendants,$tc);return $t.Count -eq 1 -and ($t[0].GetRuntimeId()-join ',') -ceq $original}
QuitUI;$r.after_close=ConvertFrom-Json -InputObject (Call @('list','--json'));foreach($row in $r.original_runs){$null=Call @('stop',[string]$row.session_id)};foreach($p in $handles){if(!$p.WaitForExit(10000)){throw 'Original fixture remains after stop'}}
$r.private_image_count=@(Get-CimInstance Win32_Process|Where-Object{$_.ExecutablePath -and $_.ExecutablePath.StartsWith($d+'\',[StringComparison]::OrdinalIgnoreCase)}).Count;if($r.private_image_count -ne 0){throw 'Private image remains'};$r.result='passed';$r.fixtures_ended=2;$r.normal_ui_exits=3
}catch{$r.result='failed';$r.error=$_.Exception.Message;$r.stack=$_.ScriptStackTrace;Save}
finally{if($priorDpi -ne [IntPtr]::Zero){$null=[DeskFlow]::SetThreadDpiAwarenessContext($priorDpi)}}
[IO.File]::WriteAllText((Join-Path $o 'result.json'),($r|ConvertTo-Json -Depth 12),[Text.UTF8Encoding]::new($false))
