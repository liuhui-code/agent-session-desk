package wirev2

import (
	"bytes"
	"encoding/hex"
	"fmt"
)

// These controls are a partial service contract, not a complete base protocol.
// Their presence does not advertise event/health/input or enable a runtime.
func controlError(reason string) error { return &Error{Phase: "control", Reason: reason} }
func controlPrefix(id uint64, binding [16]byte, kind string) ([]byte, error) {
	if id == 0 || binding == [16]byte{} {
		return nil, controlError("invalid-request")
	}
	var key [32]byte
	hex.Encode(key[:], binding[:])
	return fmt.Appendf(make([]byte, 0, 192), `{"schema":1,"type":"%s","request_id":%d,"binding":"%s"`, kind, id, key[:]), nil
}
func EncodeViewAcknowledgement(id uint64, binding [16]byte, epoch, seq uint64) ([]byte, error) {
	if epoch == 0 || seq == 0 {
		return nil, controlError("invalid-request")
	}
	data, e := controlPrefix(id, binding, "view_ack")
	if e != nil {
		return nil, e
	}
	return fmt.Appendf(data, `,"view_epoch":%d,"seq":%d}`, epoch, seq), nil
}
func EncodeCheckpointRequest(id uint64, binding [16]byte) ([]byte, error) {
	data, e := controlPrefix(id, binding, "checkpoint")
	if e != nil {
		return nil, e
	}
	return append(data, '}'), nil
}

type CheckpointResult struct {
	RequestID, Epoch, Seq uint64
	Binding               [16]byte
}

func DecodeCheckpointResult(data []byte) (CheckpointResult, error) {
	return decodeCaptureResult(data, "checkpoint_result")
}
func DecodeViewUpdateResult(data []byte) (CheckpointResult, error) {
	return decodeCaptureResult(data, "view_update_result")
}
func DecodeViewResyncResult(data []byte) (CheckpointResult, error) {
	return decodeCaptureResult(data, "view_resync_result")
}
func decodeCaptureResult(data []byte, kind string) (CheckpointResult, error) {
	var zero CheckpointResult
	if _, e := InspectJSON(Control, data); e != nil {
		return zero, e
	}
	names := [...]string{"schema", "type", "request_id", "view_epoch", "seq", "binding"}
	var fields [len(names)]jsonSpan
	e := viewFields(data, jsonSpan{viewSpace(data, 0), len(data)}, func(k []byte, value jsonSpan) error {
		for i, name := range names {
			if bytes.Equal(k, []byte(name)) {
				fields[i] = value
				return nil
			}
		}
		return controlError("unknown-field")
	})
	if e != nil {
		return zero, e
	}
	for _, span := range fields {
		if span.end == 0 {
			return zero, controlError("missing-field")
		}
	}
	schema, e := viewUint(data, fields[0], 1)
	if e != nil || schema != 1 || string(data[fields[1].start:fields[1].end]) != `"`+kind+`"` {
		return zero, controlError("schema")
	}
	var values [3]uint64
	for i := range values {
		v, e := viewUint(data, fields[i+2], ^uint64(0))
		if e != nil || v == 0 {
			return zero, controlError("sequence")
		}
		values[i] = v
	}
	binding, e := controlBinding(data, fields[5])
	if e != nil {
		return zero, e
	}
	return CheckpointResult{values[0], values[1], values[2], binding}, nil
}
