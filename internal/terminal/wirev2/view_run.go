package wirev2

import (
	"bytes"
	"unicode/utf8"
)

// String storage has one immutable wire owner and one prepaid escape arena.
// No unsafe aliases or per-field decoded string allocation are required.
type viewArena struct {
	raw     string
	bytes   []byte
	decoded string
	offset  int
	fill    bool
}

func (a *viewArena) text(data []byte, s jsonSpan) string {
	if bytes.IndexByte(data[s.start:s.end], '\\') < 0 {
		return a.raw[s.start+1 : s.end-1]
	}
	start := a.offset
	_, _, _ = viewString(data, s, true, func(r rune) {
		if a.fill {
			n := utf8.EncodeRune(a.bytes[a.offset:], r)
			a.offset += n
		} else {
			a.offset += utf8.RuneLen(r)
		}
	})
	if a.fill {
		return ""
	}
	return a.decoded[start:a.offset]
}
func (p *viewPlan) text(data []byte, s jsonSpan, limit int, a *viewArena) (string, error) {
	n, escaped, e := viewString(data, s, false, nil)
	if e != nil {
		return "", e
	}
	if n > limit {
		return "", viewError("string-limit")
	}
	if a == nil {
		if escaped {
			p.escaped += n
		}
		return "", nil
	}
	return a.text(data, s), nil
}
func (p *viewPlan) run(data []byte, s jsonSpan, a *viewArena) (ViewRun, error) {
	var r ViewRun
	var fields [8]jsonSpan
	if err := viewFields(data, s, func(key []byte, v jsonSpan) error {
		for i, name := range [...]string{"text", "fg", "bg", "flags", "width", "link", "ul", "ulc"} {
			if bytes.Equal(key, []byte(name)) {
				fields[i] = v
				return nil
			}
		}
		return viewError("unknown-field")
	}); err != nil {
		return r, err
	}
	for i := 0; i < 5; i++ {
		if fields[i].end == 0 {
			return r, viewError("missing-run-field")
		}
	}
	var err error
	r.Text, err = p.text(data, fields[0], MaxView, a)
	if err != nil {
		return r, err
	}
	width, e := viewUint(data, fields[4], uint64(p.header.Cols))
	if e != nil {
		return r, e
	}
	r.Width = uint16(width)
	n, _, _ := viewString(data, fields[0], false, nil)
	if width == 0 && n != 0 {
		return r, viewError("cell-bounds")
	}
	flags, e := viewUint(data, fields[3], 255)
	if e != nil {
		return r, e
	}
	r.Flags = uint8(flags)
	r.Foreground, e = viewColor(data, fields[1])
	if e != nil {
		return r, e
	}
	r.Background, e = viewColor(data, fields[2])
	if e != nil {
		return r, e
	}
	if fields[6].end != 0 {
		n, e := viewUint(data, fields[6], 5)
		if e != nil {
			return r, e
		}
		r.Underline = uint8(n)
	}
	if fields[7].end != 0 {
		r.UnderlineColor, e = viewColor(data, fields[7])
		if e != nil {
			return r, e
		}
	}
	if fields[5].end != 0 {
		s := fields[5]
		// null is absence; invalid explicit metadata retains HasLink and never
		// authorizes interpreting a displayed filename as the explicit target.
		if !viewLiteral(data, s, "null") {
			if data[s.start] != '"' {
				return r, viewError("string")
			}
			r.HasLink = true
			n, _, e := viewString(data, s, false, nil)
			if e == nil && n <= maxViewLink && n <= maxViewLinks-p.links {
				p.links += n
				r.Link, e = p.text(data, s, maxViewLink, a)
				if e != nil {
					return r, e
				}
			}
		}
	}
	return r, nil
}
func viewColor(data []byte, s jsonSpan) (ViewColor, error) {
	var decoded [32]byte
	n := 0
	length, _, e := viewString(data, s, false, func(r rune) {
		if r < 128 && n < len(decoded) {
			decoded[n] = byte(r)
		}
		n++
	})
	if e != nil || length != n || n > len(decoded) {
		return 0, viewError("color")
	}
	color := decoded[:n]
	if bytes.Equal(color, []byte("default")) {
		return 0, nil
	}
	if bytes.HasPrefix(color, []byte("idx:")) {
		i, e := viewUint(color, jsonSpan{4, len(color)}, 255)
		if e == nil {
			return ViewColor(1<<24 | i), nil
		}
	}
	if bytes.HasPrefix(color, []byte("rgb:")) {
		start := 4
		var packed uint32
		for j := 0; j < 3; j++ {
			end := start
			for end < len(color) && color[end] != ',' {
				end++
			}
			i, e := viewUint(color, jsonSpan{start, end}, 255)
			if e != nil {
				return 0, viewError("color")
			}
			packed = packed<<8 | uint32(i)
			if j < 2 && end == len(color) || j == 2 && end != len(color) {
				return 0, viewError("color")
			}
			start = end + 1
		}
		return ViewColor(2<<24 | packed), nil
	}
	return 0, viewError("color")
}
