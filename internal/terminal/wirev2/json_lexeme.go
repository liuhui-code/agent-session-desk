package wirev2

import "bytes"

// Protocol keys are canonical ASCII. No decoded key buffers or hash maps are
// needed, and escapes/case aliases cannot bypass duplicate/whitelist checks.
func (p *jsonCursor) key() (jsonSpan, error) {
	if p.peek() != '"' {
		return jsonSpan{}, p.err("invalid-json")
	}
	p.i++
	start := p.i
	for p.i < len(p.data) && p.peek() != '"' {
		b := p.peek()
		if !(b >= 'a' && b <= 'z' || b >= '0' && b <= '9' || b == '_') {
			return jsonSpan{}, p.err("invalid-key")
		}
		p.i++
		if p.i-start > MaxJSONKeyBytes {
			return jsonSpan{}, p.err("field-limit")
		}
	}
	if p.i == start || p.peek() != '"' {
		return jsonSpan{}, p.err("invalid-key")
	}
	s := jsonSpan{start, p.i}
	p.i++
	return s, nil
}
func (p *jsonCursor) literal(text string) error {
	if !bytes.HasPrefix(p.data[p.i:], []byte(text)) {
		return p.err("invalid-json")
	}
	p.i += len(text)
	return nil
}
func digit(b byte) bool { return b >= '0' && b <= '9' }
func (p *jsonCursor) number() error {
	if p.peek() == '-' {
		p.i++
	}
	if p.peek() == '0' {
		p.i++
	} else {
		if p.peek() < '1' || p.peek() > '9' {
			return p.err("invalid-json")
		}
		for digit(p.peek()) {
			p.i++
		}
	}
	if p.peek() == '.' {
		p.i++
		if !digit(p.peek()) {
			return p.err("invalid-json")
		}
		for digit(p.peek()) {
			p.i++
		}
	}
	if p.peek() == 'e' || p.peek() == 'E' {
		p.i++
		if p.peek() == '+' || p.peek() == '-' {
			p.i++
		}
		if !digit(p.peek()) {
			return p.err("invalid-json")
		}
		for digit(p.peek()) {
			p.i++
		}
	}
	return nil
}
func (p *jsonCursor) hex4() (uint32, error) {
	var n uint32
	for j := 0; j < 4; j++ {
		if p.i >= len(p.data) {
			return 0, p.err("invalid-json")
		}
		b := p.peek()
		p.i++
		var v byte
		switch {
		case b >= '0' && b <= '9':
			v = b - '0'
		case b >= 'a' && b <= 'f':
			v = b - 'a' + 10
		case b >= 'A' && b <= 'F':
			v = b - 'A' + 10
		default:
			return 0, p.err("invalid-json")
		}
		n = n*16 + uint32(v)
	}
	return n, nil
}
func (p *jsonCursor) quoted() (uint32, error) {
	p.i++
	var decoded uint32
	for p.i < len(p.data) {
		b := p.peek()
		p.i++
		switch {
		case b == '"':
			return decoded, nil
		case b < 0x20:
			return 0, p.err("invalid-json")
		case b == '\\':
			if p.i == len(p.data) {
				return 0, p.err("invalid-json")
			}
			e := p.peek()
			p.i++
			switch e {
			case '"', '\\', '/', 'b', 'f', 'n', 'r', 't':
				decoded++
			case 'u':
				u, err := p.hex4()
				if err != nil {
					return 0, err
				}
				if u >= 0xD800 && u <= 0xDBFF {
					if !bytes.HasPrefix(p.data[p.i:], []byte(`\u`)) {
						return 0, p.err("invalid-json")
					}
					p.i += 2
					v, err := p.hex4()
					if err != nil {
						return 0, err
					}
					if v < 0xDC00 || v > 0xDFFF {
						return 0, p.err("invalid-json")
					}
					decoded += 4
				} else if u >= 0xDC00 && u <= 0xDFFF {
					return 0, p.err("invalid-json")
				} else if u < 0x80 {
					decoded++
				} else if u < 0x800 {
					decoded += 2
				} else {
					decoded += 3
				}
			default:
				return 0, p.err("invalid-json")
			}
		default:
			decoded++ // Whole input UTF-8 is validated before this scan.
		}
	}
	return 0, p.err("invalid-json")
}
