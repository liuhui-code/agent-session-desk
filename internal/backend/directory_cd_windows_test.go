//go:build windows

package backend

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/document"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/shellintegration"
)

func TestWindowsNativeMarkdownDirectoryAfterCd(t *testing.T) {
	if os.Getenv("ASD_V2_WINDOWS_BUNDLE") == "" {
		t.Skip("set ASD_V2_WINDOWS_BUNDLE and native harness binaries for the pinned psmux")
	}
	for _, tc := range []struct{ name, shell string }{
		{"PowerShell51", filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")},
		{"PowerShell7", os.Getenv("ASD_PWSH_TEST_BINARY")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.shell == "" {
				t.Skip("set ASD_PWSH_TEST_BINARY to the installed PowerShell 7 executable")
			}
			h := newNativeHarness(t)
			quote := func(text string) string { return "'" + strings.ReplaceAll(text, "'", "''") + "'" }
			start := func(label string) (session.Session, string) {
				t.Helper()
				parent := filepath.Join(h.dir, label)
				child := filepath.Join(parent, "中文 sub;dir")
				if err := os.MkdirAll(child, 0700); err != nil {
					t.Fatal(err)
				}
				for i, dir := range []string{parent, child} {
					if err := os.WriteFile(filepath.Join(dir, "plan.md"), []byte(fmt.Sprintf("%s-%d", label, i)), 0600); err != nil {
						t.Fatal(err)
					}
				}
				initial := "if (Get-Module PSReadLine) { Set-PSReadLineOption -HistorySaveStyle SaveNothing -ErrorAction SilentlyContinue }; " +
					"function global:prompt { 'ASD_" + label + "<' + $PWD.Path + '> ' }"
				launch, err := session.InitialCommandLaunch(initial)
				if err != nil {
					t.Fatal(err)
				}
				launch.Executable, launch.Dir, launch.Name = tc.shell, parent, label
				launch.Env = []string{"APPDATA=" + parent, "LOCALAPPDATA=" + parent, "USERPROFILE=" + parent, "HOME=" + parent}
				args, ok, err := shellintegration.PrepareDirectoryArgs(tc.shell, launch.Args, "")
				if err != nil || !ok {
					t.Fatalf("prepare original PowerShell: %t %v", ok, err)
				}
				launch.Args = args
				s := h.start(launch)
				live, err := h.b.OpenTerminal(h.ctx, s, 240, 25)
				if err != nil {
					t.Fatal(err)
				}
				live = observeBundleTest(t, h.ctx, live, s)
				defer live.Close()
				bundleWaitText(t, h.ctx, live, "ASD_"+label+"<"+parent+">")
				verifyMarkdownDirectory(t, h, s, parent, label+"-0")
				bundleSubmit(t, h, live, "Set-Location -LiteralPath "+quote(child))
				bundleWaitText(t, h.ctx, live, "ASD_"+label+"<"+child+">")
				verifyMarkdownDirectory(t, h, s, child, label+"-1")
				bundleSubmit(t, h, live, "Set-Location Function:")
				bundleWaitText(t, h.ctx, live, "ASD_"+label+"<Function:")
				if _, err := h.b.CurrentDirectory(h.ctx, s); err == nil {
					t.Fatal("non-filesystem location reused the last PowerShell directory")
				}
				bundleSubmit(t, h, live, "Set-Location -LiteralPath "+quote(child))
				waitNative(t, h.ctx, "return to the filesystem", func(ctx context.Context) error {
					dir, err := h.b.CurrentDirectory(ctx, s)
					if err != nil {
						return err
					}
					if !strings.EqualFold(filepath.Clean(dir), child) {
						return fmt.Errorf("waited for %q, received %q", child, dir)
					}
					return nil
				})
				return s, child
			}
			a, aDir := start("A")
			b, bDir := start("B")
			verifyMarkdownDirectory(t, h, a, aDir, "A-1")
			verifyMarkdownDirectory(t, h, b, bDir, "B-1")
			wrong := a
			wrong.RunID = b.RunID
			if _, err := h.b.CurrentDirectory(h.ctx, wrong); err == nil {
				t.Fatal("a different Run could read the original directory")
			}
			t.Log("resolved same-named Markdown from two independent real PowerShell locations after cd; non-filesystem provider and wrong Run rejected")
		})
	}
}

func verifyMarkdownDirectory(t *testing.T, h *nativeHarness, s session.Session, wantDir, wantFile string) {
	t.Helper()
	dir, err := h.b.CurrentDirectory(h.ctx, s)
	if err != nil || !strings.EqualFold(filepath.Clean(dir), filepath.Clean(wantDir)) {
		t.Fatalf("original Run location = %q, want %q: %v", dir, wantDir, err)
	}
	path, err := document.Resolve("plan.md", dir)
	if err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != wantFile {
		t.Fatalf("opened wrong same-named file %q: %q, %v", path, data, err)
	}
}
