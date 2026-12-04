package wirev2

import (
	"bytes"
	"encoding/hex"
	"fmt"
)

func EncodePing(id uint64, binding [16]byte, nonce uint64) ([]byte, error) {
	if nonce == 0 {
		return nil, controlError("invalid-request")
	}
	data, e := controlPrefix(id, binding, "ping")
	if e != nil {
		return nil, e
	}
	return fmt.Appendf(data, `,"nonce":%d}`, nonce), nil
}

type Pong struct {
	RequestID, Nonce uint64
	Binding          [16]byte
}

func controlBinding(data []byte, span jsonSpan) ([16]byte, error) {
	var value [16]byte
	text, e := bindPlain(data, span, 32)
	if e != nil || len(text) != 32 {
		return value, controlError("identity")
	}
	for _, b := range text {
		if !(b >= '0' && b <= '9' || b >= 'a' && b <= 'f') {
			return value, controlError("identity")
		}
	}
	if _, e = hex.Decode(value[:], text); e != nil || value == [16]byte{} {
		return [16]byte{}, controlError("identity")
	}
	return value, nil
}

func DecodePong(data []byte) (Pong, error) {
	var zero Pong
	if _, e := InspectJSON(Control, data); e != nil {
		return zero, e
	}
	names := [...]string{"schema", "type", "request_id", "binding", "nonce"}
	var fields [len(names)]jsonSpan
	e := viewFields(data, jsonSpan{viewSpace(data, 0), len(data)}, func(k []byte, s jsonSpan) error {
		for i, name := range names {
			if bytes.Equal(k, []byte(name)) {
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
	if e != nil || schema != 1 || !viewLiteral(data, fields[1], `"pong"`) {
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
	nonce, e := viewUint(data, fields[4], ^uint64(0))
	if e != nil || nonce == 0 {
		return zero, controlError("sequence")
	}
	return Pong{id, nonce, binding}, nil
}
