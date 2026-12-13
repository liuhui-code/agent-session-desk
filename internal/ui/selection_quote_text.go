package ui

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

var errSelectionQuoteText = errors.New("selection quote is invalid or exceeds native input limit")

// Measure before allocating. Normalization changes only CRLF/CR line breaks;
// the reference is literal text, with no template or shell interpolation.
func formatSelectionQuote(text string) (string, error) {
	if len(text) == 0 || len(text) > terminal.MaxInputBytes || !utf8.ValidString(text) {
		return "", errSelectionQuoteText
	}
	n := 4 // first quote prefix and two final LF separators
	for i := 0; i < len(text); {
		r, size := utf8.DecodeRuneInString(text[i:])
		i += size
		if unicode.IsControl(r) && r != '\t' && r != '\r' && r != '\n' {
			return "", errSelectionQuoteText
		}
		if r == '\r' {
			if i < len(text) && text[i] == '\n' {
				i++
			}
			r = '\n'
		}
		if r == '\n' {
			n += 3
		} else {
			n += size
		}
		if n > terminal.MaxInputBytes {
			return "", errSelectionQuoteText
		}
	}
	var b strings.Builder
	b.Grow(n)
	b.WriteString("> ")
	for i := 0; i < len(text); {
		r, size := utf8.DecodeRuneInString(text[i:])
		i += size
		if r == '\r' {
			if i < len(text) && text[i] == '\n' {
				i++
			}
			r = '\n'
		}
		if r == '\n' {
			b.WriteString("\n> ")
		} else {
			b.WriteRune(r)
		}
	}
	b.WriteString("\n\n")
	return b.String(), nil
}
