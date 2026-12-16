package shellintegration

import (
	_ "embed"
	"strings"
)

//go:embed configure.ps1
var configuration string

//go:embed reader.ps1
var readerBridge string

//go:embed recover.ps1
var readerRecovery string

const readerSnapshot = `$previousReader = $null
$previousFunction = Get-Item Function:PSConsoleHostReadLine -ErrorAction SilentlyContinue
if ($null -ne $previousFunction) { $previousReader = $previousFunction.ScriptBlock }
$previousModules = @(Get-Module PSReadLine)
`

const readerPolicyCheck = `if ([Environment]::OSVersion.Platform -eq [PlatformID]::Win32NT -and
    (Get-ExecutionPolicy) -eq 'Restricted') {
    throw 'PowerShell execution policy prevents loading the packaged reader'
}
`

const tabCompletion = `if (Test-Path Function:PSConsoleHostReadLine) {
    $activeModule = @(Get-Module PSReadLine)
    if ($activeModule.Count -eq 1 -and $activeModule[0].ExportedCommands.ContainsKey('Set-PSReadLineKeyHandler')) {
        $tabHandler = $activeModule[0].ExportedCommands['Set-PSReadLineKeyHandler']
        try {
            & $tabHandler -Key Tab -Function MenuComplete -ErrorAction Stop
        } catch {
            Write-Warning 'Tab menu unavailable; keeping native shell editing.'
        }
    }
}
`

// Prepare is called only for a newly launched interactive PowerShell. The
// caller persists the original launch description, so retries/recovery never
// accumulate generated bootstraps or cache paths in user configuration.
func Prepare(executable string, args []string, cache string) ([]string, bool, error) {
	_, _, ok, err := interactiveArgs(executable, args)
	if !ok || err != nil {
		return args, ok, err
	}
	manifest, err := Ensure(cache)
	if err != nil {
		return nil, true, err
	}
	return PrepareArgs(executable, args, Bootstrap(manifest))
}

// Bootstrap runs before any optional original startup command. Import globally
// exposes PSConsoleHostReadLine; configuration variables stay in a child scope.
// It does not change execution policy, prompt, profiles or native history rules.
func Bootstrap(manifest string) string {
	quoted := "'" + strings.ReplaceAll(manifest, "'", "''") + "'"
	return "& {\n" + readerSnapshot +
		"$readerReady = $false\n$readerChanged = $false\ntry {\n" + readerPolicyCheck +
		"$readerChanged = $true\nGet-Module PSReadLine | Remove-Module -Force -ErrorAction Stop\n" +
		"$candidateModule = Import-Module -Name " + quoted + " -Force -Global -PassThru -ErrorAction Stop\n" +
		// Reflection alone does not initialize the native reader's type.
		"$null = & $candidateModule.ExportedCommands['Get-PSReadLineOption'] -ErrorAction Stop\n" + readerBridge +
		"\n$readerReady = $true\n} catch {\nif ($readerChanged) {\n" + readerRecovery +
		"\n} else {\nWrite-Warning 'PowerShell policy blocks history suggestions; using the original shell input.'\n}\n}\n" +
		tabCompletion + "if ($readerReady) {\n" + configuration + "\n}\n}"
}
