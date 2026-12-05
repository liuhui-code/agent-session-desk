package wirev2

import "unsafe"

// ApplyLineDelta creates an independent complete image. Both input owners stay
// unchanged on every outcome. It grants no negotiation, ACK, input or resync
// authority: the binding owner must establish those before calling it.
func ApplyLineDelta(base, delta *DecodedView) (*DecodedView, error) {
	if base == nil || !base.Retain() {
		return nil, viewError("delta-owner-ended")
	}
	defer base.Release()
	if delta == nil || !delta.Retain() {
		return nil, viewError("delta-owner-ended")
	}
	defer delta.Release()
	bh, dh := base.Header(), delta.Header()
	if base.budget == nil || base.budget != delta.budget {
		return nil, viewError("delta-budget")
	}
	if bh.Delta || !dh.Delta || bh.Scope != dh.Scope || bh.Epoch != dh.Epoch || dh.BaseSeq != bh.Seq || dh.Seq <= bh.Seq {
		return nil, viewError("delta-baseline")
	}
	if bh.Cols != dh.Cols || bh.Rows != dh.Rows || bh.AlternateScreen != dh.AlternateScreen || bh.CopyMode != dh.CopyMode || bh.ScrollOffset != dh.ScrollOffset {
		return nil, viewError("delta-geometry")
	}
	// Quote the fixed parser/index workspace before re-inspecting either raw
	// image. No parent pointer or delta chain survives the call.
	workspace := base.budget.Reserve(uint64(4*unsafe.Sizeof(viewPlan{}) + unsafe.Sizeof([MaxJSONRows]deltaImageRow{}) + 4096))
	if workspace == nil {
		return nil, viewError("budget-limit")
	}
	defer workspace.Release()
	bp, err := planView(immutableViewBytes(base), bh.Scope)
	if err != nil {
		return nil, err
	}
	dp, err := planView(immutableViewBytes(delta), bh.Scope)
	if err != nil {
		return nil, err
	}
	var rows [MaxJSONRows]deltaImageRow
	for i, row := range bp.rowPlans[:bp.nrows] {
		rows[row.index] = deltaImageRow{base.raw[row.span.start:row.span.end], base.rows[i].Runs}
	}
	for i, row := range dp.rowPlans[:dp.nrows] {
		rows[row.index] = deltaImageRow{delta.raw[row.span.start:row.span.end], delta.rows[i].Runs}
	}
	links := 0
	for _, row := range rows[:dh.Rows] {
		for _, run := range row.runs {
			if len(run.Link) > maxViewLinks-links {
				return nil, viewError("delta-link-limit")
			}
			links += len(run.Link)
		}
	}
	// Compose a checkpoint projection from already validated raw fields/runs.
	// Count its exact complete JSON first, retaining neither stale decorations
	// nor a chain of previous wire bodies. No encoding/json reflection buffer.
	length, ok := composeLineImage(nil, delta.raw, &dp, rows[:dh.Rows])
	if !ok {
		return nil, viewError("delta-image-limit")
	}
	memory := base.budget.Reserve(uint64(length) + uint64(unsafe.Sizeof(OwnedMessage{})))
	if memory == nil {
		return nil, viewError("budget-limit")
	}
	data := make([]byte, 0, length)
	written, ok := composeLineImage(&data, delta.raw, &dp, rows[:dh.Rows])
	if !ok || written != length || len(data) != length {
		memory.Release()
		return nil, viewError("capacity-plan")
	}
	// Existing owned admission validates combined link/text/decorations and
	// pays the typed arena before materialization; it releases on every error.
	owner := &OwnedMessage{kind: View, data: data, memory: memory, budget: base.budget}
	return owner.View(bh.Scope)
}

// Read-only borrowing is limited to retained, privately owned immutable raw
// storage. The parser must not write it; neither this slice nor an owner escapes.
func immutableViewBytes(v *DecodedView) []byte {
	return unsafe.Slice(unsafe.StringData(v.raw), len(v.raw))
}

func composeLineImage(out *[]byte, raw string, p *viewPlan, rows []deltaImageRow) (int, bool) {
	n, valid := 0, true
	emit := func(s string) {
		if !valid || len(s) > MaxView-n {
			valid = false
			return
		}
		n += len(s)
		if out != nil {
			*out = append(*out, s...)
		}
	}
	emit(`{"type":"checkpoint","base_seq":0`)
	for i, name := range viewNames {
		if i == fType || i == fBase || i == fRowsV2 || i == fChanges {
			continue
		}
		span := p.fields[i]
		if span.end != 0 {
			emit(`,"`)
			emit(name)
			emit(`":`)
			emit(raw[span.start:span.end])
		}
	}
	emit(`,"rows_v2":[`)
	for i, row := range rows {
		if i != 0 {
			emit(",")
		}
		emit(`{"runs":`)
		if !row.emit(emit) {
			return n, false
		}
		emit("}")
	}
	emit("]}")
	return n, valid
}
