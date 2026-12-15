//go:build windows

package ui

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/backend"
	"github.com/liuhui-code/agent-session-desk/internal/manager"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/store"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

type defaultIdleService struct {
	*manager.Manager
	writes atomic.Int64
}

type defaultIdleConnection struct {
	terminal.Connection
	writes *atomic.Int64
}

func (s *defaultIdleService) OpenTerminal(ctx context.Context, v session.Session, w, h int) (terminal.Connection, error) {
	c, err := s.Manager.OpenTerminal(ctx, v, w, h)
	if err != nil {
		return nil, err
	}
	return &defaultIdleConnection{c, &s.writes}, nil
}
func (c *defaultIdleConnection) SendText(ctx context.Context, text string) error {
	c.writes.Add(1)
	return c.Connection.SendText(ctx, text)
}
func (c *defaultIdleConnection) SendKey(ctx context.Context, key string) error {
	c.writes.Add(1)
	return c.Connection.SendKey(ctx, key)
}
func (c *defaultIdleConnection) SendKeyEvent(ctx context.Context, key terminal.KeyEvent) error {
	c.writes.Add(1)
	return c.Connection.SendKeyEvent(ctx, key)
}
func (c *defaultIdleConnection) Paste(ctx context.Context, text string) error {
	c.writes.Add(1)
	return c.Connection.Paste(ctx, text)
}
func (c *defaultIdleConnection) BindViewTarget(v terminal.ViewTarget) error {
	return c.Connection.(terminal.ViewTargetConnection).BindViewTarget(v)
}
func (c *defaultIdleConnection) ApplyViewTarget(s terminal.Screen, v terminal.ViewTarget) error {
	return c.Connection.(terminal.ViewTargetConnection).ApplyViewTarget(s, v)
}
func (c *defaultIdleConnection) RevokeViewTarget() {
	c.Connection.(terminal.ViewTargetConnection).RevokeViewTarget()
}
func (c *defaultIdleConnection) DrainInputs(ctx context.Context) error {
	return c.Connection.(terminal.InputDrainConnection).DrainInputs(ctx)
}

type defaultIdleRequest chan defaultIdleState
type defaultIdleState struct {
	launch, connected, focused, busy      bool
	items, tabs, pending, x, y, uiPrompts int
	source                                session.Session
	view, native, err                     string
}
type defaultIdleModel struct{ *Model }

func (m *defaultIdleModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if ch, ok := msg.(defaultIdleRequest); ok {
		w := m.workspace
		s := defaultIdleState{launch: m.launch != nil, connected: w.conn != nil, focused: w.focused, busy: w.busy || m.quickCreate != nil, items: len(m.sessions), tabs: len(w.tabs), pending: w.pending, view: m.View().Content}
		g := m.workspaceGeometry()
		s.native = w.screen.Render(g.width, g.height)
		s.uiPrompts = strings.Count(s.native, "PS ")
		s.x, s.y, _ = m.workspaceAddButton()
		if len(w.tabs) > 0 {
			s.source = w.tabs[w.active].session
		}
		if w.err != nil {
			s.err = w.err.Error()
		}
		ch <- s
		return m, nil
	}
	_, cmd := m.Model.Update(msg)
	return m, cmd
}

// Actual Manager, shell, v2 stream, writer and periodic UI polling. Input=nil
// guarantees no idle host key events; it is not a physical desktop paint test.
func TestWindowsDefaultCreationIdle(t *testing.T) {
	bundle := os.Getenv("ASD_V2_WINDOWS_BUNDLE")
	if os.Getenv("ASD_NEW_SHELL_IDLE") != "1" || bundle == "" {
		t.Skip("explicit native default-shell probe required")
	}
	for _, entry := range []string{"+", "n", "N"} {
		for _, completion := range []string{"0", "1"} {
			t.Run(entry+"/completion="+completion, func(t *testing.T) {
				root := t.TempDir()
				t.Setenv("ASD_SHELL_COMPLETION", completion)
				t.Setenv("LOCALAPPDATA", filepath.Join(root, "user-cache"))
				ctx, cancel := context.WithTimeout(context.Background(), 50*time.Second)
				t.Cleanup(cancel)
				id, _ := session.NewID()
				opts := backend.Options{TerminalBundle: bundle, RuntimeDir: filepath.Join(root, "runtime"), Namespace: "asd-blank-" + id[:12]}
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
				t.Cleanup(func() { db.Close() })
				mgr := manager.New(b, db)
				t.Cleanup(func() {
					stop, done := context.WithTimeout(context.Background(), 10*time.Second)
					defer done()
					rows, e := mgr.List(stop)
					if e != nil {
						t.Error("owned cleanup list", e)
						return
					}
					for _, s := range rows {
						if e := mgr.Stop(stop, s); e != nil {
							t.Error("owned cleanup stop", e)
						}
					}
				})
				svc := &defaultIdleService{Manager: mgr}
				load := func(context.Context) (session.Launch, error) {
					l, e := session.DefaultTerminalLaunch()
					l.Dir = root
					l.Env = []string{"PSModulePath=" + filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "Modules")}
					return l, e
				}
				m := NewWithOptions(ctx, svc, Options{LoadDefaultLaunch: load, LoadQuickLaunch: load})
				p := tea.NewProgram(&defaultIdleModel{m}, tea.WithInput(nil), tea.WithOutput(m.ObserveHostOutput(io.Discard)), tea.WithWindowSize(180, 32), tea.WithEnvironment([]string{"TERM=xterm-256color"}), tea.WithoutSignalHandler(), tea.WithContext(ctx))
				ended := make(chan error, 1)
				go func() { _, e := p.Run(); ended <- e }()
				t.Cleanup(func() { p.Kill(); <-ended; m.Close() })
				state := func() defaultIdleState {
					ch := make(defaultIdleRequest, 1)
					p.Send(ch)
					select {
					case s := <-ch:
						return s
					case <-time.After(time.Second):
						t.Fatal("state request timed out")
						return defaultIdleState{}
					}
				}
				until := func(name string, check func(defaultIdleState) bool) defaultIdleState {
					deadline := time.Now().Add(15 * time.Second)
					var s defaultIdleState
					for time.Now().Before(deadline) {
						s = state()
						if check(s) {
							return s
						}
						time.Sleep(30 * time.Millisecond)
					}
					t.Fatalf("%s: %+v", name, s)
					return s
				}
				s := until("empty workspace", func(s defaultIdleState) bool {
					return s.items == 0 && !s.busy && strings.Contains(s.view, "No open views")
				})
				if entry == "+" {
					p.Send(tea.MouseClickMsg{X: s.x, Y: s.y, Button: tea.MouseLeft})
				} else {
					p.Send(tea.KeyPressMsg{Code: rune(entry[0]), Text: entry})
				}
				if entry != "n" {
					until("empty-first-command form", func(s defaultIdleState) bool { return s.launch })
					p.Send(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
				}
				if entry == "+" {
					until("listed without view", func(s defaultIdleState) bool { return !s.launch && s.items == 1 && s.tabs == 0 })
					p.Send(tea.KeyPressMsg{Code: tea.KeyEnter})
				}
				s = until("untouched default prompt", func(s defaultIdleState) bool { return s.connected && !s.busy && s.pending == 0 && s.uiPrompts > 0 })
				target := s.source
				for i := 0; i < 30; i++ {
					s = state()
					native, e := b.Preview(ctx, target, 200)
					if e != nil {
						t.Fatal(e)
					}
					count := strings.Count(native.Text, "PS ")
					if count != 1 || s.uiPrompts != 1 || svc.writes.Load() != 0 {
						t.Fatalf("autonomous growth sample=%d writes=%d backend_prompts=%d ui_prompts=%d error=%s backend=%s ui=%s", i, svc.writes.Load(), count, s.uiPrompts, s.err, native.Text, s.native)
					}
					time.Sleep(100 * time.Millisecond)
				}
				t.Logf("entry=%s completion=%s writes=%d; original default prompt stable in backend and UI while polling", entry, completion, svc.writes.Load())
				p.Send(tea.PasteMsg{Content: `[IO.File]::WriteAllText('input.txt','INPUT_ONCE')`})
				p.Send(tea.KeyPressMsg{Code: tea.KeyEnter})
				until("explicit input usable", func(s defaultIdleState) bool {
					b, _ := os.ReadFile(filepath.Join(root, "input.txt"))
					return string(b) == "INPUT_ONCE" && s.pending == 0
				})
				if svc.writes.Load() != 2 {
					t.Fatal(fmt.Sprintf("unexpected explicit input count: %d", svc.writes.Load()))
				}
			})
		}
	}
}
