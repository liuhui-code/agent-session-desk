package pet

import (
	"sync"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/session"
)

type Activation struct {
	// The zero value requests only the existing workbench window. A nonempty
	// ID requests revalidation and navigation to that exact attention item.
	ID      string
	Version int64
}
type liveView = session.AttentionSnapshot

// Companion consumes the workbench's existing snapshots. It never queries a
// backend, resolves a request or sends terminal input. Native wakes coalesce.
type Companion struct {
	mu       sync.Mutex
	view     liveView
	wake     func()
	queued   bool
	activate func(Activation)
	last     string
}

func NewCompanion(activate func(Activation)) *Companion { return &Companion{activate: activate} }

func (c *Companion) Publish(view session.AttentionSnapshot) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.view = view.Clone()
	if !c.queued && c.wake != nil {
		c.queued = true
		c.wake() // internal nonblocking PostMessage; serialized with detach
	}
}

func (c *Companion) snapshot() liveView {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.queued = false
	return c.view.Clone()
}

func (c *Companion) setWake(wake func()) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.wake = wake
	c.queued = false
	if wake != nil {
		wake()
	}
}

func (c *Companion) Activate() bool {
	c.mu.Lock()
	if c.activate == nil {
		c.mu.Unlock()
		return false
	}
	var pending []session.AttentionItem
	for _, item := range c.view.Items {
		if c.view.CanNavigate(item, time.Now()) {
			pending = append(pending, item)
		}
	}
	if len(pending) == 0 {
		callback := c.activate
		c.mu.Unlock()
		callback(Activation{})
		return true
	}
	index := 0
	for i, item := range pending {
		if item.ID == c.last {
			index = (i + 1) % len(pending)
		}
	}
	for n := range pending {
		if i := (index + n) % len(pending); pending[i].ViewedAt == nil {
			index = i
			break
		}
	}
	item := pending[index]
	c.last = item.ID
	callback := c.activate
	c.mu.Unlock()
	callback(Activation{item.ID, item.Version})
	return true
}

func projectObservation(view session.AttentionSnapshot, now time.Time) Model {
	freshness := view.EffectiveFreshness(now)
	m := Model{Kind: Running, Uncertain: freshness != session.ObservationFresh, observedAt: view.ObservedAt, idleUntil: view.Activity.ValidUntil}
	items := view.Items
	for _, item := range items {
		if !item.ReminderDue(now) {
			continue
		}
		m.Count++
		m.Inferred = m.Inferred || item.Inferred
		if !view.TargetAvailable(item) {
			m.Uncertain = true
		}
		if item.Kind == "approval" {
			m.Kind = Approval
		} else if item.Kind == "question" && m.Kind != Approval {
			m.Kind = Question
		}
	}
	if m.Count == 0 {
		a := view.Activity
		if freshness == session.ObservationFresh && view.Stream.Health != session.StreamFailed && view.Stream.Health != session.StreamSynchronizing &&
			a.Total >= 0 && a.Idle == a.Total && (a.Total == 0 || now.Before(a.ValidUntil)) {
			m.Kind = Idle
		}
	}
	return m
}

// Update observation time without repainting unchanged captions or restarting
// the blink cycle. Native delivery still coalesces to one latest snapshot.
func (m *Model) acceptObservation(view session.AttentionSnapshot, now time.Time) bool {
	next := projectObservation(view, now)
	changed := next.Kind != m.Kind || next.Count != m.Count || next.Inferred != m.Inferred || next.Uncertain != m.Uncertain
	next.blink = m.blink
	if next.Kind == Running && m.Kind == Running {
		next.runPhase = m.runPhase
	}
	*m = next
	return changed
}
