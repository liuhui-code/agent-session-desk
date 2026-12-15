package pet

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/ui"
)

func TestAnyaRunningUsesFourWritingFramesAndStableDesk(t *testing.T) {
	for _, dpi := range []int{96, 144, 192, 384} {
		t.Run(fmt.Sprint(dpi), func(t *testing.T) {
			tokens := ui.PetDesignAtDPI(dpi)
			base, err := spritesForStyle(Anya, tokens.SpriteSize)
			if err != nil {
				t.Fatal(err)
			}
			work, err := workingSpritesForStyle(Anya, tokens.SpriteSize)
			if err != nil {
				t.Fatal(err)
			}
			seen := map[[32]byte]bool{}
			m := Model{Kind: Running}
			for i, im := range work {
				if im == nil {
					t.Fatal("writing frames missing")
				}
				if len(im.Pix) != tokens.SpriteSize*tokens.SpriteSize*4 {
					t.Fatal("unbounded writing cache")
				}
				clear, visible := false, false
				for j := 0; j < len(im.Pix); j += 4 {
					a := im.Pix[j+3]
					clear = clear || a == 0
					visible = visible || a >= tokens.SpriteAnchorAlpha
					for k := range 3 {
						if im.Pix[j+k] > a {
							t.Fatal("straight alpha")
						}
					}
				}
				if !clear || !visible {
					t.Fatal("lost transparency or character")
				}
				out := animatedFrame(m, tokens, base, work)
				hash := sha256.Sum256(out.Pix)
				if seen[hash] {
					t.Fatal("writing does not advance", i)
				}
				seen[hash] = true
				m.blink = !m.blink
				if !bytes.Equal(out.Pix, animatedFrame(m, tokens, base, work).Pix) {
					t.Fatal("desk moves with generic breathing")
				}
				m.Tick()
			}
			if !bytes.Equal(animatedFrame(m, tokens, base, work).Pix, animatedFrame(Model{Kind: Running}, tokens, base, work).Pix) {
				t.Fatal("loop seam changed frame zero")
			}
			for _, kind := range []Kind{Idle, Approval, Question, Unknown, Sync} {
				for _, blink := range []bool{false, true} {
					m := Model{Kind: kind, Count: 2, blink: blink}
					if !bytes.Equal(frame(m, tokens, base).Pix, animatedFrame(m, tokens, base, work).Pix) {
						t.Fatal("writing replaced another state", kind)
					}
				}
			}
		})
	}
}

func TestCatDoesNotRetainAnyaWritingCache(t *testing.T) {
	tokens := ui.PetDesign()
	base, err := sprites(tokens.SpriteSize)
	if err != nil {
		t.Fatal(err)
	}
	work, err := workingSpritesForStyle(Cat, tokens.SpriteSize)
	if err != nil {
		t.Fatal(err)
	}
	for _, im := range work {
		if im != nil {
			t.Fatal("cat retained extra art")
		}
	}
	m := Model{Kind: Running}
	for range 6 {
		if !bytes.Equal(frame(m, tokens, base).Pix, animatedFrame(m, tokens, base, work).Pix) {
			t.Fatal("cat run changed")
		}
		m.Tick()
	}
}
