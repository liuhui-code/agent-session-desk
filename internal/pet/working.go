package pet

import (
	_ "embed"
	"fmt"
	"image"

	"github.com/liuhui-code/agent-session-desk/internal/ui"
)

//go:embed assets/anya-working.png
var anyaWorkingSheet []byte

func workingSpritesForStyle(style Style, size int) ([4]*image.RGBA, error) {
	var empty [4]*image.RGBA
	style, err := ParseStyle(string(style))
	if err != nil {
		return empty, err
	}
	if size < 1 || size > ui.PetDesignAtDPI(ui.PetDesign().MaxDPI).SpriteSize {
		return empty, fmt.Errorf("sprite size outside bounded DPI range")
	}
	if style != Anya {
		return empty, nil
	}
	return decodeSpriteSheet(anyaWorkingSheet, size)
}

func animatedFrame(m Model, t ui.PetTokens, base, working [4]*image.RGBA) *image.RGBA {
	if m.Kind == Running && working[0] != nil {
		base[0] = working[m.RunningFrame()]
		m.blink = false // The desk is anchored; only the drawn hand/eyes move.
	}
	return frame(m, t, base)
}
