package shellintegration

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestPowerShellNativePTYHistoryAndCompletion(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX PTY fixture; Windows native console remains separate")
	}
	binary := os.Getenv("ASD_TEST_PWSH")
	if binary == "" {
		t.Skip("ASD_TEST_PWSH required for isolated real PowerShell")
	}
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 required")
	}
	root := t.TempDir()
	setup, err := os.ReadFile("testdata/native-setup.ps1")
	if err != nil {
		t.Fatal(err)
	}
	original := []string{"-NoLogo", "-NoProfile", "-NoExit", "-EncodedCommand", encodeCommand(string(setup))}
	args, ok, err := Prepare(binary, original, filepath.Join(root, "cache's module"))
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	fixture := filepath.Join(root, "launch.json")
	data, _ := json.Marshal(map[string]any{"binary": binary, "args": args, "root": root})
	if err = os.WriteFile(fixture, data, 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, python, "../../tools/fixtures/shell-completion/probe.py", fixture)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("native PTY: %v\n%s", err, output)
	}
	t.Log(string(output))
}
