//go:build windows

package ui

import (
	"context"
	"fmt"
	"io"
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

type scrollProbeRequest chan scrollProbeState
type scrollProbeState struct {
	sessionID, runID         string
	tabs                     []string
	text                     string
	cursor                   terminal.Cursor
	copyCursor               *terminal.Cursor
	viewX, viewY             int
	viewVisible, copy, ready bool
	offset                   uint64
	pending, x, y            int
	sequence                 uint64
}
type scrollProbeModel struct{ *Model }

func (m *scrollProbeModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if reply, ok := msg.(scrollProbeRequest); ok {
		w := m.workspace
		g := m.workspaceGeometry()
		s := scrollProbeState{cursor: w.screen.Cursor, copy: w.screen.CopyMode, offset: w.screen.ScrollbackOffset, ready: w.conn != nil && !w.busy, pending: w.pending, x: g.x, y: g.y}
		if w.active >= 0 && w.active < len(w.tabs) {
			s.sessionID = w.tabs[w.active].session.ID
			s.runID = w.tabs[w.active].session.RunID
		}
		for _, tab := range w.tabs {
			s.tabs = append(s.tabs, tab.session.ID)
		}
		for i := 0; i < w.screen.RowCount(); i++ {
			r := w.screen.RowAt(i)
			for j := 0; j < r.RunCount(); j++ {
				s.text += r.RunAt(j).Text
			}
			s.text += "\n"
		}
		if w.screen.CopyCursor != nil {
			c := *w.screen.CopyCursor
			s.copyCursor = &c
		}
		if c := m.View().Cursor; c != nil {
			s.viewVisible = true
			s.viewX = c.X - g.x
			s.viewY = c.Y - g.y
		}
		if f, ok := w.screen.FrameIdentity(); ok {
			s.sequence = f.Sequence
		}
		reply <- s
		return m, nil
	}
	_, cmd := m.Model.Update(msg)
	return m, cmd
}

func TestWindowsWheelHistoryHidesInputCaretUntilLivePage(t *testing.T) {
	if os.Getenv("ASD_PROGRAM_TEST_BUNDLE") == "" {
		t.Skip("explicit isolated native runtime required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Second)
	defer cancel()
	root := t.TempDir()
	id, _ := session.NewID()
	opts := backend.Options{TerminalBundle: os.Getenv("ASD_PROGRAM_TEST_BUNDLE"), RuntimeDir: filepath.Join(root, "runtime"), Namespace: "asd-cursor-" + id[:12]}
	b, e := backend.New(opts)
	if e != nil {
		t.Fatal(e)
	}
	kind, loc, e := backend.Location(opts)
	if e != nil {
		t.Fatal(e)
	}
	db, e := store.Open(ctx, filepath.Join(root, "metadata.sqlite3"), strings.ToLower(kind+":"+loc))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	mgr := manager.New(b, db)
	history := "'" + strings.ReplaceAll(filepath.Join(root, "synthetic-history.txt"), "'", "''") + "'"
	launch, e := session.InitialCommandLaunch("Set-PSReadLineOption -HistorySavePath " + history + " -HistorySaveStyle SaveNothing; function prompt { 'SCROLL_READY> ' }")
	if e != nil {
		t.Fatal(e)
	}
	launch.Name = "cursor-fixture"
	launch.Dir = root
	original, e := mgr.Start(ctx, launch)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		c, x := context.WithTimeout(context.Background(), 10*time.Second)
		defer x()
		if e := mgr.Stop(c, original); e != nil {
			t.Error("owned shell cleanup", e)
		}
	}()
	otherLaunch, e := session.InitialCommandLaunch("Set-PSReadLineOption -HistorySavePath " + "'" + strings.ReplaceAll(filepath.Join(root, "other-history.txt"), "'", "''") + "'" + " -HistorySaveStyle SaveNothing; function prompt { 'SCROLL_OTHER> ' }")
	if e != nil {
		t.Fatal(e)
	}
	otherLaunch.Name = "other-cursor-fixture"
	otherLaunch.Dir = root
	other, e := mgr.Start(ctx, otherLaunch)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		c, x := context.WithTimeout(context.Background(), 10*time.Second)
		defer x()
		if e := mgr.Stop(c, other); e != nil {
			t.Error("owned other shell cleanup", e)
		}
	}()
	model := NewWithOptions(ctx, mgr, Options{SidebarMode: "flat"})
	defer model.Close()
	p := tea.NewProgram(&scrollProbeModel{model}, tea.WithInput(nil), tea.WithOutput(model.ObserveHostOutput(io.Discard)), tea.WithWindowSize(120, 32), tea.WithEnvironment([]string{"TERM=xterm-256color"}), tea.WithoutSignalHandler())
	done := make(chan error, 1)
	go func() { _, e := p.Run(); done <- e }()
	defer func() {
		p.Quit()
		select {
		case e := <-done:
			if e != nil {
				t.Error(e)
			}
		case <-time.After(3 * time.Second):
			p.Kill()
			<-done
			t.Error("private UI did not quit normally")
		}
	}()
	state := func() scrollProbeState {
		q := make(scrollProbeRequest, 1)
		p.Send(q)
		select {
		case s := <-q:
			return s
		case <-ctx.Done():
			t.Fatal(ctx.Err())
			return scrollProbeState{}
		}
	}
	wait := func(check func(scrollProbeState) bool) scrollProbeState {
		deadline := time.Now().Add(8 * time.Second)
		for time.Now().Before(deadline) {
			s := state()
			if check(s) {
				return s
			}
			time.Sleep(25 * time.Millisecond)
		}
		t.Fatal("private cursor probe state did not arrive")
		return scrollProbeState{}
	}
	trace := func(label string, s scrollProbeState) {
		t.Logf("%s: live=%+v copy=%t offset=%d copyCursor=%+v projected=(%t,%d,%d) pending=%d seq=%d", label, s.cursor, s.copy, s.offset, s.copyCursor, s.viewVisible, s.viewX, s.viewY, s.pending, s.sequence)
	}
	switchTo := func(id string) scrollProbeState {
		s := wait(func(s scrollProbeState) bool { return s.ready && len(s.tabs) == 2 && s.pending == 0 })
		for i, tabID := range s.tabs {
			if tabID == id {
				p.Send(tea.KeyPressMsg{Code: rune('1' + i), Mod: tea.ModAlt})
				break
			}
		}
		return wait(func(s scrollProbeState) bool { return s.ready && s.pending == 0 && s.sessionID == id })
	}
	s := switchTo(original.ID)
	s = wait(func(s scrollProbeState) bool {
		return s.ready && s.sessionID == original.ID && strings.Contains(s.text, "SCROLL_READY>")
	})
	trace("initial", s)
	p.Send(tea.PasteMsg{Content: "0..79 | ForEach-Object { 'SCROLL_LINE_{0:D3}' -f $_ }"})
	p.Send(tea.KeyPressMsg{Code: tea.KeyEnter})
	s = wait(func(s scrollProbeState) bool {
		return strings.Contains(s.text, "SCROLL_LINE_079") && strings.Contains(s.text, "SCROLL_READY>") && s.pending == 0
	})
	trace("output-scrolled", s)
	p.Send(tea.PasteMsg{Content: "draft_2718"})
	s = wait(func(s scrollProbeState) bool {
		return strings.Contains(s.text, "SCROLL_READY> draft_2718") && s.pending == 0
	})
	trace("draft", s)
	for i := 0; i < 3; i++ {
		prev := s.sequence
		p.Send(tea.MouseWheelMsg{X: s.x + 5, Y: s.y + 3, Button: tea.MouseWheelUp})
		s = wait(func(s scrollProbeState) bool { return s.sequence > prev && s.pending == 0 })
		trace(fmt.Sprintf("up%d", i), s)
		if !s.copy || s.offset == 0 || s.viewVisible {
			t.Errorf("historical page still shows old input caret: copy=%t offset=%d visible=%t", s.copy, s.offset, s.viewVisible)
		}
	}
	beforeClick := s
	p.Send(tea.MouseClickMsg{X: s.x + 7, Y: s.y + 4, Button: tea.MouseLeft})
	p.Send(tea.MouseReleaseMsg{X: s.x + 7, Y: s.y + 4, Button: tea.MouseLeft})
	s = wait(func(s scrollProbeState) bool {
		return s.sequence > beforeClick.sequence && s.pending == 0 && s.copyCursor != nil && s.copyCursor.X == 7 && s.copyCursor.Y == 4
	})
	trace("history-click", s)
	if !s.copy || s.offset != beforeClick.offset || s.viewVisible {
		t.Error("click in history changed the viewport or showed an editable caret")
	}
	s = switchTo(other.ID)
	trace("other-live", s)
	if s.copy || !s.viewVisible || s.runID != other.RunID {
		t.Error("A history changed B live cursor")
	}
	s = switchTo(original.ID)
	trace("history-after-A-B-A", s)
	if !s.copy || s.offset != 9 || s.viewVisible || s.runID != original.RunID {
		t.Error("A-B-A restored a false history input cursor or changed Run")
	}
	prev := s.sequence
	p.Send(tea.KeyPressMsg{Code: tea.KeyUp})
	s = wait(func(s scrollProbeState) bool { return s.sequence > prev && s.pending == 0 })
	trace("explicit-copy-up", s)
	if !s.copy || s.copyCursor == nil || !s.viewVisible || s.viewX != s.copyCursor.X || s.viewY != s.copyCursor.Y {
		t.Error("explicit copy navigation lost its native cursor")
	}
	s = switchTo(other.ID)
	s = switchTo(original.ID)
	trace("copy-navigation-after-A-B-A", s)
	if !s.copy || s.copyCursor == nil || !s.viewVisible || s.viewX != s.copyCursor.X || s.viewY != s.copyCursor.Y {
		t.Error("A-B-A lost explicit view-owned copy navigation")
	}
	prev = s.sequence
	p.Send(tea.MouseWheelMsg{X: s.x + 5, Y: s.y + 3, Button: tea.MouseWheelUp})
	s = wait(func(s scrollProbeState) bool { return s.sequence > prev && s.pending == 0 })
	trace("browse-again", s)
	if s.viewVisible {
		t.Error("wheel browsing restored a stale copy caret")
	}
	for i := 0; i < 4; i++ {
		prev := s.sequence
		p.Send(tea.MouseWheelMsg{X: s.x + 5, Y: s.y + 3, Button: tea.MouseWheelDown})
		s = wait(func(s scrollProbeState) bool { return s.sequence > prev && s.pending == 0 })
		trace(fmt.Sprintf("down%d", i), s)
	}
	if s.copy || s.offset != 0 || !s.viewVisible || s.viewX != s.cursor.X || s.viewY != s.cursor.Y || !strings.Contains(s.text, "SCROLL_READY> draft_2718") {
		t.Errorf("return to live page lost actual input cursor or draft: %+v", s)
	}
}
