$ErrorActionPreference='Stop';$ProgressPreference='SilentlyContinue'
$r=Join-Path $env:USERPROFILE 'asd-mouse-input-20261213'
$temp=Join-Path $r 'temp2';if(Test-Path $temp){throw 'Fresh native run required'}
New-Item -ItemType Directory $temp|Out-Null
foreach($n in @('TEMP','TMP','XDG_CONFIG_HOME','XDG_STATE_HOME')){[Environment]::SetEnvironmentVariable($n,$temp,'Process')}
$base=Join-Path $env:USERPROFILE 'asd-status-chain-20261213'
$env:ASD_PROGRAM_TEST_BUNDLE=Join-Path $base 'runtime'
$env:ASD_PROGRAM_TEST_BINARY=$null
$env:ASD_NATIVE_MOUSE_CONSOLE='1'
$env:ASD_PROGRAM_TEST_CODEX=Join-Path $base 'codex-tools/codex-x86_64-pc-windows-msvc.exe'

$inputs=Join-Path $r 'test-inputs2';Expand-Archive -LiteralPath (Join-Path $r 'test-inputs.zip') -DestinationPath $inputs
Set-Location (Join-Path $inputs 'internal/ui')
$results=@()
foreach($pkg in @('ui')){
 & (Join-Path $r 'ui-mouse2.test.exe') '-test.v' '-test.run=^TestWindowsNativeMouseConsoleDoesNotTypeReports$' '-test.timeout=8m' 1> (Join-Path $r ($pkg+'2.log')) 2> (Join-Path $r ($pkg+'2.stderr'))
 $code=$LASTEXITCODE;$results+=@{package=$pkg;exit=$code;utc=[DateTime]::UtcNow.ToString('o')}
 $results|ConvertTo-Json -Depth 4|Set-Content (Join-Path $r 'native-result2.json')
 if($code){exit $code}
}
