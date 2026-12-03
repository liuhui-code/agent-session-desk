package ui

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func TestDeleteCurrentOpenAndClosedTabsPreservesSurvivorAltNavigation(t *testing.T) {
	for _, scenario := range []string{"current", "noncurrent-open", "noncurrent-closed"} {
		t.Run(scenario, func(t *testing.T) {
			c := session.Session{ID: strings.Repeat("5", 32), RunID: strings.Repeat("6", 32), BackendID: "test_c", Title: "C", Command: "fixture.exe", TerminalState: session.TerminalAvailable}
			h, _, db, a, b := deletionRealHarness(t, c)
			target := a
			cursor := 0
			if scenario != "current" {
				target = b
				cursor = 1
			}
			if scenario == "noncurrent-closed" {
				h.run(h.m.closeWorkspaceView(1))
			}
			h.send(tea.KeyPressMsg{Code: tea.KeyF6})
			h.m.cursor = cursor
			h.send(tea.KeyPressMsg{Code: tea.KeyDelete})
			h.until(func() bool { return h.m.sessionDeletion != nil && h.m.sessionDeletion.review != nil })
			h.send(tea.KeyPressMsg{Code: 'y', Text: "y"})
			h.until(func() bool {
				return h.m.sessionDeletion == nil && h.m.workspace.conn != nil && !h.m.workspace.busy && len(h.m.sessions) == 2
			})
			survivors := append([]workspaceTab(nil), h.m.workspace.tabs...)
			if len(survivors) != 2 {
				t.Fatal("wrong retained views", len(survivors))
			}
			for _, step := range []struct {
				code  rune
				index int
			}{{'1', 0}, {'j', 1}, {'k', 0}, {'2', 1}, {'1', 0}, {'p', 1}} {
				h.send(tea.KeyPressMsg{Code: step.code, Mod: tea.ModAlt})
				h.until(func() bool {
					return !h.m.workspace.busy && h.m.workspace.conn != nil && h.m.workspace.transition == workspaceIdle
				})
				got := h.m.workspace.tabs[h.m.workspace.active].session
				if got.ID == target.ID || got.ID != survivors[step.index].session.ID {
					t.Fatalf("Alt+%c selected wrong survivor", step.code)
				}
			}
			rows, err := db.History(h.ctx, 10)
			if err != nil {
				t.Fatal(err)
			}
			count := 0
			for _, row := range rows {
				if row.Deleted {
					count++
					if row.Session.ID != target.ID {
						t.Fatal("another Session deleted")
					}
				}
			}
			if len(rows) != 3 || count != 1 {
				t.Fatal("read-only history contract changed", len(rows), count)
			}
		})
	}
}

func TestExternalDeletionOfOtherSessionDoesNotCancelAcceptedInput(t *testing.T) {
	h, mgr, _, a, b := deletionRealHarness(t)
	w := h.m.workspace
	conn, generation := w.conn, w.generation
	original := conn.(*workspaceStream)
	gate := make(chan struct{})
	defer func() {
		select {
		case <-gate:
		default:
			close(gate)
		}
	}()
	original.mu.Lock()
	original.gate = gate
	original.mu.Unlock()
	h.send(tea.KeyPressMsg{Code: 'x', Text: "controlled-input"})
	if w.pending != 1 {
		t.Fatal("input not accepted")
	}
	review, err := mgr.PreviewSessionDeletion(h.ctx, b.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err = mgr.DeleteSession(h.ctx, review); err != nil {
		t.Fatal(err)
	}
	h.run(h.m.loadSessions())
	h.until(func() bool { return len(h.m.sessions) == 1 && !h.m.listBusy })
	if w.conn != conn || w.generation != generation || w.pending != 1 || w.tabs[w.active].session.ID != a.ID {
		t.Fatal("deleting another Session cancelled original input or view")
	}
	close(gate)
	h.until(func() bool { return w.pending == 0 })
	original.mu.Lock()
	defer original.mu.Unlock()
	if strings.Count(strings.Join(original.writes, "|"), "text:controlled-input") != 1 {
		t.Fatal("input lost or replayed", original.writes)
	}
}

func TestDeletionObservationFailureDoesNotPurgeUnconfirmedTargets(t *testing.T) {
	h, _, _, a, _ := deletionRealHarness(t)
	conn := h.m.workspace.conn
	h.send(sessionsMsg{generation: h.m.listGeneration, deleted: []string{a.ID}, err: errors.New("controlled deletion read failure")})
	if h.m.workspace.conn != conn || len(h.m.workspace.tabs) != 2 || h.m.listErr == nil {
		t.Fatal("failed deletion read was treated as success")
	}
}

func TestDeletedTargetLateStreamAndDiscoveryCannotReviveOrBreakSurvivor(t *testing.T) {
	h, mgr, _, a, b := deletionRealHarness(t)
	oldGeneration, oldList := h.m.workspace.generation, h.m.listGeneration
	review, err := mgr.PreviewSessionDeletion(h.ctx, a.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err = mgr.DeleteSession(h.ctx, review); err != nil {
		t.Fatal(err)
	}
	h.run(h.m.loadSessions())
	h.until(func() bool {
		return len(h.m.sessions) == 1 && h.m.workspace.conn != nil && !h.m.workspace.busy && h.m.workspace.tabs[h.m.workspace.active].session.ID == b.ID
	})
	conn := h.m.workspace.conn
	stale := &workspaceStream{closed: make(chan struct{}), frames: make(chan terminal.Screen, 1)}
	h.send(workspaceOpened{generation: oldGeneration, conn: stale})
	select {
	case <-stale.closed:
	default:
		t.Fatal("stale opened connection leaked")
	}
	h.send(workspaceFrame{generation: oldGeneration, err: errors.New("old stream failed")})
	h.send(workspaceInputDone{generation: oldGeneration, err: errors.New("old write failed")})
	h.send(sessionsMsg{generation: oldList, sessions: []session.Session{a, b}})
	h.send(activityReceipt{generation: h.m.activity.generation, epoch: h.m.activity.epoch, samples: []activitySample{{key: activityKey(a), ok: true}}})
	if len(h.m.sessions) != 1 || len(h.m.workspace.tabs) != 1 || h.m.workspace.conn != conn || h.m.workspace.err != nil {
		t.Fatal("late deleted source affected surviving workspace")
	}
	if _, ok := h.m.activity.entries[activityKey(a)]; ok {
		t.Fatal("late activity revived deleted source")
	}
}

func TestDeletingPendingSourcePreservesAnotherReminderAndAltN(t *testing.T) {
	h, _, db, a, b := deletionRealHarness(t)
	items := map[string]string{a.ID: strings.Repeat("a", 32), b.ID: strings.Repeat("b", 32)}
	for _, source := range []session.Session{a, b} {
		credential, err := session.NewAgentCredential(source.ID, source.RunID)
		if err != nil {
			t.Fatal(err)
		}
		if err = db.BindAgent(h.ctx, credential, source); err != nil {
			t.Fatal(err)
		}
		if _, err = db.ReportAttention(h.ctx, credential, session.AttentionEvent{ID: items[source.ID], Version: 1, Kind: "question", State: "pending", Title: "Controlled decision"}); err != nil {
			t.Fatal(err)
		}
	}
	h.run(h.m.loadSessions())
	h.until(func() bool { return len(h.m.attention.items) == 2 && !h.m.listBusy })
	h.send(tea.KeyPressMsg{Code: tea.KeyF6})
	h.m.cursor = 0
	h.send(tea.KeyPressMsg{Code: tea.KeyDelete})
	h.until(func() bool { return h.m.sessionDeletion != nil && h.m.sessionDeletion.review != nil })
	h.send(tea.KeyPressMsg{Code: 'y', Text: "y"})
	h.until(func() bool { return h.m.sessionDeletion == nil && h.m.workspace.conn != nil && !h.m.workspace.busy })
	h.send(AttentionActivate{ID: items[a.ID], Version: 1})
	if h.m.attention.busy {
		t.Fatal("old pet click opened deleted reminder")
	}
	h.send(tea.KeyPressMsg{Code: 'n', Mod: tea.ModAlt})
	h.until(func() bool { return !h.m.attention.busy && h.m.workspace.conn != nil && !h.m.workspace.busy })
	if len(h.m.attention.items) != 1 || h.m.attention.items[0].Source.ID != b.ID || h.m.attention.items[0].State != "pending" || h.m.workspace.tabs[h.m.workspace.active].session.ID != b.ID {
		t.Fatal("another reminder lost or wrong Alt+N target")
	}
}

func TestStopRemainsDistinctFromDeleteAndKeepsReadOnlyView(t *testing.T) {
	h, _, db, a, _ := deletionRealHarness(t)
	h.send(tea.KeyPressMsg{Code: tea.KeyF6})
	h.m.cursor = 0
	h.send(tea.KeyPressMsg{Code: 'd', Text: "d"})
	h.until(func() bool { return h.m.sessionStop != nil })
	h.send(tea.KeyPressMsg{Code: 'y', Text: "y"})
	h.until(func() bool { return h.m.sessionStop == nil && len(h.m.sessions) == 1 })
	if len(h.m.workspace.tabs) != 2 {
		t.Fatal("plain stop was silently changed into deletion")
	}
	h.send(tea.KeyPressMsg{Code: '1', Mod: tea.ModAlt})
	if h.m.workspace.tabs[h.m.workspace.active].session.ID != a.ID {
		t.Fatal("stopped read-only view contract changed")
	}
	records, err := db.History(h.ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	for _, record := range records {
		if record.Deleted {
			t.Fatal("stop wrote deletion tombstone")
		}
	}
}
