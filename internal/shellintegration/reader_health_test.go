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

func TestReaderHealthFailureRestoresTabCompletion(t *testing.T) {
	binary := os.Getenv("ASD_TEST_PWSH")
	if binary == "" {
		t.Skip("ASD_TEST_PWSH required for process-local reader rollback")
	}
	root := t.TempDir()
	old := filepath.Join(root, "original", "PSReadLine.psm1")
	bad := filepath.Join(root, "candidate", "PSReadLine.psm1")
	for path, script := range map[string]string{
		old: `function PSConsoleHostReadLine { 'ORIGINAL_READER' }
function Set-PSReadLineKeyHandler {
    param($Key, $Function)
    if ($Key -eq 'Tab') { $global:originalBinding = $Function }
}
Export-ModuleMember -Function PSConsoleHostReadLine, Set-PSReadLineKeyHandler`,
		bad: `function PSConsoleHostReadLine { 'CANDIDATE_READER' }
function Get-PSReadLineOption {
    $global:healthCheckRan = $true
    throw 'Synthetic reader type initialization failure'
}
Export-ModuleMember -Function PSConsoleHostReadLine, Get-PSReadLineOption`,
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(script), 0600); err != nil {
			t.Fatal(err)
		}
	}
	quote := func(path string) string { return "'" + strings.ReplaceAll(path, "'", "''") + "'" }
	// Isolate the earlier reflection step. A candidate can have the correct
	// method metadata and still throw when the native type first initializes.
	bootstrap := strings.Replace(Bootstrap(bad), readerBridge, "# reflection already succeeded", 1)
	script := "Import-Module -Name " + quote(old) + " -Global -ErrorAction Stop\n" + bootstrap + `
if (!$global:healthCheckRan) { throw 'Candidate health check did not run' }
if ((PSConsoleHostReadLine) -ne 'ORIGINAL_READER') { throw 'Broken candidate survived' }
if ($global:originalBinding -ne 'MenuComplete') { throw 'Original Tab menu was not configured' }
'HEALTH_RECOVERY_OK'
`
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, binary, "-NoLogo", "-NoProfile", "-NonInteractive", "-EncodedCommand", encodeCommand(script)).CombinedOutput()
	if err != nil || !strings.Contains(string(out), "HEALTH_RECOVERY_OK") {
		t.Fatalf("reader health rollback: %v\n%s", err, out)
	}
}
