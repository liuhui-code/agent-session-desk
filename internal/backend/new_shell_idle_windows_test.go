//go:build windows

package backend

import (
	"context"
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

// Real shell/backend probe. This does not exercise desktop key delivery.
func TestWindowsNewShellIdle(t *testing.T) {
	if os.Getenv("ASD_NEW_SHELL_IDLE") != "1" {
		t.Skip("explicit isolated native shell probe required")
	}
	for _, name := range []string{"powershell.exe", "pwsh.exe"} {
		for _, completion := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/completion=%v", name, completion), func(t *testing.T) {
				h := newNativeHarness(t)
				shell, err := exec.LookPath(name)
				if err != nil {
					t.Fatal(err)
				}
				l, err := session.InitialCommandLaunch(newShellIdleSetup)
				if err != nil {
					t.Fatal(err)
				}
				l.Executable, l.Dir, l.Name = shell, h.dir, "New shell idle"
				if completion {
					var eligible bool
					l.Args, eligible, err = shellintegration.Prepare(shell, l.Args, filepath.Join(h.dir, "module-cache"))
					if err != nil || !eligible {
						t.Fatal("prepare", eligible, err)
					}
				}
				s := h.start(l)
				open := func() terminal.Connection {
					c, e := h.b.OpenTerminal(h.ctx, s, 93, 31)
					if e != nil {
						t.Fatal(e)
					}
					return observeBundleTest(t, h.ctx, c, s)
				}
				c := open()
				defer func() { _ = c.Close() }()
				t.Cleanup(func() {
					capture, _ := h.b.Preview(h.ctx, s, 80)
					t.Logf("final synthetic capture: %s", capture.Text)
					for _, file := range []string{"first.txt", "prompts.txt", "input.txt", "info.txt"} {
						b, _ := os.ReadFile(filepath.Join(h.dir, file))
						t.Logf("%s=%q", file, b)
					}
				})
				bundleWaitText(t, h.ctx, c, "ASD_IDLE_PROMPT>")
				assertIdle := func(want int) {
					t.Helper()
					waitNative(t, h.ctx, "expected prompt", func(_ context.Context) error {
						b, e := os.ReadFile(filepath.Join(h.dir, "prompts.txt"))
						if e != nil {
							return e
						}
						if len(strings.Fields(string(b))) != want {
							return fmt.Errorf("want %d prompts got %q", want, b)
						}
						return nil
					})
					until := time.Now().Add(3 * time.Second)
					for time.Now().Before(until) {
						if e := c.Refresh(h.ctx); e != nil {
							t.Fatal(e)
						}
						// Read-only snapshots, not an input or a replacement shell.
						if _, e := h.b.Preview(h.ctx, s, 80); e != nil {
							t.Fatal(e)
						}
						b, e := os.ReadFile(filepath.Join(h.dir, "prompts.txt"))
						if e == nil && len(strings.Fields(string(b))) != want {
							t.Fatalf("prompt repeated without input: want=%d got=%q", want, b)
						}
						time.Sleep(100 * time.Millisecond)
					}
				}
				// Exercise identical size notifications and the management/native
				// focus widths. A redraw must not submit an empty command.
				for _, size := range [][2]int{{93, 31}, {93, 31}, {73, 30}, {93, 31}} {
					if e := c.Resize(h.ctx, size[0], size[1]); e != nil {
						t.Fatal("passive resize", e)
					}
				}
				assertIdle(1)
				bundleSubmit(t, h, c, "Add-Content -LiteralPath 'input.txt' -Value 'INPUT_ONCE'")
				newShellFile(t, h, "input.txt", "INPUT_ONCE")
				assertIdle(2)
				if err = c.Close(); err != nil {
					t.Fatal(err)
				}
				c = open()
				bundleWaitText(t, h.ctx, c, "ASD_IDLE_PROMPT>")
				assertIdle(2)
				bundleSubmit(t, h, c, "Add-Content -LiteralPath 'input.txt' -Value 'AFTER_RECONNECT'")
				newShellFile(t, h, "input.txt", "INPUT_ONCE\nAFTER_RECONNECT")
				newShellFile(t, h, "first.txt", "FIRST_ONCE")
				assertIdle(3)
				t.Log("idle snapshots wrote no Enter; initial command once; same Run reconnect and explicit input preserved")
			})
		}
	}
}

func newShellFile(t *testing.T, h *nativeHarness, name, want string) {
	t.Helper()
	waitNative(t, h.ctx, name, func(_ context.Context) error {
		b, err := os.ReadFile(filepath.Join(h.dir, name))
		if err != nil {
			return err
		}
		got := strings.TrimSpace(strings.TrimPrefix(strings.ReplaceAll(string(b), "\r\n", "\n"), "\ufeff"))
		if got != want {
			return fmt.Errorf("file differs: got %q want %q", got, want)
		}
		return nil
	})
}

const newShellIdleSetup = `Add-Content -LiteralPath 'first.txt' -Value 'FIRST_ONCE'; function global:prompt { Add-Content -LiteralPath 'prompts.txt' -Value 'PROMPT'; 'ASD_IDLE_PROMPT> ' }; [string]$PSVersionTable.PSVersion | Set-Content -LiteralPath 'info.txt'`
