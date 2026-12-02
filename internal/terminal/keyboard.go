package terminal

import (
	"context"
	"errors"
	"fmt"
	"unicode"
	"unicode/utf8"
)

// KeyEvent retains the host's logical key data until the terminal adapter.
// BaseCode is a layout hint, never a Windows VK/scan code. No raw data is invented.
// The fixed backend has no release/Kitty/CSI-u negotiation contract with this API.
type KeyEvent struct {
	Key, Text             string
	ShiftedCode, BaseCode rune
	Mod                   KeyMod
	Phase                 KeyPhase
}

type KeyPhase uint8

const (
	KeyPress KeyPhase = iota
	KeyRepeat
	KeyRelease
)

type KeyMod uint16

const (
	KeyShift KeyMod = 1 << iota
	KeyAlt
	KeyCtrl
	KeyCapsLock
	KeyNumLock
	KeyScrollLock
	KeySuper
	KeyHyper
	KeyMeta
	KeyOtherModifier // An unknown modifier: do not silently discard it.
)

// KeyEncoding selects exactly one backend operation. SingleKey uses the fixed
// single-key handler, whose Ctrl+Shift letter arm differs from send-keys.
// Named operations leave current DECCKM/console/copy-mode decisions to psmux.
type KeyEncoding struct {
	Text, Name string
	SingleKey  bool
}

var ErrUnsupportedKey = errors.New("key combination unsupported; not sent")

// EncodeKey selects the fixed psmux operation; it never guesses the target's
// negotiated modes from a stale screen, process name or the outer host protocol.
func EncodeKey(e KeyEvent) (KeyEncoding, error) {
	if e.Phase == KeyRelease {
		return KeyEncoding{}, nil // Legacy key-up must not duplicate a press.
	}
	if e.Phase > KeyRepeat || !utf8.ValidString(e.Text) || !utf8.ValidString(e.Key) || len(e.Text) > MaxInputBytes || len(e.Key) > 64 {
		return KeyEncoding{}, ErrUnsupportedKey
	}
	mods := e.Mod & ^(KeyCapsLock | KeyNumLock | KeyScrollLock)
	if mods & ^(KeyShift|KeyAlt|KeyCtrl) != 0 {
		return KeyEncoding{}, ErrUnsupportedKey
	}
	if e.Text != "" {
		if special, valid := controlKeyText(e.Key, e.Text); special {
			if !valid {
				return KeyEncoding{}, ErrUnsupportedKey
			}
			e.Text = "" // Keep the original KeyEvent intact; only this encoding copy changes.
		}
	}
	if e.Text != "" && mods&(KeyCtrl|KeyAlt) == 0 {
		for _, r := range e.Text {
			if unicode.IsControl(r) {
				return KeyEncoding{}, ErrUnsupportedKey
			}
		}
		return KeyEncoding{Text: e.Text}, nil
	}
	name := e.Key
	if name == "Space" || name == " " {
		switch mods {
		case 0, KeyShift:
			return KeyEncoding{Text: " "}, nil
		case KeyCtrl:
			// The plural handler uppercases before comparing C-Space,
			// so its mixed-case arm cannot match; generic C- emits ^S.
			return KeyEncoding{Name: "C-Space", SingleKey: true}, nil
		default:
			return KeyEncoding{}, ErrUnsupportedKey
		}
	}
	if name == "Tab" && mods == KeyShift {
		return KeyEncoding{Name: "BTab"}, nil // ADR-0080, ESC[Z not CSI 9;2~.
	}
	if name == "Escape" && mods != 0 {
		if mods == KeyAlt {
			return KeyEncoding{Name: "M-Escape", SingleKey: true}, nil
		}
		return KeyEncoding{}, ErrUnsupportedKey
	}
	if utf8.RuneCountInString(name) == 1 {
		r, _ := utf8.DecodeRuneInString(name)
		if mods&(KeyCtrl|KeyAlt) == 0 {
			if e.ShiftedCode != 0 {
				r = e.ShiftedCode
			} else if mods&KeyShift != 0 && r >= 'a' && r <= 'z' {
				r = unicode.ToUpper(r)
			} else if mods&KeyShift != 0 && (r < 'A' || r > 'Z') {
				return KeyEncoding{}, ErrUnsupportedKey
			}
			if unicode.IsPrint(r) {
				return KeyEncoding{Text: string(r)}, nil
			}
		}
		if mods&KeyCtrl != 0 && r >= 'A' && r <= 'Z' {
			r = unicode.ToLower(r)
		}
		if mods == KeyCtrl|KeyShift && r >= 'a' && r <= 'z' {
			// send-keys C-S-c takes nth(2)='S' and emits Ctrl+S. The
			// single-key handler has a dedicated arm (input.rs:4252).
			return KeyEncoding{Name: "C-S-" + string(r), SingleKey: true}, nil
		}
		if mods&KeyShift != 0 && mods&KeyAlt != 0 {
			if mods&KeyCtrl != 0 {
				return KeyEncoding{}, ErrUnsupportedKey
			}
			if e.ShiftedCode != 0 {
				r = e.ShiftedCode
			} else if r >= 'a' && r <= 'z' {
				r = unicode.ToUpper(r)
			} else if r < 'A' || r > 'Z' {
				return KeyEncoding{}, ErrUnsupportedKey
			}
			mods &^= KeyShift // M-S-b reads 'S' in the fixed M- arm.
		}
		name = string(r)
	}
	prefix := ""
	if mods&KeyCtrl != 0 {
		prefix += "C-"
	}
	if mods&KeyAlt != 0 {
		prefix += "M-"
	}
	if mods&KeyShift != 0 {
		prefix += "S-"
	}
	if !keyName.MatchString(prefix + name) {
		return KeyEncoding{}, ErrUnsupportedKey
	}
	return KeyEncoding{Name: prefix + name}, nil
}

func (c *PSMux) SendKeyEvent(ctx context.Context, e KeyEvent) error {
	encoded, err := EncodeKey(e)
	if err != nil {
		return err
	}
	if encoded.SingleKey {
		return c.write(ctx, fmt.Sprintf("send-key -t %%%d %s\n", c.options.Pane, encoded.Name))
	}
	if encoded.Name != "" {
		return c.SendKey(ctx, encoded.Name)
	}
	return c.SendText(ctx, encoded.Text)
}
