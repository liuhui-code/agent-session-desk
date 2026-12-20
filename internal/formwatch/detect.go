// Package formwatch recognizes a deliberately narrow terminal confirmation
// shape. It supplies uncertain presentation hints, never authorization.
package formwatch

import (
	"crypto/sha256"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

const MaxScanBytes = terminal.MaxFormScanBytes
const maxScanRuns = 4096

// detect returns only a digest. No prompt text escapes this bounded scan.
// known=false means browsing, incomplete/ambiguous observation or scan budget;
// it must never be interpreted as a confirmed disappearance.
func detect(s terminal.Screen) ([32]byte, bool, bool) {
	d, f, k, _ := detectKind(s)
	return d, f, k
}

func detectKind(s terminal.Screen) (digest [32]byte, found, known bool, kind string) {
	if s.CopyMode || s.ScrollbackOffset != 0 || s.CopyPrompt != nil ||
		s.Width < 1 || s.Width > terminal.MaxWidth || s.Height < 1 || s.Height > terminal.MaxHeight ||
		s.Cursor.Y < 0 || s.Cursor.Y >= s.Height || s.Cursor.X < 0 || s.Cursor.X >= s.Width || s.RowCount() > s.Height {
		return digest, false, false, ""
	}
	var lines [terminal.MaxHeight]string
	bytes, rawBytes, runs := 0, 0, 0
	// The grid can contribute at most one byte of ASCII padding per cell.
	rawLimit := MaxScanBytes + s.Width*s.Height
	for y := range s.RowCount() {
		row := s.RowAt(y)
		var b strings.Builder
		for j := range row.RunCount() {
			r := row.RunAt(j)
			runs++
			if len(r.Text) > MaxScanBytes-b.Len() || len(r.Text) > rawLimit-rawBytes ||
				runs > maxScanRuns || r.Flags&64 != 0 || !utf8.ValidString(r.Text) {
				return digest, false, false, ""
			}
			rawBytes += len(r.Text)
			for _, c := range r.Text {
				if unicode.IsControl(c) {
					return digest, false, false, ""
				}
			}
			b.WriteString(r.Text)
		}
		lines[y] = strings.TrimRight(b.String(), " ")
		bytes += len(lines[y])
		if bytes > MaxScanBytes {
			return digest, false, false, ""
		}
	}
	if o := scanPickers(lines[:s.Height]); o.Found || !o.Known {
		return o.Digest, o.Found, o.Known, o.Kind
	}
	if !s.Cursor.Visible {
		// A hidden cursor is normal in a selector and during work. It cannot
		// validate legacy inline input, but an absent selector may clear a hint.
		for _, line := range lines[:s.Height] {
			if confirmation(line) {
				return digest, false, false, ""
			}
		}
		return digest, false, true, ""
	}
	// Codex's normal composer has status/help rows below the cursor. Those
	// rows are not an incomplete legacy prompt, and must allow modal clearing.
	if s.Cursor.X >= 2 && strings.TrimSpace(lines[s.Cursor.Y]) == "› Ask Codex to do anything" {
		for _, line := range lines[s.Cursor.Y+1 : s.Height] {
			if strings.Contains(line, "for agents · ? for shortcuts") {
				return digest, false, true, ""
			}
		}
	}
	y := s.Cursor.Y
	for _, line := range lines[y+1 : s.Height] {
		if strings.TrimSpace(line) != "" {
			return digest, false, false, ""
		}
	}
	if lines[y] == "" && s.Cursor.X == 0 && y > 0 {
		y--
	}
	text := lines[y]
	if !confirmation(text) {
		// An answer being edited on the next line isn't evidence of completion.
		if y > 0 && confirmation(lines[y-1]) {
			return digest, false, false, ""
		}
		return digest, false, true, ""
	}
	// Require a complete, non-wrapping line and the cursor at its input edge.
	line, ok := s.RowAt(y).DisplayLine(s.Width)
	if !ok {
		return digest, false, false, ""
	}
	end := 0
	for i, cell := range line.Cells {
		if cell.Hidden {
			return digest, false, false, ""
		}
		if strings.TrimSpace(line.Text[cell.Start:cell.End]) != "" {
			end = i + 1
		}
	}
	if end >= s.Width || (y == s.Cursor.Y && s.Cursor.X < end) {
		return digest, false, false, ""
	}
	// rows_v2 has no reliable isWrapped flag. A full preceding row could
	// continue into this question, so do not guess a new logical prompt boundary.
	if y > 0 {
		previous, ok := s.RowAt(y - 1).DisplayLine(s.Width)
		if !ok {
			return digest, false, false, ""
		}
		for i, cell := range previous.Cells {
			if i == s.Width-1 && strings.TrimSpace(previous.Text[cell.Start:cell.End]) != "" {
				return digest, false, false, ""
			}
		}
	}
	fenced := false
	for i := 0; i < y; i++ {
		t := strings.TrimSpace(lines[i])
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			fenced = !fenced
		}
		if i >= y-2 {
			t = strings.ToLower(t)
			for _, marker := range []string{"example", "sample", "示例", "引用"} {
				if strings.Contains(t, marker) {
					return digest, false, true, ""
				}
			}
		}
	}
	if fenced {
		return digest, false, true, ""
	}
	return sha256.Sum256([]byte(text)), true, true, ""
}

func confirmation(text string) bool {
	if len(text) < 10 || len(text) > 512 || text != strings.TrimSpace(text) {
		return false
	}
	lower := strings.ToLower(text)
	if !strings.HasSuffix(lower, " [y/n]") {
		return false
	}
	question := strings.TrimSuffix(lower, " [y/n]")
	if !strings.HasSuffix(question, "?") {
		return false
	}
	for _, prefix := range []string{"allow ", "continue?", "continue ", "proceed?", "proceed ", "do you ", "are you ", "would you "} {
		if strings.HasPrefix(question, prefix) {
			return true
		}
	}
	return false
}
