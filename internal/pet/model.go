// Package pet displays existing workbench attention items in a native Windows
// companion. The separate pet-demo command remains a visual diagnostic.
package pet

import (
	"fmt"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"time"
)

type Kind string

const (
	Idle     Kind = "idle"
	Running  Kind = "running"
	Approval Kind = "approval"
	Question Kind = "question"
	Unknown  Kind = "unknown"
	Sync     Kind = "sync"
)

type Model struct {
	Inferred   bool
	Uncertain  bool
	observedAt time.Time
	idleUntil  time.Time
	Kind       Kind
	Count      int
	blink      bool
	runPhase   uint8
	demo       bool
}

func New(kind Kind, count int) (Model, error) {
	if kind != Idle && kind != Approval && kind != Question && kind != Unknown {
		return Model{}, fmt.Errorf("demo state must be idle, approval, question or unknown")
	}
	if count < 1 || count > 99 {
		return Model{}, fmt.Errorf("demo count must be 1-99")
	}
	return Model{Kind: kind, Count: count, demo: true}, nil
}
func (m Model) Label() string {
	if m.demo {
		return "DEMO"
	}
	if m.Kind == Running {
		return "RUN"
	}
	if m.Kind == Unknown {
		return "LINK"
	}
	if m.Kind == Sync {
		return "SYNC"
	}
	if m.Count > 0 {
		if m.Inferred || m.Uncertain {
			return "WAIT?"
		}
		return "WAIT"
	}
	if m.Uncertain {
		return "FREE?"
	}
	return "FREE"
}

// Native paints/animation can age an observation even while Update is stalled.
// Hidden pets need no timer: activation checks the snapshot's age independently.
func (m *Model) Age(now time.Time) {
	if m.demo || m.observedAt.IsZero() {
		return
	}
	previous := m.Kind
	if now.Before(m.observedAt) || !now.Before(m.observedAt.Add(session.AttentionFreshFor)) {
		m.Uncertain = true
		if m.Count == 0 {
			m.Kind = Running
		}
	}
	if m.Kind == Idle && !m.idleUntil.IsZero() && !now.Before(m.idleUntil) {
		m.Kind = Running
	}
	if m.Kind != previous {
		m.runPhase = 0
	}
}
func (m Model) Cell() int {
	switch m.Kind {
	case Approval:
		return 2
	case Question:
		return 3
	case Idle:
		if m.blink {
			return 1
		}
	}
	return 0
}
func (m *Model) Tick() {
	m.blink = !m.blink
	if m.Kind == Running {
		m.runPhase = (m.runPhase + 1) % 4
	}
}
func (m *Model) Next() {
	if !m.demo {
		return
	}
	m.blink = false
	m.runPhase = 0
	switch m.Kind {
	case Idle:
		m.Kind = Approval
	case Approval:
		m.Kind = Question
	case Question:
		m.Kind = Unknown
	default:
		m.Kind = Idle
	}
}
