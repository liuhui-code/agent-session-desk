package terminal

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// Render emits only text and generated SGR character attributes, never raw VT
// received from the child. These attributes are terminal content, not UI chrome.
func (s Screen) Render(width, height int) string {
	return s.render(width, height, nil)
}

func (s Screen) RenderWithCopyStyles(width, height int, styles CopyStyles) string {
	return s.render(width, height, &styles)
}

func (s Screen) render(width, height int, copyStyles *CopyStyles) string {
	width = min(max(0, width), MaxWidth)
	height = min(max(0, height), MaxHeight)
	if width == 0 || height == 0 {
		return ""
	}
	rows := make([]string, height)
	for i := range rows {
		var line strings.Builder
		var roles []int
		if copyStyles != nil && s.CopyMode {
			roles = s.copyRowRoles(i, width)
		}
		if i < s.RowCount() {
			column := 0
			row := s.RowAt(i)
			for j := range row.RunCount() {
				run := row.RunAt(j)
				if roles != nil {
					line.WriteString(paintCopyRun(run, column, roles, *copyStyles))
					column += run.Width
					continue
				}
				text := renderText(run.Text)
				codes := runSGR(run)
				if codes != "" {
					line.WriteString("\x1b[" + codes + "m")
				}
				line.WriteString(text)
				if codes != "" {
					line.WriteString("\x1b[0m")
				}
			}
			if roles != nil && column < width {
				line.WriteString(paintCopyRun(Run{Text: strings.Repeat(" ", width-column), Width: width - column}, column, roles, *copyStyles))
			}
		} else if roles != nil {
			line.WriteString(paintCopyRun(Run{Text: strings.Repeat(" ", width), Width: width}, 0, roles, *copyStyles))
		}
		row := ansi.Truncate(line.String(), width, "")
		row += strings.Repeat(" ", max(0, width-ansi.StringWidth(row)))
		rows[i] = row
	}
	return strings.Join(rows, "\n")
}

func runSGR(run Run) string {
	var codes []string
	// psmux's flags encode dim,bold,italic,underline,inverse,blink,hidden,strike.
	for i, code := range []string{"2", "1", "3", "4", "7", "5", "8", "9"} {
		if i == 3 && run.Underline > 0 && run.Underline <= 5 {
			continue
		}
		if run.Flags&(1<<i) != 0 {
			codes = append(codes, code)
		}
	}
	if run.Underline > 0 && run.Underline <= 5 {
		codes = append(codes, "4:"+strconv.Itoa(int(run.Underline)))
	}
	if color := runColorSGR(run.UnderlineColor, run.packedColors[2], 58); color != "" {
		codes = append(codes, color)
	}
	if color := runColorSGR(run.Foreground, run.packedColors[0], 38); color != "" {
		codes = append(codes, color)
	}
	if color := runColorSGR(run.Background, run.packedColors[1], 48); color != "" {
		codes = append(codes, color)
	}
	return strings.Join(codes, ";")
}

func colorSGR(value string, kind int) string {
	if value == "default" || value == "" {
		return ""
	}
	if suffix, ok := strings.CutPrefix(value, "idx:"); ok {
		n, err := strconv.Atoi(suffix)
		if err == nil && n >= 0 && n <= 255 {
			return fmt.Sprintf("%d;5;%d", kind, n)
		}
	}
	if suffix, ok := strings.CutPrefix(value, "rgb:"); ok {
		parts := strings.Split(suffix, ",")
		if len(parts) != 3 {
			return ""
		}
		var rgb [3]int
		for i, part := range parts {
			n, err := strconv.Atoi(part)
			if err != nil || n < 0 || n > 255 {
				return ""
			}
			rgb[i] = n
		}
		return fmt.Sprintf("%d;2;%d;%d;%d", kind, rgb[0], rgb[1], rgb[2])
	}
	return ""
}

// Explicit copy/UI overlays override packed source colours, including default.
func runColorSGR(override string, packed uint32, kind int) string {
	if override != "" {
		return colorSGR(override, kind)
	}
	switch packed >> 24 {
	case 1:
		return fmt.Sprintf("%d;5;%d", kind, packed&255)
	case 2:
		return fmt.Sprintf("%d;2;%d;%d;%d", kind, packed>>16&255, packed>>8&255, packed&255)
	default:
		return ""
	}
}
