package ui

import (
	"errors"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func inferCurrent(h *workspaceHarness, now time.Time) session.AttentionItem {
	h.send(workspaceFrame{generation: h.m.workspace.generation, screen: syntheticConfirmation()})
	h.m.pollForms(now)
	h.m.pollForms(now.Add(time.Second))
	if len(h.m.attention.items) != 1 || !h.m.attention.items[0].Inferred {
		h.t.Fatalf("missing inference: %+v", h.m.attention.items)
	}
	return h.m.attention.items[0]
}

func TestInferredFormsCoexistPrioritizeExplicitAndNeverReachTrustedOpen(t *testing.T) {
	h, s := attentionUIFixture(t)
	now := time.Now()
	inferred := inferCurrent(h, now)
	// A trusted item on another Run coexists. Same-Run trusted items take priority,
	// even snoozed: inference must not bypass a user's explicit snooze.
	explicit := s.item
	h.send(sessionsMsg{sessions: sampleSessions(), attention: []session.AttentionItem{explicit}})
	if len(h.m.attention.items) != 2 {
		t.Fatal("different Runs didn't coexist")
	}
	explicit.Source = inferred.Source
	until := now.Add(time.Hour)
	explicit.SnoozedUntil = &until
	h.send(sessionsMsg{sessions: sampleSessions(), attention: []session.AttentionItem{explicit}})
	if len(h.m.attention.items) != 1 || h.m.attention.items[0].Inferred {
		t.Fatal("explicit priority lost")
	}
	h.m.pollForms(now.Add(2 * time.Second))
	if len(h.m.attention.items) != 1 || h.m.attention.items[0].ReminderDue(now) {
		t.Fatal("inference bypassed explicit snooze")
	}
	h.send(sessionsMsg{sessions: sampleSessions()})
	if len(h.m.attention.items) != 0 {
		t.Fatal("trusted lifecycle resurrected old inference")
	}
	// Only a confirmed disappearance then a new form occurrence can notify again.
	h.send(workspaceFrame{generation: h.m.workspace.generation, screen: terminal.Screen{Width: 100, Height: 24, Cursor: terminal.Cursor{Visible: true}}})
	h.m.pollForms(now.Add(3 * time.Second))
	h.m.pollForms(now.Add(4 * time.Second))
	inferred = inferCurrent(h, now.Add(5*time.Second))
	// Pet navigation follows the original drain/disconnect path but never invokes
	// Manager.OpenAttention for a non-persisted ID, nor sends an answer.
	h.send(AttentionActivate{ID: inferred.ID, Version: inferred.Version})
	h.until(func() bool { return !h.m.attention.busy && h.m.workspace.conn != nil })
	if s.visits != 0 || h.m.attention.items[0].ViewedAt == nil {
		t.Fatal("inference used trusted event API or lost view receipt")
	}
	h.m.pollForms(now.Add(3 * time.Second))
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, stream := range s.streams {
		stream.mu.Lock()
		for _, write := range stream.writes {
			if strings.HasPrefix(write, "text:") || strings.HasPrefix(write, "key:") || strings.HasPrefix(write, "paste:") {
				t.Fatalf("reminder wrote input %s", write)
			}
		}
		stream.mu.Unlock()
	}
}

func TestInferredFormsSwitchOldGenerationAndConfirmedDisappearance(t *testing.T) {
	h, _ := attentionUIFixture(t)
	now := time.Now()
	first := inferCurrent(h, now)
	generation := h.m.workspace.generation
	h.send(tea.KeyPressMsg{Code: 'j', Mod: tea.ModAlt})
	h.until(func() bool { return h.m.workspace.active == 1 && h.m.workspace.conn != nil })
	// A late frame for A may not detect or clear B/A. B's ordinary shell leaves
	// A's last observation intact, explicitly marked as inferred.
	h.send(workspaceFrame{generation: generation, screen: syntheticConfirmation()})
	h.m.pollForms(now.Add(2 * time.Second))
	h.m.pollForms(now.Add(3 * time.Second))
	if len(h.m.attention.items) != 1 || h.m.attention.items[0].ID != first.ID {
		t.Fatal("switch/late callback cleared or moved A form")
	}
	// Pet click can return to original A, using its fresh connection validation.
	h.send(AttentionActivate{ID: first.ID, Version: first.Version})
	h.until(func() bool { return h.m.workspace.active == 0 && h.m.workspace.conn != nil && !h.m.attention.busy })
	h.m.pollForms(now.Add(4 * time.Second))
	h.m.pollForms(now.Add(5 * time.Second))
	if len(h.m.attention.items) != 0 {
		t.Fatal("confirmed original shell frame didn't clear inference")
	}
	h.send(AttentionActivate{ID: first.ID, Version: first.Version})
	if h.m.attention.busy {
		t.Fatal("stale activation opened cleared form")
	}
}

func TestInferredFormsUnknownDoesNotResolveAndRunChangeInvalidates(t *testing.T) {
	h, _ := attentionUIFixture(t)
	now := time.Now()
	item := inferCurrent(h, now)
	h.send(sessionsMsg{err: errors.New("synthetic discovery failure")})
	h.m.pollForms(now.Add(2 * time.Second))
	if len(h.m.attention.items) != 1 {
		t.Fatal("failure resolved inference")
	}
	h.send(AttentionActivate{ID: item.ID, Version: item.Version})
	if h.m.attention.busy {
		t.Fatal("failed observation allowed navigation")
	}
	sessions := sampleSessions()
	sessions[0].RunID = "different-run"
	h.send(sessionsMsg{sessions: sessions})
	if len(h.m.attention.items) != 0 {
		t.Fatal("replaced Run retained inference")
	}
}

func TestInferredFormsLocalSnoozeSurvivesWorkspaceSnapshots(t *testing.T) {
	h, _ := attentionUIFixture(t)
	item := inferCurrent(h, time.Now())
	h.m.attention.center = &attentionCenter{}
	_ = h.m.attentionCenterSnooze(item, 10*time.Minute)
	h.m.acceptAttentionSnapshot(nil)
	if h.m.attention.items[0].ReminderDue(time.Now()) {
		t.Fatal("snapshot lost ephemeral snooze")
	}
	if h.m.attention.center.busy {
		t.Fatal("local snooze started persistent mutation")
	}
	_ = h.m.attentionCenterSnooze(h.m.attention.items[0], 0)
	if !h.m.attention.items[0].ReminderDue(time.Now()) {
		t.Fatal("local resume failed")
	}
}

func TestFormDetectorNeverRunsOnFrameBurstOrCachedScreen(t *testing.T) {
	h, _ := attentionUIFixture(t)
	for range 1000 {
		h.send(workspaceFrame{generation: h.m.workspace.generation, screen: syntheticConfirmation()})
	}
	if len(h.m.attention.items) != 0 {
		t.Fatal("per-frame recognition bypassed poll")
	}
	h.m.workspace.disconnect()
	h.m.pollForms(time.Now())
	h.m.pollForms(time.Now().Add(time.Second))
	if len(h.m.attention.items) != 0 {
		t.Fatal("read-only retained screen used as live evidence")
	}
}

func TestExplicitLifecycleDoesNotResurrectUnchangedInferredForm(t *testing.T) {
	h, s := attentionUIFixture(t)
	inferred := inferCurrent(h, time.Now())
	explicit := s.item
	explicit.Source = inferred.Source
	h.send(sessionsMsg{sessions: sampleSessions(), attention: []session.AttentionItem{explicit}})
	// Workspace removes a resolved/withdrawn item from the pending snapshot.
	// The same already-observed screen must not resurrect it as a heuristic.
	h.send(sessionsMsg{sessions: sampleSessions()})
	if len(h.m.attention.items) != 0 {
		t.Fatal("unchanged terminal form resurrected after trusted close")
	}
}

func TestFormInferenceBindsOriginalStreamNotRetargetedListLabel(t *testing.T) {
	h, _ := attentionUIFixture(t)
	now := time.Now()
	sessions := sampleSessions()
	sessions[0].BackendID = "different-pane"
	h.send(sessionsMsg{sessions: sessions})
	// Even if discovery updates the tab's display source while retaining the old
	// stream, that stream's screen cannot become evidence for the new target.
	h.send(workspaceFrame{generation: h.m.workspace.generation, screen: syntheticConfirmation()})
	h.m.pollForms(now)
	h.m.pollForms(now.Add(time.Second))
	if len(h.m.attention.items) != 0 {
		t.Fatal("old stream form attributed to new BackendID")
	}
}

func TestConfirmedSessionDeletionForgetsLocalForm(t *testing.T) {
	h, _ := attentionUIFixture(t)
	item := inferCurrent(h, time.Now())
	h.m.forgetDeletedSession(item.Source.ID)
	h.m.pollForms(time.Now().Add(2 * time.Second))
	if len(h.m.attention.items) != 0 {
		t.Fatal("confirmed deleted Session retained inferred form")
	}
}
