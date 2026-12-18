package shellintegration

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDesktopShellKeepsCompatibleReaderAndConfiguresPredictions(t *testing.T) {
	runReaderCompatibility(t, `
function Get-PSReadLineOption { @{ EditMode = 'Windows' } }
function Set-PSReadLineOption {
    param($PredictionSource, $PredictionViewStyle, $ErrorAction)
    if ($PredictionSource) { $global:source = $PredictionSource }
    if ($PredictionViewStyle) { $global:view = $PredictionViewStyle }
}
function Set-PSReadLineKeyHandler {
    param($Key, $Function, $ErrorAction)
    if ($Key -eq 'Tab') { $global:binding = $Function }
}
`, `
if ($global:candidateImported) { throw 'Compatible desktop reader was replaced' }
if ($global:source -ne 'History' -or $global:view -ne 'InlineView') { throw 'History suggestions were not enabled on the active reader' }
if ($global:binding -ne 'MenuComplete') { throw 'Tab menu was not configured' }
`)
}

func TestDesktopShellUsesNativeCyclingWhenMenuBindingFails(t *testing.T) {
	runReaderCompatibility(t, `
function Set-PSReadLineOption { param($ErrorAction) }
function Set-PSReadLineKeyHandler {
    param($Key, $Function, $ErrorAction)
    if ($Key -eq 'Tab' -and $Function -eq 'MenuComplete') { throw 'Menu unavailable' }
    if ($Key -eq 'Tab') { $global:binding = $Function }
}
`, `
if ($global:binding -ne 'TabCompleteNext') { throw 'Native cycling was not restored' }
`)
}

func runReaderCompatibility(t *testing.T, moduleBody, checks string) {
	t.Helper()
	binary := os.Getenv("ASD_TEST_PWSH")
	if binary == "" {
		t.Skip("ASD_TEST_PWSH required for process-local reader compatibility")
	}
	root := t.TempDir()
	module := filepath.Join(root, "original", "PSReadLine.psm1")
	candidate := filepath.Join(root, "candidate", "PSReadLine.psm1")
	for path, body := range map[string]string{
		module:    "function PSConsoleHostReadLine { 'ORIGINAL_READER' }\n" + moduleBody,
		candidate: "$global:candidateImported = $true\nthrow 'Synthetic package import failure'",
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	// Exercise the desktop selection branch with synthetic modules on other hosts.
	bootstrap := strings.Replace(Bootstrap(candidate), "$PSVersionTable.PSEdition -eq 'Desktop'", "$true", 1)
	quote := "'" + strings.ReplaceAll(module, "'", "''") + "'"
	script := "Import-Module -Name " + quote + " -Global -ErrorAction Stop\n" + bootstrap + `
if ((PSConsoleHostReadLine) -ne 'ORIGINAL_READER') { throw 'Original reader lost' }
` + checks + "\n'COMPATIBILITY_OK'"
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, "-NoLogo", "-NoProfile", "-NonInteractive", "-EncodedCommand", encodeCommand(script))
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "COMPATIBILITY_OK") {
		t.Fatalf("reader compatibility: %v\n%s", err, out)
	}
}
