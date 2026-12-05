package wirev2

import "bytes"

// ViewChanged invalidates only the replaceable view description. It grants no
// input authority, native receipt, event credit or control-health evidence.
type ViewChanged struct {
	Binding    [16]byte
	Epoch, Seq uint64
}

func DecodeViewChanged(data []byte) (ViewChanged, error) {
	var zero ViewChanged
	if _, err := InspectJSON(Control, data); err != nil {
		return zero, err
	}
	names := [...]string{"schema", "type", "binding", "view_epoch", "seq"}
	var fields [len(names)]jsonSpan
	err := viewFields(data, jsonSpan{viewSpace(data, 0), len(data)}, func(k []byte, v jsonSpan) error {
		for i, name := range names {
			if bytes.Equal(k, []byte(name)) {
				fields[i] = v
				return nil
			}
		}
		return controlError("unknown-field")
	})
	if err != nil {
		return zero, err
	}
	for _, f := range fields {
		if f.end == 0 {
			return zero, controlError("missing-field")
		}
	}
	schema, err := viewUint(data, fields[0], 1)
	if err != nil || schema != 1 || !viewLiteral(data, fields[1], `"view_changed"`) {
		return zero, controlError("schema")
	}
	binding, err := controlBinding(data, fields[2])
	if err != nil {
		return zero, err
	}
	epoch, e1 := viewUint(data, fields[3], ^uint64(0))
	seq, e2 := viewUint(data, fields[4], ^uint64(0))
	if e1 != nil || e2 != nil || epoch == 0 || seq == 0 {
		return zero, controlError("sequence")
	}
	return ViewChanged{binding, epoch, seq}, nil
}
