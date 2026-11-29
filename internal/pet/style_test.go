package pet

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/ui"
)

func TestAnyaUsesDistinctBoundedTransparentFramesAndKeepsBlinkAnchor(t *testing.T) {
	for _, dpi := range []int{96, 144, 192, 384} {
		t.Run(fmt.Sprint(dpi), func(t *testing.T) {
			tokens := ui.PetDesignAtDPI(dpi)
			cat, err := sprites(tokens.SpriteSize)
			if err != nil {
				t.Fatal(err)
			}
			anya, err := spritesForStyle(Anya, tokens.SpriteSize)
			if err != nil {
				t.Fatal(err)
			}
			seen := map[[32]byte]bool{}
			for i, im := range anya {
				if len(im.Pix) != tokens.SpriteSize*tokens.SpriteSize*4 || bytes.Equal(im.Pix, cat[i].Pix) {
					t.Fatal("Anya missing or cache grew", i)
				}
				sum := sha256.Sum256(im.Pix)
				if seen[sum] {
					t.Fatal("missing distinct expression", i)
				}
				seen[sum] = true
				visible, clear := false, false
				for j := 0; j < len(im.Pix); j += 4 {
					a := im.Pix[j+3]
					visible = visible || a >= tokens.SpriteAnchorAlpha
					clear = clear || a == 0
					for k := range 3 {
						if im.Pix[j+k] > a {
							t.Fatal("straight alpha reaches layered window")
						}
					}
				}
				if !visible || !clear {
					t.Fatal("lost visible character or transparency")
				}
			}
			left, right := opaqueExtent(anya[0])
			blinkLeft, blinkRight := opaqueExtent(anya[1])
			if d := left + right - blinkLeft - blinkRight; d < -1 || d > 1 {
				t.Fatalf("blink moved horizontally: %g pixels", float64(d)/2)
			}
			for _, kind := range []Kind{Idle, Approval, Question, Unknown} {
				m := Model{Kind: kind}
				if kind == Approval || kind == Question {
					m.Count = 2
				}
				if root := os.Getenv("ASD_ANYA_PREVIEW_DIR"); root != "" {
					if err := os.MkdirAll(root, 0700); err != nil {
						t.Fatal(err)
					}
					f, err := os.OpenFile(filepath.Join(root, fmt.Sprintf("anya-%s-%d.png", kind, dpi)), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
					if err != nil {
						t.Fatal(err)
					}
					err = png.Encode(f, frame(m, tokens, anya))
					f.Close()
					if err != nil {
						t.Fatal(err)
					}
				}
			}
		})
	}
}

func TestPetStyleDefaultsStayCatAndRejectExternalOrOversizeAssets(t *testing.T) {
	tokens := ui.PetDesign()
	original, err := sprites(tokens.SpriteSize)
	if err != nil {
		t.Fatal(err)
	}
	defaultFrames, err := spritesForStyle("", tokens.SpriteSize)
	if err != nil {
		t.Fatal(err)
	}
	for i := range original {
		if !bytes.Equal(original[i].Pix, defaultFrames[i].Pix) {
			t.Fatal("default cat changed")
		}
	}
	for _, tc := range []struct {
		style Style
		size  int
	}{
		{"https://example.invalid/pet.png", tokens.SpriteSize},
		{Anya, 0},
		{Anya, ui.PetDesignAtDPI(tokens.MaxDPI).SpriteSize + 1},
	} {
		if _, err := spritesForStyle(tc.style, tc.size); err == nil {
			t.Fatal("unbounded or external asset accepted")
		}
	}
}
