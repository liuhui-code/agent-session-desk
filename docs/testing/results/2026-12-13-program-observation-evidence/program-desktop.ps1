$ErrorActionPreference='Stop';$phase=Join-Path $env:ASD_PROGRAM_TEST_ROOT 'phase.txt';$done=Join-Path $env:ASD_PROGRAM_TEST_ROOT 'done.txt'
$p=[Diagnostics.Process]::GetCurrentProcess();@{pid=$PID;filetime=$p.StartTime.ToUniversalTime().ToFileTimeUtc().ToString()}|ConvertTo-Json|Set-Content -LiteralPath (Join-Path $env:ASD_PROGRAM_TEST_ROOT 'identity.json')
$esc=[string][char]27;function Signal([string]$s){[Console]::Write($esc+']7501;'+$s+$esc+'\')}
[Console]::WriteLine($env:ASD_PROGRAM_LABEL);[Console]::Write('SAME');$last=0
while($true){$raw='';if(Test-Path $phase){$raw=[IO.File]::ReadAllText($phase)};[int]$n=0;if([int]::TryParse($raw,[ref]$n) -and $n -gt $last){switch($n % 10){
1 {Signal 'state=working:id=main:app=fixture'}
2 {[Console]::Write("`r"+$esc+"[31mSAME"+$esc+"[0m")}
3 {Signal 'state=blocked:id=main:kind=permission';Signal 'state=working:id=background'}
4 {Signal 'state=blocked:id=main:kind=permission'}
5 {Signal 'state=working:id=main'}
6 {Signal 'state=clear';Signal 'state=idle'}
7 {Signal 'state=blocked';[Console]::Write($esc+']133;A'+$esc+'\')}
8 {break}
};if($n % 10 -eq 8){break};[IO.File]::WriteAllText($done,[string]$n);$last=$n};Start-Sleep -Milliseconds 20}
