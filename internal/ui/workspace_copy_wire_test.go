package ui

import (
	"context"
	"io"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestWorkspacePasteExitsCopyBeforeOriginalPasteEnterAndBackTab(t *testing.T) {
	service := &uiV2Service{copy: true, subscribeOnly: true, workspaceFixture: &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}}, t: t, budgets: make(map[string]*wirev2.ViewBudget)}
	h := newWorkspaceHarnessObserved(t, service, func(m *Model) { m.ObserveHostOutput(io.Discard) })
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy && h.m.workspace.screen.CopyMode })
	for _, msg := range []tea.Msg{tea.PasteMsg{Content: "public 界"}, tea.KeyPressMsg{Code: tea.KeyEnter}, tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}} {
		h.send(msg)
		h.until(func() bool { return h.m.workspace.pending == 0 })
		if h.m.workspace.err != nil {
			t.Fatal("copy mode broke actual UI connection", h.m.workspace.err)
		}
	}
	service.mu.Lock()
	seen := append([]uiV2Input(nil), service.seen...)
	service.mu.Unlock()
	wants := []uiV2Input{{"first-run", "copy:exit", ""}, {"first-run", "paste", "public 界"}, {"first-run", "keys", "Enter"}, {"first-run", "keys", "BTab"}}
	if len(seen) != len(wants) {
		t.Fatal("copy wire count", seen)
	}
	for i := range wants {
		if seen[i] != wants[i] {
			t.Fatal("copy input was sent as PTY input or changed Run", seen)
		}
	}
}

func TestWorkspaceCopyWithoutHostOutputKeepsKnownRefusalLocal(t *testing.T) {
	service := &uiV2Service{copy: true, subscribeOnly: true, workspaceFixture: &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}}, t: t, budgets: make(map[string]*wirev2.ViewBudget)}
	h := newWorkspaceHarness(t, service)
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy && h.m.workspace.screen.CopyMode })
	h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
	h.until(func() bool { return h.m.workspace.pending == 0 })
	if h.m.workspace.err != nil || h.m.workspace.conn == nil {
		t.Fatal("local consumer refusal disconnected original view", h.m.workspace.err)
	}
	service.mu.Lock()
	defer service.mu.Unlock()
	if len(service.seen) != 0 || len(service.receipts) != 0 {
		t.Fatal("consumer-less copy performed wire effects", service.seen, service.receipts)
	}
}
