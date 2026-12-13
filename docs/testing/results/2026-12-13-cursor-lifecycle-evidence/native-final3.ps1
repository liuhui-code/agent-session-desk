$ErrorActionPreference='Stop';$ProgressPreference='SilentlyContinue'
$r=Join-Path $env:USERPROFILE 'asd-cursor-lifecycle-20261213'
$temp=Join-Path $r 'temp-final3';if(Test-Path $temp){throw 'Fresh native run required'}
New-Item -ItemType Directory $temp|Out-Null
foreach($n in @('TEMP','TMP','XDG_CONFIG_HOME','XDG_STATE_HOME')){[Environment]::SetEnvironmentVariable($n,$temp,'Process')}
$base=Join-Path $env:USERPROFILE 'asd-status-chain-20261213'
$env:ASD_PROGRAM_TEST_BUNDLE=Join-Path $base 'runtime'
$env:ASD_PROGRAM_TEST_BINARY=$null
$env:ASD_NATIVE_MOUSE_CONSOLE='1'
$env:ASD_PROGRAM_TEST_CODEX=Join-Path $base 'codex-tools/codex-x86_64-pc-windows-msvc.exe'

$inputs=Join-Path $r 'test-inputs-final3';Expand-Archive -LiteralPath (Join-Path $r 'test-inputs.zip') -DestinationPath $inputs
Set-Location (Join-Path $inputs 'internal/ui')
$results=@()
foreach($pkg in @('ui')){
 & (Join-Path $r 'ui-lifecycle-final3.test.exe') '-test.v' '-test.timeout=8m' 1> (Join-Path $r 'native-final3.log') 2> (Join-Path $r 'native-final3.stderr')
 $code=$LASTEXITCODE;$results+=@{package=$pkg;exit=$code;utc=[DateTime]::UtcNow.ToString('o')}
 $results|ConvertTo-Json -Depth 4|Set-Content (Join-Path $r 'native-final3-result.json')
 if($code){exit $code}
}
