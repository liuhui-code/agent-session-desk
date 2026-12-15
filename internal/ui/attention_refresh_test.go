package ui

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/session"
)

type pendingFixture struct {
	*attentionFixture
	rows []session.AttentionItem
	err  error
}

func (s *pendingFixture) PendingAttention(context.Context) ([]session.AttentionItem, error) {
	return s.rows, s.err
}

func TestExplicitAttentionRefreshSurvivesBlockedEnumerationAndConnectingView(t *testing.T) {
	h, s := attentionUIFixture(t)
	service := &pendingFixture{attentionFixture: s, rows: []session.AttentionItem{s.item}}
	h.m.service = service
	h.m.listBusy = true
	h.m.listErr = errors.New("terminal enumeration failed")
	h.m.workspace.busy = true
	if !h.m.workspaceConnecting() {
		t.Fatal("fixture is not connecting")
	}
	var published session.AttentionSnapshot
	h.m.attentionObserver = func(v session.AttentionSnapshot) { published = v }
	h.send(h.m.loadAttention()())
	if len(h.m.attention.items) != 1 || len(published.Items) != 1 {
		t.Fatal("independent pending read missing", published)
	}
	if !h.m.listBusy || h.m.listErr == nil {
		t.Fatal("attention read changed discovery state")
	}
	h.m.workspace.busy = false
	h.send(AttentionHTTPHealth{Healthy: false})
	h.until(func() bool { return !h.m.attention.read.busy })
	if len(h.m.attention.items) != 1 || h.m.attentionSnapshotAt(time.Now()).Freshness == session.ObservationFresh {
		t.Fatal("HTTP failure hid request or retained fresh authority")
	}
	// A late Workspace snapshot cannot replace the newer explicit snapshot.
	h.send(sessionsMsg{generation: h.m.listGeneration, observedAt: time.Now(), sessions: sampleSessions()})
	if len(h.m.attention.items) != 1 {
		t.Fatal("Workspace overwrote independent pending")
	}
	service.err = errors.New("metadata read failed")
	h.send(h.m.loadAttention()())
	if len(h.m.attention.items) != 1 {
		t.Fatal("read failure lost pending")
	}
	service.err = nil
	service.rows = nil
	h.send(h.m.loadAttention()())
	if len(h.m.attention.items) != 0 || len(published.Items) != 0 {
		t.Fatal("resolved pending not published")
	}
}

func TestIndependentAttentionReadRunsDuringAttachAndRejectsClosedModel(t *testing.T) {
	h, s := attentionUIFixture(t)
	h.m.service = &pendingFixture{attentionFixture: s, rows: []session.AttentionItem{s.item}}
	h.m.attaching = true
	cmd := h.m.loadAttention()
	if cmd == nil {
		t.Fatal("attach stopped explicit observation")
	}
	h.send(cmd())
	if len(h.m.attention.items) != 1 {
		t.Fatal("attach lost explicit event")
	}
	h.m.attaching = false
	cmd = h.m.loadAttention()
	receipt := cmd()
	h.m.Close()
	h.send(receipt)
	if h.m.loadAttention() != nil {
		t.Fatal("closed model started reader")
	}
}

func TestAttentionRefreshRejectsPreDeletionAndPreSnoozeReceipts(t *testing.T) {
	for _, reason := range []string{"delete", "snooze"} {
		t.Run(reason, func(t *testing.T) {
			h, s := attentionUIFixture(t)
			service := &pendingFixture{attentionFixture: s, rows: []session.AttentionItem{s.item}}
			h.m.service = service
			cmd := h.m.loadAttention()
			if cmd == nil {
				t.Fatal("refresh not started")
			}
			receipt := cmd()
			h.m.invalidateAttentionRead()
			if reason == "delete" {
				h.m.forgetDeletedSession(s.item.Source.ID)
			}
			h.send(receipt)
			if len(h.m.attention.items) != 0 {
				t.Fatal("stale read resurrected pending")
			}
		})
	}
}
