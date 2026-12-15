//go:build windows

package ui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/backend"
	"github.com/liuhui-code/agent-session-desk/internal/manager"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/store"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func defaultConsoleOptions(root, bundle, role string) backend.Options {
	return backend.Options{TerminalBundle: bundle, RuntimeDir: filepath.Join(root, role+"-runtime"), Namespace: "asd-default-" + role}
}

// A real Tea child in a real ConPTY, with original stdin/stdout and output mode
// initialization. Only desktop window binding is outside this fixture.
func TestWindowsDefaultIdleConsoleChild(t *testing.T) {
	root := os.Getenv("ASD_DEFAULT_IDLE_CHILD_ROOT")
	if root == "" {
		t.Skip("only the owned console parent launches this helper")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	opts := defaultConsoleOptions(root, os.Getenv("ASD_V2_WINDOWS_BUNDLE"), "inner")
	b, err := backend.New(opts)
	if err != nil {
		t.Fatal(err)
	}
	kind, location, err := backend.Location(opts)
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(ctx, filepath.Join(root, "metadata.sqlite3"), strings.ToLower(kind+":"+location))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	load := func(context.Context) (session.Launch, error) {
		l, e := session.DefaultTerminalLaunch()
		l.Dir = root
		l.Env = []string{"PSModulePath=" + filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "Modules")}
		return l, e
	}
	m := NewWithOptions(ctx, manager.New(b, db), Options{LoadDefaultLaunch: load, LoadQuickLaunch: load})
	defer m.Close()
	p := tea.NewProgram(m, tea.WithInput(os.Stdin), tea.WithOutput(m.ObserveHostOutput(os.Stdout)), tea.WithContext(ctx))
	if _, err = p.Run(); err != nil {
		t.Fatal(err)
	}
}

func TestWindowsDefaultIdleConsole(t *testing.T) {
	bundle := os.Getenv("ASD_V2_WINDOWS_BUNDLE")
	if os.Getenv("ASD_NEW_SHELL_IDLE") != "1" || bundle == "" {
		t.Skip("explicit owned native console probe required")
	}
	for _, entry := range []string{"+", "n", "N"} {
		t.Run(entry, func(t *testing.T) {
			root := t.TempDir()
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()
			outer, err := backend.New(defaultConsoleOptions(root, bundle, "outer"))
			if err != nil {
				t.Fatal(err)
			}
			inner, err := backend.New(defaultConsoleOptions(root, bundle, "inner"))
			if err != nil {
				t.Fatal(err)
			}
			exe, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			ui, err := outer.Start(ctx, session.Launch{Name: "Owned native UI", Executable: exe, Args: []string{"-test.run=^TestWindowsDefaultIdleConsoleChild$", "-test.timeout=55s"}, Dir: root, Env: []string{"ASD_DEFAULT_IDLE_CHILD_ROOT=" + root, "ASD_SHELL_COMPLETION=1", "LOCALAPPDATA=" + filepath.Join(root, "cache")}})
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				stop, done := context.WithTimeout(context.Background(), 15*time.Second)
				defer done()
				rows, e := inner.List(stop)
				if e != nil {
					t.Error(e)
				}
				for _, s := range rows {
					if e := inner.Stop(stop, s); e != nil {
						t.Error(e)
					}
				}
				if e := outer.Stop(stop, ui); e != nil {
					t.Error(e)
				}
			}()
			c, err := outer.OpenTerminal(ctx, ui, 180, 32)
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()
			view := terminal.ViewTarget{SessionID: ui.ID, RunID: ui.RunID, Generation: 1}
			authority := c.(terminal.ViewTargetConnection)
			if err := authority.BindViewTarget(view); err != nil {
				t.Fatal(err)
			}
			ready := make(chan error, 1)
			go func() {
				first := true
				for {
					screen, e := c.Next(ctx)
					if e != nil {
						if first {
							ready <- e
						}
						return
					}
					e = authority.ApplyViewTarget(screen, view)
					screen.Release()
					if first {
						ready <- e
						first = false
					}
					if e != nil {
						return
					}
				}
			}()
			select {
			case e := <-ready:
				if e != nil {
					t.Fatal(e)
				}
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			capture := func() string {
				p, e := outer.Preview(ctx, ui, 200)
				if e != nil {
					t.Fatal(e)
				}
				return p.Text
			}
			until := func(name string, check func(string) bool) string {
				end := time.Now().Add(15 * time.Second)
				var text string
				for time.Now().Before(end) {
					text = capture()
					if check(text) {
						return text
					}
					time.Sleep(50 * time.Millisecond)
				}
				t.Fatalf("%s: %s", name, text)
				return text
			}
			until("native UI empty", func(s string) bool { return strings.Contains(s, "No open views") })
			if entry == "+" {
				mouse := c.(terminal.ProgramMouseConnection)
				if err := mouse.Mouse(ctx, "down", "left", 0, 2, 0); err != nil {
					t.Fatal(err)
				}
				if err := mouse.Mouse(ctx, "up", "left", 0, 2, 0); err != nil {
					t.Fatal(err)
				}
			} else {
				if err := c.SendText(ctx, entry); err != nil {
					t.Fatal(err)
				}
			}
			if entry != "n" {
				until("native blank form", func(s string) bool { return strings.Contains(s, "Name (optional)") })
				if err := c.SendKey(ctx, "C-s"); err != nil {
					t.Fatal(err)
				}
			}
			var original session.Session
			until("one created shell", func(string) bool {
				rows, e := inner.List(ctx)
				if e == nil && len(rows) == 1 {
					original = rows[0]
					return true
				}
				return false
			})
			if entry == "+" {
				until("list-only creation acknowledged", func(s string) bool {
					return !strings.Contains(s, "Name (optional)") && strings.Contains(s, "Session created")
				})
				if err := c.SendKey(ctx, "Enter"); err != nil {
					t.Fatal(err)
				}
			}
			until("native default prompt visible", func(s string) bool { return strings.Contains(s, "PS ") })
			for i := 0; i < 30; i++ {
				paint := capture()
				p, e := inner.Preview(ctx, original, 200)
				if e != nil {
					t.Fatal(e)
				}
				outerCount, innerCount := strings.Count(paint, "PS "), strings.Count(p.Text, "PS ")
				if outerCount != 1 || innerCount != 1 {
					t.Fatalf("autonomous growth sample=%d outer=%d inner=%d UI=%s SHELL=%s", i, outerCount, innerCount, paint, p.Text)
				}
				time.Sleep(100 * time.Millisecond)
			}
			t.Logf("entry=%s native input idle: original prompt stable in real Tea ConPTY and original shell", entry)
			if err := c.SendText(ctx, `[IO.File]::WriteAllText('input.txt','INPUT_ONCE')`); err != nil {
				t.Fatal(err)
			}
			if err := c.SendKey(ctx, "Enter"); err != nil {
				t.Fatal(err)
			}
			until("explicit native input", func(string) bool {
				b, _ := os.ReadFile(filepath.Join(root, "input.txt"))
				return string(b) == "INPUT_ONCE"
			})
			if err := c.SendKey(ctx, "F6"); err != nil {
				t.Fatal(err)
			}
			until("management before normal quit", func(s string) bool { return strings.Contains(s, "Navigation:") })
			if err := c.SendText(ctx, "q"); err != nil {
				t.Fatal(err)
			}
		})
	}
}
