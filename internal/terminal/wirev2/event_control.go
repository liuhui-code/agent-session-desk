package wirev2

import (
	"bytes"
	"fmt"
)

func EncodeEventSubscription(id uint64, binding [16]byte) ([]byte, error) {
	data, e := controlPrefix(id, binding, "event_subscribe")
	if e != nil {
		return nil, e
	}
	return append(data, `,"program_clipboard":true}`...), nil
}
func EncodeEventReceipt(id uint64, binding [16]byte, seq uint64, consumed bool) ([]byte, error) {
	if seq == 0 {
		return nil, controlError("invalid-request")
	}
	kind := "event_received"
	if consumed {
		kind = "event_consumed"
	}
	data, e := controlPrefix(id, binding, kind)
	if e != nil {
		return nil, e
	}
	return fmt.Appendf(data, `,"delivery_seq":%d}`, seq), nil
}

type EventSubscription struct {
	RequestID uint64
	Binding   [16]byte
	Enabled   bool
}

func DecodeEventSubscription(data []byte) (EventSubscription, error) {
	var zero EventSubscription
	if _, e := InspectJSON(Control, data); e != nil {
		return zero, e
	}
	names := [...]string{"schema", "type", "request_id", "binding", "enabled"}
	var fields [len(names)]jsonSpan
	e := viewFields(data, jsonSpan{viewSpace(data, 0), len(data)}, func(k []byte, s jsonSpan) error {
		for i, n := range names {
			if bytes.Equal(k, []byte(n)) {
				fields[i] = s
				return nil
			}
		}
		return controlError("unknown-field")
	})
	if e != nil {
		return zero, e
	}
	for _, s := range fields {
		if s.end == 0 {
			return zero, controlError("missing-field")
		}
	}
	schema, e := viewUint(data, fields[0], 1)
	if e != nil || schema != 1 || !viewLiteral(data, fields[1], `"event_subscription"`) {
		return zero, controlError("schema")
	}
	id, e := viewUint(data, fields[2], ^uint64(0))
	if e != nil || id == 0 {
		return zero, controlError("sequence")
	}
	binding, e := controlBinding(data, fields[3])
	if e != nil {
		return zero, e
	}
	enabled, e := viewBool(data, fields[4])
	if e != nil {
		return zero, controlError("enabled")
	}
	return EventSubscription{id, binding, enabled}, nil
}
