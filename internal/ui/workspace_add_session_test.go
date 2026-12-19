package ui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"fmt"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"strings"
	"testing"
)

func requestListedSession(t *testing.T, h *workspaceHarness) {
	t.Helper()
	// Model-level contract only; this is not a host titlebar click.
	h.run(h.m.beginSessionCreation())
}
func submitSessionAdd(h *workspaceHarness) { h.send(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl}) }
func TestWorkspaceAddSessionListsWithoutOpeningTabThenSwitchesInWorkbench(t *testing.T) {
	h, s := attentionUIFixture(t)
	before := len(h.m.workspace.tabs)
	active := h.m.workspace.tabs[h.m.workspace.active].session
	generation := h.m.listGeneration
	requestListedSession(t, h)
	if h.m.launch == nil || !h.m.launch.listOnly || profileStartCount(s) != 0 {
		t.Fatal("list-only request bypassed existing form")
	}
	submitSessionAdd(h)
	h.until(func() bool { return h.m.launch == nil && h.m.workspace.conn != nil && !h.m.workspace.busy })
	selected, ok := h.m.selected()
	if !ok || selected.ID != "created-1" || len(h.m.sessions) != len(sampleSessions())+1 || len(h.m.workspace.tabs) != before || !sameRun(active, h.m.workspace.tabs[h.m.workspace.active].session) || h.m.workspace.focused {
		t.Fatal("list-only creation opened Tab or failed to select Session")
	}
	for _, tab := range h.m.workspace.tabs {
		if tab.session.ID == selected.ID {
			t.Fatal("list-only creation appended extra Tab")
		}
	}
	h.send(sessionsMsg{generation: generation, sessions: sampleSessions()})
	if selected, _ := h.m.selected(); selected.ID != "created-1" {
		t.Fatal("old discovery removed created Session")
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
	h.until(func() bool {
		return h.m.workspace.conn != nil && !h.m.workspace.busy && h.m.workspace.tabs[h.m.workspace.active].session.ID == "created-1"
	})
	if profileStartCount(s) != 1 {
		t.Fatal("switch restarted Session")
	}
	h.m.workspace.focused = false
	h.m.selectWorkspaceSession(active)
	h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
	h.until(func() bool {
		return h.m.workspace.conn != nil && !h.m.workspace.busy && sameRun(active, h.m.workspace.tabs[h.m.workspace.active].session)
	})
}
func TestWorkspaceAddSessionModelCancelDoesNotStart(t *testing.T) {
	h, s := attentionUIFixture(t)
	before := len(h.m.workspace.tabs)
	requestListedSession(t, h)
	h.send(tea.KeyPressMsg{Code: tea.KeyEsc})
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy })
	if profileStartCount(s) != 0 || len(h.m.sessions) != len(sampleSessions()) || len(h.m.workspace.tabs) != before {
		t.Fatal("cancel created state")
	}
}
func TestWorkspaceAddSessionDiscoveryBeforeReceiptDoesNotOpenView(t *testing.T) {
	s := &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return nil, nil }}}
	gate := make(chan struct{})
	s.startGate = gate
	h := newWorkspaceHarness(t, s)
	h.until(func() bool { return !h.m.listBusy })
	requestListedSession(t, h)
	submitSessionAdd(h)
	submitSessionAdd(h)
	h.until(func() bool { s.mu.Lock(); defer s.mu.Unlock(); return len(s.created) == 1 })
	h.send(pollMsg{generation: h.m.pollGeneration})
	h.until(func() bool { return len(h.m.sessions) == 1 })
	if len(h.m.workspace.tabs) != 0 || h.m.workspace.conn != nil {
		t.Fatal("discovery auto-opened first Session")
	}
	close(gate)
	h.until(func() bool { return h.m.launch == nil })
	h.send(tea.WindowSizeMsg{Width: 120, Height: 32})
	if len(h.m.sessions) != 1 || len(h.m.workspace.tabs) != 0 || h.m.workspace.conn != nil {
		t.Fatal("receipt or resize created Tab")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.starts) != 1 {
		t.Fatal("duplicate submit started twice")
	}
}
func TestWorkspaceAddSessionFailureHasNoPhantomTabOrRow(t *testing.T) {
	for _, uncertain := range []bool{false, true} {
		t.Run(fmt.Sprint(uncertain), func(t *testing.T) {
			h, s := attentionUIFixture(t)
			s.startErr = fmt.Errorf("synthetic failure")
			if uncertain {
				s.startResult = session.Session{ID: "uncertain", RunID: "uncertain-run"}
			}
			before := len(h.m.workspace.tabs)
			requestListedSession(t, h)
			submitSessionAdd(h)
			h.until(func() bool { return h.m.launch != nil && h.m.launch.err != nil && !h.m.launch.busy })
			if len(h.m.workspace.tabs) != before || len(h.m.sessions) != len(sampleSessions()) {
				t.Fatal("failed create added state")
			}
			if uncertain {
				submitSessionAdd(h)
				if profileStartCount(s) != 1 {
					t.Fatal("uncertain creation retried")
				}
			}
		})
	}
}
func TestWorkspaceAddSessionDrainsOriginalDraftAndConsumesLaterInput(t *testing.T) {
	h, s := attentionUIFixture(t)
	s.mu.Lock()
	stream := s.streams["first"]
	s.mu.Unlock()
	gate := make(chan struct{})
	stream.mu.Lock()
	stream.gate = gate
	stream.mu.Unlock()
	h.send(tea.KeyPressMsg{Code: 'a', Text: "original draft"})
	requestListedSession(t, h)
	if h.m.launch != nil {
		t.Fatal("creation opened before input drained")
	}
	h.send(tea.PasteMsg{Content: "must not replay"})
	close(gate)
	h.until(func() bool { return h.m.launch != nil })
	stream.mu.Lock()
	var inputs []string
	for _, v := range stream.writes {
		if !strings.HasPrefix(v, "size:") {
			inputs = append(inputs, v)
		}
	}
	stream.mu.Unlock()
	if strings.Join(inputs, ",") != "text:original draft" {
		t.Fatal(inputs)
	}
	if profileStartCount(s) != 0 {
		t.Fatal("navigation started Session")
	}
}
func TestWorkspaceAttentionHeaderRemainsClickable(t *testing.T) {
	h, s := attentionUIFixture(t)
	h.send(sessionsMsg{sessions: sampleSessions(), attention: []session.AttentionItem{s.item}})
	text, left, top := h.m.workspaceReminderAt()
	if text == "" {
		t.Fatal("missing attention header")
	}
	h.send(tea.MouseClickMsg{X: left, Y: top, Button: tea.MouseLeft})
	h.until(func() bool { return h.m.attention.center != nil })
	if h.m.launch != nil {
		t.Fatal("reminder click opened creation")
	}
}
