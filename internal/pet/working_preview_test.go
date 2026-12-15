package pet

import (
	"image"
	"image/color"
	"image/color/palette"
	"image/draw"
	"image/gif"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/ui"
)

// Export the actual application renderer, not a separate animation mockup.
func TestExportAnyaWorkingPreview(t *testing.T) {
	root := os.Getenv("ASD_ANYA_WORK_PREVIEW_DIR")
	if root == "" {
		t.Skip("explicit preview destination required")
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	tokens := ui.PetDesign()
	base, err := spritesForStyle(Anya, tokens.SpriteSize)
	if err != nil {
		t.Fatal(err)
	}
	work, err := workingSpritesForStyle(Anya, tokens.SpriteSize)
	if err != nil {
		t.Fatal(err)
	}
	colors := append(color.Palette{color.NRGBA{}}, palette.Plan9[:255]...)
	animation := &gif.GIF{LoopCount: 0, BackgroundIndex: 0}
	m := Model{Kind: Running}
	for n := range 4 {
		pixels := animatedFrame(m, tokens, base, work)
		f, e := os.Create(filepath.Join(root, "writing-"+strconv.Itoa(n)+".png"))
		if e != nil {
			t.Fatal(e)
		}
		e = png.Encode(f, pixels)
		closeErr := f.Close()
		if e != nil || closeErr != nil {
			t.Fatal(e, closeErr)
		}
		indexed := image.NewPaletted(pixels.Bounds(), colors)
		draw.FloydSteinberg.Draw(indexed, indexed.Bounds(), pixels, image.Point{})
		animation.Image = append(animation.Image, indexed)
		animation.Delay = append(animation.Delay, tokens.RunningMS/10)
		animation.Disposal = append(animation.Disposal, gif.DisposalBackground)
		m.Tick()
	}
	f, err := os.Create(filepath.Join(root, "anya-writing.gif"))
	if err != nil {
		t.Fatal(err)
	}
	err = gif.EncodeAll(f, animation)
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		t.Fatal(err, closeErr)
	}
}
