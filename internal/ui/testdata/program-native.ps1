$ErrorActionPreference='Stop';$done=Join-Path $env:ASD_PROGRAM_TEST_ROOT 'done.txt'
$p=[Diagnostics.Process]::GetCurrentProcess();@{pid=$PID;filetime=$p.StartTime.ToUniversalTime().ToFileTimeUtc().ToString()}|ConvertTo-Json|Set-Content -LiteralPath (Join-Path $env:ASD_PROGRAM_TEST_ROOT 'identity.json')
$esc=[string][char]27;function Signal([string]$s){[Console]::Write($esc+']7501;'+$s+$esc+'\')}
[Console]::Write('SAME');$last=0
# Each numbered empty marker is immutable; no reader races a truncating writer.
while($true){$n=$last+1;$phase=Join-Path $env:ASD_PROGRAM_TEST_ROOT ('phase-'+$n+'.ready');if(Test-Path $phase){switch($n){
1 {Signal 'state=working:id=main:app=fixture'}
2 {[Console]::Write("`r"+$esc+"[31mSAME"+$esc+"[0m")}
3 {Signal 'state=blocked:id=main:kind=permission';Signal 'state=working:id=background'}
4 {Signal 'state=blocked:id=main:kind=permission'}
5 {Signal 'state=working:id=main'}
6 {Signal 'state=clear';Signal 'state=idle'}
7 {Signal 'state=blocked';[Console]::Write($esc+']133;A'+$esc+'\')}
8 {break}
};if($n -eq 8){break};[IO.File]::WriteAllText($done,[string]$n);$last=$n};Start-Sleep -Milliseconds 20}
