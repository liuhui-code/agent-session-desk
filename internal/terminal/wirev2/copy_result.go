package wirev2

type CopyStateReply struct {
	RequestID, Sequence uint64
	Binding             [16]byte
	Cols, Rows          uint16
	CopyMode            bool
	ScrollOffset        uint64
}

func DecodeCopyStateResult(data []byte) (CopyStateReply, error) {
	var zero CopyStateReply
	names := [...]string{"schema", "type", "request_id", "input_seq", "binding", "cols", "rows", "copy_mode", "scroll_offset"}
	var f [len(names)]jsonSpan
	if e := inputFields(data, names[:], f[:]); e != nil {
		return zero, e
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
	return CopyStateReply{id, seq, binding, uint16(cols), uint16(rows), copyMode, offset}, nil
}
