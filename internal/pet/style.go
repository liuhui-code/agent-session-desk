package pet

import "fmt"

// Style selects a built-in character, never an arbitrary file or remote URL.
type Style string

const (
	Cat  Style = "cat"
	Anya Style = "anya"
)

func ParseStyle(value string) (Style, error) {
	if value == "" {
		return Cat, nil
	}
	style := Style(value)
	if style != Cat && style != Anya {
		return "", fmt.Errorf("unknown pet style %q; use cat or anya", value)
	}
	return style, nil
}
