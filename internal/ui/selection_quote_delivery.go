package ui

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

// The ordinary host clipboard reader remains the sole event reader. Hold at
// most its one native intent until the input result identifies our own yank;
// unrelated yanks keep the existing host route, regardless of wire ordering.
func (m *Model) interceptSelectionQuote(i selectionQuoteIntent, forward func() tea.Cmd) (tea.Cmd, bool) {
	q := m.workspace.quote
	if q == nil || !q.busy {
		return nil, false
	}
	id, ok := i.SelectionRequestID()
	if !ok {
		return nil, false
	}
	if q.requestID != 0 && id != q.requestID {
		return nil, false
	}
	q.intent, q.forward = i, forward
	if q.requestID == 0 && !q.failed {
		return nil, true
	}
	return m.finishSelectionQuote(q), true
}
func (m *Model) finishSelectionQuote(q *selectionQuoteState) tea.Cmd {
	i, forward := q.intent, q.forward
	q.intent, q.forward = nil, nil
	id, ok := i.SelectionRequestID()
	if !q.failed && (!ok || id != q.requestID) {
		if forward != nil {
			return forward()
		}
		return nil
	}
	retire := func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		return selectionQuoteRetired{q.target.Generation, i.Complete(ctx, terminal.EventRejected)}
	}
	m.workspace.quote = nil
	if q.cancelled || !m.selectionQuoteTargetCurrent(q) {
		return retire
	}
	text, e := i.BorrowSelectionQuote(q.target, q.requestID)
	if e != nil {
		m.status = "Selection source changed; nothing added"
		return retire
	}
	payload, e := formatSelectionQuote(text)
	if e != nil {
		m.status = "Selection is empty, too large or contains unsupported controls; nothing added"
		return retire
	}
	before := m.workspace.pending
	cmd := m.workspaceWrite(workspaceInput{kind: "paste", text: payload})
	if m.workspace.pending > before {
		m.status = "Selection paste queued; no Enter added"
	}
	return tea.Batch(cmd, retire)
}

// This final check deliberately does not require the old selection frame: the
// native copy request invalidated it. Paste still crosses a fresh Apply/ACK and
// CopyExit fence on this exact connection; no reconnect or old-input replay.
func (m *Model) selectionQuoteTargetCurrent(q *selectionQuoteState) bool {
	w := m.workspace
	if w.conn != q.conn || w.target != q.target || w.busy || w.err != nil || w.transition != workspaceIdle || m.listErr != nil || w.active < 0 || w.active >= len(w.tabs) {
		return false
	}
	t := w.tabs[w.active]
	return t.live && t.viewID == q.viewID && sameStopTarget(t.session, q.source) && t.session.TerminalState == q.source.TerminalState
}

func selectionQuoteSuccessNotice(status string) bool {
	return status == "Selection paste queued; no Enter added"
}
