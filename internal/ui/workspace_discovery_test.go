package ui

import (
	"context"
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/session"
)

func TestDiscoveryAbsenceDoesNotCloseHealthyNativeClient(t *testing.T) {
	svc := &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}}
	h := newWorkspaceHarness(t, svc)
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.listBusy })
	w := h.m.workspace
	conn, generation := w.conn, w.generation
	original := w.tabs[w.active].session
	h.m.sessions = nil
	h.m.workspaceSessions()
	if w.conn != conn || w.generation != generation || w.err != nil {
		t.Fatalf("enumeration absence disconnected native client: %v", w.err)
	}
	h.m.sessions = []session.Session{original}
	h.m.workspaceSessions()
	if w.conn != conn || w.err != nil || !w.tabs[w.active].live {
		t.Fatal("original did not reconcile without reconnect")
	}
	original.TerminalState = session.TerminalExited
	h.m.sessions = []session.Session{original}
	h.m.workspaceSessions()
	if w.conn != nil || w.err == nil {
		t.Fatal("explicit original exit did not disconnect")
	}
}

func TestDiscoveryUncertaintyPreservesOriginalActiveAndRetainedClients(t *testing.T) {
	h, svc := newWarmHarness(t)
	w := h.m.workspace
	first := w.conn
	h.run(h.m.activateWorkspaceNow(1))
	h.until(func() bool { return w.conn != nil && !w.busy })
	second := w.conn
	rows := sampleSessions()
	for i := range rows {
		rows[i].TerminalState = session.TerminalUnknown
	}
	h.send(sessionsMsg{generation: h.m.listGeneration, sessions: rows})
	if w.conn != second || w.err != nil || len(w.warm) != 1 {
		t.Fatalf("unknown pane observations invalidated validated clients: %v", w.err)
	}
	h.run(h.m.workspaceCycleShortcut(-1))
	if w.conn != first || w.busy {
		t.Fatal("switch did not reuse the original client while discovery was uncertain")
	}
	w.focused = true
	h.send(tea.KeyPressMsg{Code: 'z', Text: "z"})
	h.until(func() bool { return strings.Contains(directDragWrites(svc, "first"), "text:z") && w.pending == 0 })
	exited := append([]session.Session(nil), rows...)
	exited[0].PaneExit = &session.PaneExit{PaneID: "%1"}
	exited[1].BackendID = "replacement-target"
	h.send(sessionsMsg{generation: h.m.listGeneration, sessions: exited})
	if w.conn != nil || w.err == nil || len(w.warm) != 0 {
		t.Fatal("explicit pane exit or changed backend identity left a client interactive")
	}
	svc.mu.Lock()
	defer svc.mu.Unlock()
	if len(svc.opened) != 2 {
		t.Fatal("unexpected new terminal connection")
	}
}

func TestDiscoveryColdUnknownWaitsWithoutOpeningAndRecovers(t *testing.T) {
	rows := sampleSessions()[:1]
	original := rows[0]
	rows[0].TerminalState = session.TerminalUnknown
	svc := &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return rows, nil }}}
	h := newWorkspaceHarness(t, svc)
	h.until(func() bool { return len(h.m.sessions) == 1 && !h.m.listBusy })
	w := h.m.workspace
	if w.err != nil || w.conn != nil || w.busy || !strings.Contains(h.m.View().Content, "Waiting to verify the original terminal") {
		t.Fatalf("cold unknown terminal did not wait for verification: %v", w.err)
	}
	if cmd := h.m.connectWorkspace(); cmd != nil {
		t.Fatal("explicit reconnect authorized a new client from an unknown observation")
	}
	h.send(sessionsMsg{generation: h.m.listGeneration})
	if w.err != nil || w.conn != nil || w.busy || !strings.Contains(h.m.View().Content, "Waiting to verify the original terminal") {
		t.Fatal("temporary omission prevented the original from later being verified")
	}
	h.send(sessionsMsg{generation: h.m.listGeneration, sessions: []session.Session{original}})
	h.until(func() bool { return w.conn != nil && !w.busy })
	svc.mu.Lock()
	defer svc.mu.Unlock()
	if len(svc.opened) != 1 || svc.opened[0] != original.ID || w.streamSource.BackendID != original.BackendID {
		t.Fatal("verified result did not open exactly the original terminal")
	}
}

func TestDiscoveryColdFailureDoesNotClaimEmptyWorkspace(t *testing.T) {
	m := New(context.Background(), &workspaceFixture{})
	t.Cleanup(m.Close)
	m.width, m.height = 120, 32
	if m.loadSessions() == nil || !strings.Contains(m.View().Content, "Checking for existing sessions") {
		t.Fatal("initial discovery was shown as a confirmed empty workspace")
	}
	m.Update(sessionsMsg{generation: m.listGeneration, err: context.DeadlineExceeded})
	view := m.View().Content
	if strings.Contains(view, "No open views") || !strings.Contains(view, "Session list timed out") {
		t.Fatal("failed discovery was shown as a confirmed empty workspace")
	}
	m.Update(sessionsMsg{generation: m.listGeneration})
	if !strings.Contains(m.View().Content, "No open views") {
		t.Fatal("the confirmed empty workspace lost its empty-state guidance")
	}
}

func TestDiscoveryUnavailableSwitchClearsOutgoingScreenAndInput(t *testing.T) {
	h, svc := newDirectDragHarness(t)
	w := h.m.workspace
	w.pending = 1 // Hold the switch until the original write completes.
	h.run(h.m.activateWorkspace(1))
	w.focused = true
	h.send(tea.KeyPressMsg{Code: 'z', Text: "z"})
	if len(w.buffered) != 1 {
		t.Fatal("fixture did not buffer input for the switch target")
	}
	rows := sampleSessions()
	rows[1].TerminalState = session.TerminalExited
	h.send(sessionsMsg{generation: h.m.listGeneration, sessions: rows})
	h.send(workspaceInputDone{generation: w.generation})
	if w.active != 1 || w.conn != nil || w.busy || len(w.buffered) != 0 ||
		strings.Contains(h.m.View().Content, "shell marker first") {
		t.Fatal("unavailable switch exposed the previous terminal or kept unsent input")
	}
	h.send(sessionsMsg{generation: h.m.listGeneration, sessions: sampleSessions()})
	h.until(func() bool { return w.conn != nil && !w.busy })
	if strings.Contains(directDragWrites(svc, "second"), "text:z") {
		t.Fatal("reconnected terminal received the discarded input")
	}
}

func TestDiscoveryAbsenceStillAcceptsNativeStreamFailure(t *testing.T) {
	svc := &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}}
	h := newWorkspaceHarness(t, svc)
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.listBusy })
	w := h.m.workspace
	h.m.sessions = nil
	h.m.workspaceSessions()
	h.m.Update(workspaceFrame{generation: w.generation, err: errors.New("original stream ended")})
	if w.conn != nil || w.err == nil {
		t.Fatal("actual stream failure was hidden by discovery uncertainty")
	}
}
