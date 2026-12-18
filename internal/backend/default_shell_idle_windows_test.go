//go:build windows

package backend

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/shellintegration"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

// Preserve the original prompt, including the old system reader. A custom
// prompt/startup fixture can mask a failed import and is not a substitute.
func TestWindowsDefaultShellIdle(t *testing.T) {
	if os.Getenv("ASD_NEW_SHELL_IDLE") != "1" {
		t.Skip("explicit isolated native runtime required")
	}
	for _, spec := range []struct {
		name, mode string
		first      bool
	}{{"powershell.exe", "default", false}, {"powershell.exe", "builtin", false}, {"powershell.exe", "builtin", true}, {"pwsh.exe", "default", false}} {
		var baseline string // t.Run is deliberately sequential: calibrate the actual original module.
		for _, completion := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/%s/first=%v/completion=%v", spec.name, spec.mode, spec.first, completion), func(t *testing.T) {
				h := newNativeHarness(t)
				shell, err := exec.LookPath(spec.name)
				if err != nil {
					t.Fatal(err)
				}
				first := ""
				if spec.first {
					first = `[IO.File]::AppendAllText('first.txt', 'FIRST'+[Environment]::NewLine)`
				}
				l, err := session.InitialCommandLaunch(first)
				if err != nil {
					t.Fatal(err)
				}
				l.Executable, l.Dir, l.Name = shell, h.dir, "Untouched default shell"
				if spec.mode == "builtin" {
					l.Env = []string{"PSModulePath=" + filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "Modules")}
				}
				if completion {
					var eligible bool
					l.Args, eligible, err = shellintegration.Prepare(shell, l.Args, filepath.Join(h.dir, "module-cache"))
					if err != nil || !eligible {
						t.Fatal(eligible, err)
					}
				}
				s := h.start(l)
				t.Cleanup(func() {
					p, e := h.b.Preview(h.ctx, s, 200)
					t.Logf("final original prompt capture (error=%v): %s", e, p.Text)
				})
				open := func() terminal.Connection {
					c, e := h.b.OpenTerminal(h.ctx, s, 180, 32)
					if e != nil {
						t.Fatal(e)
					}
					return observeBundleTest(t, h.ctx, c, s)
				}
				c := open()
				defer func() { c.Close() }()
				h.waitPreview(s, "PS ")
				assertIdle := func(want int) {
					t.Helper()
					for i := 0; i < 30; i++ {
						if err := c.Refresh(h.ctx); err != nil {
							t.Fatal(err)
						}
						p, e := h.b.Preview(h.ctx, s, 200)
						if e != nil {
							t.Fatal(e)
						}
						if n := strings.Count(p.Text, "PS "); n != want {
							t.Fatalf("prompt grew without input sample=%d want=%d got=%d screen=%s", i, want, n, p.Text)
						}
						time.Sleep(100 * time.Millisecond)
					}
					if spec.first {
						newShellFile(t, h, "first.txt", "FIRST")
					}
				}
				assertIdle(1)
				// First actual terminal input is after the no-input growth check.
				bundleSubmit(t, h, c, strings.Join([]string{
					`[IO.File]::WriteAllText('module.txt', [string](Get-Module PSReadLine).Version)`,
					`[IO.File]::WriteAllText('bridge.txt', (Get-Command PSConsoleHostReadLine).Definition)`,
					`$o = PSReadLine\Get-PSReadLineOption -ErrorAction Stop`,
					`[IO.File]::WriteAllText('options.txt', ([string]$o.EditMode + ',' + [string]$o.PredictionSource))`,
					`[IO.File]::AppendAllText('input.txt', 'INPUT'+[Environment]::NewLine)`,
				}, "; "))
				newShellFile(t, h, "input.txt", "INPUT")
				module, _ := os.ReadFile(filepath.Join(h.dir, "module.txt"))
				bridge, _ := os.ReadFile(filepath.Join(h.dir, "bridge.txt"))
				options, _ := os.ReadFile(filepath.Join(h.dir, "options.txt"))
				editMode, prediction, _ := strings.Cut(string(options), ",")
				if editMode == "" {
					t.Fatal("native reader option command unavailable")
				}
				hasBridge := strings.Contains(string(bridge), "$reader.Invoke")
				t.Logf("loaded module=%q exact bridge=%v native edit mode=%q", module, hasBridge, options)
				if !completion {
					baseline = string(module)
				}
				packaged := string(module) == "2.4.5" && hasBridge
				reused := spec.name == "powershell.exe" && string(module) == baseline && !hasBridge
				// A successful feature path must expose real prediction even
				// when the initial search path only has the old system module.
				if completion && (prediction != "History" || (!packaged && !reused)) {
					t.Fatal("supported integration silently fell back")
				}
				if !completion && (baseline == "" || hasBridge) {
					t.Fatal("disabled integration changed the original reader")
				}
				assertIdle(2)
				if err := c.Close(); err != nil {
					t.Fatal(err)
				}
				c = open()
				assertIdle(2)
				bundleSubmit(t, h, c, `[IO.File]::AppendAllText('input.txt', 'AFTER'+[Environment]::NewLine)`)
				newShellFile(t, h, "input.txt", "INPUT\nAFTER")
				assertIdle(3)
			})
		}
	}
}
