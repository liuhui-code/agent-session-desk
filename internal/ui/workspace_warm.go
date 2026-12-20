package ui

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

// Only adapters with a validating, persistent stream opt in. Legacy polling
// clients keep their existing reconnect lifecycle.
type retainedWorkspaceConnection interface{ RetainOnTabSwitch() bool }

type workspaceWarm struct {
	source                     session.Session
	conn                       terminal.Connection
	ctx                        context.Context
	cancel                     context.CancelFunc
	target                     terminal.ViewTarget
	screen                     terminal.Screen
	delivery                   *workspaceDelivery
	inputs                     chan workspaceInput
	readBusy, clipboardReading bool
	clipboardGeneration        uint64
}

func (v *workspaceWarm) close() {
	revokeWorkspaceTarget(v.conn)
	if v.cancel != nil {
		v.cancel()
	}
	if v.delivery != nil {
		v.delivery.close()
	}
	if v.conn != nil {
		_ = v.conn.Close()
	}
	v.screen.Release()
}

func (w *workspaceState) closeWarm(keepScreens bool) {
	// Remember the newest clients last so they stay at the head of the cache.
	for i := len(w.warm) - 1; i >= 0; i-- {
		v := w.warm[i]
		if keepScreens {
			w.rememberSnapshot(v.source, v.screen)
		}
		v.close()
	}
	w.warm = nil
}

func (w *workspaceState) pruneWarm() {
	for i := len(w.warm) - 1; i >= 0; i-- {
		v := w.warm[i]
		for _, tab := range w.tabs {
			if sameRun(tab.session, v.source) && tab.live && !v.matches(tab) {
				w.dropWarm(activityKey(v.source))
				break
			}
		}
	}
}

func (v *workspaceWarm) matches(tab workspaceTab) bool {
	return v.conn != nil && v.ctx.Err() == nil && tab.live && tab.session.PaneExit == nil &&
		activityKey(tab.session) == activityKey(v.source) &&
		(tab.session.TerminalState == session.TerminalAvailable || tab.session.TerminalState == session.TerminalUnknown)
}

func (w *workspaceState) hasOriginalClient(index int) bool {
	tab := w.tabs[index]
	if index == w.active && w.conn != nil && w.err == nil && activityKey(tab.session) == activityKey(w.streamSource) {
		return true
	}
	for _, v := range w.warm {
		if v.matches(tab) {
			return true
		}
	}
	return false
}

func (w *workspaceState) dropWarm(key string) {
	for i := len(w.warm) - 1; i >= 0; i-- {
		if activityKey(w.warm[i].source) == key {
			w.warm[i].close()
			w.warm = append(w.warm[:i], w.warm[i+1:]...)
		}
	}
}

func (w *workspaceState) takeWarm(index int) *workspaceWarm {
	if index < 0 || index >= len(w.tabs) {
		return nil
	}
	tab := w.tabs[index]
	key := activityKey(tab.session)
	for i, v := range w.warm {
		if activityKey(v.source) != key {
			continue
		}
		w.warm = append(w.warm[:i], w.warm[i+1:]...)
		if !v.matches(tab) {
			v.close()
			return nil
		}
		return v
	}
	return nil
}

func (m *Model) parkWorkspace() bool {
	w := m.workspace
	c, ok := w.conn.(retainedWorkspaceConnection)
	if !ok || !c.RetainOnTabSwitch() || w.busy || w.err != nil || w.pending != 0 || w.quote != nil || w.programPointer != nil || w.copyPointer != nil || w.pendingHost != nil || w.pendingClipboard != nil || w.visibleCopy != nil || m.clipboard.inflight != nil {
		return false
	}
	v := &workspaceWarm{source: w.streamSource, conn: w.conn, ctx: w.ctx, cancel: w.cancel, target: w.target, screen: w.screen, delivery: w.delivery, inputs: w.inputs, readBusy: w.readBusy, clipboardReading: w.clipboardReading, clipboardGeneration: w.clipboardGeneration}
	w.dropWarm(activityKey(v.source))
	w.conn, w.cancel, w.delivery = nil, nil, nil
	w.screen = terminal.Screen{}
	w.disconnect() // retire UI authority without closing the transferred owners
	w.warm = append([]*workspaceWarm{v}, w.warm...)
	for len(w.warm) > workspaceSnapshotLimit {
		last := len(w.warm) - 1
		evicted := w.warm[last]
		w.rememberSnapshot(evicted.source, evicted.screen)
		evicted.close()
		w.warm = w.warm[:last]
	}
	return true
}

func (m *Model) restoreWorkspace(v *workspaceWarm) tea.Cmd {
	w := m.workspace
	w.conn, w.ctx, w.cancel, w.target = v.conn, v.ctx, v.cancel, v.target
	w.streamSource, w.delivery, w.readBusy, w.inputs = v.source, v.delivery, v.readBusy, v.inputs
	w.clipboardReading, w.clipboardGeneration = v.clipboardReading, v.clipboardGeneration
	w.replaceScreen(v.screen)
	w.err, w.busy, w.transition = nil, false, workspaceIdle
	m.activity.layoutKey = ""
	m.rememberWorkspace()
	commands := []tea.Cmd{m.activityTick(), m.readWorkspaceClipboard()}
	if !w.readBusy {
		commands = append(commands, m.readWorkspace())
	}
	g := m.workspaceGeometry()
	if g.width != v.screen.Width || g.height != v.screen.Height {
		commands = append(commands, m.workspaceSize())
	}
	buffered := w.buffered
	w.buffered = nil
	for _, action := range buffered {
		cmd, _ := m.enqueueWorkspaceInput(action)
		commands = append(commands, cmd)
	}
	return tea.Batch(commands...)
}

func readWarmWorkspace(v *workspaceWarm) tea.Cmd {
	v.readBusy = true
	slot := new(workspaceDelivery)
	v.delivery = slot
	ctx, conn, generation := v.ctx, v.conn, v.target.Generation
	return func() tea.Msg {
		timer := time.NewTimer(250 * time.Millisecond)
		defer timer.Stop()
		var screen terminal.Screen
		var err error
		select {
		case <-ctx.Done():
			err = ctx.Err()
		case <-timer.C:
			screen, err = conn.Next(ctx)
		}
		slot.publish(workspaceFrame{generation, screen, err})
		return workspaceDeliveredFrame{slot}
	}
}

// Route frames by the immutable connection identity; UI input/gesture receipts
// continue to use the fresh activation generation and cannot revive on return.
func (m *Model) warmWorkspaceEvent(msg tea.Msg) (tea.Msg, tea.Cmd, bool) {
	w := m.workspace
	if w == nil {
		return msg, nil, false
	}
	if cmd, handled := m.warmClipboardEvent(msg); handled {
		return nil, cmd, true
	}
	frame, ok := msg.(workspaceFrame)
	if !ok {
		return msg, nil, false
	}
	if w.conn != nil && frame.generation == w.target.Generation {
		frame.generation = w.generation
		return frame, nil, false
	}
	for i, v := range w.warm {
		if frame.generation != v.target.Generation {
			continue
		}
		err := frame.err
		if err == nil {
			err = applyWorkspaceScreen(v.conn, frame.screen, v.target)
		}
		if err != nil {
			frame.screen.Release()
			w.rememberSnapshot(v.source, v.screen)
			v.close()
			w.warm = append(w.warm[:i], w.warm[i+1:]...)
			return nil, nil, true
		}
		v.screen.Release()
		v.screen = frame.screen
		m.observeForwardedAttention(v.source, v.conn, v.screen)
		return nil, readWarmWorkspace(v), true
	}
	return msg, nil, false
}

// A cancelled old clipboard reader must retire before its replacement starts.
// Any intent returned across a switch is rejected, never replayed on return.
func (m *Model) warmClipboardEvent(msg tea.Msg) (tea.Cmd, bool) {
	var generation uint64
	var intent *terminal.HostClipboardIntent
	switch event := msg.(type) {
	case workspaceHostClipboard:
		generation, intent = event.generation, event.intent
	case workspaceClipboard:
		generation = event.generation
	default:
		return nil, false
	}
	w := m.workspace
	if generation == w.generation {
		return nil, false
	}
	var restart tea.Cmd
	tracked := false
	if w.conn != nil && w.clipboardReading && generation == w.clipboardGeneration {
		tracked = true
		w.clipboardReading = intent != nil
		if intent == nil {
			restart = m.readWorkspaceClipboard()
		}
	} else {
		for _, v := range w.warm {
			if v.clipboardReading && generation == v.clipboardGeneration {
				tracked = true
				v.clipboardReading = intent != nil
				break
			}
		}
	}
	if intent == nil {
		return restart, true
	}
	return tea.Batch(restart, func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = intent.Complete(ctx, terminal.EventRejected)
		if tracked {
			return workspaceHostClipboard{generation: generation}
		}
		return nil
	}), true
}
