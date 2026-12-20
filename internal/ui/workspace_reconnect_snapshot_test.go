package ui

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestWorkspaceV2DisconnectKeepsPaidReadOnlyScreen(t *testing.T) {
	s := &uiV2Service{
		workspaceFixture: &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}},
		t:                t,
		initialText:      "original wire screen",
		budgets:          make(map[string]*wirev2.ViewBudget),
		peers:            make(map[string]net.Conn),
	}
	h := newWorkspaceHarness(t, s)
	h.until(func() bool { return h.m.workspace.conn != nil })
	s.mu.Lock()
	peer, budget := s.peers["first-run"], s.budgets["first-run"]
	s.mu.Unlock()
	h.send(tea.KeyPressMsg{Code: 'j', Mod: tea.ModAlt})
	h.until(func() bool { return h.m.workspace.active == 1 && h.m.workspace.conn != nil })
	if err := peer.Close(); err != nil {
		t.Fatal(err)
	}
	h.until(func() bool { return len(h.m.workspace.warm) == 0 })
	h.send(tea.KeyPressMsg{Code: 'k', Mod: tea.ModAlt})
	view := h.m.View()
	if !strings.Contains(view.Content, "original wire screen") || !strings.Contains(view.Content, "Read-only last observed screen") {
		t.Fatal("closing the v2 budget discarded the target's already-paid last screen")
	}
	if _, live := h.m.workspace.screen.FrameIdentity(); live || view.Cursor != nil || h.m.workspace.conn != nil {
		t.Fatal("retained view can still be used as a live frame")
	}
	h.until(func() bool { return h.m.workspace.conn != nil && budget.Used() == 0 })
}

func TestWorkspaceRetryKeepsOriginalScreenAfterForegroundFailure(t *testing.T) {
	h, _ := newWarmHarness(t)
	h.until(func() bool { return strings.Contains(h.m.View().Content, "shell marker first") })
	h.send(workspaceFrame{generation: h.m.workspace.generation, err: errors.New("foreground stream closed")})
	if h.m.workspace.err == nil {
		t.Fatal("fixture did not disconnect the original terminal")
	}
	h.send(tea.KeyPressMsg{Code: 'r', Text: "r"})
	view := h.m.View()
	if !strings.Contains(view.Content, "shell marker first") || strings.Contains(view.Content, "Connecting to the original terminal") {
		t.Fatal("retry cleared the last observed screen of the original Run")
	}
	if view.Cursor != nil || h.m.workspace.conn != nil || !strings.Contains(view.Content, "Read-only last observed screen") {
		t.Fatal("retry gave the old frame live input authority")
	}
}

func TestWorkspaceFailedReopenDoesNotConsumeItsLastScreen(t *testing.T) {
	h := newWorkspaceHarness(t, directDragFixture())
	h.until(func() bool { return strings.Contains(h.m.View().Content, "shell marker first") })
	h.send(tea.KeyPressMsg{Code: 'j', Mod: tea.ModAlt})
	h.until(func() bool { return strings.Contains(h.m.View().Content, "shell marker second") })
	h.send(tea.KeyPressMsg{Code: 'k', Mod: tea.ModAlt})
	if !strings.Contains(h.m.View().Content, "Read-only last observed screen") {
		t.Fatal("fixture did not start reopening with the target's last screen")
	}
	h.send(workspaceOpened{generation: h.m.workspace.generation, err: errors.New("first reopen failed")})
	h.send(tea.KeyPressMsg{Code: 'r', Text: "r"})
	view := h.m.View()
	if !strings.Contains(view.Content, "shell marker first") || !strings.Contains(view.Content, "Read-only last observed screen") || view.Cursor != nil {
		t.Fatal("the second connection attempt lost its own read-only last frame")
	}
}

func TestWorkspaceHelpReconnectKeepsActiveAndBackgroundScreens(t *testing.T) {
	h, _ := newWarmHarness(t)
	h.send(tea.KeyPressMsg{Code: 'j', Mod: tea.ModAlt})
	h.until(func() bool { return strings.Contains(h.m.View().Content, "shell marker second") })
	h.send(tea.KeyPressMsg{Code: tea.KeyF6})
	h.send(tea.KeyPressMsg{Code: '?', Text: "?"})
	h.until(func() bool { return h.m.help && h.m.workspace.conn == nil })

	assertCached := func(want, other string) {
		t.Helper()
		view := h.m.View()
		if !strings.Contains(view.Content, want) || strings.Contains(view.Content, other) || strings.Contains(view.Content, "Connecting to the original terminal") {
			t.Fatalf("reconnecting after Help should show only %q", want)
		}
		if view.Cursor != nil || h.m.workspace.conn != nil || !strings.Contains(view.Content, "Read-only last observed screen") {
			t.Fatal("reconnecting after Help must keep the cached screen read-only")
		}
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyEscape})
	assertCached("shell marker second", "shell marker first")
	h.until(func() bool { return !h.m.workspace.busy && h.m.workspace.conn != nil })
	h.send(tea.KeyPressMsg{Code: 'k', Mod: tea.ModAlt})
	assertCached("shell marker first", "shell marker second")
}
