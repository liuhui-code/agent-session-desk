package ui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"time"
)

type hostZoomState struct {
	adjust  func(context.Context, int) error
	busy    bool
	pending int
}
type hostZoomDone struct{ err error }

func (m *Model) hostZoomEvent(msg tea.Msg) (tea.Cmd, bool) {
	if done, ok := msg.(hostZoomDone); ok {
		m.hostZoom.busy = false
		if done.err != nil {
			m.hostZoom.pending = 0
			m.status = "Font zoom failed; host settings unchanged or outcome unconfirmed"
			return nil, true
		}
		return m.startHostZoom(), true
	}
	wheel, ok := msg.(tea.MouseWheelMsg)
	if !ok || wheel.Mod & ^(tea.ModCapsLock|tea.ModNumLock|tea.ModScrollLock) != tea.ModCtrl {
		return nil, false
	}
	delta := 0
	switch wheel.Button {
	case tea.MouseWheelUp:
		delta = 1
	case tea.MouseWheelDown:
		delta = -1
	default:
		return nil, false
	}
	if m.hostZoom.adjust == nil {
		m.status = "Font zoom unavailable for this host; use its font controls"
		return nil, true
	}
	m.hostZoom.pending = max(-32, min(32, m.hostZoom.pending+delta))
	return m.startHostZoom(), true
}
func (m *Model) startHostZoom() tea.Cmd {
	z := &m.hostZoom
	if z.busy || z.pending == 0 {
		return nil
	}
	delta, adjust := z.pending, z.adjust
	z.pending = 0
	z.busy = true
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(m.ctx, 2*time.Second)
		defer cancel()
		return hostZoomDone{adjust(ctx, delta)}
	}
}
