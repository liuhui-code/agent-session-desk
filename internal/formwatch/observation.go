package formwatch

import (
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Observation contains no terminal text. It is a hint, never an agent event.
type Observation struct {
	Digest       [32]byte
	Found, Known bool
	Kind         string
}

// ScanVisible accepts only a complete current live grid supplied by a scoped
// backend observation. Preview/history and truncated output are not inputs.
// Without cursor metadata it recognizes only the strict picker signatures;
// it never guesses an inline [y/N] input edge.
func ScanVisible(text string) Observation {
	if len(text) > MaxScanBytes || !utf8.ValidString(text) {
		return Observation{}
	}
	for _, c := range text {
		if unicode.IsControl(c) && c != '\n' {
			return Observation{}
		}
	}
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	if len(lines) > terminal.MaxHeight {
		return Observation{}
	}
	return scanPickers(lines)
}

func scanPickers(lines []string) Observation {
	if o := codeAgentPicker(lines); o.Found || !o.Known {
		return o
	}
	if o := devecoPicker(lines); o.Found || !o.Known {
		return o
	}
	d, f, k := codexPicker(lines)
	return Observation{Digest: d, Found: f, Known: k}
}
