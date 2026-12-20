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

const reuseDesktopReader = `$reuseReader = $false
if ($PSVersionTable.PSEdition -eq 'Desktop' -and $null -ne $previousReader -and $previousModules.Count -eq 1) {
    $commands = $previousModules[0].ExportedCommands
    if ($commands.ContainsKey('Get-PSReadLineOption') -and $commands.ContainsKey('Set-PSReadLineOption') -and
        $commands['Set-PSReadLineOption'].Parameters.ContainsKey('PredictionSource')) {
        try {
            $null = & $commands['Get-PSReadLineOption'] -ErrorAction Stop
            $reuseReader = $true
        } catch {
            # Try the packaged reader when the current one cannot initialize.
        }
    }
}
`

// Prepare is called only for a newly launched interactive PowerShell. The
// caller persists the original launch description, so retries/recovery never
// accumulate generated bootstraps or cache paths in user configuration.
func Prepare(executable string, args []string, cache string) ([]string, bool, error) {
	return prepare(executable, args, cache, PrepareArgs)
}

// PrepareWithDirectory keeps completion and terminal directory reporting
// independent. An empty cache requests only the directory reporter.
func PrepareWithDirectory(executable string, args []string, cache string) ([]string, bool, error) {
	if cache == "" {
		return PrepareDirectoryArgs(executable, args, "")
	}
	return prepare(executable, args, cache, PrepareDirectoryArgs)
}

func prepare(executable string, args []string, cache string, apply func(string, []string, string) ([]string, bool, error)) ([]string, bool, error) {
	_, _, ok, err := interactiveArgs(executable, args)
	if !ok || err != nil {
		return args, ok, err
	}
	manifest, err := Ensure(cache)
	if err != nil {
		return nil, true, err
	}
	return apply(executable, args, Bootstrap(manifest))
}

// Bootstrap runs before any optional original startup command. Import globally
// exposes PSConsoleHostReadLine; configuration variables stay in a child scope.
// It does not change execution policy, prompt, profiles or native history rules.
func Bootstrap(manifest string) string {
	quoted := "'" + strings.ReplaceAll(manifest, "'", "''") + "'"
	return "& {\n" + readerSnapshot + reuseDesktopReader +
		"if (!$reuseReader) {\n$readerChanged = $false\ntry {\n" + readerPolicyCheck +
		"$readerChanged = $true\nGet-Module PSReadLine | Remove-Module -Force -ErrorAction Stop\n" +
		"$candidateModule = Import-Module -Name " + quoted + " -Force -Global -PassThru -ErrorAction Stop\n" +
		// Reflection alone does not initialize the native reader's type.
		"$null = & $candidateModule.ExportedCommands['Get-PSReadLineOption'] -ErrorAction Stop\n" + readerBridge +
		"\n} catch {\nif ($readerChanged) {\n" + readerRecovery +
		"\n} else {\nWrite-Warning 'PowerShell policy blocks the packaged line editor; keeping native shell input.'\n}\n}\n}\n" +
		configuration + "\n}"
}
