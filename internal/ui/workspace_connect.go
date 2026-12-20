package ui

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func (m *Model) connectWorkspace() tea.Cmd {
	if m.profiles.dialog != nil {
		return nil
	}
	w := m.workspace
	if len(w.tabs) == 0 || m.closed || m.selectionQuoteModal() || m.snippets.dialog != nil || m.recoveryUI.center != nil || m.diagnostic.open || m.releaseUI.open || m.attention.busy || m.attention.center != nil || m.attaching || m.history.open || m.help || m.launch != nil || m.densitySettings != nil || m.search != nil || m.rename != nil || m.groupDialog != nil || m.groupRemoval != nil || m.sessionStop != nil || m.sessionDeletion != nil {
		return nil
	}
	if !w.tabs[w.active].canConnect() {
		return nil
	}
	g := m.workspaceGeometry()
	if g.width < 1 || g.height < 1 {
		return nil
	}
	target := w.tabs[w.active].session
	w.disconnect()
	// A failed attempt may have already taken this Run's cached screen.
	cached := w.takeScreen(w.active)
	if activityKey(w.streamSource) == activityKey(target) && cacheableWorkspaceScreen(w.screen) {
		if current, ok := w.screen.RetainReadOnly(); ok {
			cached.Release()
			cached = current
		}
	}
	w.replaceScreen(cached)
	w.err = nil
	w.busy = true
	m.diagnostic.connectStart = time.Now()
	m.diagnostic.connectGeneration = w.generation
	m.pauseActivity()
	w.ctx, w.cancel = context.WithCancel(m.ctx)
	generation, ctx, service := w.generation, w.ctx, w.service
	w.target = terminal.ViewTarget{SessionID: string(target.ID), RunID: string(target.RunID), Generation: generation, DeletionGeneration: m.deletionEpoch}
	boundTarget := w.target
	w.streamSource = target
	slot := new(workspaceOpenDelivery)
	w.opening = slot
	return func() tea.Msg {
		conn, err := service.OpenTerminal(ctx, target, g.width, g.height)
		if err == nil && conn != nil {
			err = bindWorkspaceTarget(conn, boundTarget)
		}
		var screen terminal.Screen
		if err == nil && conn != nil {
			screen, err = conn.Next(ctx)
		}
		if err != nil && conn != nil {
			screen.Release()
			_ = conn.Close()
			conn = nil
		}
		if ctx.Err() != nil && conn != nil {
			screen.Release()
			_ = conn.Close()
			conn = nil
			err = ctx.Err()
		}
		slot.publish(workspaceOpened{screen: screen, generation: generation, conn: conn, err: err, width: g.width, height: g.height})
		return workspaceDeliveredOpen{slot}
	}
}
