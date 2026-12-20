//go:build windows

package ui

import (
	"context"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf16"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/liuhui-code/agent-session-desk/internal/backend"
	"github.com/liuhui-code/agent-session-desk/internal/manager"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/store"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

type selectionProbeRequest chan selectionProbeState
type selectionProbeState struct {
	copy, selection, focused, cursor, connected, busy bool
	pending, markerRow, nativeX, nativeY              int
	bounds                                            terminal.Selection
	g                                                 workspaceGeometry
	status, failure                                   string
}
type selectionProbeModel struct{ *Model }

func (m *selectionProbeModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if reply, ok := msg.(selectionProbeRequest); ok {
		w := m.workspace
		s := selectionProbeState{copy: w.screen.CopyMode, selection: w.screen.Selection != nil, focused: w.focused, cursor: m.View().Cursor != nil, connected: w.conn != nil, busy: w.busy, pending: w.pending, g: m.workspaceGeometry(), status: m.status, markerRow: -1, nativeX: w.screen.Cursor.X, nativeY: w.screen.Cursor.Y}
		if w.screen.Selection != nil {
			s.bounds = *w.screen.Selection
		}
		if w.err != nil {
			s.failure = w.err.Error()
		}
		for y, line := range strings.Split(ansi.Strip(w.screen.Render(s.g.width, s.g.height)), "\n") {
			if strings.Contains(line, "SELECT_PUBLIC_2718") {
				s.markerRow = y
			}
		}

		reply <- s
		return m, nil
	}
	_, cmd := m.Model.Update(msg)
	return m, cmd
}

func TestWindowsNativeSelectionReturnsVisibleInputAndPaste(t *testing.T) {
	bundle := os.Getenv("ASD_COPY_INPUT_BUNDLE")
	if bundle == "" {
		t.Skip("explicit isolated copy/input runtime required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	root := t.TempDir()
	id, _ := session.NewID()
	opts := backend.Options{TerminalBundle: bundle, RuntimeDir: filepath.Join(root, "runtime"), Namespace: "asd-copy-" + id[:12]}
	b, e := backend.New(opts)
	if e != nil {
		t.Fatal(e)
	}
	kind, location, e := backend.Location(opts)
	if e != nil {
		t.Fatal(e)
	}
	db, e := store.Open(ctx, filepath.Join(root, "metadata.sqlite3"), strings.ToLower(kind+":"+location))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	mgr := manager.New(b, db)
	// Enough output puts the original live prompt on the last native row.
	history := "'" + strings.ReplaceAll(filepath.Join(root, "synthetic-history.txt"), "'", "''") + "'"
	script := `Set-PSReadLineOption -HistorySavePath ` + history + ` -HistorySaveStyle SaveNothing; function global:prompt { "P> " }; Clear-Host; "SELECT_PUBLIC_2718"; 1..40|ForEach-Object { "ROW_$_" }; "SELECT_PUBLIC_2718"`
	var startupBytes []byte
	for _, u := range utf16.Encode([]rune(script)) {
		startupBytes = append(startupBytes, byte(u), byte(u>>8))
	}
	shell, e := mgr.Start(ctx, session.Launch{Name: "selection", Executable: filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe"), Args: []string{"-NoLogo", "-NoProfile", "-NoExit", "-EncodedCommand", base64.StdEncoding.EncodeToString(startupBytes)}, Dir: root})
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		c, x := context.WithTimeout(context.Background(), 15*time.Second)
		defer x()
		if e := mgr.Stop(c, shell); e != nil {
			t.Error(e)
		}
	}()
	marker := filepath.Join(root, "paste-once.txt")
	paste := `Add-Content -LiteralPath '` + strings.ReplaceAll(marker, "'", "''") + `' -Value 'PASTE_ONCE'`
	m := NewWithOptions(ctx, mgr, Options{SidebarMode: "flat", ReadClipboard: func(context.Context) (string, error) { return paste, nil }})
	out := &clipboardOutput{wake: make(chan struct{}, 1)}
	p := tea.NewProgram(&selectionProbeModel{m}, tea.WithOutput(m.ObserveHostOutput(out)), tea.WithInput(nil), tea.WithWindowSize(120, 32), tea.WithEnvironment([]string{"TERM=xterm-256color"}), tea.WithoutSignalHandler())
	ended := make(chan error, 1)
	go func() { _, e := p.Run(); ended <- e }()
	defer func() { p.Kill(); <-ended; m.Close() }()
	state := func() selectionProbeState {
		t.Helper()
		ch := make(selectionProbeRequest, 1)
		p.Send(ch)
		select {
		case s := <-ch:
			return s
		case <-time.After(time.Second):
			t.Fatal("program state request timed out")
			return selectionProbeState{}
		}
	}
	until := func(name string, check func(selectionProbeState) bool) selectionProbeState {
		t.Helper()
		end := time.Now().Add(8 * time.Second)
		var s selectionProbeState
		for time.Now().Before(end) {
			s = state()
			if check(s) {
				return s
			}
			time.Sleep(20 * time.Millisecond)
		}
		out.Lock()
		raw := out.buffer.String()
		out.Unlock()
		for _, piece := range strings.Split(raw, "\x1b]52;c;")[1:] {
			body := strings.SplitN(piece, "\x07", 2)[0]
			if text, e := base64.StdEncoding.DecodeString(body); e == nil && len(text) < 128 {
				t.Logf("synthetic host copy payload=%q", text)
			}
		}
		t.Fatalf("%s: %+v", name, s)
		return s
	}
	s := until("initial live cursor", func(s selectionProbeState) bool {
		return s.connected && !s.busy && s.pending == 0 && s.cursor && s.nativeX == 3 && s.nativeY == s.g.height-1 && s.markerRow == s.g.height-2
	})
	p.Send(tea.MouseClickMsg{X: s.g.x + 6, Y: s.g.y + s.markerRow, Button: tea.MouseLeft})
	p.Send(tea.MouseReleaseMsg{X: s.g.x + 6, Y: s.g.y + s.markerRow, Button: tea.MouseLeft})
	if after := state(); after.pending != 0 || after.copy || !after.cursor || after.nativeX != s.nativeX || after.nativeY != s.nativeY {
		t.Fatalf("live click changed the PowerShell input cursor: %+v", after)
	}
	p.Send(tea.MouseClickMsg{X: s.g.x, Y: s.g.y + s.markerRow, Button: tea.MouseLeft})
	p.Send(tea.MouseMotionMsg{X: s.g.x + 17, Y: s.g.y + s.markerRow, Button: tea.MouseLeft})
	p.Send(tea.MouseReleaseMsg{X: s.g.x + 17, Y: s.g.y + s.markerRow, Button: tea.MouseLeft})
	encoded := base64.StdEncoding.EncodeToString([]byte("SELECT_PUBLIC_2718"))
	selected := until("release retains native highlight without copying", func(s selectionProbeState) bool {
		out.Lock()
		copied := strings.Contains(out.buffer.String(), "]52;c;")
		out.Unlock()
		if copied {
			t.Fatal("mouse release copied before CtrlC")
		}
		return s.pending == 0 && s.copy && s.selection && s.connected
	})
	time.Sleep(150 * time.Millisecond)
	if s := state(); !s.copy || !s.selection || s.pending != 0 {
		t.Fatalf("release did not settle with selection: %+v", s)
	} else if s.cursor {
		t.Fatalf("native mouse selection draws an editable cursor: %+v", s)
	}
	out.Lock()
	before := out.buffer.String()
	out.Unlock()
	if strings.Contains(before, "]52;c;") {
		t.Fatal("release produced a delayed copy")
	}
	for i := 1; i <= 3; i++ {
		p.Send(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl, IsRepeat: i == 2})
		until("CtrlC copies and retains native selection", func(s selectionProbeState) bool {
			out.Lock()
			copies := strings.Count(out.buffer.String(), "]52;c;"+encoded)
			out.Unlock()
			return copies == i && s.pending == 0 && s.copy && s.selection && s.bounds == selected.bounds && s.connected
		})
	}
	p.Send(tea.KeyPressMsg{Code: 'v', Mod: tea.ModCtrl})
	until("paste drained with cursor", func(s selectionProbeState) bool { return s.pending == 0 && s.cursor && !s.copy })
	p.Send(tea.KeyPressMsg{Code: tea.KeyEnter})
	until("paste executed once", func(s selectionProbeState) bool {
		raw, _ := os.ReadFile(marker)
		return strings.TrimSpace(string(raw)) == "PASTE_ONCE" && s.connected
	})
}
