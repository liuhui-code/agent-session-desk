package document

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Visible prose separators delimit bare paths. Names containing these marks or
// whitespace need Markdown/ASCII quotes; delimited targets are parsed first.
func proseSeparator(r rune) bool { return strings.ContainsRune("，。；：！？、", r) }

// A parenthesized path separated from preceding text is self-contained. A
// parenthesis adjoining an earlier path fragment can still be its filename.
func parenthesizedReference(text string, start, end int) bool {
	if start < 1 || end >= len(text) {
		return false
	}
	left, size := utf8.DecodeLastRuneInString(text[:start])
	right, _ := utf8.DecodeRuneInString(text[end:])
	if !(left == '(' && right == ')' || left == '（' && right == '）') {
		return false
	}
	if start == size {
		return true
	}
	previous, _ := utf8.DecodeLastRuneInString(text[:start-size])
	return unicode.IsSpace(previous) || proseSeparator(previous)
}

func hasAbsolutePrefix(text string) bool {
	// Recognition runs on all platforms, including when it sees a Windows path.
	return strings.HasPrefix(text, "/") || strings.HasPrefix(text, `\\`) || strings.Contains(text, "://") ||
		len(text) > 2 && text[1] == ':' && (text[2] == '/' || text[2] == '\\')
}

// Protect complete AND malformed Markdown syntax locally. One unrelated link
// must not disable every bare reference on the row; conversely its fragments
// must never become a different relative filename. Each byte is marked at most
// once by the outer Markdown span and once by the non-overlapping quote regex.
func protectedSyntax(text string) []bool {
	protected := make([]bool, len(text))
	mark := func(start, end int) {
		for i := max(0, start); i < end; i++ {
			protected[i] = true
		}
	}
	label, start, depth := -1, -1, 0
	for i := 0; i < len(text); i++ {
		b := text[i]
		if depth > 0 {
			if b == '(' {
				depth++
			}
			if b == ')' {
				depth--
				if depth == 0 {
					mark(start, i+1)
					label, start = -1, -1
				}
			}
			continue
		}
		if b == '[' {
			label = i
		}
		if b == ']' && i+1 < len(text) && text[i+1] == '(' {
			start = label
			if start < 0 {
				start = i
			}
			depth = 1
			i++
		}
	}
	if depth > 0 {
		mark(start, len(text))
	}
	for _, m := range quotedLink.FindAllStringIndex(text, -1) {
		mark(m[0], m[1])
	}
	return protected
}
