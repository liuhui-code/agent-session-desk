package wirev2

import "bytes"

type CopyStateReply struct {
	HasYank             bool
	YankEventID         uint64
	RequestID, Sequence uint64
	Binding             [16]byte
	Cols, Rows          uint16
	CopyMode            bool
	ScrollOffset        uint64
}

func DecodeCopyStateResult(data []byte) (CopyStateReply, error) {
	var zero CopyStateReply
	names := [...]string{"schema", "type", "request_id", "input_seq", "binding", "cols", "rows", "copy_mode", "scroll_offset", "yank_event_id"}
	var f [len(names)]jsonSpan
	if _, e := InspectJSON(Control, data); e != nil {
		return zero, e
	}
	if e := viewFields(data, jsonSpan{viewSpace(data, 0), len(data)}, func(k []byte, s jsonSpan) error {
		for i, n := range names {
			if bytes.Equal(k, []byte(n)) {
				f[i] = s
				return nil
			}
		}
		return inputError("unknown-field")
	}); e != nil {
		return zero, e
	}
	for _, s := range f[:9] {
		if s.end == 0 {
			return zero, inputError("missing-field")
		}
	}
	if schema, e := viewUint(data, f[0], 1); e != nil || schema != 1 {
		return zero, inputError("schema")
	}
	if !viewLiteral(data, f[1], `"copy_state_result"`) {
		return zero, inputError("schema")
	}
	id, e := viewUint(data, f[2], ^uint64(0))
	if e != nil || id == 0 {
		return zero, inputError("sequence")
	}
	seq, e := viewUint(data, f[3], ^uint64(0))
	if e != nil || seq == 0 {
		return zero, inputError("sequence")
	}
	binding, e := controlBinding(data, f[4])
	if e != nil {
		return zero, e
	}
	cols, e := viewUint(data, f[5], 500)
	if e != nil || cols == 0 {
		return zero, inputError("copy-result")
	}
	rows, e := viewUint(data, f[6], 200)
	if e != nil || rows == 0 {
		return zero, inputError("copy-result")
	}
	copyMode, e := viewBool(data, f[7])
	if e != nil {
		return zero, inputError("copy-result")
	}
	offset, e := viewUint(data, f[8], ^uint64(0))
	if e != nil {
		return zero, inputError("copy-result")
	}
	result := CopyStateReply{RequestID: id, Sequence: seq, Binding: binding, Cols: uint16(cols), Rows: uint16(rows), CopyMode: copyMode, ScrollOffset: offset, HasYank: f[9].end != 0}
	if result.HasYank {
		result.YankEventID, e = viewUint(data, f[9], ^uint64(0))
		if e != nil {
			return zero, inputError("copy-result")
		}
	}
	return result, nil
}
