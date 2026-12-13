package ui

import (
	"strings"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func TestSelectionQuoteTextPreservesLiteralUnicodeAndLines(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"中文 👩🏽‍💻 é $HOME `literal`", "> 中文 👩🏽‍💻 é $HOME `literal`\n\n"},
		{"a\r\nb\rc\n\n> d\t ", "> a\n> b\n> c\n> \n> > d\t \n\n"},
		{" x\n", ">  x\n> \n\n"},
	} {
		got, e := formatSelectionQuote(tc.in)
		if e != nil || got != tc.want {
			t.Fatalf("quote=%q want=%q err=%v", got, tc.want, e)
		}
	}
}
func TestSelectionQuoteTextRejectsInvalidControlsAndOverflow(t *testing.T) {
	for _, s := range []string{"", "\xff", "a\x00b", "\x1b[31m", "\x7f", "\u009b", "\x03", strings.Repeat("x", terminal.MaxInputBytes+1), strings.Repeat("\n", terminal.MaxInputBytes/2)} {
		if got, e := formatSelectionQuote(s); e == nil || got != "" {
			t.Fatalf("accepted invalid or over-limit text: %d bytes", len(s))
		}
	}
}
func TestSelectionQuoteTextOutputByteBoundary(t *testing.T) {
	s := strings.Repeat("x", terminal.MaxInputBytes-4)
	got, e := formatSelectionQuote(s)
	if e != nil || len(got) != terminal.MaxInputBytes {
		t.Fatal("exact output boundary", len(got), e)
	}
	if _, e = formatSelectionQuote(s + "x"); e == nil {
		t.Fatal("accepted one output byte beyond native input limit")
	}
}
