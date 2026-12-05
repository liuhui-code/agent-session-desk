package wirev2

import "unsafe"

type deltaImageRow struct {
	raw  string
	runs []ViewRun
}

// Preserve the existing typed absence/invalid-target marker. Re-admitting raw
// link text could otherwise activate a target masked in the prior complete
// image when an unrelated row frees link budget. Never fall back to the label.
func (row deltaImageRow) emit(emit func(string)) bool {
	masked := false
	for _, r := range row.runs {
		masked = masked || r.HasLink && r.Link == ""
	}
	if !masked {
		emit(row.raw)
		return true
	}
	data := unsafe.Slice(unsafe.StringData(row.raw), len(row.raw)) // retained immutable input
	index := 0
	emit("[")
	err := viewArray(data, jsonSpan{0, len(data)}, func(s jsonSpan) error {
		if index >= len(row.runs) {
			return viewError("capacity-plan")
		}
		if index != 0 {
			emit(",")
		}
		r := row.runs[index]
		index++
		if !r.HasLink || r.Link != "" {
			emit(row.raw[s.start:s.end])
			return nil
		}
		var link jsonSpan
		if err := viewFields(data, s, func(key []byte, value jsonSpan) error {
			if string(key) == "link" {
				link = value
			}
			return nil
		}); err != nil {
			return err
		}
		if link.end == 0 {
			return viewError("capacity-plan")
		}
		emit(row.raw[s.start:link.start])
		emit(`""`)
		emit(row.raw[link.end:s.end])
		return nil
	})
	emit("]")
	return err == nil && index == len(row.runs)
}
