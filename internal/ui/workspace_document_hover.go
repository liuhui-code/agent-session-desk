package ui

import (
	"context"
	"strings"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

type documentHover struct {
	x, y           int
	pointed, ready bool
	hit            documentHit
	geometry       workspaceGeometry
	pending        *documentOpen
	resolving      documentHit
	view           documentHoverView
}

type documentHoverView struct {
	frame  terminal.FrameIdentity
	offset uint64
	copy   bool
}

func (w *workspaceState) currentDocumentHoverView() documentHoverView {
	frame, _ := w.screen.FrameIdentity()
	frame.Sequence = 0 // Preserve an unchanged link across ordinary frame updates.
	return documentHoverView{frame, w.screen.ScrollbackOffset, w.screen.CopyMode}
}

type documentHoverResolved documentResolved

func (h *documentHover) clear() {
	if h.pending != nil {
		h.pending.cancel()
	}
	h.hit = documentHit{}
	h.ready = false
}

func (m *Model) documentHoverAt(x, y int) tea.Cmd {
	w := m.workspace
	h := &w.documentHover
	hit, ok := m.workspaceDocumentAt(x, y)
	if !ok || hit.ref == "" || m.openDocument == nil {
		h.clear()
		return nil
	}
	geometry := m.workspaceGeometry()
	view := w.currentDocumentHoverView()
	if h.hit == hit && h.geometry == geometry && h.view == view {
		return nil
	}
	h.clear()
	hit.ref = strings.Clone(hit.ref)
	h.hit, h.geometry, h.view = hit, geometry, view
	return m.resolveDocumentHover()
}

func (m *Model) documentHoverMotion(msg tea.MouseMotionMsg) tea.Cmd {
	w := m.workspace
	h := &w.documentHover
	h.x, h.y, h.pointed = msg.X, msg.Y, msg.Button == tea.MouseNone
	if !h.pointed || !documentCtrl(msg.Mod) {
		h.clear()
		return nil
	}
	return m.documentHoverAt(msg.X, msg.Y)
}

func (m *Model) documentHoverKey(key tea.Key, press bool) tea.Cmd {
	h := &m.workspace.documentHover
	if key.Code == tea.KeyLeftCtrl || key.Code == tea.KeyRightCtrl {
		if press && h.pointed && documentCtrl(key.Mod|tea.ModCtrl) {
			return m.documentHoverAt(h.x, h.y)
		}
		h.clear()
	} else if press {
		h.clear()
	}
	return nil
}

func (m *Model) resolveDocumentHover() tea.Cmd {
	w := m.workspace
	h := &w.documentHover
	service, ok := m.service.(markdownService)
	if !ok || h.pending != nil || h.hit.ref == "" || w.ctx.Err() != nil {
		return nil
	}
	h.pending = w.newDocumentOpen()
	h.resolving = h.hit
	resolve := resolveDocument(service, h.pending, h.hit.ref)
	return func() tea.Msg { return documentHoverResolved(resolve().(documentResolved)) }
}

func (m *Model) finishDocumentHover(result documentHoverResolved) tea.Cmd {
	w := m.workspace
	h := &w.documentHover
	op := result.operation
	if op == nil || h.pending != op {
		return nil
	}
	h.pending = nil
	contextErr := op.ctx.Err()
	op.cancel()
	m.validateDocumentHover()
	if h.resolving != h.hit || contextErr == context.Canceled {
		return m.resolveDocumentHover()
	}
	h.ready = result.path != "" && result.err == nil && contextErr == nil && w.documentTargetCurrent(op)
	return nil
}

func (m *Model) validateDocumentHover() {
	w := m.workspace
	h := &w.documentHover
	if h.hit.ref == "" {
		return
	}
	hit, ok := m.workspaceDocumentAt(h.x, h.y)
	if !ok || h.hit != hit || h.geometry != m.workspaceGeometry() || h.view != w.currentDocumentHoverView() {
		h.clear()
	}
}

func (m *Model) documentUnderline() documentRange {
	w := m.workspace
	h := w.documentHover
	if h.ready && h.geometry == m.workspaceGeometry() && w.terminalInputFocused() && w.transition == workspaceIdle &&
		h.view == w.currentDocumentHoverView() && terminal.FrameSynchronized(w.conn, w.screen) {
		return h.hit.documentRange
	}
	return documentRange{}
}

func (m *Model) renderDocumentUnderline(content string) string {
	span := m.documentUnderline()
	if span.start >= span.end {
		return content
	}
	rows := strings.Split(content, "\n")
	if span.row >= len(rows) {
		return content
	}
	lines := uv.NewStyledString(rows[span.row]).Lines(ansi.GraphemeWidth)
	if len(lines) != 1 {
		return content
	}
	line := lines[0]
	column := 0
	for i := range line {
		cell := &line[i]
		if column >= span.start && column+cell.Width <= span.end {
			cell.Style.Underline = m.tokens.workspace.documentUnderline
		}
		column += cell.Width
	}
	rows[span.row] = ensureExactWidth(line.Render(), ansi.StringWidth(rows[span.row]))
	return strings.Join(rows, "\n")
}
