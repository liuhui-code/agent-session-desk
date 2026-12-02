package terminal

// Capabilities describe the existing transport, not the outer terminal's
// negotiation or a guessed Agent mode. The PTY owner remains mode authority.
type KeyboardCapabilities struct {
	MaxFunction                      int
	Modifiers                        KeyMod
	Text, KeyRelease, DistinctKeypad bool
	BackendOwnsModes                 bool
	RawWin32, CSIu, Kitty            bool
}

func PSMuxKeyboardCapabilities() KeyboardCapabilities {
	return KeyboardCapabilities{MaxFunction: 12, Modifiers: KeyShift | KeyAlt | KeyCtrl, Text: true, BackendOwnsModes: true}
}

// Each endpoint declares its actual policy. UI depends on this contract, not
// backend spellings or encodings. Plan is pure: no I/O or mode mutation.
// This is not a mode-negotiation advertisement.
type KeyboardPolicy interface {
	Capabilities() KeyboardCapabilities
	Plan(KeyEvent) (KeyPlan, error)
}
type psmuxPolicy struct{}

func PSMuxInputPolicy() KeyboardPolicy                 { return psmuxPolicy{} }
func (psmuxPolicy) Capabilities() KeyboardCapabilities { return PSMuxKeyboardCapabilities() }
func (psmuxPolicy) Plan(e KeyEvent) (KeyPlan, error)   { return PlanKey(e) }
func (c *PSMux) InputPolicy() KeyboardPolicy           { return PSMuxInputPolicy() }

type KeyDisposition uint8

const (
	KeyTransmit KeyDisposition = iota
	KeyIgnoreRelease
	KeyIgnoreModifier
)

type KeyLoss uint8

const (
	LossKeypadIdentity KeyLoss = 1 << iota
	LossShiftControlDistinction
)

type KeyPlan struct {
	Event        KeyEvent
	Class        KeyClass
	Disposition  KeyDisposition
	PossibleLoss KeyLoss
	Encoding     KeyEncoding
}

// PlanKey is the single semantic policy for the pinned transport. UI may
// preflight it; only Connection.SendKeyEvent writes. Never use a cached screen
// or process name to choose a terminal mode here.
func PlanKey(event KeyEvent) (KeyPlan, error) {
	e, class, err := NormalizeKey(psmuxLegacyEvent(event))
	p := KeyPlan{Event: e, Class: class}
	if err != nil {
		return p, err
	}
	if e.Phase == KeyRelease {
		p.Disposition = KeyIgnoreRelease
		return p, nil
	}
	if class == ClassModifier {
		p.Disposition = KeyIgnoreModifier
		return p, nil
	}
	caps := PSMuxKeyboardCapabilities()
	mods := e.Mod & ^(KeyCapsLock | KeyNumLock | KeyScrollLock)
	if mods & ^caps.Modifiers != 0 {
		return p, ErrUnsupportedKey
	}
	if class == ClassFunction && int(e.Identity-IdentityF1+1) > caps.MaxFunction {
		return p, ErrUnsupportedKey
	}
	if e.Location == LocationKeypad {
		p.PossibleLoss |= LossKeypadIdentity
	}
	if class == ClassCharacter && mods == KeyCtrl|KeyShift {
		p.PossibleLoss |= LossShiftControlDistinction
	}
	wire := e
	if class == ClassControl {
		wire.Text = ""
	}
	if (class != ClassCharacter && class != ClassText) || e.Identity == IdentitySpace {
		wire.Key = psmuxKeyName(e.Identity)
	}
	p.Encoding, err = encodePSMuxLegacy(wire)
	return p, err
}
