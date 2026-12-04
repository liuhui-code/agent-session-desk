package wirev2

import "strconv"

// NewViewportInput shares input sequence/credit; no CLI or text payload is used.
// The old complete baseline identifies the coordinates being invalidated.
func NewViewportInput(id uint64, binding [16]byte, cols, rows uint16, epoch, seq uint64, budget *ViewBudget) (*OutgoingInput, error) {
	if cols == 0 || cols > 500 || rows == 0 || rows > 200 || epoch == 0 || seq == 0 {
		return nil, inputError("viewport")
	}
	var storage [160]byte
	suffix := append(storage[:0], `,"cols":`...)
	suffix = strconv.AppendUint(suffix, uint64(cols), 10)
	suffix = append(suffix, `,"rows":`...)
	suffix = strconv.AppendUint(suffix, uint64(rows), 10)
	suffix = append(suffix, `,"view_epoch":`...)
	suffix = strconv.AppendUint(suffix, epoch, 10)
	suffix = append(suffix, `,"view_seq":`...)
	suffix = strconv.AppendUint(suffix, seq, 10)
	return newInputSuffix(id, binding, "resize", "", suffix, budget)
}

type ViewportReply struct {
	RequestID, Sequence uint64
	Binding             [16]byte
	Cols, Rows          uint16
	NativeCalls         uint32
}

func DecodeViewportResult(data []byte) (ViewportReply, error) {
	var zero ViewportReply
	names := [...]string{"schema", "type", "request_id", "input_seq", "binding", "cols", "rows", "native_calls"}
	var f [len(names)]jsonSpan
	if e := inputFields(data, names[:], f[:]); e != nil {
		return zero, e
	}
	if !viewLiteral(data, f[1], `"viewport_result"`) {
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
		return zero, inputError("viewport")
	}
	rows, e := viewUint(data, f[6], 200)
	if e != nil || rows == 0 {
		return zero, inputError("viewport")
	}
	calls, e := viewUint(data, f[7], uint64(^uint32(0)))
	if e != nil {
		return zero, inputError("viewport")
	}
	return ViewportReply{id, seq, binding, uint16(cols), uint16(rows), uint32(calls)}, nil
}
