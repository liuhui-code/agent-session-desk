package wirev2

import (
	"bytes"
	"encoding/hex"
)

// BindRequest carries only the already validated backend target. Local ASD
// Session/Run, namespace/state and deletion generations remain endpoint guards.
type BindRequest struct {
	RequestID  uint64
	Features   Features
	Session    string
	PaneID     uint64
	Cols, Rows uint16
}
type Bound struct {
	RequestID uint64
	Features  Features
	Scope     ViewScope
	// Backend-effective pane size, after applying native window policy.
	Cols, Rows uint16
}

var bindNames = [...]string{"schema", "type", "request_id", "features", "session_name", "pane_id", "cols", "rows", "binding", "backend_epoch", "pane_epoch"}

func bindError(reason string) error { return &Error{Phase: "bind", Reason: reason} }
func bindPlain(data []byte, s jsonSpan, limit int) ([]byte, error) {
	n, escaped, e := viewString(data, s, false, nil)
	if e != nil || escaped || n == 0 || n > limit {
		return nil, bindError("invalid-string")
	}
	return data[s.start+1 : s.end-1], nil
}
func parseBind(data []byte, ack bool) (BindRequest, ViewScope, error) {
	var req BindRequest
	var scope ViewScope
	if _, e := InspectJSON(Control, data); e != nil {
		return req, scope, e
	}
	var fields [len(bindNames)]jsonSpan
	limit := 8
	if ack {
		limit = len(bindNames)
	}
	err := viewFields(data, jsonSpan{viewSpace(data, 0), len(data)}, func(key []byte, s jsonSpan) error {
		for i, name := range bindNames[:limit] {
			if bytes.Equal(key, []byte(name)) {
				fields[i] = s
				return nil
			}
		}
		return bindError("unknown-field")
	})
	if err != nil {
		return req, scope, bindError("unknown-field")
	}
	for _, s := range fields[:limit] {
		if s.end == 0 {
			return req, scope, bindError("missing-field")
		}
	}
	u := func(i int, max uint64) uint64 {
		if err != nil {
			return 0
		}
		var n uint64
		n, err = viewUint(data, fields[i], max)
		return n
	}
	if u(0, 1) != 1 {
		return req, scope, bindError("schema")
	}
	typeName := `"bind"`
	if ack {
		typeName = `"bound"`
	}
	if !viewLiteral(data, fields[1], typeName) {
		return req, scope, bindError("type")
	}
	req.RequestID = u(2, ^uint64(0))
	req.PaneID = u(5, ^uint64(0))
	req.Cols = uint16(u(6, 500))
	req.Rows = uint16(u(7, MaxJSONRows))
	if err != nil || req.RequestID == 0 || req.Cols == 0 || req.Rows == 0 {
		return req, scope, bindError("bounds")
	}
	features, e := bindPlain(data, fields[3], 256)
	if e != nil {
		return req, scope, e
	}
	req.Features, e = ParseFeatures(features)
	if e != nil {
		return req, scope, bindError("features")
	}
	session, e := bindPlain(data, fields[4], 256)
	if e != nil {
		return req, scope, e
	}
	if ack {
		for j, out := range []*[16]byte{&scope.Binding, &scope.BackendEpoch, &scope.PaneEpoch} {
			id, e := bindPlain(data, fields[8+j], 32)
			if e != nil || len(id) != 32 {
				return req, scope, bindError("identity")
			}
			for _, b := range id {
				if !(b >= '0' && b <= '9' || b >= 'a' && b <= 'f') {
					return req, scope, bindError("identity")
				}
			}
			if _, e = hex.Decode(out[:], id); e != nil || *out == [16]byte{} {
				return req, scope, bindError("identity")
			}
		}
	}
	// Only the validated, at-most-256B target key is copied. No DOM, arbitrary
	// array or entire control payload is retained by the handshake objects.
	req.Session = string(session)
	scope.Session = req.Session
	scope.PaneID = req.PaneID
	return req, scope, nil
}
func DecodeBindRequest(data []byte) (BindRequest, error) {
	r, _, e := parseBind(data, false)
	if e != nil {
		return BindRequest{}, e
	}
	return r, e
}
func DecodeBound(data []byte) (Bound, error) {
	r, s, e := parseBind(data, true)
	if e != nil {
		return Bound{}, e
	}
	return Bound{RequestID: r.RequestID, Features: r.Features, Scope: s, Cols: r.Cols, Rows: r.Rows}, e
}
