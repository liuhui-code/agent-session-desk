package terminal

import (
	"fmt"
	"strconv"
	"unicode"
	"unicode/utf8"
)

// KeyIdentity is independent of a host library, OS virtual keys and backend
// command spellings. Unknown identities are retained, never invented as text.
type KeyIdentity uint16

const (
	IdentityUnspecified KeyIdentity = iota
	IdentityCharacter
	IdentityText
	IdentityUnknown
	IdentityEnter
	IdentityTab
	IdentitySpace
	IdentityBackspace
	IdentityEscape
	IdentityLeft
	IdentityRight
	IdentityUp
	IdentityDown
	IdentityHome
	IdentityEnd
	IdentityPageUp
	IdentityPageDown
	IdentityInsert
	IdentityDelete
	IdentityBegin
	IdentityFind
	IdentitySelect
	IdentityShift
	IdentityControl
	IdentityAlt
	IdentitySuper
	IdentityHyper
	IdentityMeta
	IdentityCapsLock
	IdentityNumLock
	IdentityScrollLock
	IdentityF1  KeyIdentity = 64
	IdentityF63 KeyIdentity = IdentityF1 + 62
)

type KeyLocation uint8

const (
	LocationStandard KeyLocation = iota
	LocationKeypad
	LocationLeft
	LocationRight
)

type KeyClass uint8

const (
	ClassUnknown KeyClass = iota
	ClassText
	ClassCharacter
	ClassControl
	ClassNavigation
	ClassFunction
	ClassModifier
)

type keyDefinition struct {
	name       string
	class      KeyClass
	associated []string
}

var keyDefinitions = map[KeyIdentity]keyDefinition{
	IdentityEnter:     {"Enter", ClassControl, []string{"\r", "\n", "\r\n"}},
	IdentityTab:       {"Tab", ClassControl, []string{"\t"}},
	IdentityBackspace: {"Backspace", ClassControl, []string{"\b", "\x7f"}},
	IdentityEscape:    {"Escape", ClassControl, []string{"\x1b"}},
	IdentitySpace:     {"Space", ClassCharacter, []string{" "}},
	IdentityLeft:      {name: "Left", class: ClassNavigation}, IdentityRight: {name: "Right", class: ClassNavigation},
	IdentityUp: {name: "Up", class: ClassNavigation}, IdentityDown: {name: "Down", class: ClassNavigation},
	IdentityHome: {name: "Home", class: ClassNavigation}, IdentityEnd: {name: "End", class: ClassNavigation},
	IdentityPageUp: {name: "PageUp", class: ClassNavigation}, IdentityPageDown: {name: "PageDown", class: ClassNavigation},
	IdentityInsert: {name: "Insert", class: ClassNavigation}, IdentityDelete: {name: "Delete", class: ClassNavigation},
	IdentityBegin: {name: "Begin", class: ClassNavigation}, IdentityFind: {name: "Find", class: ClassNavigation}, IdentitySelect: {name: "Select", class: ClassNavigation},
	IdentityShift: {name: "Shift", class: ClassModifier}, IdentityControl: {name: "Control", class: ClassModifier},
	IdentityAlt: {name: "Alt", class: ClassModifier}, IdentitySuper: {name: "Super", class: ClassModifier},
	IdentityHyper: {name: "Hyper", class: ClassModifier}, IdentityMeta: {name: "Meta", class: ClassModifier},
	IdentityCapsLock: {name: "CapsLock", class: ClassModifier}, IdentityNumLock: {name: "NumLock", class: ClassModifier}, IdentityScrollLock: {name: "ScrollLock", class: ClassModifier},
}

func describeKey(id KeyIdentity) keyDefinition {
	if id >= IdentityF1 && id <= IdentityF63 {
		return keyDefinition{name: fmt.Sprintf("F%d", id-IdentityF1+1), class: ClassFunction}
	}
	if id == IdentityText {
		return keyDefinition{class: ClassText}
	}
	if id == IdentityCharacter {
		return keyDefinition{class: ClassCharacter}
	}
	return keyDefinitions[id]
}

// NormalizeKey validates semantic event shape without changing its observed
// text/hints/modifiers/location. Legacy string callers remain a boundary adapter.
func NormalizeKey(e KeyEvent) (KeyEvent, KeyClass, error) {
	if e.Phase > KeyRelease || !utf8.ValidString(e.Text) || !utf8.ValidString(e.Key) || len(e.Text) > MaxInputBytes || len(e.Key) > 64 || e.Location > LocationRight {
		return e, ClassUnknown, ErrUnsupportedKey
	}
	if e.Identity == IdentityUnspecified {
		e.Identity = legacyIdentity(e.Key, e.Text)
	}
	d := describeKey(e.Identity)
	if e.Identity == IdentityCharacter {
		r, _ := utf8.DecodeRuneInString(e.Key)
		if utf8.RuneCountInString(e.Key) != 1 || !unicode.IsPrint(r) {
			return e, ClassUnknown, ErrUnsupportedKey
		}
	}
	if d.class == ClassUnknown {
		return e, ClassUnknown, ErrUnsupportedKey
	}
	if d.class == ClassModifier && e.Text != "" {
		return e, d.class, ErrUnsupportedKey
	}
	if d.class == ClassControl && e.Text != "" {
		valid := false
		for _, s := range d.associated {
			valid = valid || s == e.Text
		}
		if !valid {
			return e, d.class, ErrUnsupportedKey
		}
	}
	if (d.class == ClassNavigation || d.class == ClassFunction) && e.Text != "" {
		return e, d.class, ErrUnsupportedKey
	}
	return e, d.class, nil
}
func legacyIdentity(name, text string) KeyIdentity {
	if name == "" && text != "" {
		return IdentityText
	}
	for id, d := range keyDefinitions {
		if d.name == name {
			return id
		}
	}
	if len(name) > 1 && name[0] == 'F' {
		if n, err := strconv.Atoi(name[1:]); err == nil && n >= 1 && n <= 63 {
			return IdentityF1 + KeyIdentity(n-1)
		}
	}
	if utf8.RuneCountInString(name) == 1 {
		return IdentityCharacter
	}
	return IdentityUnknown
}
