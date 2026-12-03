package wirev2

import (
	"bytes"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

// These iterators only run after inspectJSON has validated syntax, canonical
// keys, UTF-8, depth and collection counts. Spans borrow the immutable payload.
func viewSpace(data []byte, i int) int {
	for i < len(data) && (data[i] == ' ' || data[i] == '\n' || data[i] == '\r' || data[i] == '\t') {
		i++
	}
	return i
}
func viewEnd(data []byte, i int) int {
	depth, quoted := 0, false
	for j := i; j < len(data); j++ {
		b := data[j]
		if quoted {
			if b == '\\' {
				j++
			} else if b == '"' {
				quoted = false
				if depth == 0 {
					return j + 1
				}
			}
			continue
		}
		switch b {
		case '"':
			quoted = true
		case '{', '[':
			depth++
		case '}', ']':
			if depth == 0 {
				return j
			}
			depth--
			if depth == 0 {
				return j + 1
			}
		case ',', ' ', '\n', '\r', '\t':
			if depth == 0 {
				return j
			}
		}
	}
	return len(data)
}
func viewFields(data []byte, s jsonSpan, visit func([]byte, jsonSpan) error) error {
	if s.end-s.start < 2 || data[s.start] != '{' {
		return viewError("shape")
	}
	i := viewSpace(data, s.start+1)
	for data[i] != '}' {
		start := i + 1
		i = start
		for data[i] != '"' {
			i++
		}
		key := data[start:i]
		i = viewSpace(data, i+1) + 1 // validated colon
		i = viewSpace(data, i)
		end := viewEnd(data, i)
		if err := visit(key, jsonSpan{i, end}); err != nil {
			return err
		}
		i = viewSpace(data, end)
		if data[i] == ',' {
			i = viewSpace(data, i+1)
		}
	}
	return nil
}
func viewArray(data []byte, s jsonSpan, visit func(jsonSpan) error) error {
	if s.end-s.start < 2 || data[s.start] != '[' {
		return viewError("shape")
	}
	i := viewSpace(data, s.start+1)
	for data[i] != ']' {
		end := viewEnd(data, i)
		if err := visit(jsonSpan{i, end}); err != nil {
			return err
		}
		i = viewSpace(data, end)
		if data[i] == ',' {
			i = viewSpace(data, i+1)
		}
	}
	return nil
}
func viewError(reason string) error { return &Error{Phase: "view", Reason: reason} }
func viewUint(data []byte, s jsonSpan, limit uint64) (uint64, error) {
	if s.end == s.start {
		return 0, viewError("number")
	}
	var n uint64
	for _, b := range data[s.start:s.end] {
		if !digit(b) || uint64(b-'0') > limit || n > (limit-uint64(b-'0'))/10 {
			return 0, viewError("number")
		}
		n = n*10 + uint64(b-'0')
	}
	return n, nil
}
func viewBool(data []byte, s jsonSpan) (bool, error) {
	switch string(data[s.start:s.end]) {
	case "true":
		return true, nil
	case "false":
		return false, nil
	default:
		return false, viewError("boolean")
	}
}

// viewString validates and counts decoded bytes without creating a string.
// The optional sink is used only with a prepaid, exactly sized arena.
func viewString(data []byte, s jsonSpan, controls bool, sink func(rune)) (int, bool, error) {
	if s.end-s.start < 2 || data[s.start] != '"' {
		return 0, false, viewError("string")
	}
	n, escaped := 0, false
	for i := s.start + 1; i < s.end-1; {
		r, size := utf8.DecodeRune(data[i : s.end-1])
		i += size
		if r == '\\' {
			escaped = true
			e := data[i]
			i++
			switch e {
			case '"', '\\', '/':
				r = rune(e)
			case 'b':
				r = '\b'
			case 'f':
				r = '\f'
			case 'n':
				r = '\n'
			case 'r':
				r = '\r'
			case 't':
				r = '\t'
			case 'u':
				p := jsonCursor{data: data, i: i}
				u, _ := p.hex4()
				i = p.i
				r = rune(u)
				if u >= 0xD800 && u <= 0xDBFF {
					p.i += 2
					v, _ := p.hex4()
					i = p.i
					r = utf16.DecodeRune(rune(u), rune(v))
				}
			}
		}
		if !controls && unicode.IsControl(r) {
			return 0, escaped, viewError("control-character")
		}
		n += utf8.RuneLen(r)
		if sink != nil {
			sink(r)
		}
	}
	return n, escaped, nil
}
func viewLiteral(data []byte, s jsonSpan, text string) bool {
	return bytes.Equal(data[s.start:s.end], []byte(text))
}
