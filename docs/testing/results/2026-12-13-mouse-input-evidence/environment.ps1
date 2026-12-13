$ErrorActionPreference='Stop'
$r=Join-Path $env:USERPROFILE 'asd-mouse-input-20261213'
$os=Get-CimInstance Win32_OperatingSystem
$record=@{windows_version=$os.Version;windows_build=$os.BuildNumber;process_architecture=$env:PROCESSOR_ARCHITECTURE;system_conpty_sha256=(Get-FileHash (Join-Path $env:SystemRoot 'System32/conpty.dll') -Algorithm SHA256 -ErrorAction SilentlyContinue).Hash;observer_powershell=$PSVersionTable.PSVersion.ToString();scope='private Console; no clipboard/foreground/user shell history'}
$record|ConvertTo-Json|Set-Content (Join-Path $r 'environment.json');$record|ConvertTo-Json
