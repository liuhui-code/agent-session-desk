package ui

import (
	"context"
	"errors"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

type selectionQuoteIntent interface {
	SelectionRequestID() (uint64, bool)
	BorrowSelectionQuote(terminal.ViewTarget, uint64) (string, error)
	Complete(context.Context, terminal.EventDisposition) error
}
type selectionQuoteState struct {
	x, y                     int
	visible, busy, cancelled bool
	failed                   bool
	notice                   string
	target                   terminal.ViewTarget
	viewID                   uint64
	source                   session.Session
	conn                     terminal.Connection
	frame                    terminal.FrameIdentity
	requestID                uint64
	result                   chan selectionQuoteRequested
	intent                   selectionQuoteIntent
	forward                  func() tea.Cmd
}
type selectionQuoteRequested struct {
	quote     *selectionQuoteState
	requestID uint64
	err       error
}
type selectionQuoteExpired struct{ quote *selectionQuoteState }
type selectionQuoteRetired struct {
	generation uint64
	err        error
}

func (m *Model) selectionQuoteModal() bool {
	return m.workspace != nil && m.workspace.quote != nil && m.workspace.quote.visible
}
func (m *Model) selectionQuoteMenuBusy() bool {
	w := m.workspace
	return w.quote != nil && (w.quote.busy || !terminal.FrameSynchronized(w.conn, w.screen))
}
func (m *Model) selectionQuoteCurrent(q *selectionQuoteState) bool {
	w := m.workspace
	if w == nil || w.quote != q || w.conn != q.conn || w.busy || w.err != nil || w.transition != workspaceIdle || m.listErr != nil || w.active < 0 || w.active >= len(w.tabs) {
		return false
	}
	t := w.tabs[w.active]
	return q.target == w.target && t.viewID == q.viewID && t.live && t.session.TerminalState == session.TerminalAvailable && sameStopTarget(t.session, q.source)
}
func (m *Model) beginSelectionQuote(msg tea.MouseClickMsg) bool {
	w := m.workspace
	if msg.Button != tea.MouseRight || msg.Mod != 0 || w.conn == nil || !w.focused || w.busy || w.err != nil || w.transition != workspaceIdle || w.pending != 0 || w.active < 0 || w.active >= len(w.tabs) || w.copyPointer != nil || w.programPointer != nil || w.quote != nil || !w.screen.CopyMode || w.screen.Selection == nil || w.screen.CopyPrompt != nil {
		return false
	}
	c, ok := w.conn.(terminal.SelectionQuoteConnection)
	if !ok || !c.SelectionQuoteAvailable() {
		return false
	}
	g := m.workspaceGeometry()
	if msg.X < g.x || msg.X >= g.x+min(g.width, w.screen.Width) || msg.Y < g.y || msg.Y >= g.y+min(g.height, w.screen.Height) {
		return false
	}
	if quoteMenuGeometry(m.tokens, m.styles, m.width, m.height, msg.X, msg.Y, "").width == 0 {
		m.status = "Enlarge window before adding a selection"
		return true
	}
	frame, _ := w.screen.FrameIdentity()
	t := w.tabs[w.active]
	w.quote = &selectionQuoteState{x: msg.X, y: msg.Y, visible: true, target: w.target, viewID: t.viewID, source: t.session, conn: w.conn, frame: frame}
	return true
}
func (m *Model) cancelSelectionQuote() {
	q := m.workspace.quote
	if q == nil {
		return
	}
	q.visible, q.cancelled = false, true
	if !q.busy {
		m.workspace.quote = nil
	}
}
func (m *Model) requestSelectionQuote() tea.Cmd {
	w := m.workspace
	q := w.quote
	if q == nil || q.busy {
		return nil
	}
	if !m.selectionQuoteCurrent(q) || !w.screen.CopyMode || w.screen.Selection == nil || w.screen.CopyPrompt != nil {
		m.cancelSelectionQuote()
		m.status = "Selection changed; select again"
		return nil
	}
	if !terminal.FrameSynchronized(w.conn, w.screen) {
		return nil
	}
	// Opening the menu grants no input authority. Confirmation refers to the
	// currently displayed selection, with a fresh exact-frame native fence.
	q.frame, _ = w.screen.FrameIdentity()
	q.result = make(chan selectionQuoteRequested, 1)
	before := w.pending
	cmd := m.workspaceWrite(workspaceInput{kind: "selection-quote", selection: q})
	if w.pending == before {
		return cmd
	}
	q.busy = true
	ctx := w.ctx
	return tea.Batch(cmd, func() tea.Msg {
		select {
		case result := <-q.result:
			return result
		case <-ctx.Done():
			return selectionQuoteRequested{quote: q, err: ctx.Err()}
		}
	}, tea.Tick(5*time.Second, func(time.Time) tea.Msg { return selectionQuoteExpired{q} }))
}
func writeSelectionQuoteRequest(ctx context.Context, conn terminal.Connection, q *selectionQuoteState) error {
	c, ok := conn.(terminal.SelectionQuoteConnection)
	id := uint64(0)
	err := terminal.ErrInputNotSent
	if ok {
		id, err = c.RequestSelectionQuote(ctx, q.frame)
	}
	q.result <- selectionQuoteRequested{q, id, err}
	return err
}
func (m *Model) selectionQuoteEvent(msg tea.Msg) (tea.Cmd, bool) {
	w := m.workspace
	switch v := msg.(type) {
	case selectionQuoteRetired:
		if v.generation != w.generation {
			return nil, true
		}
		if v.err != nil {
			m.status = "Selection transfer ended without confirmation; not replayed"
			return nil, true
		}
		return m.resumeWorkspaceHostClipboard(), true
	case selectionQuoteRequested:
		q := v.quote
		if w.quote != q {
			return nil, true
		}
		q.requestID = v.requestID
		if v.err != nil || v.requestID == 0 {
			q.failed, q.cancelled, q.visible = true, true, false
			if errors.Is(v.err, terminal.ErrInputNotSent) || v.err == nil {
				w.quote = nil
				m.status = "Selection changed or unavailable; nothing added"
				if q.forward != nil {
					return q.forward(), true
				}
				return nil, true
			}
			// An uncertain command may still own a late yank. Keep the one
			// cancellation slot until the input failure revokes this connection.
			return nil, true
		}
		if q.intent != nil {
			return m.finishSelectionQuote(q), true
		}
		return nil, true
	case selectionQuoteExpired:
		if w.quote == v.quote && v.quote.busy {
			m.cancelSelectionQuote()
			m.status = "Selection transfer timed out; no automatic retry"
		}
		return nil, true
	}
	if !m.selectionQuoteModal() {
		return nil, false
	}
	q := w.quote
	switch v := msg.(type) {
	case tea.WindowSizeMsg:
		m.cancelSelectionQuote()
		return nil, false
	case tea.KeyPressMsg:
		switch v.String() {
		case "esc", "ctrl+c":
			m.cancelSelectionQuote()
		case "enter":
			return m.requestSelectionQuote(), true
		}
		return nil, true
	case tea.MouseClickMsg:
		g := quoteMenuGeometry(m.tokens, m.styles, m.width, m.height, q.x, q.y, q.notice)
		if v.Button == tea.MouseLeft && v.Mod == 0 && g.actionHit(v.X, v.Y) {
			return m.requestSelectionQuote(), true
		}
		m.cancelSelectionQuote()
		return nil, true
	case tea.PasteMsg, tea.KeyReleaseMsg, tea.MouseReleaseMsg, tea.MouseMotionMsg, tea.MouseWheelMsg:
		return nil, true
	}
	return nil, false
}
