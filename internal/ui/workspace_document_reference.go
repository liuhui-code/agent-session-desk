package ui

import (
	"strings"

	"github.com/liuhui-code/agent-session-desk/internal/document"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func (m *Model) workspaceDocumentReference(x, y, width int) (string, bool) {
	w := m.workspace
	row := w.screen.RowAt(y)
	// Copy painting advances between runs by native widths. Without a cell map,
	// disagreeing native/render widths cannot safely identify a visible target.
	if w.screen.CopyMode && !documentCopyWidthsMatch(row) {
		return "", false
	}
	line, ok := row.DisplayLine(width)
	if !ok || x >= len(line.Cells) || line.Cells[x].Hidden {
		return "", false
	}
	cell := line.Cells[x]
	// Explicit targets are authoritative, even when invalid. The caller consumes
	// and validates them; never reinterpret a misleading display label instead.
	if cell.Link != nil {
		return *cell.Link, true
	}
	ref, ok := document.AtByte(line.Text, cell.Start)
	if !ok {
		return "", false
	}
	first, last := -1, -1
	for col, c := range line.Cells {
		if c.End <= ref.Start || c.Start >= ref.End {
			continue
		}
		if c.Hidden || c.Link != nil || c.Start < ref.Start || c.End > ref.End {
			return "", false
		}
		if first < 0 {
			first = col
		}
		last = col
	}
	if first < 0 || line.Cells[first].Start != ref.Start || line.Cells[last].End != ref.End {
		return "", false
	}
	if !ref.Delimited {
		// An adjacent unmatched quote/backtick belongs to incomplete syntax;
		// do not reinterpret its apparent filename as an independent bare token.
		if (ref.Start > 0 && strings.ContainsAny(line.Text[ref.Start-1:ref.Start], "`\"'")) ||
			(ref.End < len(line.Text) && strings.ContainsAny(line.Text[ref.End:ref.End+1], "`\"'")) {
			return "", false
		}
		// No rows_v2 wrap map: a bare token touching the right edge may continue
		// below. Only a separator inside this row establishes its right boundary.
		if last+1 >= width {
			return "", false
		}
		if first == 0 && y > 0 && documentRowFull(w.screen.RowAt(y-1), width) {
			return "", false
		}
	}
	return ref.Text, true
}

func documentCopyWidthsMatch(row terminal.Row) bool {
	for j := range row.RunCount() {
		run := row.RunAt(j)
		line, ok := (terminal.Row{Runs: []terminal.Run{run}}).DisplayLine(terminal.MaxWidth)
		if !ok || len(line.Cells) != run.Width {
			return false
		}
		end := 0
		if len(line.Cells) > 0 {
			end = line.Cells[len(line.Cells)-1].End
		}
		if end != len(line.Text) {
			return false
		}
	}
	return true
}

func documentRowFull(row terminal.Row, width int) bool {
	line, ok := row.DisplayLine(width)
	if !ok {
		return true
	}
	if len(line.Cells) < width {
		end := 0
		if len(line.Cells) > 0 {
			end = line.Cells[len(line.Cells)-1].End
		}
		return strings.TrimSpace(line.Text[end:]) != ""
	}
	last := line.Cells[width-1]
	return last.Hidden || strings.TrimSpace(line.Text[last.Start:last.End]) != ""
}
