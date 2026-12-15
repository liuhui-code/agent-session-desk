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
)

// Preserve the ordinary prompt and empty command. Instrumenting prompt in a
// startup script is intentionally NOT a substitute for this regression.
func TestWindowsDefaultShellIdle(t *testing.T) {
	if os.Getenv("ASD_NEW_SHELL_IDLE") != "1" {
		t.Skip("explicit isolated native runtime required")
	}
	for _, spec := range []struct{ name, mode string }{{"powershell.exe", "default"}, {"powershell.exe", "builtin"}, {"powershell.exe", "restricted"}, {"pwsh.exe", "default"}} {
		for _, completion := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/%s/completion=%v", spec.name, spec.mode, completion), func(t *testing.T) {
				h := newNativeHarness(t)
				shell, err := exec.LookPath(spec.name)
				if err != nil {
					t.Fatal(err)
				}
				l, err := session.DefaultTerminalLaunch()
				if err != nil {
					t.Fatal(err)
				}
				l.Executable, l.Dir, l.Name = shell, h.dir, "Untouched default shell"
				if spec.mode == "builtin" {
					l.Env = append(l.Env, "PSModulePath="+filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "Modules"))
				}
				if completion {
					manifest, e := shellintegration.Ensure(filepath.Join(h.dir, "module-cache"))
					if e != nil {
						t.Fatal(e)
					}
					code := strings.Replace(shellintegration.Bootstrap(manifest), "} catch { Write-Warning", "} catch { [IO.File]::WriteAllText('setup-error.txt', ($_ | Out-String)); Write-Warning", 1)
					var eligible bool
					l.Args, eligible, err = shellintegration.PrepareArgs(shell, l.Args, code)
					if err != nil || !eligible {
						t.Fatal(eligible, err)
					}
				}
				if spec.mode == "restricted" {
					// This only restricts this owned process. No Set-ExecutionPolicy
					// or persistent machine/user policy change is performed.
					l.Args = append([]string{"-ExecutionPolicy", "Restricted"}, l.Args...)
				}
				s := h.start(l)
				t.Cleanup(func() {
					failure, _ := os.ReadFile(filepath.Join(h.dir, "setup-error.txt"))
					t.Logf("synthetic bootstrap failure: %s", failure)
					p, e := h.b.Preview(h.ctx, s, 200)
					t.Logf("final untouched prompt capture (error=%v): %s", e, p.Text)
				})
				c, err := h.b.OpenTerminal(h.ctx, s, 180, 32)
				if err != nil {
					t.Fatal(err)
				}
				c = observeBundleTest(t, h.ctx, c, s)
				defer c.Close()
				h.waitPreview(s, "PS ")
				counts := make([]int, 0, 30)
				for i := 0; i < 30; i++ {
					if err := c.Refresh(h.ctx); err != nil {
						t.Fatal(err)
					}
					p, e := h.b.Preview(h.ctx, s, 200)
					if e != nil {
						t.Fatal(e)
					}
					n := strings.Count(p.Text, "PS ")
					counts = append(counts, n)
					if n != 1 {
						t.Fatalf("default prompt grew without input: counts=%v screen=%s", counts, p.Text)
					}
					time.Sleep(100 * time.Millisecond)
				}
				t.Logf("untouched default prompt counts=%v", counts)
				// First actual input occurs only AFTER the autonomous-growth check.
				bundleSubmit(t, h, c, `[IO.File]::WriteAllText('module.txt', [string](Get-Module PSReadLine).Version); [IO.File]::WriteAllText('bridge.txt', (Get-Command PSConsoleHostReadLine).Definition); [IO.File]::WriteAllText('input.txt', 'INPUT_ONCE')`)
				newShellFile(t, h, "input.txt", "INPUT_ONCE")
				module, err := os.ReadFile(filepath.Join(h.dir, "module.txt"))
				if err != nil {
					t.Fatal(err)
				}
				t.Logf("actual loaded PSReadLine=%q", module)
				if completion && string(module) != "2.4.5" {
					t.Fatalf("requested integration silently fell back: module=%q", module)
				}
				bridge, _ := os.ReadFile(filepath.Join(h.dir, "bridge.txt"))
				t.Logf("exact reader bridge installed=%v", strings.Contains(string(bridge), "$reader.Invoke"))
				if completion && !strings.Contains(string(bridge), "$reader.Invoke") {
					t.Fatal("module loaded but exact native reader bridge absent")
				}
			})
		}
	}
}
