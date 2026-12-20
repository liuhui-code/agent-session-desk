package ui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"fmt"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

type warmTestConnection struct{ *targetAwareConnection }

func (*warmTestConnection) RetainOnTabSwitch() bool { return true }

type warmTestService struct{ *workspaceFixture }

func (s *warmTestService) OpenTerminal(ctx context.Context, v session.Session, width, height int) (terminal.Connection, error) {
	c, err := s.workspaceFixture.OpenTerminal(ctx, v, width, height)
	if err != nil {
		return nil, err
	}
	return &warmTestConnection{&targetAwareConnection{Connection: c}}, nil
}

func warmRetentionRows() []session.Session {
	rows := sampleSessions()
	for i := 2; i < 12; i++ {
		s := rows[0]
		s.ID = fmt.Sprint(i)
		s.RunID = fmt.Sprint("run-", i)
		rows = append(rows, s)
	}
	return rows
}

func TestWorkspaceWarmRetentionEvictsAndClosesExactOwners(t *testing.T) {
	rows := warmRetentionRows()
	f := &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return rows, nil }}}
	h := newWorkspaceHarness(t, &warmTestService{f})
	h.until(func() bool { return h.m.workspace.conn != nil })
	for i := 1; i < 12; i++ {
		h.run(h.m.activateWorkspaceNow(i))
		h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy })
		if len(h.m.workspace.warm) != min(i, 10) {
			t.Fatal("wrong retained count", i, len(h.m.workspace.warm))
		}
	}
	f.mu.Lock()
	first := f.streams["first"]
	second := f.streams["second"]
	f.mu.Unlock()
	select {
	case <-first.closed:
	default:
		t.Fatal("LRU client was not closed")
	}
	select {
	case <-second.closed:
		t.Fatal("non-LRU client was closed")
	default:
	}
	h.run(h.m.activateWorkspaceNow(1))
	if h.m.workspace.busy || h.m.workspace.conn == nil {
		t.Fatal("tenth retained client was evicted before transfer")
	}
	h.m.forgetDeletedSessions([]string{"second", "11"})
	select {
	case <-second.closed:
	default:
		t.Fatal("deleted active client remained live")
	}
	f.mu.Lock()
	last := f.streams["11"]
	f.mu.Unlock()
	select {
	case <-last.closed:
	default:
		t.Fatal("deleted background client remained live")
	}
	h.m.Close()
	f.mu.Lock()
	defer f.mu.Unlock()
	for id, stream := range f.streams {
		select {
		case <-stream.closed:
		default:
			t.Fatal("quit leaked client", id)
		}
	}
}

func TestWorkspaceWarmEvictionLeavesReadOnlyScreenForReturn(t *testing.T) {
	rows := warmRetentionRows()
	f := &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return rows, nil }}}
	h := newWorkspaceHarness(t, &warmTestService{f})
	h.until(func() bool { return h.m.workspace.conn != nil })
	for i := 1; i < len(rows); i++ {
		h.send(tea.KeyPressMsg{Code: 'j', Mod: tea.ModAlt})
		h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy })
	}
	h.send(tea.KeyPressMsg{Code: 'j', Mod: tea.ModAlt})
	view := h.m.View()
	if !strings.Contains(view.Content, "shell marker first") || strings.Contains(view.Content, "shell marker 11") || strings.Contains(view.Content, "Connecting to the original terminal") {
		t.Fatal("connection eviction discarded the returning view's own screen")
	}
	if view.Cursor != nil || h.m.workspace.conn != nil || !strings.Contains(view.Content, "Read-only last observed screen") {
		t.Fatal("evicted connection returned with live input authority")
	}
}

func TestWorkspaceWarmInactiveClose(t *testing.T) {
	h, f := newWarmHarness(t)
	h.run(h.m.activateWorkspaceNow(1))
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy })
	f.mu.Lock()
	first := f.streams["first"]
	f.mu.Unlock()
	h.run(h.m.closeWorkspaceView(0))
	if len(h.m.workspace.warm) != 0 {
		t.Fatal("closed view retained client")
	}
	select {
	case <-first.closed:
	default:
		t.Fatal("closed view left original client open")
	}
}

func TestWorkspaceWarmBackgroundFailureOnlyClosesItsOwnClient(t *testing.T) {
	h, f := newWarmHarness(t)
	h.run(h.m.activateWorkspaceNow(1))
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy })
	active := h.m.workspace.conn
	f.mu.Lock()
	first := f.streams["first"]
	f.mu.Unlock()
	_ = first.Close()
	h.until(func() bool { return len(h.m.workspace.warm) == 0 })
	if h.m.workspace.conn != active || h.m.workspace.err != nil {
		t.Fatal("background failure disconnected foreground")
	}
	h.send(tea.KeyPressMsg{Code: 'k', Mod: tea.ModAlt})
	view := h.m.View()
	if !strings.Contains(view.Content, "shell marker first") || strings.Contains(view.Content, "shell marker second") || strings.Contains(view.Content, "Connecting to the original terminal") {
		t.Fatal("reconnecting after a background failure should show only the target's last screen")
	}
	if view.Cursor != nil || h.m.workspace.conn != nil || !strings.Contains(view.Content, "Read-only last observed screen") {
		t.Fatal("last screen acquired live authority while its background client reconnects")
	}
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy })
	f.mu.Lock()
	opens := len(f.opened)
	f.mu.Unlock()
	if opens != 3 {
		t.Fatal("failed background view did not reconnect once", opens)
	}
}

func TestWorkspaceWarmReturnIgnoresOldInputReceipt(t *testing.T) {
	h, _ := newWarmHarness(t)
	old := h.m.workspace.generation
	h.run(h.m.activateWorkspaceNow(1))
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy })
	h.run(h.m.activateWorkspaceNow(0))
	h.m.workspace.pending = 1
	h.send(workspaceInputDone{generation: old, err: fmt.Errorf("late old input")})
	if h.m.workspace.pending != 1 || h.m.workspace.err != nil {
		t.Fatal("old activation receipt affected current input")
	}
	h.m.workspace.pending = 0
}

func TestWorkspaceWarmV2ActualWireReusesBindingAndReleasesBudget(t *testing.T) {
	s := &uiV2Service{workspaceFixture: &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}}, t: t, budgets: make(map[string]*wirev2.ViewBudget)}
	h := newWorkspaceHarness(t, s)
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy })
	first := h.m.workspace.conn
	h.run(h.m.activateWorkspaceNow(1))
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy })
	h.run(h.m.activateWorkspaceNow(0))
	if first != h.m.workspace.conn || h.m.workspace.busy {
		t.Fatal("wire connection reopened")
	}
	h.send(tea.PasteMsg{Content: "warm-original"})
	h.until(func() bool { return h.m.workspace.pending == 0 })
	s.mu.Lock()
	seen := append([]uiV2Input(nil), s.seen...)
	s.mu.Unlock()
	if h.m.workspace.err != nil || len(seen) != 1 || seen[0] != (uiV2Input{"first-run", "paste", "warm-original"}) {
		t.Fatal("retained binding input mismatch", seen, h.m.workspace.err)
	}
	h.m.Close()
	h.until(func() bool {
		s.mu.Lock()
		defer s.mu.Unlock()
		for _, b := range s.budgets {
			if b.Used() != 0 {
				return false
			}
		}
		return true
	})
}

func TestWorkspaceWarmCancelledClipboardReaderCanResumeOnReturn(t *testing.T) {
	gate, started := make(chan struct{}), make(chan struct{}, 2)
	var once sync.Once
	defer once.Do(func() { close(gate) })
	s := &uiV2Service{subscribeGate: gate, subscribeStarted: started, subscribeOnly: true, workspaceFixture: &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}}, t: t, budgets: make(map[string]*wirev2.ViewBudget)}
	h := newWorkspaceHarness(t, s)
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy })
	h.m.ObserveHostOutput(io.Discard)
	h.run(h.m.readWorkspaceClipboard())
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("subscription did not reach wire")
	}
	original := h.m.workspace.conn
	h.run(h.m.activateWorkspace(1))
	h.until(func() bool { return h.m.workspace.active == 1 && h.m.workspace.conn != nil && !h.m.workspace.busy })
	once.Do(func() { close(gate) })
	h.run(h.m.activateWorkspace(0))
	h.until(func() bool {
		return h.m.workspace.active == 0 && h.m.workspace.clipboardReading && h.m.workspace.clipboardGeneration == h.m.workspace.generation
	})
	if h.m.workspace.conn != original || h.m.workspace.err != nil {
		t.Fatal("clipboard cancellation broke retained connection", h.m.workspace.err)
	}
	h.m.Close()
	h.until(func() bool {
		s.mu.Lock()
		defer s.mu.Unlock()
		for _, b := range s.budgets {
			if b.Used() != 0 {
				return false
			}
		}
		return true
	})
}

func TestWorkspaceWarmLateClipboardIntentRetiresBeforeReaderRestarts(t *testing.T) {
	s := &uiV2Service{clipboard: true, workspaceFixture: &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}}, t: t, budgets: make(map[string]*wirev2.ViewBudget)}
	h := newWorkspaceHarness(t, s)
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy })
	h.m.ObserveHostOutput(io.Discard)
	msg := h.m.readWorkspaceClipboard()()
	original := h.m.workspace.conn
	h.run(h.m.activateWorkspace(1))
	h.until(func() bool { return h.m.workspace.active == 1 && h.m.workspace.conn != nil && !h.m.workspace.busy })
	h.run(h.m.activateWorkspace(0))
	h.until(func() bool { return h.m.workspace.active == 0 && !h.m.workspace.busy })
	oldReader := h.m.workspace.clipboardGeneration
	_, completion := h.m.Update(msg)
	if h.m.workspace.clipboardGeneration != oldReader {
		t.Fatal("replacement reader started before old intent completion")
	}
	h.run(completion)
	h.until(func() bool {
		return h.m.workspace.clipboardGeneration == h.m.workspace.generation && h.m.workspace.clipboardReading
	})
	if h.m.workspace.conn != original || h.m.clipboard.inflight != nil {
		t.Fatal("late intent reached host or broke retained connection")
	}

}

func newWarmHarness(t *testing.T) (*workspaceHarness, *workspaceFixture) {
	f := &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}}
	h := newWorkspaceHarness(t, &warmTestService{f})
	h.until(func() bool { return h.m.workspace.conn != nil })
	return h, f
}
func TestWorkspaceWarmSwitchKeepsConnectionAndBackgroundScreen(t *testing.T) {
	h, f := newWarmHarness(t)
	first := h.m.workspace.conn
	generation := h.m.workspace.generation
	h.run(h.m.activateWorkspaceNow(1))
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy })
	f.mu.Lock()
	stream := f.streams["first"]
	f.mu.Unlock()
	select {
	case <-stream.closed:
		t.Fatal("switch closed retained client")
	default:
	}
	stream.frames <- terminal.Screen{Width: 80, Height: 24, Rows: []terminal.Row{{Runs: []terminal.Run{{Text: "new background output"}}}}}
	// A background frame must be consumed without replacing the active view.
	h.until(func() bool { return h.m.workspace.warm[0].screen.RowAt(0).RunAt(0).Text == "new background output" })
	if strings.Contains(h.m.View().Content, "new background output") {
		t.Fatal("background output replaced active view")
	}
	h.run(h.m.activateWorkspaceNow(0))
	if h.m.workspace.conn != first || h.m.workspace.busy || !strings.Contains(h.m.View().Content, "new background output") {
		t.Fatal("return did not immediately reuse live connection and latest screen")
	}
	if h.m.workspace.generation == generation {
		t.Fatal("activation reused UI authority")
	}
	f.mu.Lock()
	opens := len(f.opened)
	f.mu.Unlock()
	if opens != 2 {
		t.Fatal("return reopened terminal", opens)
	}
	h.m.Close()
	select {
	case <-stream.closed:
	default:
		t.Fatal("quit leaked retained client")
	}
}
