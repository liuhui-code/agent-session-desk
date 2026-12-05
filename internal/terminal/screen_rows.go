package terminal

import "github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"

// Row is either legacy owned runs or a borrowed packed typed row. All access
// requires the original Screen owner to stay alive; RunAt does not retain it.
type Row struct {
	Runs   []Run `json:"runs"`
	packed []wirev2.ViewRun
}

func (s Screen) RowCount() int {
	if s.owner != nil && s.owner.view != nil {
		return len(s.owner.view.Rows())
	}
	return len(s.Rows)
}
func (s Screen) RowAt(index int) Row {
	if index < 0 || index >= s.RowCount() {
		return Row{}
	}
	if s.owner != nil && s.owner.view != nil {
		return Row{packed: s.owner.view.Rows()[index].Runs}
	}
	return s.Rows[index]
}
func (r Row) RunCount() int {
	if r.packed != nil {
		return len(r.packed)
	}
	return len(r.Runs)
}
func (r Row) RunAt(index int) Run {
	if index < 0 || index >= r.RunCount() {
		return Run{}
	}
	if r.packed == nil {
		return r.Runs[index]
	}
	v := &r.packed[index]
	run := Run{Text: v.Text, Width: int(v.Width), Flags: v.Flags, Underline: v.Underline, packedColors: [3]uint32{uint32(v.Foreground), uint32(v.Background), uint32(v.UnderlineColor)}}
	if v.HasLink {
		run.Link = &v.Link
	}
	return run
}
