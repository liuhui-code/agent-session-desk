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

func TestPrepareDirectoryArgsWrapsPromptAfterStartupWithoutCompletion(t *testing.T) {
	original := "function global:prompt { 'custom PS> ' }"
	args, ok, err := PrepareWithDirectory("powershell.exe", []string{"-NoProfile", "-NoExit", "-EncodedCommand", encodeCommand(original)}, "")
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	cmd, err := decodeCommand(args[len(args)-1])
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(cmd, "\n"+original+"\n") || !strings.Contains(cmd, "']9;9;'") || strings.Contains(cmd, "PSReadLine") {
		t.Fatal("cwd setup altered the startup body or loaded completion")
	}
}

func TestPowerShellDirectoryPromptRetainsCustomPromptAndReportsCurrentLocation(t *testing.T) {
	pwsh := os.Getenv("ASD_TEST_PWSH")
	if pwsh == "" {
		t.Skip("ASD_TEST_PWSH required for isolated PowerShell parser and prompt execution")
	}
	root := t.TempDir()
	first, second := filepath.Join(root, "旧 cwd"), filepath.Join(root, "新的 cwd;name")
	for _, dir := range []string{first, second} {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	setLocation := func(dir string) string {
		return "\n$null = $ExecutionContext.SessionState.Path.SetLocation('" + strings.ReplaceAll(dir, "'", "''") + "')\nprompt"
	}
	cmd := "function global:prompt { 'custom PS> ' }\n" + directoryPrompt +
		setLocation(first) + setLocation(second) + setLocation("Function:")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	p := exec.CommandContext(ctx, pwsh, "-NoLogo", "-NoProfile", "-EncodedCommand", encodeCommand(cmd))
	p.Dir = root
	p.Env = append(os.Environ(), "HOME="+root, "USERPROFILE="+root, "XDG_CACHE_HOME="+root, "XDG_CONFIG_HOME="+root,
		"PSModulePath="+filepath.Join(filepath.Dir(pwsh), "Modules"), "POWERSHELL_TELEMETRY_OPTOUT=1")
	data, err := p.CombinedOutput()
	if err != nil {
		t.Fatalf("isolated PowerShell exit: %v: %q", err, data)
	}
	out := string(data)
	firstAt := strings.Index(out, "\x1b]9;9;"+first+"\a")
	secondAt := strings.Index(out, "\x1b]9;9;"+second+"\a")
	resetAt := strings.Index(out, "\x1b]9;9;ASD:NO-FILESYSTEM\a")
	if firstAt < 0 || secondAt <= firstAt || resetAt <= secondAt || strings.Count(out, "custom PS> ") != 3 {
		t.Fatalf("custom prompt or directory report lost: %q", data)
	}
}
