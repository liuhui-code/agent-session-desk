package ui

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

type quoteTestIntent struct {
	mu        sync.Mutex
	id        uint64
	text      string
	target    terminal.ViewTarget
	borrowed  int
	completed []terminal.EventDisposition
}

func (i *quoteTestIntent) SelectionRequestID() (uint64, bool) { return i.id, i.id != 0 }
func (i *quoteTestIntent) BorrowSelectionQuote(t terminal.ViewTarget, id uint64) (string, error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if t != i.target || id != i.id {
		return "", errors.New("wrong selection source")
	}
	i.borrowed++
	return i.text, nil
}
func (i *quoteTestIntent) Complete(_ context.Context, d terminal.EventDisposition) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.completed = append(i.completed, d)
	return nil
}
func heldQuote(t *testing.T) (*workspaceHarness, *quoteWorkspaceFixture, *selectionQuoteState) {
	t.Helper()
	h, s := selectionQuoteHarness(t)
	g := h.m.workspaceGeometry()
	h.send(tea.MouseClickMsg{Button: tea.MouseRight, X: g.x + 2, Y: g.y})
	q := h.m.workspace.quote
	if q == nil {
		t.Fatal("quote menu missing")
	}
	q.busy = true
	return h, s, q
}
func quoteWrites(s *quoteWorkspaceFixture) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var all []string
	for _, c := range s.streams {
		c.mu.Lock()
		all = append(all, c.writes...)
		c.mu.Unlock()
	}
	return all
}
func TestSelectionQuoteCorrelatesEitherDeliveryOrderAndPastesOnlyOnce(t *testing.T) {
	for _, eventFirst := range []bool{true, false} {
		t.Run(map[bool]string{true: "event-first", false: "result-first"}[eventFirst], func(t *testing.T) {
			h, s, q := heldQuote(t)
			i := &quoteTestIntent{id: 7, text: "中文\nsecond", target: q.target}
			forwarded := false
			deliver := func() {
				cmd, ok := h.m.interceptSelectionQuote(i, func() tea.Cmd { forwarded = true; return nil })
				if !ok {
					t.Fatal("selection escaped interception")
				}
				h.run(cmd)
			}
			if eventFirst {
				deliver()
			}
			h.send(selectionQuoteRequested{quote: q, requestID: 7})
			if !eventFirst {
				deliver()
			}
			h.until(func() bool { return h.m.workspace.pending == 0 && len(quoteWrites(s)) > 0 })
			writes := quoteWrites(s)
			if len(writes) != 1 || writes[0] != "paste:> 中文\n> second\n\n" || forwarded {
				t.Fatal("quote escaped one paste", writes, forwarded)
			}
			h.until(func() bool { return i.completeCount() == 1 })
			if i.borrowed != 1 || i.completeCount() != 1 || i.completed[0] != terminal.EventRejected {
				t.Fatal("quote claimed host output or duplicated custody", i)
			}
			if h.m.workspace.quote != nil {
				t.Fatal("completed selection retained menu")
			}
		})
	}
}
func TestSelectionQuoteForeignYankKeepsOrdinaryRoute(t *testing.T) {
	h, s, q := heldQuote(t)
	foreign := &quoteTestIntent{id: 99, text: "foreign", target: q.target}
	forwarded := 0
	if cmd, ok := h.m.interceptSelectionQuote(foreign, func() tea.Cmd { forwarded++; return nil }); !ok || cmd != nil {
		t.Fatal("unresolved source was not held")
	}
	h.send(selectionQuoteRequested{quote: q, requestID: 7})
	if forwarded != 1 || foreign.borrowed != 0 || h.m.workspace.quote != q || len(quoteWrites(s)) != 0 {
		t.Fatal("foreign source quoted or original route lost")
	}
	own := &quoteTestIntent{id: 7, text: "own", target: q.target}
	cmd, ok := h.m.interceptSelectionQuote(own, nil)
	if !ok {
		t.Fatal("own source rejected")
	}
	h.run(cmd)
	h.until(func() bool { return h.m.workspace.pending == 0 && len(quoteWrites(s)) == 1 })
	if quoteWrites(s)[0] != "paste:> own\n\n" {
		t.Fatal("wrong selection pasted", quoteWrites(s))
	}
}
func TestSelectionQuoteCancelReplacementAndQueueRefusalNeverPaste(t *testing.T) {
	for _, kind := range []string{"cancel", "new-run", "queue-full", "control", "timeout", "discovery-unknown"} {
		t.Run(kind, func(t *testing.T) {
			h, s, q := heldQuote(t)
			q.requestID = 7
			i := &quoteTestIntent{id: 7, text: "public", target: q.target}
			switch kind {
			case "cancel":
				h.send(tea.KeyPressMsg{Code: tea.KeyEscape})
			case "new-run":
				h.m.workspace.tabs[h.m.workspace.active].session.RunID = "replacement"
			case "queue-full":
				h.m.workspace.inputs = make(chan workspaceInput, workspaceInputCapacity)
				for range workspaceInputCapacity {
					h.m.workspace.inputs <- workspaceInput{kind: "text", text: "blocked"}
				}
			case "control":
				i.text = "\x1b[31mwrong"
			case "timeout":
				h.send(selectionQuoteExpired{q})
			case "discovery-unknown":
				h.m.listErr = errors.New("unknown")
			}
			cmd, ok := h.m.interceptSelectionQuote(i, nil)
			if !ok {
				t.Fatal("late selected text escaped suppression")
			}
			h.run(cmd)
			h.until(func() bool { return i.completeCount() == 1 })
			if len(quoteWrites(s)) != 0 || i.completed[0] != terminal.EventRejected {
				t.Fatal("cancelled selection wrote input or host output", quoteWrites(s), i)
			}
		})
	}
}
func TestSelectionQuoteConfirmUsesWriterAndMouseMenuHit(t *testing.T) {
	h, s := selectionQuoteHarness(t)
	g := h.m.workspaceGeometry()
	h.send(tea.MouseClickMsg{Button: tea.MouseRight, X: g.x + 2, Y: g.y})
	q := h.m.workspace.quote
	if q == nil {
		t.Fatal("menu missing")
	}
	r := quoteMenuGeometry(h.m.tokens, h.m.styles, h.m.width, h.m.height, q.x, q.y, "")
	h.send(tea.MouseClickMsg{Button: tea.MouseLeft, X: r.actionX, Y: r.actionY})
	h.until(func() bool { return q.requestID == 7 })
	i := &quoteTestIntent{id: 7, text: "selected", target: q.target}
	cmd, ok := h.m.interceptSelectionQuote(i, nil)
	if !ok {
		t.Fatal("missing selection route")
	}
	h.run(cmd)
	h.until(func() bool { return h.m.workspace.pending == 0 && len(quoteWrites(s)) == 2 })
	writes := strings.Join(quoteWrites(s), ",")
	if writes != "selection-request,paste:> selected\n\n" {
		t.Fatal("menu click/Enter reached terminal or order changed", writes)
	}
}

func (i *quoteTestIntent) completeCount() int {
	i.mu.Lock()
	defer i.mu.Unlock()
	return len(i.completed)
}
