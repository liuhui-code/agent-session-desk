package ui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"fmt"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"strings"
	"testing"
)

func clickSessionAdd(t *testing.T, h *workspaceHarness) {
	t.Helper()
	x, y, width := h.m.workspaceAddButton()
	if width == 0 {
		t.Fatal("missing +")
	}
	h.send(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
}
func submitSessionAdd(h *workspaceHarness) { h.send(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl}) }
func TestWorkspaceAddSessionListsWithoutOpeningTabThenSwitchesInWorkbench(t *testing.T) {
	h, s := attentionUIFixture(t)
	before := len(h.m.workspace.tabs)
	active := h.m.workspace.tabs[h.m.workspace.active].session
	generation := h.m.listGeneration
	clickSessionAdd(t, h)
	if h.m.launch == nil || !h.m.launch.listOnly || profileStartCount(s) != 0 {
		t.Fatal("+ bypassed existing form")
	}
	submitSessionAdd(h)
	h.until(func() bool { return h.m.launch == nil && h.m.workspace.conn != nil && !h.m.workspace.busy })
	selected, ok := h.m.selected()
	if !ok || selected.ID != "created-1" || len(h.m.sessions) != len(sampleSessions())+1 || len(h.m.workspace.tabs) != before || !sameRun(active, h.m.workspace.tabs[h.m.workspace.active].session) || h.m.workspace.focused {
		t.Fatal("+ opened Tab or failed to select listed Session")
	}
	for _, tab := range h.m.workspace.tabs {
		if tab.session.ID == selected.ID {
			t.Fatal("+ appended hidden extra Tab")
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
func TestWorkspaceAddSessionCancelAndRepeatedClicksDoNotStart(t *testing.T) {
	h, s := attentionUIFixture(t)
	before := len(h.m.workspace.tabs)
	clickSessionAdd(t, h)
	original := h.m.launch
	clickSessionAdd(t, h)
	if h.m.launch != original {
		t.Fatal("repeat click replaced dialog")
	}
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
	clickSessionAdd(t, h)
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
			clickSessionAdd(t, h)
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
	clickSessionAdd(t, h)
	if h.m.launch != nil {
		t.Fatal("+ opened before input drained")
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
func TestWorkspaceAddSessionDoesNotInterceptOtherHeaderClicks(t *testing.T) {
	h, s := attentionUIFixture(t)
	x, y, width := h.m.workspaceAddButton()
	for _, msg := range []tea.MouseClickMsg{{X: x, Y: y, Button: tea.MouseRight}, {X: x + width, Y: y, Button: tea.MouseLeft}} {
		h.send(msg)
	}
	if h.m.launch != nil || profileStartCount(s) != 0 {
		t.Fatal("outside/right click opened form")
	}
	h.send(sessionsMsg{sessions: sampleSessions(), attention: []session.AttentionItem{s.item}})
	text, left, top := h.m.attentionHeader()
	if text == "" || left < x+width || top != y {
		t.Fatal("reminder overlaps +")
	}
	h.send(tea.MouseClickMsg{X: left, Y: top, Button: tea.MouseLeft})
	h.until(func() bool { return h.m.attention.center != nil })
	if h.m.launch != nil {
		t.Fatal("reminder click became +")
	}
}
