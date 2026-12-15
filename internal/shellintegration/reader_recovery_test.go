package shellintegration

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Exercise a partially imported reader, not just a missing file before any
// mutation. Never consult a profile, history file or real user's module path.
func TestReaderInitializationFailure(t *testing.T) {
	binary := os.Getenv("ASD_TEST_PWSH")
	if binary == "" {
		t.Skip("ASD_TEST_PWSH required for isolated process-local recovery")
	}
	for _, spec := range []struct{ prior, strict bool }{{false, false}, {true, false}, {false, true}, {true, true}} {
		prior := spec.prior
		name := "without-reader"
		if prior {
			name = "with-reader"
		}
		t.Run(fmt.Sprintf("%s/strict=%v", name, spec.strict), func(t *testing.T) {
			root := t.TempDir()
			module := filepath.Join(root, "PSReadLine.psm1")
			fake := `function PSConsoleHostReadLine { 'BROKEN' }
function Get-PSReadLineOption { }
$global:partialImportObserved = $true
Export-ModuleMember -Function PSConsoleHostReadLine, Get-PSReadLineOption
`
			if err := os.WriteFile(module, []byte(fake), 0600); err != nil {
				t.Fatal(err)
			}
			script := "Remove-Item Function:PSConsoleHostReadLine -ErrorAction SilentlyContinue\n"
			if prior {
				script += "function global:PSConsoleHostReadLine { 'ORIGINAL' }\n"
			}
			if spec.strict {
				script += "Set-StrictMode -Version 2; $ErrorActionPreference = 'Stop'\n"
			}
			script += Bootstrap(module) + "\n"
			script += "if (-not $global:partialImportObserved) { throw 'Partial import not reached' }\n"
			if prior {
				script += "if ((PSConsoleHostReadLine) -ne 'ORIGINAL') { throw 'Original reader not restored' }\n"
			} else {
				script += "if (Test-Path Function:PSConsoleHostReadLine) { throw 'Broken reader remains callable' }\n"
			}
			script += "'RECOVERY_OK'"
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, binary, "-NoLogo", "-NoProfile", "-NonInteractive", "-EncodedCommand", encodeCommand(script))
			output, err := cmd.CombinedOutput()
			if err != nil || !strings.Contains(string(output), "RECOVERY_OK") {
				t.Fatalf("reader rollback: %v\n%s", err, output)
			}
		})
	}
}

func TestReaderModuleRecovery(t *testing.T) {
	binary := os.Getenv("ASD_TEST_PWSH")
	if binary == "" {
		t.Skip("ASD_TEST_PWSH required for module rollback")
	}
	root := t.TempDir()
	old := filepath.Join(root, "old")
	bad := filepath.Join(root, "bad")
	for _, dir := range []string{old, bad} {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	files := map[string]string{
		filepath.Join(old, "PSReadLine.psm1"): `function PSConsoleHostReadLine { 'ORIGINAL' }
function Get-PSReadLineOption { 'ORIGINAL_OPTION' }
Export-ModuleMember -Function PSConsoleHostReadLine, Get-PSReadLineOption`,
		filepath.Join(old, "PSReadLine.psd1"): `@{ RootModule='PSReadLine.psm1'; ModuleVersion='1.2.3'; FunctionsToExport='PSConsoleHostReadLine','Get-PSReadLineOption' }`,
		filepath.Join(bad, "PSReadLine.psm1"): `function PSConsoleHostReadLine { 'BROKEN' }
function Get-PSReadLineOption { 'BROKEN_OPTION' }
Export-ModuleMember -Function PSConsoleHostReadLine, Get-PSReadLineOption`,
	}
	for name, body := range files {
		if err := os.WriteFile(name, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	quote := func(path string) string { return "'" + strings.ReplaceAll(path, "'", "''") + "'" }
	script := "Import-Module -Name " + quote(filepath.Join(old, "PSReadLine.psd1")) + " -Global -ErrorAction Stop\n"
	script += Bootstrap(filepath.Join(bad, "PSReadLine.psm1")) + "\n"
	script += `if ([string](Get-Module PSReadLine).Version -ne '1.2.3') { throw 'Original module manifest lost' }
if ((PSConsoleHostReadLine) -ne 'ORIGINAL') { throw 'Original reader lost' }
if ((Get-PSReadLineOption) -ne 'ORIGINAL_OPTION') { throw 'Original exported command lost' }
'MODULE_RECOVERY_OK'`
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, binary, "-NoLogo", "-NoProfile", "-NonInteractive", "-EncodedCommand", encodeCommand(script)).CombinedOutput()
	if err != nil || !strings.Contains(string(output), "MODULE_RECOVERY_OK") {
		t.Fatalf("module rollback: %v\n%s", err, output)
	}
}
