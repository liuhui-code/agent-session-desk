//go:build windows

package pet

import (
	"github.com/liuhui-code/agent-session-desk/internal/ui"
	"testing"
)

func TestWindowsPetSwitchesCharacterWithoutChangingAttentionOrSurface(t *testing.T) {
	s, err := newSurface(ui.PetDesign().Width, ui.PetDesign().Height)
	if err != nil {
		t.Fatal(err)
	}
	defer s.close()
	companion := NewCompanion(func(Activation) {})
	m := Model{Kind: Question, Count: 7, blink: true}
	w := &nativeWindow{model: m, tokens: ui.PetDesign(), live: companion, surface: s}
	for i := 0; i < 8; i++ {
		choice := Cat
		if i%2 == 1 {
			choice = Anya
		}
		if err := w.setStyle(choice); err != nil {
			t.Fatal(err)
		}
		if w.style != choice || w.model != m || w.live != companion || w.surface != s {
			t.Fatal("appearance change altered reminder, owner or native surface")
		}
		if len(w.images[0].Pix) != w.tokens.SpriteSize*w.tokens.SpriteSize*4 {
			t.Fatal("replacement cache not bounded")
		}
		for _, im := range w.working {
			if (choice == Cat && im != nil) || (choice == Anya && (im == nil || len(im.Pix) != w.tokens.SpriteSize*w.tokens.SpriteSize*4)) {
				t.Fatal("writing cache not replaced with selected character")
			}
		}
	}
	before := w.images
	beforeWorking := w.working
	if err := w.setStyle(Style("external.png")); err == nil || w.style != Anya || w.images != before || w.working != beforeWorking || w.model != m {
		t.Fatal("invalid style changed existing reminder")
	}
}

func TestWindowsTrayRestoreHintIsStableAcrossPaintStates(t *testing.T) {
	companion := NewCompanion(func(Activation) {})
	w := &nativeWindow{hwnd: 1, live: companion}
	var tip [128]uint16
	for _, style := range []Style{Cat, Anya} {
		for _, kind := range []Kind{Idle, Approval, Question, Unknown} {
			w.style = style
			w.model = Model{Kind: kind, Count: 7, blink: true}
			data := w.trayData()
			if tip == ([128]uint16{}) {
				tip = data.Tip
			} else if tip != data.Tip {
				t.Fatal("tray restore hint depends on animation or attention")
			}
		}
	}
}
