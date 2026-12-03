package wirev2

import (
	"bytes"
	"unicode/utf8"
)

const (
	MaxJSONDepth      = 16
	MaxJSONFields     = 64
	MaxJSONKeyBytes   = 64
	MaxJSONBudget     = 8 * 1024 * 1024
	MaxJSONRows       = 200
	MaxJSONRunsPerRow = 500
	MaxJSONRuns       = 100000
)

type JSONUsage struct {
	Nodes, Objects, Arrays, Fields, Strings uint32
	DecodedBytes, BudgetBytes, Depth        uint32
	Rows, Runs                              uint32
}

// InspectJSON is a pre-allocation gate, not schema or binding authorization.
// BudgetBytes is a conservative admission estimate, not measured heap/RSS or
// a replacement for charging actual typed allocations in the endpoint.
func InspectJSON(kind Kind, data []byte) (JSONUsage, error) {
	return inspectJSON(kind, data, false)
}

// Typed views use their concrete capacity plan instead of the generic DOM
// quote. Only DecodeView may select this path, before semantic validation.
func inspectJSON(kind Kind, data []byte, typedView bool) (JSONUsage, error) {
	p := jsonCursor{data: data, typedView: typedView}
	if len(data) == 0 || uint64(len(data)) > uint64(logicalLimit(kind)) {
		return JSONUsage{}, p.err("message-limit")
	}
	if !utf8.Valid(data) {
		return JSONUsage{}, p.err("invalid-utf8")
	}
	p.space()
	if p.peek() != '{' {
		return JSONUsage{}, p.err("invalid-json")
	}
	if err := p.value(0, jsonAny); err != nil {
		return JSONUsage{}, err
	}
	p.space()
	if p.i != len(data) {
		return JSONUsage{}, p.err("invalid-json")
	}
	return p.usage, nil
}

type jsonRole uint8

const (
	jsonAny jsonRole = iota
	jsonRows
	jsonChanges
	jsonRuns
	jsonRow
	jsonChangedRow
	jsonRun
)

type jsonSpan struct{ start, end int }
type jsonCursor struct {
	data      []byte
	i         int
	usage     JSONUsage
	typedView bool
}

func (p *jsonCursor) err(reason string) error {
	return &Error{Phase: "json", Reason: reason, Declared: uint32(len(p.data)), Read: uint32(p.i)}
}
func (p *jsonCursor) charge(n uint32) error {
	if !p.typedView && n > MaxJSONBudget-p.usage.BudgetBytes {
		return p.err("budget-limit")
	}
	p.usage.BudgetBytes += n
	return nil
}
func (p *jsonCursor) peek() byte {
	if p.i >= len(p.data) {
		return 0
	}
	return p.data[p.i]
}
func (p *jsonCursor) space() {
	for p.i < len(p.data) {
		switch p.data[p.i] {
		case ' ', '\t', '\r', '\n':
			p.i++
		default:
			return
		}
	}
}
func (p *jsonCursor) value(depth uint32, role jsonRole) error {
	p.space()
	if role >= jsonRows && role <= jsonRuns && p.peek() != '[' {
		return p.err("collection-shape")
	}
	if role >= jsonRow && p.peek() != '{' {
		return p.err("collection-shape")
	}
	if err := p.charge(16); err != nil {
		return err
	}
	p.usage.Nodes++
	switch p.peek() {
	case '{', '[':
		if depth >= MaxJSONDepth {
			return p.err("depth-limit")
		}
		depth++
		p.usage.Depth = max(p.usage.Depth, depth)
		if p.peek() == '{' {
			return p.object(depth, role)
		}
		return p.array(depth, role)
	case '"':
		n, err := p.quoted()
		if err != nil {
			return err
		}
		if err = p.charge(24 + n); err != nil {
			return err
		}
		p.usage.Strings++
		p.usage.DecodedBytes += n
		return nil
	case 't':
		return p.literal("true")
	case 'f':
		return p.literal("false")
	case 'n':
		return p.literal("null")
	default:
		return p.number()
	}
}
func (p *jsonCursor) object(depth uint32, role jsonRole) error {
	if err := p.charge(32); err != nil {
		return err
	}
	p.usage.Objects++
	p.i++
	p.space()
	if p.peek() == '}' {
		p.i++
		return nil
	}
	var keys [MaxJSONFields]jsonSpan
	count := 0
	for {
		if count == len(keys) {
			return p.err("field-limit")
		}
		key, err := p.key()
		if err != nil {
			return err
		}
		for _, old := range keys[:count] {
			if bytes.Equal(p.data[old.start:old.end], p.data[key.start:key.end]) {
				return p.err("duplicate-key")
			}
		}
		keys[count] = key
		count++
		name := p.data[key.start:key.end]
		if !jsonAllowed(role, name) {
			return p.err("unknown-field")
		}
		if err = p.charge(16 + uint32(len(name))); err != nil {
			return err
		}
		p.usage.Fields++
		p.usage.DecodedBytes += uint32(len(name))
		p.space()
		if p.peek() != ':' {
			return p.err("invalid-json")
		}
		p.i++
		if err = p.value(depth, jsonCollection(name)); err != nil {
			return err
		}
		p.space()
		if p.peek() == '}' {
			p.i++
			return nil
		}
		if p.peek() != ',' {
			return p.err("invalid-json")
		}
		p.i++
		p.space()
	}
}
func (p *jsonCursor) array(depth uint32, role jsonRole) error {
	if err := p.charge(24); err != nil {
		return err
	}
	p.usage.Arrays++
	p.i++
	p.space()
	if p.peek() == ']' {
		p.i++
		return nil
	}
	count := uint32(0)
	for {
		child := jsonAny
		switch role {
		case jsonRows, jsonChanges:
			if count >= MaxJSONRows || p.usage.Rows >= MaxJSONRows {
				return p.err("collection-limit")
			}
			p.usage.Rows++
			child = jsonRow
			if role == jsonChanges {
				child = jsonChangedRow
			}
		case jsonRuns:
			if count >= MaxJSONRunsPerRow || p.usage.Runs >= MaxJSONRuns {
				return p.err("collection-limit")
			}
			p.usage.Runs++
			child = jsonRun
		}
		if err := p.charge(8); err != nil {
			return err
		}
		if err := p.value(depth, child); err != nil {
			return err
		}
		count++
		p.space()
		if p.peek() == ']' {
			p.i++
			return nil
		}
		if p.peek() != ',' {
			return p.err("invalid-json")
		}
		p.i++
		p.space()
	}
}
func jsonCollection(key []byte) jsonRole {
	switch string(key) {
	case "rows_v2":
		return jsonRows
	case "changes":
		return jsonChanges
	case "runs":
		return jsonRuns
	}
	return jsonAny
}
func jsonAllowed(role jsonRole, key []byte) bool {
	switch role {
	case jsonRow:
		return bytes.Equal(key, []byte("runs"))
	case jsonChangedRow:
		return bytes.Equal(key, []byte("runs")) || bytes.Equal(key, []byte("row"))
	case jsonRun:
		switch string(key) {
		case "text", "fg", "bg", "flags", "width", "link", "ul", "ulc":
			return true
		}
		return false
	}
	return true
}
