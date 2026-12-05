package wirev2

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"math"
	"sync"
	"unicode/utf8"
	"unsafe"
)

const MaxPendingEvents = 64
const MaxPendingEventBytes = 256 * 1024
const MaxClipboardText = 64 * 1024

// ClipboardHeader is semantic metadata from an authenticated binding. It does
// not authorize a host action or supply local Session/Run/deletion freshness.
type ClipboardHeader struct {
	Scope                           ViewScope
	EventID, DeliverySeq, RequestID uint64
	Source, Audience, Selector      string
}

// ClipboardEvent owns immutable decoded text. Accessors borrow until the last
// Release. Retention is not consumption and must never return server credit.
type ClipboardEvent struct {
	header       ClipboardHeader
	text         string
	raw, scratch []byte
	budget       *ViewBudget
	charge       uint64
	mu           sync.Mutex
	refs         uint32
}

func (v *ClipboardEvent) Header() ClipboardHeader { return v.header }
func (v *ClipboardEvent) Text() string            { return v.text }
func (v *ClipboardEvent) Retain() bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.refs == 0 || v.refs == math.MaxUint32 {
		return false
	}
	v.refs++
	return true
}
func (v *ClipboardEvent) Release() {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.refs == 0 {
		return
	}
	v.refs--
	if v.refs != 0 {
		return
	}
	v.header = ClipboardHeader{}
	v.text = ""
	v.raw = nil
	v.scratch = nil
	v.budget.mu.Lock()
	v.budget.used -= v.charge
	v.budget.mu.Unlock()
	v.charge = 0
}
func (v *ClipboardEvent) Format(s fmt.State, verb rune) {
	v.mu.Lock()
	defer v.mu.Unlock()
	fmt.Fprintf(s, "terminal clipboard intent (sequence=%d bytes=%d)", v.header.DeliverySeq, len(v.text))
}
func eventError(reason string) error { return &Error{Phase: "event", Reason: reason} }

func DecodeClipboardEvent(data []byte, expected ViewScope, budget *ViewBudget) (*ClipboardEvent, error) {
	if _, e := InspectJSON(Event, data); e != nil {
		return nil, e
	}
	names := [...]string{"schema", "type", "binding", "backend_epoch", "pane_epoch", "event_id", "delivery_seq", "source", "audience", "request_id", "selector", "text_b64"}
	var fields [len(names)]jsonSpan
	err := viewFields(data, jsonSpan{viewSpace(data, 0), len(data)}, func(key []byte, s jsonSpan) error {
		for i, n := range names {
			if bytes.Equal(key, []byte(n)) {
				fields[i] = s
				return nil
			}
		}
		return eventError("unknown-field")
	})
	if err != nil {
		return nil, err
	}
	for _, s := range fields {
		if s.end == 0 {
			return nil, eventError("missing-field")
		}
	}
	schema, e := viewUint(data, fields[0], 1)
	if e != nil || schema != 1 || !viewLiteral(data, fields[1], `"clipboard"`) {
		return nil, eventError("schema")
	}
	for i, want := range [][16]byte{expected.Binding, expected.BackendEpoch, expected.PaneEpoch} {
		got, e := controlBinding(data, fields[i+2])
		if e != nil || got != want || want == [16]byte{} {
			return nil, eventError("scope")
		}
	}
	h := ClipboardHeader{Scope: expected, Source: "program_osc52", Audience: "pane_subscribers"}
	h.EventID, e = viewUint(data, fields[5], ^uint64(0))
	if e != nil || h.EventID == 0 {
		return nil, eventError("sequence")
	}
	h.DeliverySeq, e = viewUint(data, fields[6], ^uint64(0))
	if e != nil || h.DeliverySeq == 0 {
		return nil, eventError("sequence")
	}
	if viewLiteral(data, fields[7], `"program_osc52"`) && viewLiteral(data, fields[8], `"pane_subscribers"`) {
		h.RequestID, e = viewUint(data, fields[9], 0)
	} else if viewLiteral(data, fields[7], `"user_yank"`) && viewLiteral(data, fields[8], `"origin_binding"`) {
		h.Source, h.Audience = "user_yank", "origin_binding"
		h.RequestID, e = viewUint(data, fields[9], ^uint64(0))
		if e == nil && h.RequestID == 0 {
			return nil, eventError("request")
		}
	} else {
		return nil, eventError("unsupported-source")
	}
	if e != nil {
		return nil, eventError("request")
	}
	selector, e := eventPlain(data, fields[10], 8)
	if e != nil {
		return nil, e
	}
	for _, b := range selector {
		if !bytes.ContainsRune([]byte("cpqs01234567"), rune(b)) {
			return nil, eventError("selector")
		}
	}
	encoded, e := eventPlain(data, fields[11], ((MaxClipboardText+2)/3)*4)
	if e != nil || len(encoded)%4 != 0 {
		return nil, eventError("base64")
	}
	for i, b := range encoded {
		if b >= 'A' && b <= 'Z' || b >= 'a' && b <= 'z' || b >= '0' && b <= '9' || b == '+' || b == '/' {
			continue
		}
		if b != '=' || i < len(encoded)-2 {
			return nil, eventError("base64")
		}
	}
	size := base64.StdEncoding.DecodedLen(len(encoded))
	for i := len(encoded) - 1; i >= 0 && encoded[i] == '='; i-- {
		size--
	}
	if size < 0 || size > MaxClipboardText {
		return nil, eventError("text-limit")
	}
	// Charge the borrowed wire owner and both temporary bytes/immutable text;
	// all remain retained here, sharing the existing 8MiB decoded-view budget.
	charge := uint64(cap(data)+2*size+len(selector)) + uint64(unsafe.Sizeof(ClipboardEvent{}))
	if budget == nil || !budget.acquire(charge) {
		return nil, eventError("budget-limit")
	}
	v := &ClipboardEvent{header: h, raw: data, budget: budget, charge: charge, refs: 1, scratch: make([]byte, size)}
	n, e := base64.StdEncoding.Strict().Decode(v.scratch, encoded)
	if e != nil || n != size || !utf8.Valid(v.scratch) || bytes.IndexByte(v.scratch, 0) >= 0 {
		v.Release()
		return nil, eventError("invalid-text")
	}
	v.header.Selector = string(selector)
	v.text = string(v.scratch)
	return v, nil
}
func eventPlain(data []byte, s jsonSpan, max int) ([]byte, error) {
	n, escaped, e := viewString(data, s, false, nil)
	if e != nil || escaped || n > max {
		return nil, eventError("invalid-string")
	}
	return data[s.start+1 : s.end-1], nil
}
