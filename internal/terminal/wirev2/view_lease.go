package wirev2

import (
	"sync"
	"unsafe"
)

// ViewLease pays for consumer projections retained alongside decoded views.
// It does not return credit or authorize an input. No finalizer is involved.
type ViewLease struct {
	once   sync.Once
	budget *ViewBudget
	charge uint64
}

func (b *ViewBudget) Reserve(bytes uint64) *ViewLease {
	if bytes > MaxJSONBudget {
		return nil
	}
	cost := bytes + uint64(unsafe.Sizeof(ViewLease{}))
	if !b.acquire(cost) {
		return nil
	}
	return &ViewLease{budget: b, charge: cost}
}
func (v *DecodedView) ProjectionBudget() *ViewBudget { return v.budget }
func (l *ViewLease) Release() {
	if l == nil {
		return
	}
	l.once.Do(func() { l.budget.mu.Lock(); l.budget.used -= l.charge; l.budget.mu.Unlock() })
}
