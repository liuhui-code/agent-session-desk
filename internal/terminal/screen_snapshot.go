package terminal

import (
	"strings"
	"unsafe"
)

// Snapshot creates independent display storage. Managed screens prepay that
// storage in the same budget; plain legacy screens retain their existing UI
// cache bound. No terminal authority or live connection is copied.
func (s Screen) Snapshot() (Screen, bool) {
	n := uint64(unsafe.Sizeof(Screen{})+unsafe.Sizeof(screenOwner{})) + uint64(s.RowCount())*uint64(unsafe.Sizeof(Row{})) + uint64(len(s.Status)) + 256
	for i := range s.RowCount() {
		row := s.RowAt(i)
		for j := range row.RunCount() {
			r := row.RunAt(j)
			n += uint64(unsafe.Sizeof(Run{})) + uint64(len(r.Text)+len(r.Foreground)+len(r.Background)+len(r.UnderlineColor))
			if r.Link != nil {
				n += uint64(len(*r.Link)) + 32
			}
		}
	}
	n += uint64(len(s.CopyHighlights)) * uint64(unsafe.Sizeof(CopyHighlight{}))
	if s.CopyPrompt != nil {
		n += uint64(len(s.CopyPrompt.Text))
	}
	if s.Selection != nil {
		n += uint64(len(s.Selection.Mode))
	}
	copy := s
	copy.owner = nil
	if s.owner != nil {
		lease := s.owner.budget.Reserve(n)
		if lease == nil {
			return Screen{}, false
		}
		copy.owner = &screenOwner{refs: 1, lease: lease, budget: s.owner.budget}
	}
	copy.Status = strings.Clone(s.Status)
	copy.Rows = make([]Row, s.RowCount())
	for i := range s.RowCount() {
		row := s.RowAt(i)
		copy.Rows[i].Runs = make([]Run, row.RunCount())
		for j := range row.RunCount() {
			copy.Rows[i].Runs[j] = row.RunAt(j)
		}
		for j := range copy.Rows[i].Runs {
			r := &copy.Rows[i].Runs[j]
			r.Text = strings.Clone(r.Text)
			r.Foreground = strings.Clone(r.Foreground)
			r.Background = strings.Clone(r.Background)
			r.UnderlineColor = strings.Clone(r.UnderlineColor)
			if r.Link != nil {
				link := strings.Clone(*r.Link)
				r.Link = &link
			}
		}
	}
	copy.CopyHighlights = make([]CopyHighlight, len(s.CopyHighlights))
	for i := range s.CopyHighlights {
		copy.CopyHighlights[i] = s.CopyHighlights[i]
	}
	if s.CopyPrompt != nil {
		p := *s.CopyPrompt
		p.Text = strings.Clone(p.Text)
		copy.CopyPrompt = &p
	}
	if s.Selection != nil {
		v := *s.Selection
		v.Mode = strings.Clone(v.Mode)
		copy.Selection = &v
	}
	if s.CopyCursor != nil {
		v := *s.CopyCursor
		copy.CopyCursor = &v
	}
	return copy, true
}
