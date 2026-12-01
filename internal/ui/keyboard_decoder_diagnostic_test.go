package ui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
)

// Exercises the pinned decoder, not a Windows console or hardware keyboard.
func TestFixedInputDecoderCharacterization(t *testing.T) {
	cases := []struct{ name, bytes, want string }{
		{"host backtab", "\x1b[Z", "shift+tab"},
		{"host ctrl-c", "\x03", "ctrl+c"},
		{"host ctrl-left", "\x1b[1;5D", "ctrl+left"},
		{"host alt-b", "\x1bb", "alt+b"},
		{"psmux modified tab", "\x1b[9;2~", ""},
		{"psmux shift-enter", "\x1b\r", "alt+enter"},
		{"win32 shift-tab down", "\x1b[9;15;9;1;16;1_", "shift+tab"},
		{"win32 ctrl-c down", "\x1b[67;46;3;1;8;1_", "ctrl+c"},
	}
	for _, c := range cases {
		var d uv.EventDecoder
		n, event := d.Decode([]byte(c.bytes))
		if n != len(c.bytes) {
			t.Fatal("decoder did not consume exact input", c.name)
		}
		key, ok := event.(uv.KeyPressEvent)
		if !ok {
			if _, unknown := event.(uv.UnknownCsiEvent); c.want != "" || !unknown {
				t.Fatalf("%s: unexpected %T", c.name, event)
			}
			t.Logf("%s hex=%x -> %T %v", c.name, c.bytes, event, event)
			continue
		}
		msg := tea.KeyPressMsg(key)
		if msg.String() != c.want {
			t.Fatalf("%s: got %q want %q", c.name, msg.String(), c.want)
		}
		t.Logf("%s hex=%x -> %s code=%d mod=%d text=%q", c.name, c.bytes, msg.String(), msg.Code, msg.Mod, msg.Text)
	}
}
