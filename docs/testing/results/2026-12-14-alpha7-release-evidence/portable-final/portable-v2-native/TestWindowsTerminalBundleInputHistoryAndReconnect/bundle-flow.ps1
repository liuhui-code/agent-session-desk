
$ErrorActionPreference='Stop'
$initialInput=[Console]::InputEncoding.CodePage
[Text.Encoding]::RegisterProvider([Text.CodePagesEncodingProvider]::Instance)
[Console]::OutputEncoding=[Text.UTF8Encoding]::new($false)
[Console]::InputEncoding=[Text.Encoding]::GetEncoding(437)
@{initial=$initialInput;input=[Console]::InputEncoding.CodePage;output=[Console]::OutputEncoding.CodePage}|ConvertTo-Json|Set-Content encoding-control.json -Encoding utf8NoBOM
$p=Get-Process -Id $PID
@{PID=$PID;Created=$p.StartTime.ToUniversalTime().ToFileTimeUtc();Path=$p.Path}|ConvertTo-Json|Set-Content root.json -Encoding utf8NoBOM
Clear-Host
1..40|ForEach-Object{'history line '+$_}
[IO.File]::WriteAllText((Join-Path $PWD 'seeded.txt'),'seeded')
# Deliberate OEM control: the application cannot represent CJK in CP437.
'BUNDLE_ENCODING_CONTROL_READY'
$line=[Console]::ReadLine()
[IO.File]::WriteAllText((Join-Path $PWD 'cp437.txt'),$line,[Text.UTF8Encoding]::new($false))
[Console]::InputEncoding=[Text.UTF8Encoding]::new($false)
@{input=[Console]::InputEncoding.CodePage;output=[Console]::OutputEncoding.CodePage}|ConvertTo-Json|Set-Content encoding-utf8.json -Encoding utf8NoBOM
'BUNDLE_INPUT_READY'
$line=[Console]::ReadLine()
[IO.File]::WriteAllText((Join-Path $PWD 'normal.txt'),$line,[Text.UTF8Encoding]::new($false))
while(!(Test-Path alt-gate.txt)){Start-Sleep -Milliseconds 20}
[Console]::Write("`e[?1049h`e[2J`e[HBUNDLE_ALT_READY")
try{
 $line=[Console]::ReadLine()
 [IO.File]::WriteAllText((Join-Path $PWD 'alt.txt'),$line,[Text.UTF8Encoding]::new($false))
 [IO.File]::WriteAllText((Join-Path $PWD 'size.txt'),([string][Console]::WindowWidth+','+[string][Console]::WindowHeight))
}finally{[Console]::Write("`e[?1049l")}
'BUNDLE_ALT_DONE'
