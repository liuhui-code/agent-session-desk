package terminal

// Pinned psmux 3.4.0/ASD alpha compatibility adapter. Its plural/single-key
// quirks belong here only, never in host event or application action handling.
import (
	"unicode"
	"unicode/utf8"
)

var psmuxKeyAliases = map[string]KeyIdentity{"BSpace": IdentityBackspace, "PPage": IdentityPageUp, "NPage": IdentityPageDown, "DC": IdentityDelete, "IC": IdentityInsert, " ": IdentitySpace, "BTab": IdentityTab}

func psmuxLegacyEvent(e KeyEvent) KeyEvent {
	if e.Identity == IdentityUnspecified {
		if id, ok := psmuxKeyAliases[e.Key]; ok {
			e.Identity = id
		}
		if e.Key == "BTab" {
			e.Mod |= KeyShift
		}
	}
	return e
}

func psmuxKeyName(id KeyIdentity) string {
	switch id {
	case IdentityBackspace:
		return "BSpace"
	case IdentityPageUp:
		return "PPage"
	case IdentityPageDown:
		return "NPage"
	case IdentityInsert:
		return "IC"
	case IdentityDelete:
		return "DC"
	}
	return describeKey(id).name
}

func encodePSMuxLegacy(e KeyEvent) (KeyEncoding, error) {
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
