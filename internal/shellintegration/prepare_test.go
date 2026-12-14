package shellintegration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrepareSkipsAgentWithoutCreatingCache(t *testing.T) {
	root := filepath.Join(t.TempDir(), "absent")
	args := []string{"--resume", "public"}
	got, ok, err := Prepare("codex.exe", args, root)
	if err != nil || ok || strings.Join(got, "|") != strings.Join(args, "|") {
		t.Fatal(got, ok, err)
	}
	if _, err = os.Stat(root); !os.IsNotExist(err) {
		t.Fatal("agent launch created shell cache")
	}
}
func TestBootstrapQuotesModulePathAndKeepsStartupBody(t *testing.T) {
	root := filepath.Join(t.TempDir(), "cache's 中文")
	got, ok, err := Prepare("powershell.exe", []string{"-NoProfile", "-NoExit", "-EncodedCommand", encodeBody("$global:kept='中文😀'")}, root)
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	body, err := decodeCommand(got[len(got)-1])
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(body, "cache''s 中文") || !strings.HasSuffix(body, "\n$global:kept='中文😀'") {
		t.Fatal("quoted path or original startup lost")
	}
	if strings.Contains(body, "Set-ExecutionPolicy") || strings.Contains(body, "Install-Module") {
		t.Fatal("bootstrap changed system policy or installed modules")
	}
}
