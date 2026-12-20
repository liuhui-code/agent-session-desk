package terminal

import (
	"math"
	"sync"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

type screenOwner struct {
	frame  FrameIdentity
	live   bool
	mu     sync.Mutex
	refs   uint32
	view   *wirev2.DecodedView
	lease  *wirev2.ViewLease
	budget *wirev2.ViewBudget
}

// Retain creates one additional immutable Screen owner before a value copy is
// stored. Plain legacy screens need no explicit owner. Borrowing is not retain.
func (s Screen) Retain() bool {
	if s.owner == nil {
		return true
	}
	s.owner.mu.Lock()
	defer s.owner.mu.Unlock()
	if s.owner.refs == 0 || s.owner.refs == math.MaxUint32 {
		return false
	}
	s.owner.refs++
	return true
}

// RetainReadOnly keeps already-paid screen storage for display after its
// connection has ended. Only this value loses its live frame identity.
func (s Screen) RetainReadOnly() (Screen, bool) {
	if !s.Retain() {
		return Screen{}, false
	}
	s.readOnly = true
	return s, true
}

// Release retires this owning value. Do not use copies made without Retain.
func (s *Screen) Release() {
	if s == nil {
		return
	}
	o := s.owner
	*s = Screen{}
	if o == nil {
		return
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.refs == 0 {
		return
	}
	o.refs--
	if o.refs == 0 {
		if o.view != nil {
			o.view.Release()
		}
		o.lease.Release()
	}
}
