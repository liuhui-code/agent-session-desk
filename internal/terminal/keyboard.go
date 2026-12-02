package terminal

import (
	"context"
	"errors"
	"fmt"
)

// KeyEvent retains the host's logical key data until the terminal adapter.
// BaseCode is a layout hint, never a Windows VK/scan code. No raw data is invented.
// The fixed backend has no release/Kitty/CSI-u negotiation contract with this API.
type KeyEvent struct {
	Identity KeyIdentity
	Location KeyLocation
	// SourceCode is an opaque host logical symbol, not a Win32 VK or scan code.
	SourceCode            rune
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
// EncodeKey is the legacy facade for callers that need only the backend
// operation. New consumers can inspect PlanKey's class, losses and disposition.
func EncodeKey(e KeyEvent) (KeyEncoding, error) { p, err := PlanKey(e); return p.Encoding, err }

func (c *PSMux) SendKeyEvent(ctx context.Context, e KeyEvent) error {
	plan, err := c.InputPolicy().Plan(e)
	encoded := plan.Encoding
	if err != nil {
		return err
	}
	if plan.Disposition != KeyTransmit {
		return nil
	}
	if encoded.SingleKey {
		return c.write(ctx, fmt.Sprintf("send-key -t %%%d %s\n", c.options.Pane, encoded.Name))
	}
	if encoded.Name != "" {
		return c.SendKey(ctx, encoded.Name)
	}
	return c.SendText(ctx, encoded.Text)
}
