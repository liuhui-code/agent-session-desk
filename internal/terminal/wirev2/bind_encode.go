package wirev2

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

func validBindRequest(r BindRequest) bool {
	return r.RequestID != 0 && r.Features.Valid() && r.Cols > 0 && r.Cols <= 500 && r.Rows > 0 && r.Rows <= MaxJSONRows &&
		len(r.Session) > 0 && len(r.Session) <= 256 && utf8.ValidString(r.Session) && !strings.ContainsAny(r.Session, "\"\\") &&
		!strings.ContainsFunc(r.Session, unicode.IsControl)
}
func EncodeBindRequest(r BindRequest) ([]byte, error) { return encodeBind(r, nil) }
func EncodeBound(b Bound) ([]byte, error) {
	r := BindRequest{RequestID: b.RequestID, Features: b.Features, Session: b.Scope.Session, PaneID: b.Scope.PaneID, Cols: b.Cols, Rows: b.Rows}
	return encodeBind(r, &b.Scope)
}
func encodeBind(r BindRequest, s *ViewScope) ([]byte, error) {
	if !validBindRequest(r) {
		return nil, bindError("invalid-request")
	}
	if s != nil && (s.Binding == [16]byte{} || s.BackendEpoch == [16]byte{} || s.PaneEpoch == [16]byte{} || s.Session != r.Session || s.PaneID != r.PaneID) {
		return nil, bindError("identity")
	}
	// All variable fields are validated before this one bounded allocation.
	out := make([]byte, 0, 512+len(r.Session))
	out = append(out, `{"schema":1,"type":"`...)
	if s == nil {
		out = append(out, "bind"...)
	} else {
		out = append(out, "bound"...)
	}
	out = append(out, `","request_id":`...)
	out = strconv.AppendUint(out, r.RequestID, 10)
	out = append(out, `,"features":"`...)
	out, _ = r.Features.AppendTo(out)
	out = append(out, `","session_name":"`...)
	out = append(out, r.Session...)
	out = append(out, `","pane_id":`...)
	out = strconv.AppendUint(out, r.PaneID, 10)
	out = append(out, `,"cols":`...)
	out = strconv.AppendUint(out, uint64(r.Cols), 10)
	out = append(out, `,"rows":`...)
	out = strconv.AppendUint(out, uint64(r.Rows), 10)
	if s != nil {
		for i, id := range [][16]byte{s.Binding, s.BackendEpoch, s.PaneEpoch} {
			out = append(out, ',', '"')
			out = append(out, bindNames[8+i]...)
			out = append(out, '"', ':', '"')
			for _, b := range id {
				const h = "0123456789abcdef"
				out = append(out, h[b>>4], h[b&15])
			}
			out = append(out, '"')
		}
	}
	out = append(out, '}')
	if len(out) > MaxControl {
		return nil, bindError("message-limit")
	}
	return out, nil
}
