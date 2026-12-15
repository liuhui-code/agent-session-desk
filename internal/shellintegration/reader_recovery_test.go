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
