// Package document recognizes explicit Markdown references, never terminal commands.
package document

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
)

var (
	markdownReference = regexp.MustCompile(`(?i)^(.+\.(?:md|markdown))(?:#[^\r\n]*|:[0-9]+(?::[0-9]+)?)?$`)
	inlineLink        = regexp.MustCompile(`\[[^\]\r\n]+\]\((?:<([^>\r\n]+)>|([^()\r\n]+))\)`)
	quotedLink        = regexp.MustCompile("`[^`\\r\\n]+`|\"[^\"\\r\\n]+\"|'[^'\\r\\n]+'|“[^”\\r\\n]+”|‘[^’\\r\\n]+’")
)

// At maps the displayed terminal cell to a single fully visible reference.
// It supports inline Markdown, quoted paths and plain paths; no VT is executed.
func At(text string, column int) (string, bool) {
	ref, ok := referenceAt(text, func(start, end int) bool {
		return column >= ansi.StringWidth(text[:start]) && column < ansi.StringWidth(text[:end])
	})
	return ref.Text, ok
}

// Reference preserves the complete visible syntax's byte range. Delimited
// references include their quotes or Markdown brackets, not just the target.
type Reference struct {
	Text       string
	Start, End int
	Delimited  bool
}

// AtByte accepts a byte offset supplied by a rendered grapheme/cell map. It
// does not infer cell coordinates from widths of arbitrary string prefixes.
func AtByte(text string, offset int) (Reference, bool) {
	return referenceAt(text, func(start, end int) bool { return offset >= start && offset < end })
}

func referenceAt(text string, hit func(int, int) bool) (Reference, bool) {
	if len(text) > 64*1024 || !utf8.ValidString(text) {
		return Reference{}, false
	}
	for _, m := range inlineLink.FindAllStringSubmatchIndex(text, -1) {
		if !hit(m[0], m[1]) {
			continue
		}
		start, end := m[2], m[3]
		if start < 0 {
			start, end = m[4], m[5]
		}
		ref := strings.TrimSpace(text[start:end])
		return Reference{ref, m[0], m[1], true}, markdownReference.MatchString(ref)
	}
	for _, m := range quotedLink.FindAllStringIndex(text, -1) {
		if hit(m[0], m[1]) {
			_, first := utf8.DecodeRuneInString(text[m[0]:])
			_, last := utf8.DecodeLastRuneInString(text[:m[1]])
			ref := text[m[0]+first : m[1]-last]
			return Reference{ref, m[0], m[1], true}, markdownReference.MatchString(ref)
		}
	}
	// Protect local Markdown syntax and unquoted paths containing spaces.
	// An unrelated link elsewhere must not invalidate this independent target.
	protected := protectedSyntax(text)
	uncertainPrefix := false
	anchoredPrefix := false
	connector := false
	boundary := func(r rune) bool {
		return unicode.IsSpace(r) || proseSeparator(r) || strings.ContainsRune("`\"'()[]{}<>（）“”‘’", r)
	}
	for offset := 0; offset < len(text); {
		r, size := utf8.DecodeRuneInString(text[offset:])
		if boundary(r) {
			// Only an explicit clause separator can end an ambiguous path prefix.
			// Commas/colons inside a path must not turn its suffix into another file.
			if proseSeparator(r) && (!uncertainPrefix || r == '；') {
				uncertainPrefix, anchoredPrefix = false, false
			}
			if !unicode.IsSpace(r) {
				connector = false
			}
			offset += size
			continue
		}
		start := offset
		for offset < len(text) {
			r, size = utf8.DecodeRuneInString(text[offset:])
			if boundary(r) {
				break
			}
			offset += size
		}
		end := offset
		covered := false
		for _, masked := range protected[start:end] {
			if masked {
				covered = true
				break
			}
		}
		if covered {
			connector = false
			continue
		}
		ref := strings.TrimRight(text[start:end], ",;.!?")
		end = start + len(ref)
		isLink := markdownReference.MatchString(ref)
		if hit(start, end) && isLink {
			if uncertainPrefix && !parenthesizedReference(text, start, end) {
				return Reference{}, false
			}
			return Reference{ref, start, end, false}, true
		}
		if !isLink && strings.ContainsAny(ref, `/\`) {
			uncertainPrefix = true
			anchoredPrefix = anchoredPrefix || hasAbsolutePrefix(ref)
		}
		word := strings.ToLower(ref)
		if connector && !anchoredPrefix {
			switch strings.TrimSuffix(word, ":") {
			case "open", "see", "read", "view", "check":
				uncertainPrefix = false
			}
		}
		connector = word == "then" || word == "and" || word == "or"
		if end < offset {
			uncertainPrefix, anchoredPrefix = false, false
		} // Completed prose sentence/token.
	}
	return Reference{}, false
}
