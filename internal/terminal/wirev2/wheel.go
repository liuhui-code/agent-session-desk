package wirev2

// Wheel is semantic intent. The native mode decides between program mouse and
// history; the result never labels a copy-state mutation as written PTY input.
func NewWheelInput(id uint64, binding [16]byte, m MouseCommand, epoch, seq uint64, budget *ViewBudget) (*OutgoingInput, error) {
	if !m.valid(id) || (m.Action != MouseWheelUp && m.Action != MouseWheelDown) || epoch == 0 || seq == 0 {
		return nil, inputError("wheel-command")
	}
	var storage [256]byte
	return newInputSuffix(id, binding, "wheel", "", mouseSuffix(storage[:0], m, epoch, seq), budget)
}

type WheelReply struct {
	CopyStateReply
	NativeWritten bool
	QueuedItems   uint64
}

func DecodeWheelResult(data []byte) (WheelReply, error) {
	var zero WheelReply
	names := [...]string{"schema", "type", "request_id", "input_seq", "binding", "cols", "rows", "copy_mode", "scroll_offset", "native_written", "queued_items"}
	var f [len(names)]jsonSpan
	if e := inputFields(data, names[:], f[:]); e != nil {
		return zero, e
	}
	if !viewLiteral(data, f[1], `"wheel_result"`) {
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
		return zero, inputError("wheel-result")
	}
	rows, e := viewUint(data, f[6], 200)
	if e != nil || rows == 0 {
		return zero, inputError("wheel-result")
	}
	copy, e := viewBool(data, f[7])
	if e != nil {
		return zero, e
	}
	offset, e := viewUint(data, f[8], ^uint64(0))
	if e != nil {
		return zero, e
	}
	native, e := viewBool(data, f[9])
	if e != nil {
		return zero, e
	}
	queued, e := viewUint(data, f[10], ^uint64(0))
	if e != nil || native != (queued > 0) || native && copy {
		return zero, inputError("wheel-evidence")
	}
	return WheelReply{CopyStateReply: CopyStateReply{RequestID: id, Sequence: seq, Binding: binding, Cols: uint16(cols), Rows: uint16(rows), CopyMode: copy, ScrollOffset: offset}, NativeWritten: native, QueuedItems: queued}, nil
}
