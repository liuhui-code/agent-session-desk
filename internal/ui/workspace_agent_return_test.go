package ui

import (
	"context"
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func TestAgentReturnAndIdleDoNotReplaceOriginalWorkspace(t *testing.T) {
	s := &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}}
	h := newWorkspaceHarness(t, s)
	h.until(func() bool { return h.m.workspace.conn != nil && h.m.workspace.pending == 0 })
	w := h.m.workspace
	original, conn, generation := w.tabs[w.active], w.conn, w.generation
	s.mu.Lock()
	stream := s.streams["first"]
	s.mu.Unlock()
	shell := w.screen
	agent := terminal.Screen{Width: shell.Width, Height: shell.Height, AlternateScreen: true, WantsMouse: true, Cursor: terminal.Cursor{Visible: false}, Rows: []terminal.Row{{Runs: []terminal.Run{{Text: "Agent", Width: 5}}}}}
	stream.frames <- agent
	h.until(func() bool { return w.screen.AlternateScreen && w.screen.WantsMouse })
	stream.frames <- shell
	h.until(func() bool { return !w.screen.AlternateScreen && !w.screen.WantsMouse })
	// A periodic refresh and an old connection's queued failures do not own
	// this restored shell or its input. No process is launched by these frames.
	h.run(h.m.refreshWorkspace())
	h.until(func() bool { return w.pending == 0 })
	h.send(workspaceFrame{generation: generation - 1, err: errors.New("old stream read failure")})
	h.send(workspaceInputDone{generation: generation - 1, err: errors.New("old writer failure")})
	if w.conn != conn || w.generation != generation || w.err != nil || w.tabs[w.active] != original || !w.focused {
		t.Fatal("Agent return/idle/stale callback replaced original target")
	}
	h.send(tea.KeyPressMsg{Code: 'z', Text: "z"})
	h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
	h.until(func() bool { return w.pending == 0 })
	stream.mu.Lock()
	writes := append([]string(nil), stream.writes...)
	stream.mu.Unlock()
	var inputs []string
	for _, v := range writes {
		if strings.HasPrefix(v, "text:") || strings.HasPrefix(v, "key:") {
			inputs = append(inputs, v)
		}
	}
	if strings.Join(inputs, "|") != "text:z|key:Enter" {
		t.Fatal(inputs)
	}
	t.Log("original Session/Run/Tab/connection retained across Agent flags, shell restoration, refresh and stale read/write callbacks; one text+Enter")
}

func TestCurrentStreamFailureRemainsReadOnlyUntilExplicitOriginalRetry(t *testing.T) {
	s := &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}}
	h := newWorkspaceHarness(t, s)
	h.until(func() bool { return h.m.workspace.conn != nil && h.m.workspace.pending == 0 })
	w := h.m.workspace
	original, screen, generation := w.tabs[w.active], w.screen, w.generation
	s.mu.Lock()
	old := s.streams["first"]
	s.mu.Unlock()
	h.send(workspaceFrame{generation: generation, err: errors.New("terminal stream read timed out; Run state is unknown")})
	if w.conn != nil || w.err == nil || w.focused || w.tabs[w.active] != original || w.screen.Rows[0].Runs[0].Text != screen.Rows[0].Runs[0].Text {
		t.Fatal("failed stream retained input authority or lost identity/snapshot")
	}
	old.mu.Lock()
	before := len(old.writes)
	old.mu.Unlock()
	h.send(tea.KeyPressMsg{Code: 'z', Text: "z"})
	h.run(h.m.workspaceSessions())
	if w.conn != nil || w.err == nil {
		t.Fatal("metadata refresh silently reconnected")
	}
	old.mu.Lock()
	after := len(old.writes)
	old.mu.Unlock()
	if after != before {
		t.Fatal("input sent on failed stream")
	}
	h.send(tea.KeyPressMsg{Code: 'r', Text: "r"})
	h.until(func() bool { return w.conn != nil && w.pending == 0 })
	if w.tabs[w.active] != original {
		t.Fatal("retry replaced Session/Run/Tab")
	}
	s.mu.Lock()
	current := s.streams["first"]
	s.mu.Unlock()
	if current == old {
		t.Fatal("retry reused failed connection")
	}
	h.send(workspaceFrame{generation: generation, err: errors.New("late original stream failure")})
	if w.conn == nil || w.err != nil {
		t.Fatal("late stream failure killed explicit retry")
	}
	current.mu.Lock()
	defer current.mu.Unlock()
	for _, v := range current.writes {
		if strings.HasPrefix(v, "text:") || strings.HasPrefix(v, "key:") {
			t.Fatal("unsent input replayed", v)
		}
	}
	t.Log("current failure revoked input; explicit retry retained original Session/Run/Tab; no unsent replay; old failure ignored")
}
