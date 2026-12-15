//go:build windows

package pet

// Replace only the selected character frames. Keep the existing HWND, DIB, owner,
// pending item and blink state; no image cache is accumulated per character.
func (w *nativeWindow) setStyle(style Style) error {
	style, err := ParseStyle(string(style))
	if err != nil {
		return err
	}
	if w.style == style && w.images[0] != nil {
		return nil
	}
	images, err := spritesForStyle(style, w.tokens.SpriteSize)
	if err != nil {
		return err
	}
	working, err := workingSpritesForStyle(style, w.tokens.SpriteSize)
	if err != nil {
		return err
	}
	w.style, w.images, w.working = style, images, working
	return nil
}
