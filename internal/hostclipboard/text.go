// Package hostclipboard reads bounded text only for an explicit paste gesture.
// Clipboard contents and errors containing content must never be logged.
package hostclipboard

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf16"
)

const MaxBytes = 64 * 1024

var ErrUnavailable = errors.New("clipboard text unavailable")
var ErrLimit = errors.New("clipboard text exceeds byte limit or has invalid UTF-16")

func decodeText(units []uint16) (string, error) {
	end := -1
	for i, v := range units {
		if v == 0 {
			end = i
			break
		}
	}
	if end < 0 {
		return "", ErrLimit
	}
	units = units[:end]
	for i := 0; i < len(units); i++ {
		v := units[i]
		if v >= 0xd800 && v <= 0xdbff {
			if i+1 >= len(units) || units[i+1] < 0xdc00 || units[i+1] > 0xdfff {
				return "", ErrLimit
			}
			i++
		} else if v >= 0xdc00 && v <= 0xdfff {
			return "", ErrLimit
		}
	}
	text := string(utf16.Decode(units))
	if len(text) > MaxBytes {
		return "", ErrLimit
	}
	// Match the host paste action: retain HT/CR/LF, remove other C0/C1 so
	// clipboard data cannot become an interrupt or terminal escape control.
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\t' && r != '\r' && r != '\n' {
			return -1
		}
		return r
	}, text), nil
}
