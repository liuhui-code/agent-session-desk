package ui

import (
	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"testing"
)

func TestHostEnterAndPasteDecoderCharacterization(t *testing.T) {
	for _, s := range []string{"\r", "\n", "\x1b[13;28;13;1;0;1_", "\x1b[13;28;13;1;256;1_", "\x1b[13;28;13;1;128;1_", "\x1b[57414u", "\x1b[13;1;13u", "\x1b[13;1:2;13u", "\x1b[17;29;0;1;8;1_", "\x1b[86;47;22;1;8;1_"} {
		var d uv.EventDecoder
		n, v := d.Decode([]byte(s))
		k, ok := v.(uv.KeyPressEvent)
		if !ok {
			t.Logf("hex=%x consumed=%d type=%T", s, n, v)
			continue
		}
		e := workspaceKeyEvent(tea.Key(k))
		plan, err := terminal.EncodeKey(e)
		t.Logf("hex=%x code=%d base=%d mod=%d text=%q logical=%q plan=%+v err=%v", s, k.Code, k.BaseCode, k.Mod, k.Text, e.Key, plan, err)
	}
}
