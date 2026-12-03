package wirev2

import (
	"bytes"
	"unicode/utf8"
)

func (p *viewPlan) decorations(data []byte) error {
	if s := p.fields[fStatus]; s.end != 0 {
		if _, e := p.text(data, s, 64*1024, nil); e != nil {
			return e
		}
	}
	label, cursor := p.fields[fLabel], p.fields[fStatusCursor]
	if (label.end == 0) != (cursor.end == 0) {
		return viewError("prompt")
	}
	if label.end != 0 {
		if !p.header.CopyMode || p.fields[fStatus].end == 0 {
			return viewError("prompt")
		}
		n, _, _ := viewString(data, p.fields[fStatus], false, nil)
		l, e := viewUint(data, label, uint64(n))
		if e != nil {
			return e
		}
		c, e := viewUint(data, cursor, uint64(n))
		if e != nil || c < l {
			return viewError("prompt")
		}
		// Check UTF-8 boundaries in decoded bytes, not cell or rune counts.
		position := 0
		validL, validC := l == 0, c == 0
		_, _, e = viewString(data, p.fields[fStatus], false, func(r rune) {
			position += utf8.RuneLen(r)
			validL = validL || position == int(l)
			validC = validC || position == int(c)
		})
		if e != nil || !validL || !validC {
			return viewError("prompt")
		}
		p.header.HasPrompt = true
		p.header.StatusLabel = uint32(l)
		p.header.StatusCursor = uint32(c)
	}
	if s := p.fields[fSelection]; s.end != 0 && !viewLiteral(data, s, "null") {
		if !p.header.CopyMode {
			return viewError("copy-state")
		}
		var f [5]jsonSpan
		if e := viewFields(data, s, func(key []byte, v jsonSpan) error {
			for i, name := range [...]string{"start_row", "start_col", "end_row", "end_col", "mode"} {
				if bytes.Equal(key, []byte(name)) {
					f[i] = v
					return nil
				}
			}
			return viewError("unknown-field")
		}); e != nil {
			return e
		}
		var values [4]uint16
		for i := 0; i < 4; i++ {
			if f[i].end == 0 {
				return viewError("selection")
			}
			limit := p.header.Cols - 1
			if i%2 == 0 {
				limit = p.header.Rows - 1
			}
			n, e := viewUint(data, f[i], uint64(limit))
			if e != nil {
				return e
			}
			values[i] = uint16(n)
		}
		if values[2] < values[0] || f[4].end == 0 {
			return viewError("selection")
		}
		switch string(data[f[4].start:f[4].end]) {
		case `"char"`:
			p.header.Selection.Mode = "char"
		case `"line"`:
			p.header.Selection.Mode = "line"
		case `"rect"`:
			p.header.Selection.Mode = "rect"
		default:
			return viewError("selection")
		}
		p.header.Selection.StartRow = values[0]
		p.header.Selection.StartCol = values[1]
		p.header.Selection.EndRow = values[2]
		p.header.Selection.EndCol = values[3]
		p.header.HasSelection = true
	}
	if s := p.fields[fCopyCursor]; s.end != 0 && !viewLiteral(data, s, "null") {
		if !p.header.CopyMode {
			return viewError("copy-state")
		}
		var row, col jsonSpan
		if e := viewFields(data, s, func(key []byte, v jsonSpan) error {
			switch string(key) {
			case "row":
				row = v
			case "col":
				col = v
			default:
				return viewError("unknown-field")
			}
			return nil
		}); e != nil {
			return e
		}
		if row.end == 0 || col.end == 0 {
			return viewError("copy-cursor")
		}
		r, e := viewUint(data, row, 65535)
		if e != nil {
			return e
		}
		c, e := viewUint(data, col, 65535)
		if e != nil {
			return e
		}
		// Preserve the existing resize behavior: an optional stale copy caret
		// is hidden, without discarding an otherwise valid search prompt.
		if r < uint64(p.header.Rows) && c < uint64(p.header.Cols) {
			p.header.HasCopyCursor = true
			p.header.CopyCursor = ViewCursor{Row: uint16(r), Col: uint16(c)}
		}
	}
	if s := p.fields[fHighlights]; s.end != 0 {
		if e := p.highlights(data, s, nil); e != nil {
			return e
		}
	}
	return nil
}
func (p *viewPlan) highlights(data []byte, s jsonSpan, out []ViewHighlight) error {
	count := 0
	err := viewArray(data, s, func(item jsonSpan) error {
		if count >= int(p.header.Rows)*int(p.header.Cols)*4 {
			return viewError("highlight-count")
		}
		var values [4]uint16
		n := 0
		if e := viewArray(data, item, func(v jsonSpan) error {
			if n >= 4 {
				return viewError("highlight")
			}
			limit := uint64(p.header.Cols - 1)
			if n == 0 {
				limit = uint64(p.header.Rows - 1)
			}
			if n == 3 {
				limit = 3
			}
			x, e := viewUint(data, v, limit)
			values[n] = uint16(x)
			n++
			return e
		}); e != nil {
			return e
		}
		if n != 4 || values[2] < values[1] || !p.header.CopyMode {
			return viewError("highlight")
		}
		if out != nil {
			out[count] = ViewHighlight{values[0], values[1], values[2], values[3]}
		}
		count++
		return nil
	})
	p.nhighlights = count
	return err
}
