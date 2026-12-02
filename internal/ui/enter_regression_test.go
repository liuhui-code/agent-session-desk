package ui

import (
	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"strings"
	"testing"
)

func TestEnterHostShapesUseLogicalKeyOnce(t *testing.T) {
	for _, wire := range []string{"\r", "\x1b[13;28;13;1;0;1_", "\x1b[13;1;13u", "\x1b[13;1:2;13u", "\x1b[57414u"} {
		var d uv.EventDecoder
		_, event := d.Decode([]byte(wire))
		key := tea.KeyPressMsg(event.(uv.KeyPressEvent))
		h, s := attentionUIFixture(t)
		h.send(key)
		if strings.Contains(h.m.status, "unsupported") {
			t.Fatalf("host %x: %s", wire, h.m.status)
		}
		h.until(func() bool { return h.m.workspace.pending == 0 })
		s.mu.Lock()
		stream := s.streams["first"]
		s.mu.Unlock()
		stream.mu.Lock()
		got := append([]string(nil), stream.writes...)
		stream.mu.Unlock()
		if len(got) != 1 || got[0] != "key:Enter" {
			t.Fatalf("host %x got %v", wire, got)
		}
	}
}
func TestPureModifierDoesNotPoisonFollowingEnterStatus(t *testing.T) {
	h, _ := attentionUIFixture(t)
	h.send(tea.KeyPressMsg{Code: tea.KeyLeftCtrl, Mod: tea.ModCtrl})
	if strings.Contains(h.m.status, "unsupported") {
		t.Fatal("modifier reported as rejected combination")
	}
	h.m.status = "Key combination unsupported; not sent"
	h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
	if strings.Contains(h.m.status, "unsupported") {
		t.Fatal("old unsupported notice stuck after accepted Enter")
	}
}
func TestNamedSpecialAssociatedTextCannotInjectPayload(t *testing.T) {
	if _, err := terminal.EncodeKey(terminal.KeyEvent{Key: "Enter", Text: "evil\rcommand"}); err == nil {
		t.Fatal("noncanonical special text accepted")
	}
}
