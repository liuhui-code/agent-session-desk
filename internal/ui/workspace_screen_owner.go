package ui

import "github.com/liuhui-code/agent-session-desk/internal/terminal"

// Both arguments are owning values. Borrowed screens must first Retain.
func (w *workspaceState) replaceScreen(s terminal.Screen) {
	w.screen.Release()
	w.screen = s
	w.observeCursorFrame()
}
func discardWorkspaceOpened(msg workspaceOpened) {
	msg.screen.Release()
	if msg.conn != nil {
		_ = msg.conn.Close()
	}
}

func bindWorkspaceTarget(conn terminal.Connection, target terminal.ViewTarget) error {
	if c, ok := conn.(terminal.ViewTargetConnection); ok {
		return c.BindViewTarget(target)
	}
	return nil
}
func applyWorkspaceScreen(conn terminal.Connection, s terminal.Screen, target terminal.ViewTarget) error {
	if c, ok := conn.(terminal.ViewTargetConnection); ok {
		return c.ApplyViewTarget(s, target)
	}
	return nil
}
func revokeWorkspaceTarget(conn terminal.Connection) {
	if c, ok := conn.(terminal.ViewTargetConnection); ok {
		c.RevokeViewTarget()
	}
}
