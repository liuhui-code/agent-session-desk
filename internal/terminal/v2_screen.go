package terminal

import (
	"unsafe"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

// ProjectV2Screen borrows immutable strings from a retained typed owner and
// pays metadata before allocation. Rows borrow the one packed typed owner;
// rendering never materializes a second whole-screen run array. It grants no input.
func ProjectV2Screen(v *wirev2.DecodedView) (Screen, error) {
	if v == nil || !v.Retain() {
		return Screen{}, wirev2.NewFailure("screen", "owner-ended", 0, 0, nil)
	}
	h := v.Header()
	if h.Delta {
		v.Release()
		return Screen{}, wirev2.NewFailure("screen", "checkpoint-required", 0, 0, nil)
	}
	cost := uint64(unsafe.Sizeof(Screen{})+unsafe.Sizeof(screenOwner{})) + uint64(len(v.Highlights()))*uint64(unsafe.Sizeof(CopyHighlight{})) + 256
	lease := v.ProjectionBudget().Reserve(cost)
	if lease == nil {
		v.Release()
		return Screen{}, wirev2.NewFailure("screen", "budget-limit", 0, 0, nil)
	}
	s := Screen{Program: h.Program, Width: int(h.Cols), Height: int(h.Rows), Cursor: projectCursor(h.Cursor), AlternateScreen: h.AlternateScreen, WantsMouse: h.WantsMouse, CopyMode: h.CopyMode, ScrollbackOffset: h.ScrollOffset, Status: h.Status}
	s.Cursor.Visible = s.Cursor.Visible && !h.CopyMode && h.ScrollOffset == 0
	s.owner = &screenOwner{refs: 1, view: v, lease: lease, budget: v.ProjectionBudget(), live: true, frame: FrameIdentity{h.Scope.Binding, h.Epoch, h.Seq}}
	if h.HasPrompt {
		s.CopyPrompt = &CopyPrompt{h.Status, int(h.StatusLabel), int(h.StatusCursor)}
	}
	if h.HasSelection {
		r := h.Selection
		s.Selection = &Selection{int(r.StartRow), int(r.StartCol), int(r.EndRow), int(r.EndCol), r.Mode}
	}
	if h.HasCopyCursor {
		c := projectCursor(h.CopyCursor)
		s.CopyCursor = &c
	}
	s.CopyHighlights = make([]CopyHighlight, len(v.Highlights()))
	for i, r := range v.Highlights() {
		s.CopyHighlights[i] = CopyHighlight{int(r.Row), int(r.Start), int(r.End), int(r.Kind)}
	}
	return s, nil
}
func projectCursor(c wirev2.ViewCursor) Cursor {
	return Cursor{int(c.Col), int(c.Row), !c.Hidden, int(c.Shape)}
}
