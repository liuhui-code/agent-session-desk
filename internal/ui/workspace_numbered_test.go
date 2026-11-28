package ui

import (
	"context"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/config"
	"github.com/liuhui-code/agent-session-desk/internal/keybindings"
	"github.com/liuhui-code/agent-session-desk/internal/session"
)

func numberedWorkspace(t *testing.T, options ...Options) (*workspaceHarness, *workspaceFixture) {
	t.Helper()
	s := &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}}
	h := newWorkspaceHarness(t, s, options...)
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy && h.m.workspace.pending == 0 })
	return h, s
}

func TestWorkspaceNumberSelectsOriginalViewWithoutTerminalInput(t *testing.T) {
	h, s := numberedWorkspace(t)
	h.send(tea.KeyPressMsg{Code: '2', Mod: tea.ModAlt})
	if h.m.workspace.active != 1 {
		t.Fatal("Alt+2 did not select the second open view")
	}
	h.until(func() bool { return strings.Contains(h.m.View().Content, "shell marker second") && !h.m.workspace.busy })
	if !h.m.workspace.focused {
		t.Fatal("number selection changed terminal focus")
	}
	h.send(tea.KeyPressMsg{Code: '1', Mod: tea.ModAlt})
	h.until(func() bool { return strings.Contains(h.m.View().Content, "shell marker first") && !h.m.workspace.busy })
	s.mu.Lock()
	defer s.mu.Unlock()
	if strings.Join(s.opened, ",") != "first,second,first" || len(s.starts) != 0 {
		t.Fatalf("view selection restarted a Run or chose the wrong original: %v", s.opened)
	}
	for _, stream := range s.streams {
		stream.mu.Lock()
		for _, write := range stream.writes {
			if !strings.HasPrefix(write, "size:") {
				t.Errorf("shortcut leaked terminal input: %q", write)
			}
		}
		stream.mu.Unlock()
	}
}

func TestWorkspaceMissingNumberDoesNotWrapOrReachTerminal(t *testing.T) {
	h, s := numberedWorkspace(t)
	h.send(tea.KeyPressMsg{Code: '2', Mod: tea.ModAlt})
	h.until(func() bool {
		return h.m.workspace.active == 1 && h.m.workspace.conn != nil && !h.m.workspace.busy && h.m.workspace.pending == 0
	})
	h.send(tea.KeyPressMsg{Code: '9', Mod: tea.ModAlt})
	if h.m.workspace.active != 1 || h.m.workspace.busy {
		t.Fatal("missing ninth view wrapped to an existing view")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.opened) != 2 {
		t.Fatal("missing position reopened a terminal")
	}
	stream := s.streams["second"]
	stream.mu.Lock()
	defer stream.mu.Unlock()
	for _, write := range stream.writes {
		if !strings.HasPrefix(write, "size:") {
			t.Fatalf("missing position leaked input: %q", write)
		}
	}
}

func TestWorkspaceNumbersReachAllNineOpenPositions(t *testing.T) {
	rows := make([]session.Session, 9)
	for i := range rows {
		rows[i] = session.Session{ID: fmt.Sprintf("session-%d", i), RunID: fmt.Sprintf("run-%d", i), BackendID: fmt.Sprintf("backend-%d", i), Title: fmt.Sprintf("View %d", i+1), TerminalState: session.TerminalAvailable}
	}
	s := &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return rows, nil }}}
	h := newWorkspaceHarness(t, s)
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy && h.m.workspace.pending == 0 })
	for i := range rows {
		h.send(tea.KeyPressMsg{Code: rune('1' + i), Mod: tea.ModAlt | tea.ModCapsLock | tea.ModNumLock})
		h.until(func() bool {
			return h.m.workspace.active == i && h.m.workspace.conn != nil && !h.m.workspace.busy && h.m.workspace.pending == 0
		})
		if h.m.workspace.tabs[h.m.workspace.active].session.RunID != rows[i].RunID {
			t.Fatal("ordinal selected a different Run")
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.opened) != 9 || len(s.starts) != 0 {
		t.Fatal("ordinal selection restarted or duplicated a view")
	}
}

func numberedWrites(s *workspaceFixture, id string) string {
	s.mu.Lock()
	stream := s.streams[id]
	s.mu.Unlock()
	stream.mu.Lock()
	defer stream.mu.Unlock()
	return strings.Join(stream.writes, ",")
}

func TestWorkspaceNumberWaitsForOriginalInputAndDoesNotRetarget(t *testing.T) {
	h, s := numberedWorkspace(t)
	s.mu.Lock()
	first := s.streams["first"]
	s.mu.Unlock()
	gate := make(chan struct{})
	first.mu.Lock()
	first.gate = gate
	first.mu.Unlock()
	h.send(tea.KeyPressMsg{Code: 'a', Text: "a"})
	h.send(tea.KeyPressMsg{Code: '2', Mod: tea.ModAlt})
	if h.m.workspace.active != 0 || h.m.workspace.transition != workspaceSwitch {
		close(gate)
		t.Fatal("number selection interrupted accepted original input")
	}
	h.send(tea.KeyPressMsg{Code: '1', Mod: tea.ModAlt})
	if h.m.workspace.switchTarget != h.m.workspace.tabs[1].viewID {
		close(gate)
		t.Fatal("later shortcut retargeted the pending switch")
	}
	close(gate)
	h.until(func() bool {
		return h.m.workspace.active == 1 && h.m.workspace.conn != nil && !h.m.workspace.busy && h.m.workspace.pending == 0
	})
	h.send(tea.KeyPressMsg{Code: 'b', Text: "b"})
	h.until(func() bool { return h.m.workspace.pending == 0 })
	if got := numberedWrites(s, "first"); strings.Count(got, "text:a") != 1 || strings.Contains(got, "text:b") || strings.Contains(got, "key:") {
		t.Fatalf("original input changed: %s", got)
	}
	if got := numberedWrites(s, "second"); strings.Count(got, "text:b") != 1 || strings.Contains(got, "text:a") || strings.Contains(got, "key:") {
		t.Fatalf("target input changed: %s", got)
	}
}

func TestWorkspaceNumberKeepsFocusSidebarAndTemporaryReveal(t *testing.T) {
	for _, management := range []bool{false, true} {
		t.Run(fmt.Sprint(management), func(t *testing.T) {
			var saves atomic.Int32
			h, _ := numberedWorkspace(t, Options{SidebarMode: "grouped", DefaultGroupCollapsed: true, SaveUISettings: func(context.Context, config.UISettings) error { saves.Add(1); return nil }})
			if management {
				h.send(tea.KeyPressMsg{Code: tea.KeyF6})
			} else {
				h.send(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
			}
			hidden := h.m.workspace.sidebarHidden
			h.send(tea.KeyPressMsg{Code: '2', Mod: tea.ModAlt})
			h.until(func() bool {
				return h.m.workspace.active == 1 && h.m.workspace.conn != nil && !h.m.workspace.busy && h.m.workspace.pending == 0
			})
			selected, ok := h.m.selected()
			if h.m.workspace.focused == management || h.m.workspace.sidebarHidden != hidden || !ok || selected.ID != "second" || saves.Load() != 0 {
				t.Fatal("number selection changed focus/sidebar or persisted a temporary reveal")
			}
		})
	}
}

func TestWorkspaceNumberUsesViewOrderAfterReorderAndClose(t *testing.T) {
	h, _ := numberedWorkspace(t)
	h.send(tea.KeyPressMsg{Code: tea.KeyF6})
	h.send(tea.KeyPressMsg{Code: ']', Text: "]"})
	h.send(tea.KeyPressMsg{Code: '1', Mod: tea.ModAlt})
	h.until(func() bool {
		return h.m.workspace.conn != nil && !h.m.workspace.busy && h.m.workspace.pending == 0 && h.m.workspace.tabs[h.m.workspace.active].session.ID == "second"
	})
	h.send(tea.KeyPressMsg{Code: 'x', Text: "x"})
	h.until(func() bool {
		return len(h.m.workspace.tabs) == 1 && h.m.workspace.conn != nil && !h.m.workspace.busy && h.m.workspace.pending == 0
	})
	h.send(tea.KeyPressMsg{Code: '2', Mod: tea.ModAlt})
	if h.m.workspace.active != 0 || h.m.workspace.tabs[0].session.ID != "first" {
		t.Fatal("closed view retained an ordinal or numbering followed sidebar order")
	}
}

func TestWorkspaceNumberRemapAndDisableReturnOldKeyToTerminal(t *testing.T) {
	for _, binding := range []string{"alt+x", ""} {
		t.Run(binding, func(t *testing.T) {
			h, s := numberedWorkspace(t, Options{Keybindings: keybindings.Map{Overrides: map[string]string{"workspace.tab_2": binding}}})
			h.send(tea.KeyPressMsg{Code: '2', Mod: tea.ModAlt})
			h.until(func() bool { return h.m.workspace.pending == 0 })
			if h.m.workspace.active != 0 || !strings.Contains(numberedWrites(s, "first"), "key:") {
				t.Fatal("old key was not returned to the original terminal")
			}
			if binding != "" {
				h.send(tea.KeyPressMsg{Code: 'x', Mod: tea.ModAlt})
				h.until(func() bool { return h.m.workspace.active == 1 && h.m.workspace.conn != nil && !h.m.workspace.busy })
			}
		})
	}
}

func TestWorkspaceNumberDoesNotEscapeSnippetDialog(t *testing.T) {
	h, _ := numberedWorkspace(t)
	h.send(tea.KeyPressMsg{Code: tea.KeyF7})
	h.send(tea.KeyPressMsg{Code: '2', Mod: tea.ModAlt})
	if h.m.snippets.dialog == nil || h.m.workspace.active != 0 {
		t.Fatal("number shortcut escaped the current dialog")
	}
}

func TestWorkspaceNumberDoesNotCaptureOtherModifiersOrAnEmptyWorkspace(t *testing.T) {
	h, _ := numberedWorkspace(t)
	for _, mod := range []tea.KeyMod{tea.ModCtrl | tea.ModAlt, tea.ModShift | tea.ModAlt, tea.ModMeta | tea.ModAlt} {
		h.send(tea.KeyPressMsg{Code: '2', Mod: mod})
		if h.m.workspace.active != 0 {
			t.Fatal("nonmatching modifiers selected a view")
		}
	}
	empty := &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return nil, nil }}}
	blank := newWorkspaceHarness(t, empty)
	blank.until(func() bool { return !blank.m.listBusy })
	blank.send(tea.KeyPressMsg{Code: '1', Mod: tea.ModAlt})
	if len(blank.m.workspace.tabs) != 0 {
		t.Fatal("empty ordinal created a view")
	}
}
