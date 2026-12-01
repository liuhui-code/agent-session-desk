package terminal_test

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func TestDisplayCellProjectionMatchesRenderedGraphemes(t *testing.T) {
	a, b := "file:///synthetic/a.md", "file:///synthetic/b.md"
	row := terminal.Row{Runs: []terminal.Run{{Text: "中", Width: 2, Link: &a}, {Text: "文", Width: 2, Link: &b}, {Text: "e\u0301 ", Width: 2}}}
	line, ok := row.DisplayLine(5)
	if !ok || len(line.Cells) != 5 {
		t.Fatal(line, ok)
	}
	for col, want := range []string{a, a, b, b, ""} {
		c := line.Cells[col]
		got := ""
		if c.Link != nil {
			got = *c.Link
		}
		if got != want {
			t.Fatal(col, got, want)
		}
	}
	if line.Cells[0].Start != line.Cells[1].Start || line.Cells[2].Start != line.Cells[3].Start || line.Text[line.Cells[4].Start:line.Cells[4].End] != "e\u0301" {
		t.Fatal("one grapheme split across display cells", line)
	}
	painted := ansi.Strip((terminal.Screen{Rows: []terminal.Row{row}}).Render(5, 1))
	if painted != "中文e\u0301" {
		t.Fatal("render expectation", painted)
	}
	clipped, _ := row.DisplayLine(3)
	if len(clipped.Cells) != 2 || strings.TrimSpace(ansi.Strip((terminal.Screen{Rows: []terminal.Row{row}}).Render(3, 1))) != "中" {
		t.Fatal("half glyph painted/hit", clipped)
	}
}

func TestDisplayProjectionHidesConflictingSameCellTargets(t *testing.T) {
	a, b := "file:///a.md", "file:///b.md"
	for _, row := range []terminal.Row{
		{Runs: []terminal.Run{{Text: "x", Width: 1, Link: &a}, {Text: "\u0301", Width: 0, Link: &b}}},
		{Runs: []terminal.Run{{Text: "中", Width: 2, Link: &a, Flags: 64}}},
	} {
		line, ok := row.DisplayLine(10)
		if !ok || len(line.Cells) == 0 {
			t.Fatal(line, ok)
		}
		for _, c := range line.Cells {
			if !c.Hidden {
				t.Fatal("hidden or conflicting attribute escaped", c)
			}
		}
	}
}
