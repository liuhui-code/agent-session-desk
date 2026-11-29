package pet

import (
	"image"
	"image/color"
	"testing"
)

var sampledChannels uint64

func TestSpriteSamplingKeepsExactChannelsWithoutPerPixelObjects(t *testing.T) {
	for _, src := range []image.Image{
		image.NewNRGBA(image.Rect(3, 4, 6, 6)),
		image.NewRGBA(image.Rect(3, 4, 6, 6)),
		image.NewPaletted(image.Rect(3, 4, 6, 6), color.Palette{color.Transparent, color.White}),
	} {
		for i, a := range []uint8{0, 1, 127, 128, 254, 255} {
			c := color.NRGBA{R: 255, G: 177, B: 65, A: a}
			x, y := 3+i%3, 4+i/3
			switch im := src.(type) {
			case *image.NRGBA:
				im.SetNRGBA(x, y, c)
			case *image.RGBA:
				im.Set(x, y, c)
			case *image.Paletted:
				im.Set(x, y, c)
			}
		}
		read := rgbaReader(src)
		for y := 3; y <= 6; y++ {
			for x := 2; x <= 6; x++ {
				r, g, b, a := read(x, y)
				wr, wg, wb, wa := src.At(x, y).RGBA()
				if r != wr || g != wg || b != wb || a != wa {
					t.Fatalf("sample changed %T %d,%d", src, x, y)
				}
			}
		}
		switch src.(type) {
		case *image.NRGBA, *image.RGBA:
			n := testing.AllocsPerRun(5, func() {
				for y := 4; y < 6; y++ {
					for x := 3; x < 6; x++ {
						r, g, b, a := read(x, y)
						sampledChannels += uint64(r) + uint64(g) + uint64(b) + uint64(a)
					}
				}
			})
			if n != 0 {
				t.Fatalf("%T sampler allocates per pixel: %g", src, n)
			}
		}
	}
}
