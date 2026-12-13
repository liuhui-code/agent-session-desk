$ErrorActionPreference='Stop';$r=Join-Path $env:USERPROFILE 'asd-status-chain-20261213';$temp=Join-Path $r 'quiet-ui';if(Test-Path $temp){throw 'Fresh native GREEN required'};New-Item -ItemType Directory $temp|Out-Null
$env:ASD_PROGRAM_TEST_BUNDLE=Join-Path $r 'runtime';$env:ASD_PROGRAM_TEST_BINARY=$null
$env:ASD_PROGRAM_TEST_CODEX=Join-Path $r 'codex-tools/codex-x86_64-pc-windows-msvc.exe'
foreach($n in @('TEMP','TMP','XDG_CONFIG_HOME','XDG_STATE_HOME')){[Environment]::SetEnvironmentVariable($n,$temp,'Process')}
Set-Location (Join-Path $r 'test-inputs3/internal/ui')
& (Join-Path $r 'ui-quiet.test.exe') '-test.v' '-test.timeout=8m' 1> (Join-Path $r 'quiet-ui.log') 2> (Join-Path $r 'quiet-ui.stderr')
$code=$LASTEXITCODE;@{exit=$code;utc=[DateTime]::UtcNow.ToString('o')}|ConvertTo-Json|Set-Content (Join-Path $r 'quiet-ui-result.json');Get-Content -Raw (Join-Path $r 'quiet-ui.log')
