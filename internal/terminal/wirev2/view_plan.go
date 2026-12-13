package wirev2

import (
	"bytes"
	"encoding/hex"
	"unsafe"
)

const maxViewWidth = 500
const maxViewLink = 4096
const maxViewLinks = 64 * 1024

var viewNames = [...]string{
	"schema", "type", "binding", "backend_epoch", "pane_epoch", "session_name", "pane_id",
	"view_epoch", "seq", "base_seq", "cols", "rows", "cursor_row", "cursor_col", "hide_cursor",
	"cursor_shape", "alternate_screen", "wants_mouse", "copy_mode", "scroll_offset",
	"rows_v2", "changes", "status_message", "status_label", "status_cursor", "selection", "copy_cursor", "copy_hl",
	"output_seq", "bell_seq", "program_revision", "program_occurrence", "program_state", "program_source", "program_kind", "program_incomplete", "output_age_ms",
}

const (
	fSchema = iota
	fType
	fBinding
	fBackend
	fPane
	fSession
	fPaneID
	fEpoch
	fSeq
	fBase
	fCols
	fRows
	fCursorRow
	fCursorCol
	fHide
	fShape
	fAlternate
	fMouse
	fCopy
	fScroll
	fRowsV2
	fChanges
	fStatus
	fLabel
	fStatusCursor
	fSelection
	fCopyCursor
	fHighlights
	fOutputSeq
	fBellSeq
	fProgramRevision
	fProgramOccurrence
	fProgramState
	fProgramSource
	fProgramKind
	fProgramIncomplete
	fOutputAge
)

type viewRowPlan struct {
	span  jsonSpan
	index uint16
	runs  int
}
type viewPlan struct {
	header                                    ViewHeader
	fields                                    [len(viewNames)]jsonSpan
	rowPlans                                  [MaxJSONRows]viewRowPlan
	nrows, nruns, nhighlights, escaped, links int
}

func planView(data []byte, expected ViewScope) (viewPlan, error) {
	p := viewPlan{}
	if _, err := inspectJSON(View, data, true); err != nil {
		return p, err
	}
	err := viewFields(data, jsonSpan{viewSpace(data, 0), len(data)}, func(key []byte, s jsonSpan) error {
		for i, name := range viewNames {
			if bytes.Equal(key, []byte(name)) {
				p.fields[i] = s
				return nil
			}
		}
		return viewError("unknown-field")
	})
	if err != nil {
		return p, err
	}
	for i := fSchema; i <= fScroll; i++ {
		if p.fields[i].end == 0 {
			return p, viewError("missing-field")
		}
	}
	u := func(i int, limit uint64) uint64 {
		if err != nil {
			return 0
		}
		var n uint64
		n, err = viewUint(data, p.fields[i], limit)
		return n
	}
	b := func(i int) bool {
		if err != nil {
			return false
		}
		var v bool
		v, err = viewBool(data, p.fields[i])
		return v
	}
	if u(fSchema, 1) != 1 {
		return p, viewError("schema")
	}
	switch string(data[p.fields[fType].start:p.fields[fType].end]) {
	case `"checkpoint"`:
	case `"delta"`:
		p.header.Delta = true
	default:
		return p, viewError("type")
	}
	if err = p.identity(data, expected); err != nil {
		return p, err
	}
	p.header.Epoch = u(fEpoch, ^uint64(0))
	p.header.Seq = u(fSeq, ^uint64(0))
	p.header.BaseSeq = u(fBase, ^uint64(0))
	p.header.Cols = uint16(u(fCols, maxViewWidth))
	p.header.Rows = uint16(u(fRows, MaxJSONRows))
	if p.header.Cols == 0 || p.header.Rows == 0 || p.header.Epoch == 0 || p.header.Seq == 0 {
		return p, viewError("bounds")
	}
	if (!p.header.Delta && p.header.BaseSeq != 0) || (p.header.Delta && (p.header.BaseSeq == 0 || p.header.BaseSeq >= p.header.Seq)) {
		return p, viewError("baseline")
	}
	p.header.Cursor.Row = uint16(u(fCursorRow, uint64(p.header.Rows-1)))
	p.header.Cursor.Col = uint16(u(fCursorCol, uint64(p.header.Cols))) // native pending wrap
	p.header.Cursor.Hidden = b(fHide)
	p.header.Cursor.Shape = uint8(u(fShape, uint64(CursorShapeUnset)))
	if p.header.Cursor.Shape > 6 && p.header.Cursor.Shape != CursorShapeUnset {
		return p, viewError("cursor-shape")
	}
	p.header.AlternateScreen = b(fAlternate)
	p.header.WantsMouse = b(fMouse)
	p.header.CopyMode = b(fCopy)
	p.header.ScrollOffset = u(fScroll, ^uint64(0))
	if err != nil {
		return p, err
	}
	if err = p.program(data); err != nil {
		return p, err
	}
	field, other := fRowsV2, fChanges
	if p.header.Delta {
		field, other = other, field
	}
	if p.fields[field].end == 0 || p.fields[other].end != 0 {
		return p, viewError("collection-type")
	}
	var seen [MaxJSONRows]bool
	err = viewArray(data, p.fields[field], func(s jsonSpan) error {
		if p.nrows >= int(p.header.Rows) {
			return viewError("row-count")
		}
		rp := viewRowPlan{index: uint16(p.nrows)}
		hasIndex, hasRuns := false, false
		if e := viewFields(data, s, func(key []byte, v jsonSpan) error {
			switch string(key) {
			case "row":
				n, e := viewUint(data, v, uint64(p.header.Rows-1))
				rp.index = uint16(n)
				hasIndex = true
				return e
			case "runs":
				rp.span = v
				hasRuns = true
				return nil
			default:
				return viewError("unknown-field")
			}
		}); e != nil {
			return e
		}
		if hasIndex != p.header.Delta || !hasRuns || seen[rp.index] {
			return viewError("row-index")
		}
		seen[rp.index] = true
		cells := 0
		if e := viewArray(data, rp.span, func(run jsonSpan) error {
			r, e := p.run(data, run, nil)
			cells += int(r.Width)
			rp.runs++
			p.nruns++
			if cells > int(p.header.Cols) || rp.runs > int(p.header.Cols) {
				return viewError("cell-bounds")
			}
			return e
		}); e != nil {
			return e
		}
		p.rowPlans[p.nrows] = rp
		p.nrows++
		return nil
	})
	if err != nil {
		return p, err
	}
	if !p.header.Delta && p.nrows != int(p.header.Rows) {
		return p, viewError("row-count")
	}
	if err = p.decorations(data); err != nil {
		return p, err
	}
	return p, nil
}
func (p *viewPlan) identity(data []byte, expected ViewScope) error {
	ids := []*[16]byte{&p.header.Scope.Binding, &p.header.Scope.BackendEpoch, &p.header.Scope.PaneEpoch}
	for j, i := range []int{fBinding, fBackend, fPane} {
		s := p.fields[i]
		v := data[s.start:s.end]
		if len(v) != 34 || v[0] != '"' || v[33] != '"' {
			return viewError("identity")
		}
		for _, b := range v[1:33] {
			if !(b >= '0' && b <= '9' || b >= 'a' && b <= 'f') {
				return viewError("identity")
			}
		}
		if _, e := hex.Decode(ids[j][:], v[1:33]); e != nil || *ids[j] == [16]byte{} {
			return viewError("identity")
		}
	}
	if p.header.Scope.Binding != expected.Binding || p.header.Scope.BackendEpoch != expected.BackendEpoch || p.header.Scope.PaneEpoch != expected.PaneEpoch {
		return viewError("identity")
	}
	n, e := viewUint(data, p.fields[fPaneID], ^uint64(0))
	if e != nil || n != expected.PaneID {
		return viewError("identity")
	}
	p.header.Scope.PaneID = n
	s := p.fields[fSession]
	length, escaped, e := viewString(data, s, false, nil)
	// Session keys are canonical plain UTF-8; no escaped identity aliases.
	if e != nil || escaped || length == 0 || length > 256 || string(data[s.start+1:s.end-1]) != expected.Session {
		return viewError("identity")
	}
	return nil
}
func (p *viewPlan) bytes(data []byte) uint64 {
	// Sizeof is layout accounting only; no unsafe memory operations/conversions.
	return uint64(unsafe.Sizeof(DecodedView{})) + uint64(len(data)) + uint64(p.escaped)*2 +
		uint64(p.nrows)*uint64(unsafe.Sizeof(ViewRow{})) + uint64(p.nruns)*uint64(unsafe.Sizeof(ViewRun{})) +
		uint64(p.nhighlights)*uint64(unsafe.Sizeof(ViewHighlight{}))
}
