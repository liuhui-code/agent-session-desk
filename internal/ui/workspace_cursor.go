package ui

import "github.com/liuhui-code/agent-session-desk/internal/terminal"

// The viewport chooses which cursor role to render. Terminal state still owns
// coordinates and visibility; a connection is only a replaceable transport.
type workspaceCursorRole uint8

const (
	workspaceTerminalCursor workspaceCursorRole = iota
	workspaceCopyNavigationCursor
)

type workspaceCursorState struct {
	role             workspaceCursorRole
	sessionID, runID string
}

func (w *workspaceState) setCursorRole(role workspaceCursorRole) {
	if w.active < 0 || w.active >= len(w.tabs) {
		return
	}
	tab := &w.tabs[w.active]
	tab.cursor = workspaceCursorState{role: role, sessionID: tab.session.ID, runID: tab.session.RunID}
}
func (w *workspaceState) copyNavigationCursor() bool {
	if w.active < 0 || w.active >= len(w.tabs) {
		return false
	}
	tab := &w.tabs[w.active]
	return tab.cursor.role == workspaceCopyNavigationCursor && tab.cursor.sessionID == tab.session.ID && tab.cursor.runID == tab.session.RunID
}
func (w *workspaceState) observeCursorInput(action workspaceInput) {
	switch action.kind {
	case "scroll", "paste", "clipboard-paste", "copy-drag", "pointer":
		w.setCursorRole(workspaceTerminalCursor)
	case "copy-mode":
		w.setCursorRole(workspaceCopyNavigationCursor)
	case "key-event":
		if !w.screen.CopyMode {
			w.setCursorRole(workspaceTerminalCursor)
			return
		}
		switch action.key.Identity {
		case terminal.IdentityUp, terminal.IdentityDown, terminal.IdentityLeft, terminal.IdentityRight,
			terminal.IdentityHome, terminal.IdentityEnd, terminal.IdentityPageUp, terminal.IdentityPageDown:
			w.setCursorRole(workspaceCopyNavigationCursor)
		}
	}
}
func (w *workspaceState) observeCursorFrame() {
	// Cached/connecting frames cannot change a view's mode. Nor can a frame that
	// predates pending input or the connection's applied-state fence.
	if w.conn != nil && !w.busy && w.pending == 0 && w.screen.Width > 0 && !w.screen.CopyMode && terminal.FrameSynchronized(w.conn, w.screen) {
		w.setCursorRole(workspaceTerminalCursor)
	}
}
func (w *workspaceState) viewportCursor() terminal.Cursor {
	if w.screen.CopyMode && w.copyNavigationCursor() && w.screen.CopyCursor != nil {
		return *w.screen.CopyCursor
	}
	// No inference from the previous mouse event. A fresh history frame already
	// carries a hidden terminal cursor, including after switching or reopening.
	cursor := w.screen.Cursor
	cursor.Visible = cursor.Visible && !w.screen.CopyMode && w.screen.ScrollbackOffset == 0
	return cursor
}
