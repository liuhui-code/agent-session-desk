package ui

import (
	"strings"
	"unicode/utf8"

	"github.com/liuhui-code/agent-session-desk/internal/document"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

type documentRange struct{ row, start, end int }

type documentHit struct {
	documentRange
	ref string
}

func (m *Model) workspaceDocumentAt(x, y int) (documentHit, bool) {
	w := m.workspace
	if !w.focused || w.conn == nil || w.busy || w.err != nil || w.transition != workspaceIdle || w.active < 0 || w.active >= len(w.tabs) ||
		w.programPointer != nil || w.copyPointer != nil || w.split.dragging || w.screen.CopyPrompt != nil || !terminal.FrameSynchronized(w.conn, w.screen) {
		return documentHit{}, false
	}
	g := m.workspaceGeometry()
	x, y = x-g.x, y-g.y
	width, height := min(g.width, w.screen.Width), min(g.height, w.screen.Height)
	if x < 0 || x >= width || y < 0 || y >= height || y >= w.screen.RowCount() {
		return documentHit{}, false
	}
	return m.workspaceDocumentReference(x, y, width)
}

func (m *Model) workspaceDocumentReference(x, y, width int) (documentHit, bool) {
	w := m.workspace
	row := w.screen.RowAt(y)
	// Copy painting advances between runs by native widths. Without a cell map,
	// disagreeing native/render widths cannot safely identify a visible target.
	if w.screen.CopyMode && !documentCopyWidthsMatch(row) {
		return documentHit{}, false
	}
	line, ok := row.DisplayLine(width)
	if !ok || x >= len(line.Cells) || line.Cells[x].Hidden {
		return documentHit{}, false
	}
	cell := line.Cells[x]
	// Explicit targets are authoritative, even when invalid. The caller consumes
	// and validates them; never reinterpret a misleading display label instead.
	if cell.Link != nil {
		match := func(c terminal.DisplayCell) bool {
			return !c.Hidden && c.Link != nil && *c.Link == *cell.Link
		}
		start, end := x, x+1
		for start > 0 && match(line.Cells[start-1]) {
			start--
		}
		for end < len(line.Cells) && match(line.Cells[end]) {
			end++
		}
		return documentHit{documentRange{y, start, end}, *cell.Link}, true
	}
	ref, ok := document.AtByte(line.Text, cell.Start)
	if !ok {
		return documentHit{}, false
	}
	first, last := -1, -1
	for col, c := range line.Cells {
		if c.End <= ref.Start || c.Start >= ref.End {
			continue
		}
		if c.Hidden || c.Link != nil || c.Start < ref.Start || c.End > ref.End {
			return documentHit{}, false
		}
		if first < 0 {
			first = col
		}
		last = col
	}
	if first < 0 || line.Cells[first].Start != ref.Start || line.Cells[last].End != ref.End {
		return documentHit{}, false
	}
	if !ref.Delimited {
		// An adjacent unmatched quote/backtick belongs to incomplete syntax;
		// do not reinterpret its apparent filename as an independent bare token.
		previous, _ := utf8.DecodeLastRuneInString(line.Text[:ref.Start])
		next, _ := utf8.DecodeRuneInString(line.Text[ref.End:])
		if strings.ContainsRune("`\"'“”‘’", previous) || strings.ContainsRune("`\"'“”‘’", next) {
			return documentHit{}, false
		}
		// No rows_v2 wrap map: a bare token touching the right edge may continue
		// below. Only a separator inside this row establishes its right boundary.
		if last+1 >= width {
			return documentHit{}, false
		}
		if first == 0 && y > 0 && documentRowFull(w.screen.RowAt(y-1), width) {
			return documentHit{}, false
		}
	}
	return documentHit{documentRange{y, first, last + 1}, ref.Text}, true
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
