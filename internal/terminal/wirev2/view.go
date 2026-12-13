package wirev2

import (
	"math"
	"sync"
)

// ViewScope comes from an authenticated, Manager-validated binding. Decoding
// cannot create a binding or authorize a Session/Run from payload strings.
type ViewScope struct {
	Binding, BackendEpoch, PaneEpoch [16]byte
	Session                          string
	PaneID                           uint64
}

type ViewColor uint32

// CursorShapeUnset preserves the native "no child DECSCUSR observed" state.
// It must not emit a cursor override that replaces the host's chosen default.
const CursorShapeUnset uint8 = 255

type ViewRun struct {
	Text, Link                             string
	Foreground, Background, UnderlineColor ViewColor
	Width                                  uint16
	Flags, Underline                       uint8
	HasLink                                bool
}
type ViewRow struct {
	Index uint16
	Runs  []ViewRun
}
type ViewCursor struct {
	Row, Col uint16
	Shape    uint8
	Hidden   bool
}
type ViewSelection struct {
	StartRow, StartCol, EndRow, EndCol uint16
	Mode                               string
}
type ViewHighlight struct{ Row, Start, End, Kind uint16 }
type ViewHeader struct {
	Program                               ProgramObservation
	Scope                                 ViewScope
	Delta                                 bool
	Epoch, Seq, BaseSeq                   uint64
	Cols, Rows                            uint16
	Cursor                                ViewCursor
	AlternateScreen, WantsMouse, CopyMode bool
	ScrollOffset                          uint64
	Status                                string
	HasPrompt                             bool
	StatusLabel, StatusCursor             uint32
	HasSelection                          bool
	Selection                             ViewSelection
	HasCopyCursor                         bool
	CopyCursor                            ViewCursor
}

// ViewBudget charges all simultaneously retained owners, including old UI and
// new decoder views. It is not a process RSS or allocator-overhead meter.
type ViewBudget struct {
	mu     sync.Mutex
	used   uint64
	closed bool
	limit  uint64
	parent *ViewLease
}

func (b *ViewBudget) Used() uint64 { b.mu.Lock(); defer b.mu.Unlock(); return b.used }
func (b *ViewBudget) Close() {
	b.mu.Lock()
	b.closed = true
	parent := b.retireParentLocked()
	b.mu.Unlock()
	parent.Release()
}

// DecodedView is immutable while retained. Accessors borrow storage: callers
// must not modify it, and must hold an owner reference throughout its use.
type DecodedView struct {
	rawMemory    *ViewLease
	header       ViewHeader
	rows         []ViewRow
	highlights   []ViewHighlight
	runs         []ViewRun
	raw, decoded string
	scratch      []byte
	budget       *ViewBudget
	charge       uint64
	mu           sync.Mutex
	refs         uint32
}

func (v *DecodedView) Header() ViewHeader          { return v.header }
func (v *DecodedView) Rows() []ViewRow             { return v.rows }
func (v *DecodedView) Highlights() []ViewHighlight { return v.highlights }

func DecodeView(data []byte, expected ViewScope, budget *ViewBudget) (*DecodedView, error) {
	plan, err := planView(data, expected)
	if err != nil {
		return nil, err
	}
	charge := plan.bytes(data)
	if budget == nil || !budget.acquire(charge) {
		return nil, viewError("budget-limit")
	}
	v := &DecodedView{header: plan.header, budget: budget, charge: charge, refs: 1}
	v.raw = string(data)
	v.scratch = make([]byte, plan.escaped)
	v.rows = make([]ViewRow, plan.nrows)
	v.runs = make([]ViewRun, plan.nruns)
	v.highlights = make([]ViewHighlight, plan.nhighlights)
	if err = v.materialize(data, &plan); err != nil {
		v.Release()
		return nil, err
	}
	return v, nil
}

func (b *ViewBudget) acquire(n uint64) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	limit := uint64(MaxJSONBudget)
	if b.limit != 0 {
		limit = b.limit
	}
	if b.closed || b.used > limit || n > limit-b.used {
		return false
	}
	b.used += n
	return true
}
func (v *DecodedView) Retain() bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.refs == 0 || v.refs == math.MaxUint32 {
		return false
	}
	v.refs++
	return true
}

// Release is idempotent after the final reference. Each successful Retain
// requires one Release; there is no finalizer that silently returns credits.
func (v *DecodedView) Release() {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.refs == 0 {
		return
	}
	v.refs--
	if v.refs != 0 {
		return
	}
	v.header = ViewHeader{}
	v.rows = nil
	v.runs = nil
	v.highlights = nil
	v.raw = ""
	v.decoded = ""
	v.scratch = nil
	v.rawMemory.Release()
	v.rawMemory = nil
	v.budget.release(v.charge)
	v.charge = 0
}
func (v *DecodedView) materialize(data []byte, plan *viewPlan) error {
	// Fill one prepaid arena, then create its immutable string owner once.
	// The staging slice remains charged until Release, including transient
	// overlap during conversion; it cannot disappear from the accounting.
	a := viewArena{raw: v.raw, bytes: v.scratch, fill: true}
	plan.links = 0
	if len(v.scratch) != 0 {
		for _, rp := range plan.rowPlans[:plan.nrows] {
			if err := viewArray(data, rp.span, func(s jsonSpan) error { _, e := plan.run(data, s, &a); return e }); err != nil {
				return err
			}
		}
		if s := plan.fields[fStatus]; s.end != 0 {
			if _, e := plan.text(data, s, 64*1024, &a); e != nil {
				return e
			}
		}
	}
	if a.offset != len(v.scratch) {
		return viewError("capacity-plan")
	}
	v.decoded = string(v.scratch)
	a = viewArena{raw: v.raw, decoded: v.decoded}
	plan.links = 0
	offset := 0
	for i, rp := range plan.rowPlans[:plan.nrows] {
		start := offset
		if err := viewArray(data, rp.span, func(s jsonSpan) error {
			r, e := plan.run(data, s, &a)
			if e != nil {
				return e
			}
			v.runs[offset] = r
			offset++
			return nil
		}); err != nil {
			return err
		}
		v.rows[i] = ViewRow{Index: rp.index, Runs: v.runs[start:offset:offset]}
	}
	s := plan.fields[fSession]
	v.header.Scope.Session = v.raw[s.start+1 : s.end-1]
	if s := plan.fields[fStatus]; s.end != 0 {
		var e error
		v.header.Status, e = plan.text(data, s, 64*1024, &a)
		if e != nil {
			return e
		}
	}
	if s := plan.fields[fHighlights]; s.end != 0 {
		if e := plan.highlights(data, s, v.highlights); e != nil {
			return e
		}
	}
	if a.offset != len(v.scratch) {
		return viewError("capacity-plan")
	}
	return nil
}
