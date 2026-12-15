package pet

import (
	"github.com/liuhui-code/agent-session-desk/internal/ui"
	"testing"
)

func BenchmarkPetSpriteCache(b *testing.B) {
	for _, style := range []Style{Cat, Anya} {
		b.Run(string(style), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := spritesForStyle(style, ui.PetDesign().SpriteSize); err != nil {
					b.Fatal(err)
				}
				if _, err := workingSpritesForStyle(style, ui.PetDesign().SpriteSize); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
