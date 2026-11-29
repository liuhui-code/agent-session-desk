package pet

import "image"

// Keep the decoder's exact 16-bit premultiplication. Calling Image.At for each
// source pixel boxes millions of tiny Color values while filling four frames.
func rgbaReader(src image.Image) func(int, int) (uint32, uint32, uint32, uint32) {
	switch pixels := src.(type) {
	case *image.NRGBA:
		return func(x, y int) (uint32, uint32, uint32, uint32) {
			return pixels.NRGBAAt(x, y).RGBA()
		}
	case *image.RGBA:
		return func(x, y int) (uint32, uint32, uint32, uint32) {
			return pixels.RGBAAt(x, y).RGBA()
		}
	default:
		return func(x, y int) (uint32, uint32, uint32, uint32) {
			return src.At(x, y).RGBA()
		}
	}
}
