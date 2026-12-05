package wirev2

import "unsafe"

// EventWindowBytes is prepaid within the original 8MiB, not an extra budget.
// It covers 64/256KiB accepted events, their decoded text, and one maximum
// in-progress/invalid event before the queue limit can be checked.
const EventWindowBytes = 1 << 20
const ProgressWindowBytes = 16 << 10
const eventWindowNeed = MaxPendingEventBytes*5/2 + MaxPendingEvents*(unsafe.Sizeof(ClipboardEvent{})+8) + 2*MaxAction + 2*MaxClipboardText + unsafe.Sizeof(assembly{}) + unsafe.Sizeof(OwnedMessage{}) + 4*unsafe.Sizeof(ViewLease{})

func (b *ViewBudget) retireParentLocked() *ViewLease {
	if !b.closed || b.used != 0 {
		return nil
	}
	parent := b.parent
	b.parent = nil
	return parent
}
func (b *ViewBudget) release(n uint64) {
	b.mu.Lock()
	b.used -= n
	parent := b.retireParentLocked()
	b.mu.Unlock()
	parent.Release()
}

func reserveWindow(parent *ViewBudget, bytes uint64) (*ViewBudget, error) {
	if parent == nil || bytes == 0 || bytes > MaxJSONBudget {
		return nil, eventError("budget-limit")
	}
	lease := parent.Reserve(bytes + uint64(unsafe.Sizeof(ViewBudget{})))
	if lease == nil {
		return nil, eventError("budget-limit")
	}
	return &ViewBudget{limit: bytes, parent: lease}, nil
}

// ReserveProgressWindow prepays the four fixed control-progress owners within
// the original parent budget. It creates no payload buffer, queue or worker.
func ReserveProgressWindow(parent *ViewBudget) (*ViewBudget, error) {
	return reserveWindow(parent, ProgressWindowBytes)
}

// ReserveEventWindow is called before subscribing or admitting a copy gesture. One
// persistent receiver class avoids accumulating a separate 1MiB hold for each
// cancelled gesture with older program events still retained. No data buffer
// or worker is allocated here. Close only after the original reader has ended.
func (d *OwnedDecoder) ReserveEventWindow() error {
	if d == nil || d.budget == nil {
		return eventError("owner-state")
	}
	if d.eventWindowClosed.Load() {
		return eventError("owner-state")
	}
	if d.eventWindow.Load() != nil {
		return nil
	}
	if eventWindowNeed > EventWindowBytes {
		return eventError("window-bound")
	}
	budget, e := reserveWindow(d.budget, EventWindowBytes)
	if e != nil {
		return e
	}
	if !d.eventWindow.CompareAndSwap(nil, budget) {
		budget.Close()
	}
	if d.eventWindowClosed.Load() {
		d.eventWindow.Load().Close()
		return eventError("owner-state")
	}
	return nil
}

// Clipboard decodes against the same pre-body budget as this raw owner.
// It does not grant origin, local Run, or host effect permission.
func (m *OwnedMessage) Clipboard(scope ViewScope) (*ClipboardEvent, error) {
	if m == nil || m.kind != Event || m.memory == nil {
		return nil, eventError("owner-state")
	}
	return DecodeClipboardEvent(m.data, scope, m.budget)
}
