$ErrorActionPreference='Stop';$ProgressPreference='SilentlyContinue'
$r=Join-Path $env:USERPROFILE 'asd-selection-quote-20261213'
$expected=Get-Content -Raw (Join-Path $r 'test-run2-sha256.txt')
if((Get-FileHash (Join-Path $r 'ui-selection-quote-run2.test.exe') -Algorithm SHA256).Hash.ToLowerInvariant() -cne $expected.Trim()){throw 'Test binary changed'}
$temp=Join-Path $r 'temp-run2';if(Test-Path $temp){throw 'Fresh isolated run required'}
[IO.Directory]::CreateDirectory($temp)|Out-Null
foreach($n in @('TEMP','TMP','XDG_CONFIG_HOME','XDG_STATE_HOME')){[Environment]::SetEnvironmentVariable($n,$temp,'Process')}
$base=Join-Path $env:USERPROFILE 'asd-status-chain-20261213'
$env:ASD_PROGRAM_TEST_BUNDLE=Join-Path $base 'runtime'
$env:ASD_PROGRAM_TEST_CODEX=Join-Path $base 'codex-tools/codex-x86_64-pc-windows-msvc.exe'
$env:ASD_PROGRAM_TEST_BINARY=$null
& (Join-Path $r 'ui-selection-quote-run2.test.exe') '-test.v' '-test.timeout=4m' '-test.run=^(TestSelectionQuote.*|TestWindowsRealCodexSelectionQuotePreservesDraftUntilExplicitEnter)$' 1> (Join-Path $r 'native-run2.log') 2> (Join-Path $r 'native-run2.stderr')
$code=$LASTEXITCODE
@{exit=$code;utc=[DateTime]::UtcNow.ToString('o')}|ConvertTo-Json|Set-Content (Join-Path $r 'native-run2-result.json')
exit $code
