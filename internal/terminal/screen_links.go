package terminal

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Retained link metadata is bounded independently of the wire frame. Rejected
// metadata keeps its explicit-link identity, without retaining the bad target.
func boundLinks(rows []Row) {
	remaining := MaxLinksBytes
	empty := ""
	for i := range rows {
		for j := range rows[i].Runs {
			r := &rows[i].Runs[j]
			if r.Link == nil {
				continue
			}
			s := *r.Link
			if len(s) > MaxLinkBytes || len(s) > remaining || !utf8.ValidString(s) || strings.ContainsFunc(s, unicode.IsControl) {
				r.Link = &empty
				continue
			}
			remaining -= len(s)
		}
	}
}
