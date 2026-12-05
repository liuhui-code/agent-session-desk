package wirev2

import "bytes"

type InputReply struct {
	Kind                             string
	RequestID, Sequence, QueuedItems uint64
	Binding                          [16]byte
	Reason                           string
}
type InputCredit struct {
	Binding                        [16]byte
	ThroughSequence, ReleasedBytes uint64
}

func inputFields(data []byte, names []string, fields []jsonSpan) error {
	if _, e := InspectJSON(Control, data); e != nil {
		return e
	}
	if e := viewFields(data, jsonSpan{viewSpace(data, 0), len(data)}, func(k []byte, s jsonSpan) error {
		for i, n := range names {
			if bytes.Equal(k, []byte(n)) {
				fields[i] = s
				return nil
			}
		}
		return inputError("unknown-field")
	}); e != nil {
		return e
	}
	for _, s := range fields {
		if s.end == 0 {
			return inputError("missing-field")
		}
	}
	schema, e := viewUint(data, fields[0], 1)
	if e != nil || schema != 1 {
		return inputError("schema")
	}
	return nil
}
func DecodeInputReceipt(data []byte) (InputReply, error) {
	var zero InputReply
	names := [...]string{"schema", "type", "request_id", "input_seq", "binding", "queued_items", "reason"}
	var f [len(names)]jsonSpan
	if e := inputFields(data, names[:], f[:]); e != nil {
		return zero, e
	}
	kind := ""
	for _, k := range []string{"received", "input_written", "input_rejected"} {
		if viewLiteral(data, f[1], `"`+k+`"`) {
			kind = k
		}
	}
	if kind == "" {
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
	items, e := viewUint(data, f[5], ^uint64(0))
	if e != nil {
		return zero, e
	}
	reason := ""
	if kind == "input_rejected" {
		for _, r := range []string{"mode-refused", "input-disabled", "native-capacity", "native-unsupported", "resource-refused", "expired", "mode-stale", "mode-ignored", "mouse-bounds", "mouse-coordinate-unrepresentable"} {
			if viewLiteral(data, f[6], `"`+r+`"`) {
				reason = r
			}
		}
		if reason == "" || items != 0 {
			return zero, inputError("result")
		}
	} else if !viewLiteral(data, f[6], `""`) || kind == "received" && items != 0 || kind == "input_written" && items == 0 {
		return zero, inputError("result")
	}
	return InputReply{kind, id, seq, items, binding, reason}, nil
}
func DecodeInputCredit(data []byte) (InputCredit, error) {
	var zero InputCredit
	names := [...]string{"schema", "type", "binding", "through_input_seq", "released_bytes"}
	var f [len(names)]jsonSpan
	if e := inputFields(data, names[:], f[:]); e != nil {
		return zero, e
	}
	if !viewLiteral(data, f[1], `"input_credit"`) {
		return zero, inputError("schema")
	}
	binding, e := controlBinding(data, f[2])
	if e != nil {
		return zero, e
	}
	seq, e := viewUint(data, f[3], ^uint64(0))
	if e != nil || seq == 0 {
		return zero, inputError("sequence")
	}
	n, e := viewUint(data, f[4], ^uint64(0))
	if e != nil || n == 0 {
		return zero, inputError("sequence")
	}
	return InputCredit{binding, seq, n}, nil
}
