package wirev2

import "unsafe"

// View consumes the sole wire storage into the typed immutable owner. It is
// deliberately unavailable for arbitrary caller []byte: DecodeView keeps its
// copying contract. A Borrow is read-only and ends when this method is called.
func (m *OwnedMessage) View(scope ViewScope) (*DecodedView, error) {
	if m == nil || m.kind != View || m.memory == nil {
		return nil, viewError("owner-ended")
	}
	defer m.Release()
	plan, err := planView(m.data, scope)
	if err != nil {
		return nil, err
	}
	charge := plan.bytes(m.data) - uint64(len(m.data))
	if !m.budget.acquire(charge) {
		return nil, viewError("budget-limit")
	}
	data := m.data
	// OwnedDecoder allocated this array once; it is never reused or mutated.
	// The immutable string keeps the array alive until the final typed Release.
	raw := unsafe.String(unsafe.SliceData(data), len(data))
	v := &DecodedView{header: plan.header, budget: m.budget, charge: charge, raw: raw, rawMemory: m.memory, refs: 1}
	m.data, m.memory = nil, nil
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
