package ui

import (
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/recovery"
	"github.com/liuhui-code/agent-session-desk/internal/session"
)

func TestRecoveryHistoryExcludesDeletedSessionButRetainsOtherCandidates(t *testing.T) {
	h, _, _, a, b := deletionRealHarness(t)
	d := &recoveryCenter{busy: true}
	h.m.recoveryUI.center = d
	h.send(recoveryHistoryLoaded{center: d, rows: []session.HistoryRecord{{Session: a, Deleted: true}, {Session: b}}})
	if len(d.rows) != 1 || d.rows[0].ID != b.ID {
		t.Fatal("recovery lists retained deleted thread as a restore candidate")
	}
}

func TestDeletionDoesNotAcceptLateQuickCreateForDeletedSource(t *testing.T) {
	h, mgr, _, a, _ := deletionRealHarness(t)
	request := &quickLaunchState{}
	h.m.quickCreate = request
	review, err := mgr.PreviewSessionDeletion(h.ctx, a.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err = mgr.DeleteSession(h.ctx, review); err != nil {
		t.Fatal(err)
	}
	h.run(h.m.loadSessions())
	h.until(func() bool { return len(h.m.sessions) == 1 && !h.m.listBusy })
	h.send(quickLaunchResult{request: request, session: a})
	for _, tab := range h.m.workspace.tabs {
		if tab.session.ID == a.ID {
			t.Fatal("late creation result resurrected deleted Tab")
		}
	}
	for _, row := range h.m.sessions {
		if row.ID == a.ID {
			t.Fatal("late creation result resurrected deleted list row")
		}
	}
}

func TestDeletionRejectsLateDialogAndRecoveryReview(t *testing.T) {
	for _, route := range []string{"dialog", "recovery-review"} {
		t.Run(route, func(t *testing.T) {
			h, mgr, _, a, b := deletionRealHarness(t)
			dialog := &launchDialog{busy: true}
			center := &recoveryCenter{busy: true, rows: []session.Session{a, b}}
			if route == "dialog" {
				h.m.launch = dialog
			} else {
				h.m.recoveryUI.center = center
			}
			review, err := mgr.PreviewSessionDeletion(h.ctx, a.ID)
			if err != nil {
				t.Fatal(err)
			}
			if err = mgr.DeleteSession(h.ctx, review); err != nil {
				t.Fatal(err)
			}
			h.run(h.m.loadSessions())
			h.until(func() bool { return len(h.m.sessions) == 1 && !h.m.listBusy })
			if route == "dialog" {
				h.send(launchResult{dialog: dialog, session: a})
			} else {
				h.send(recoveryReviewed{center: center, source: a, review: recovery.Review{Source: a}})
			}
			for _, tab := range h.m.workspace.tabs {
				if tab.session.ID == a.ID {
					t.Fatal("late dialog callback resurrected deleted view")
				}
			}
			if route == "recovery-review" && center.detail && center.review.Source.ID == a.ID {
				t.Fatal("late recovery callback restored deleted source authority")
			}
		})
	}
}

func TestDeletedReminderLateReplyDoesNotConsumeAnotherOpenRequest(t *testing.T) {
	h, s := attentionUIFixture(t)
	old := s.item
	old.Source = sampleSessions()[0]
	old.ID = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	h.m.attention.opening = &old
	h.m.attention.busy = true
	oldRequest := h.m.attention.opening
	h.m.forgetDeletedSession(old.Source.ID)
	current := s.item
	h.m.acceptAttentionSnapshot([]session.AttentionItem{current})
	h.m.attention.opening = &current
	h.m.attention.busy = true
	activeRequest := h.m.attention.opening
	h.send(attentionOpened{item: old, request: oldRequest})
	if !h.m.attention.busy || h.m.attention.opening != activeRequest {
		t.Fatal("deleted reminder reply consumed another Session's pending navigation")
	}
}

func TestDeletionRetainsValidOtherSessionCreationReceipt(t *testing.T) {
	h, mgr, _, a, b := deletionRealHarness(t)
	request := &quickLaunchState{}
	h.m.quickCreate = request
	review, err := mgr.PreviewSessionDeletion(h.ctx, a.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err = mgr.DeleteSession(h.ctx, review); err != nil {
		t.Fatal(err)
	}
	h.run(h.m.loadSessions())
	h.until(func() bool { return len(h.m.sessions) == 1 && !h.m.listBusy })
	h.m.workspace.focused = false
	h.send(quickLaunchResult{request: request, session: b})
	if !h.m.workspace.focused || len(h.m.workspace.tabs) != 1 || h.m.workspace.tabs[0].session.ID != b.ID {
		t.Fatal("unrelated deletion discarded a currently verified creation receipt")
	}
}
