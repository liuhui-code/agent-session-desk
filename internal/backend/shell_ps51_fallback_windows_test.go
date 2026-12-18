//go:build windows

package backend

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/shellintegration"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func TestWindowsPS51NativeTabFallback(t *testing.T) {
	if os.Getenv("ASD_PS51_TAB_FALLBACK") != "1" {
		t.Skip("set ASD_PS51_TAB_FALLBACK=1 for isolated Windows PowerShell 5.1")
	}
	h := newNativeHarness(t)
	shell := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	launch, err := session.InitialCommandLaunch(strings.Join([]string{
		"if ($PSVersionTable.PSVersion.Major -ne 5 -or $PSVersionTable.PSVersion.Minor -ne 1) { throw 'Windows PowerShell 5.1 required' }",
		"$p = Get-Module PSReadLine",
		"if ($p -and $p.ExportedCommands.ContainsKey('Set-PSReadLineOption')) { & $p.ExportedCommands['Set-PSReadLineOption'] -HistorySavePath (Join-Path $PWD 'private-history.txt') -HistorySaveStyle SaveNothing }",
		"function global:prompt { 'ASD_PS51> ' }",
		"function global:ASDLegacyFirst { [IO.File]::AppendAllText((Join-Path $PWD 'receipt.txt'), 'first') }",
		"function global:ASDLegacySecond { [IO.File]::AppendAllText((Join-Path $PWD 'receipt.txt'), 'second') }",
		"[IO.File]::WriteAllText((Join-Path $PWD 'reader.txt'), ((Get-ExecutionPolicy).ToString() + ',' + [string]$p.Version))",
	}, "; "))
	if err != nil {
		t.Fatal(err)
	}
	launch.Executable, launch.Dir, launch.Name = shell, h.dir, "Synthetic PS51 fallback"
	launch.Env = []string{
		"APPDATA=" + h.dir, "LOCALAPPDATA=" + h.dir, "USERPROFILE=" + h.dir, "HOME=" + h.dir,
		"PSModulePath=" + filepath.Join(filepath.Dir(shell), "Modules"),
	}
	missing := filepath.Join(h.dir, "absent", "PSReadLine.psd1")
	var eligible bool
	launch.Args, eligible, err = shellintegration.PrepareArgs(shell, launch.Args, shellintegration.Bootstrap(missing))
	if err != nil || !eligible {
		t.Fatal("prepare Windows PowerShell", eligible, err)
	}
	s := h.start(launch)
	open := func() terminal.Connection {
		t.Helper()
		live, err := h.b.OpenTerminal(h.ctx, s, 120, 25)
		if err != nil {
			t.Fatal(err)
		}
		return observeBundleTest(t, h.ctx, live, s)
	}
	live := open()
	defer func() { live.Close() }()
	bundleWaitText(t, h.ctx, live, "ASD_PS51>")
	reader, err := os.ReadFile(filepath.Join(h.dir, "reader.txt"))
	if err != nil || len(reader) == 0 {
		t.Fatalf("policy and reader observation missing: %v", err)
	}
	t.Logf("effective policy and reader: %s", reader)

	complete := func(prefix, command, before, after string) {
		t.Helper()
		if err := live.SendText(h.ctx, prefix); err != nil {
			t.Fatal(err)
		}
		bundleWaitText(t, h.ctx, live, "ASD_PS51> "+prefix)
		if err := live.SendKeyEvent(h.ctx, terminal.KeyEvent{Identity: terminal.IdentityTab}); err != nil {
			t.Fatal(err)
		}
		completionFrame(t, h.ctx, live, "native completion draft", func(text, _ string, cursor terminal.Cursor) bool {
			return strings.HasSuffix(strings.TrimSpace(text), "ASD_PS51> "+command) && cursor.X >= len("ASD_PS51> "+command)
		})
		data, err := os.ReadFile(filepath.Join(h.dir, "receipt.txt"))
		if string(data) != before || (before == "" && !os.IsNotExist(err)) || (before != "" && err != nil) {
			t.Fatalf("Tab submitted input: %q, %v", data, err)
		}
		if err := live.SendKeyEvent(h.ctx, terminal.KeyEvent{Identity: terminal.IdentityEnter}); err != nil {
			t.Fatal(err)
		}
		completionFrame(t, h.ctx, live, "new prompt after explicit submission", func(text, _ string, cursor terminal.Cursor) bool {
			return strings.HasSuffix(strings.TrimSpace(text), "ASD_PS51>") && cursor.X == len("ASD_PS51> ")
		})
		bundleExactFile(t, h, "receipt.txt", after)
	}
	complete("ASDLegacyF", "ASDLegacyFirst", "", "first")
	if err := live.Close(); err != nil {
		t.Fatal(err)
	}
	live = open()
	bundleWaitText(t, h.ctx, live, "ASD_PS51>")
	complete("ASDLegacyS", "ASDLegacySecond", "first", "firstsecond")
}
