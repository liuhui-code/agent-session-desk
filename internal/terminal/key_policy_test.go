package terminal

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestPSMuxPolicyCategoryMatrix(t *testing.T) {
	keys := []struct {
		id    KeyIdentity
		key   string
		class KeyClass
	}{
		{IdentityEnter, "Enter", ClassControl}, {IdentityTab, "Tab", ClassControl},
		{IdentityBackspace, "BSpace", ClassControl}, {IdentityLeft, "Left", ClassNavigation},
		{IdentityRight, "Right", ClassNavigation}, {IdentityUp, "Up", ClassNavigation}, {IdentityDown, "Down", ClassNavigation},
		{IdentityHome, "Home", ClassNavigation}, {IdentityEnd, "End", ClassNavigation},
		{IdentityPageUp, "PPage", ClassNavigation}, {IdentityPageDown, "NPage", ClassNavigation},
		{IdentityInsert, "IC", ClassNavigation}, {IdentityDelete, "DC", ClassNavigation},
	}
	for n := 1; n <= 12; n++ {
		keys = append(keys, struct {
			id    KeyIdentity
			key   string
			class KeyClass
		}{IdentityF1 + KeyIdentity(n-1), fmt.Sprint("F", n), ClassFunction})
	}
	count := 0
	for _, k := range keys {
		for mods := KeyMod(0); mods < 8; mods++ {
			for _, locks := range []KeyMod{0, KeyCapsLock | KeyNumLock | KeyScrollLock} {
				for phase := KeyPress; phase <= KeyRelease; phase++ {
					e := KeyEvent{Identity: k.id, SourceCode: 12345, Location: LocationKeypad, ShiftedCode: '!', BaseCode: 'q', Mod: mods | locks, Phase: phase}
					p, err := PSMuxInputPolicy().Plan(e)
					if err != nil || p.Event != e || p.Class != k.class {
						t.Fatalf("event=%+v plan=%+v err=%v", e, p, err)
					}
					old, legacyErr := EncodeKey(KeyEvent{Key: k.key, Mod: mods | locks, Phase: phase})
					if legacyErr != nil || old != p.Encoding {
						t.Fatalf("legacy contract changed: %+v %v != %+v", old, legacyErr, p.Encoding)
					}
					if phase == KeyRelease {
						if p.Disposition != KeyIgnoreRelease || p.Encoding != (KeyEncoding{}) {
							t.Fatal("release duplicated", p)
						}
					} else {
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
						want := prefix + k.key
						if k.id == IdentityTab && mods == KeyShift {
							want = "BTab"
						}
						if p.Disposition != KeyTransmit || p.Encoding != (KeyEncoding{Name: want}) || p.PossibleLoss&LossKeypadIdentity == 0 {
							t.Fatalf("event=%+v plan=%+v want=%s", e, p, want)
						}
					}
					count++
				}
			}
		}
	}
	t.Logf("%d class/modifier/lock/phase combinations", count)
}

func TestPSMuxPolicyTextAndCharacterClasses(t *testing.T) {
	for mods, want := range []KeyEncoding{{Text: "b"}, {Text: "B"}, {Name: "M-b"}, {Name: "M-B"}, {Name: "C-b"}, {Name: "C-S-b", SingleKey: true}, {Name: "C-M-b"}, {}} {
		e := KeyEvent{Identity: IdentityCharacter, Key: "b", Mod: KeyMod(mods)}
		p, err := PlanKey(e)
		if mods == 7 {
			if !errors.Is(err, ErrUnsupportedKey) {
				t.Fatal("ambiguous legacy combination", p, err)
			}
			continue
		}
		if err != nil || p.Encoding != want || p.Event != e {
			t.Fatal(e, p, want, err)
		}
	}
	for _, e := range []KeyEvent{
		{Identity: IdentityText, Text: "中文é👩‍💻"},
		{Identity: IdentityCharacter, Key: "ф", Text: "ф", BaseCode: 'a'},
		{Identity: IdentityCharacter, Key: "1", Text: "!", Mod: KeyShift},
		{Identity: IdentityCharacter, Key: "b", ShiftedCode: 'B', Mod: KeyShift},
		{Identity: IdentityCharacter, Key: "b", Mod: KeyCtrl},
		{Identity: IdentityCharacter, Key: "b", Mod: KeyAlt | KeyShift},
		{Identity: IdentitySpace, Mod: KeyCtrl},
	} {
		p, err := PlanKey(e)
		if err != nil || p.Event != e || (p.Encoding.Text == "") == (p.Encoding.Name == "") || (p.Encoding.SingleKey && p.Encoding.Name == "") {
			t.Fatal(e, p, err)
		}
	}
	for _, mods := range []KeyMod{KeySuper, KeyHyper, KeyMeta, KeyOtherModifier, KeyMod(1 << 15)} {
		for _, id := range []KeyIdentity{IdentityText, IdentityCharacter, IdentityEnter, IdentityF1} {
			e := KeyEvent{Identity: id, Key: "x", Text: "x", Mod: mods}
			if _, err := PlanKey(e); !errors.Is(err, ErrUnsupportedKey) {
				t.Fatalf("unsupported modifier degraded to text: %+v", e)
			}
		}
	}
	for id := IdentityF1; id <= IdentityF63; id++ {
		p, err := PlanKey(KeyEvent{Identity: id})
		if id > IdentityF1+11 {
			if !errors.Is(err, ErrUnsupportedKey) {
				t.Fatal(id, p, err)
			}
		} else if err != nil {
			t.Fatal(id, err)
		}
	}
}

func TestGenericNormalizerAndLegacyFacadeStaySeparate(t *testing.T) {
	for _, name := range []string{"BSpace", "PPage", "NPage", "IC", "DC", "BTab"} {
		if _, _, err := NormalizeKey(KeyEvent{Key: name}); err == nil {
			t.Fatal("psmux name leaked into generic classifier", name)
		}
		if _, err := EncodeKey(KeyEvent{Key: name}); err != nil {
			t.Fatal("legacy facade broke", name, err)
		}
	}
	for _, id := range []KeyIdentity{IdentityEnter, IdentityTab, IdentityBackspace, IdentityEscape} {
		for _, text := range describeKey(id).associated {
			e := KeyEvent{Identity: id, Text: text}
			p, err := PlanKey(e)
			bare, _ := PlanKey(KeyEvent{Identity: id})
			if err != nil || p.Event != e || p.Encoding != bare.Encoding {
				t.Fatal(e, p, err)
			}
		}
	}
	for _, e := range []KeyEvent{
		{Identity: IdentityCharacter, Key: "\x03"}, {Identity: IdentityCharacter, Key: "ab"},
		{Identity: IdentityEnter, Text: "hello"}, {Identity: IdentityEnter, Text: "\rtext"},
		{Identity: IdentityUp, Text: "x"}, {Identity: IdentityF1, Text: "x"},
		{Identity: IdentityShift, Text: "x"}, {Identity: IdentityText, Text: "\x1b"},
		{Identity: IdentityText, Text: strings.Repeat("x", MaxInputBytes+1)},
		{Identity: IdentityUnknown, SourceCode: 12345}, {Identity: IdentityEnter, Location: KeyLocation(99)},
	} {
		if _, err := PlanKey(e); !errors.Is(err, ErrUnsupportedKey) {
			t.Fatal("malformed semantic shape accepted", e)
		}
	}
}

func TestModifierLocationsAndReleasesHaveNoWireOperation(t *testing.T) {
	for _, id := range []KeyIdentity{IdentityControl, IdentityShift, IdentityAlt, IdentitySuper, IdentityHyper, IdentityMeta, IdentityCapsLock, IdentityNumLock, IdentityScrollLock} {
		for location := LocationStandard; location <= LocationRight; location++ {
			for phase := KeyPress; phase <= KeyRelease; phase++ {
				e := KeyEvent{Identity: id, Location: location, Phase: phase, Mod: KeySuper | KeyCtrl}
				p, err := PlanKey(e)
				if err != nil || p.Event != e || p.Disposition == KeyTransmit || p.Encoding != (KeyEncoding{}) {
					t.Fatal(e, p, err)
				}
			}
		}
	}
	c := PSMuxInputPolicy().Capabilities()
	if !c.BackendOwnsModes || !c.Text || c.MaxFunction != 12 || c.RawWin32 || c.CSIu || c.Kitty || c.KeyRelease || c.DistinctKeypad {
		t.Fatal("overstated fixed backend", c)
	}
}
