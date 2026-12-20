package ui

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

// One immutable rendered view, shared with the renderer, never a second history.
// Only whitelisted events with unchanged visible state may reuse it. All other
// updates invalidate conservatively, including every terminal frame and mode.
type workspacePresentation struct {
	view         tea.View
	stamp        presentationStamp
	valid, reuse bool
	cost         time.Duration
}

type presentationStamp struct {
	workspace                  *workspaceState
	width, height, cursor, top int
	active                     int
	generation                 uint64
	focused, failed            bool
	synchronizing              bool
	closed                     bool
	status                     string
	geometry                   workspaceGeometry
	split                      workspaceSplit
	documentUnderline          documentRange
}

func (m *Model) presentationStamp() (presentationStamp, bool) {
	if m.profiles.dialog != nil {
		return presentationStamp{}, false
	}
	w := m.workspace
	if w == nil || m.selectionQuoteModal() || m.snippets.dialog != nil || m.recoveryUI.center != nil || m.diagnostic.open || m.releaseUI.open || m.attention.center != nil || m.attaching || m.history.open || m.help || m.launch != nil || m.densitySettings != nil || m.search != nil || m.rename != nil || m.groupDialog != nil || m.groupRemoval != nil || m.sessionStop != nil || m.sessionDeletion != nil {
		return presentationStamp{}, false
	}
	return presentationStamp{workspace: w, width: m.width, height: m.height, cursor: m.cursor, top: m.viewOffset, active: w.active, generation: w.generation, focused: w.focused, synchronizing: terminal.SynchronizationPending(w.conn), failed: w.err != nil, closed: m.closed, status: m.status, geometry: m.workspaceGeometry(), split: w.split, documentUnderline: m.documentUnderline()}, true
}

func (m *Model) beginPresentation(msg tea.Msg) (presentationStamp, bool) {
	p := &m.presentation
	p.reuse = false
	switch msg.(type) {
	case tea.MouseMotionMsg, workspaceInputDone, workspaceProgramHoverDone:
		if stamp, ok := m.presentationStamp(); ok {
			if stamp != p.stamp {
				p.valid = false
			}
			return stamp, true
		}
	}
	p.valid = false
	return presentationStamp{}, false
}

func (m *Model) endPresentation(before presentationStamp, track bool) {
	if !track {
		return
	}
	after, ok := m.presentationStamp()
	if ok && before == after {
		m.presentation.reuse = m.presentation.valid
	} else {
		m.presentation.valid = false
	}
}

func clonePresentation(view tea.View) tea.View {
	if view.Cursor != nil {
		cursor := *view.Cursor
		view.Cursor = &cursor
	}
	return view
}

func (m *Model) View() tea.View {
	p := &m.presentation
	if p.reuse && p.valid {
		// A permit is for exactly the View following this Update. Direct View
		// calls still reflect state, including existing component-test setters.
		p.reuse = false
		return clonePresentation(p.view)
	}
	start := time.Now()
	view := m.view()
	p.cost = time.Since(start)
	p.view, p.valid = clonePresentation(view), true
	p.stamp, _ = m.presentationStamp()
	return view
}

// A scheduling budget, not a style token or a latency promise. Leave at least
// one renderer interval beyond the previous View cost before accepting another
// replaceable full snapshot. One existing read command waits; input FIFO and
// the validating stream reader keep running. Never apply this to stream bytes.
func presentationRead(ctx context.Context, conn terminal.Connection, generation uint64, cost time.Duration) tea.Cmd {
	delay := time.Second/60 + min(max(cost, 0), 100*time.Millisecond)
	return func() tea.Msg {
		timer := time.NewTimer(delay)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return workspaceFrame{generation: generation, err: ctx.Err()}
		case <-timer.C:
		}
		if err := ctx.Err(); err != nil {
			return workspaceFrame{generation: generation, err: err}
		}
		screen, err := conn.Next(ctx)
		if ctx.Err() != nil {
			screen.Release()
			return workspaceFrame{generation: generation, err: ctx.Err()}
		}
		return workspaceFrame{generation, screen, err}
	}
}
