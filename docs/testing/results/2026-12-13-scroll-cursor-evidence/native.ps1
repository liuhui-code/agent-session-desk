$ErrorActionPreference='Stop';$ProgressPreference='SilentlyContinue'
$r=Join-Path $env:USERPROFILE 'asd-scroll-cursor-20261213'
$temp=Join-Path $r 'temp';if(Test-Path $temp){throw 'Fresh run required'}
New-Item -ItemType Directory $temp|Out-Null
foreach($n in @('TEMP','TMP','XDG_CONFIG_HOME','XDG_STATE_HOME')){[Environment]::SetEnvironmentVariable($n,$temp,'Process')}
$env:ASD_PROGRAM_TEST_BUNDLE=Join-Path $env:USERPROFILE 'asd-status-chain-20261213/runtime'
$env:ASD_SCROLL_CURSOR_PROBE='1'
& (Join-Path $r 'ui-cursor.test.exe') '-test.v' '-test.run=^TestWindowsScrollCursorDiagnostic$' '-test.timeout=90s' 1> (Join-Path $r 'diagnosis.log') 2> (Join-Path $r 'diagnosis.stderr')
$code=$LASTEXITCODE
@{exit=$code;utc=[DateTime]::UtcNow.ToString('o')}|ConvertTo-Json|Set-Content (Join-Path $r 'result.json')
exit $code
