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
	return "& {\n" + readerSnapshot + "try { Get-Module PSReadLine | Remove-Module -Force -ErrorAction Stop\nImport-Module -Name " + quoted + " -Force -Global -ErrorAction Stop\n" + readerBridge + "\n" + configuration + "\n} catch {\n" + readerRecovery + "\n} }"
}
