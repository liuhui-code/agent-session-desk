package terminal

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
)

// DisplayCell maps a whole rendered grapheme (including both cells of a wide
// glyph) to byte offsets. It is a Go render projection, not native pane cells:
// rows_v2 supplies only total run widths, without a per-cell or wrap map.
type DisplayCell struct {
	Start, End int
	Link       *string
	Hidden     bool
}

type DisplayLine struct {
	Text  string
	Cells []DisplayCell
}

func renderText(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, text)
}

// DisplayLine follows Render's text sanitation and grapheme truncation. It is
// built only on demand, never retained as an additional screen/history cache.
func (r Row) DisplayLine(width int) (DisplayLine, bool) {
	if width <= 0 || width > MaxWidth {
		return DisplayLine{}, false
	}
	type span struct {
		start, end int
		link       *string
		hidden     bool
	}
	var text strings.Builder
	var spans []span
	for i := range r.RunCount() {
		run := r.RunAt(i)
		if !utf8.ValidString(run.Text) || len(run.Text) > 64*1024-text.Len() {
			return DisplayLine{}, false
		}
		start := text.Len()
		text.WriteString(renderText(run.Text))
		spans = append(spans, span{start, text.Len(), run.Link, run.Flags&64 != 0})
	}
	line := DisplayLine{Text: text.String()}
	index := 0
	for pos := 0; pos < len(line.Text); {
		cluster, cells := ansi.FirstGraphemeCluster(line.Text[pos:], ansi.GraphemeWidth)
		size := len(cluster)
		if size <= 0 {
			return DisplayLine{}, false
		}
		if len(line.Cells)+cells > width {
			break
		} // Render never paints half a glyph.
		cell := DisplayCell{Start: pos, End: pos + size}
		for index < len(spans) && spans[index].end <= pos {
			index++
		}
		if index < len(spans) {
			cell.Link = spans[index].link
		}
		for j := index; j < len(spans) && spans[j].start < pos+size; j++ {
			cell.Hidden = cell.Hidden || spans[j].hidden
			// A grapheme split across different link attributes is ambiguous.
			if !sameLink(cell.Link, spans[j].link) {
				cell.Hidden = true
			}
		}
		for range cells {
			line.Cells = append(line.Cells, cell)
		}
		pos += size
	}
	return line, true
}

func sameLink(a, b *string) bool { return a == b || (a != nil && b != nil && *a == *b) }
