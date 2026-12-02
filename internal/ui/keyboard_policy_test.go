package ui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"strings"
	"testing"
)

func TestHostKeypadCategoryUsesSharedLogicalSemantics(t *testing.T) {
	cases := []struct {
		code rune
		want string
	}{
		{tea.KeyKpEnter, "key:Enter"}, {tea.KeyKpUp, "key:Up"}, {tea.KeyKpDown, "key:Down"},
		{tea.KeyKpLeft, "key:Left"}, {tea.KeyKpRight, "key:Right"}, {tea.KeyKpHome, "key:Home"},
		{tea.KeyKpEnd, "key:End"}, {tea.KeyKpPgUp, "key:PPage"}, {tea.KeyKpPgDown, "key:NPage"},
		{tea.KeyKpInsert, "key:IC"}, {tea.KeyKpDelete, "key:DC"},
	}
	for _, c := range cases {
		h, s := attentionUIFixture(t)
		h.send(tea.KeyPressMsg{Code: c.code})
		if h.m.status == "Key combination unsupported; not sent" {
			t.Errorf("host key category rejected: code=%d", c.code)
			continue
		}
		h.until(func() bool { return h.m.workspace.pending == 0 })
		s.mu.Lock()
		stream := s.streams["first"]
		s.mu.Unlock()
		stream.mu.Lock()
		got := append([]string(nil), stream.writes...)
		stream.mu.Unlock()
		if len(got) != 1 || got[0] != c.want {
			t.Errorf("code=%d got %v want %s", c.code, got, c.want)
		}
	}
}

func TestHostKeypadCharactersUseObservedTextOrLogicalCharacter(t *testing.T) {
	for code, char := range keypadCharacters {
		e := workspaceKeyEvent(tea.Key{Code: code})
		p, err := terminal.PSMuxInputPolicy().Plan(e)
		if err != nil || e.SourceCode != code || e.Location != terminal.LocationKeypad || p.Event != e || p.Encoding.Text != string(char) || p.PossibleLoss&terminal.LossKeypadIdentity == 0 {
			t.Fatalf("code=%d event=%+v plan=%+v err=%v", code, e, p, err)
		}
	}
}

// Synthetic alternate endpoint proves UI consults its declared policy. This
// does NOT add F13 transport support to psmux or advertise a negotiated mode.
type f13Policy struct{ terminal.KeyboardPolicy }

func (p f13Policy) Capabilities() terminal.KeyboardCapabilities {
	c := p.KeyboardPolicy.Capabilities()
	c.MaxFunction = 13
	return c
}
func (p f13Policy) Plan(e terminal.KeyEvent) (terminal.KeyPlan, error) {
	if e.Identity == terminal.IdentityF1+12 && e.Mod == 0 && e.Phase != terminal.KeyRelease {
		return terminal.KeyPlan{Event: e, Class: terminal.ClassFunction}, nil
	}
	return p.KeyboardPolicy.Plan(e)
}

type policyConnection struct {
	terminal.Connection
	events chan terminal.KeyEvent
}

func (c *policyConnection) InputPolicy() terminal.KeyboardPolicy {
	return f13Policy{terminal.PSMuxInputPolicy()}
}
func (c *policyConnection) SendKeyEvent(_ context.Context, e terminal.KeyEvent) error {
	_, err := c.InputPolicy().Plan(e)
	if err == nil {
		c.events <- e
	}
	return err
}

type policyService struct {
	workspaceFixture
	events chan terminal.KeyEvent
}

func (s *policyService) OpenTerminal(ctx context.Context, v session.Session, w, h int) (terminal.Connection, error) {
	c, err := s.workspaceFixture.OpenTerminal(ctx, v, w, h)
	if err != nil {
		return nil, err
	}
	return &policyConnection{Connection: c, events: s.events}, nil
}
func TestWorkspaceUsesEndpointPolicyRatherThanPSMuxPreflight(t *testing.T) {
	s := &policyService{events: make(chan terminal.KeyEvent, 4)}
	s.fakeService.list = func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }
	h := newWorkspaceHarness(t, s)
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy })
	h.send(tea.KeyPressMsg{Code: tea.KeyF13})
	h.until(func() bool { return h.m.workspace.pending == 0 })
	if len(s.events) != 1 || strings.Contains(h.m.status, "unsupported") {
		t.Fatal("endpoint policy ignored", h.m.status, len(s.events))
	}
	e := <-s.events
	if e.Identity != terminal.IdentityF1+12 || e.SourceCode != tea.KeyF13 {
		t.Fatal("original event lost", e)
	}
	if _, err := terminal.PSMuxInputPolicy().Plan(e); err == nil {
		t.Fatal("real backend falsely advertises F13")
	}
}

func TestConnectingEndpointRejectionDrainsFollowingInputAndClose(t *testing.T) {
	gate := make(chan struct{})
	s := &workspaceFixture{openGate: gate}
	s.fakeService.list = func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }
	h := newWorkspaceHarness(t, s)
	h.until(func() bool { return h.m.workspace.busy })
	h.send(tea.KeyPressMsg{Code: tea.KeyF13})
	h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
	if len(h.m.workspace.buffered) != 2 {
		t.Fatal("pre-connect host semantics lost", len(h.m.workspace.buffered))
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyF6})
	h.send(tea.KeyPressMsg{Code: 'x', Text: "x"})
	close(gate)
	h.until(func() bool {
		return h.m.workspace.active == 0 && h.m.workspace.conn != nil && !h.m.workspace.busy && strings.Contains(h.m.View().Content, "shell marker second")
	})
	s.mu.Lock()
	stream := s.streams["first"]
	s.mu.Unlock()
	stream.mu.Lock()
	defer stream.mu.Unlock()
	var input []string
	for _, write := range stream.writes {
		if !strings.HasPrefix(write, "size:") {
			input = append(input, write)
		}
	}
	if strings.Join(input, "|") != "key:Enter" || h.m.workspace.err != nil {
		t.Fatal("local rejection blocked, replayed or crossed Run", stream.writes, h.m.workspace.err)
	}
}

func TestSharedKeyboardPolicyThroughModelFIFOAndActualWire(t *testing.T) {
	cases := []struct {
		name string
		key  tea.KeyPressMsg
		wire string
	}{
		{"text", tea.KeyPressMsg{Code: 'z', Text: "z"}, "send-keys -t %7 -H 7a\n"},
		{"IME commit", tea.KeyPressMsg{Code: tea.KeyExtended, Text: "中文"}, "send-keys -t %7 -H e4 b8 ad e6 96 87\n"},
		{"tab", tea.KeyPressMsg{Code: tea.KeyTab, Text: "\t"}, "send-keys -t %7 Tab\n"},
		{"backtab", tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}, "send-keys -t %7 BTab\n"},
		{"enter", tea.KeyPressMsg{Code: tea.KeyEnter, Text: "\r"}, "send-keys -t %7 Enter\n"},
		{"escape", tea.KeyPressMsg{Code: tea.KeyEscape, Text: "\x1b"}, "send-keys -t %7 Escape\n"},
		{"backspace", tea.KeyPressMsg{Code: tea.KeyBackspace, Text: "\x7f"}, "send-keys -t %7 BSpace\n"},
		{"navigation", tea.KeyPressMsg{Code: tea.KeyLeft, Mod: tea.ModCtrl}, "send-keys -t %7 C-Left\n"},
		{"function", tea.KeyPressMsg{Code: tea.KeyF12}, "send-keys -t %7 F12\n"},
		{"keypad", tea.KeyPressMsg{Code: tea.KeyKpDown}, "send-keys -t %7 Down\n"},
		{"repeat", tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl, IsRepeat: true}, "send-keys -t %7 C-c\n"},
		{"modifier", tea.KeyPressMsg{Code: tea.KeyRightCtrl}, ""},
		{"unsupported", tea.KeyPressMsg{Code: 'z', Text: "z", Mod: tea.ModSuper}, ""},
	}
	for _, mode := range []string{"terminal", "observed copy mode", "management"} {
		for _, tc := range cases {
			t.Run(mode+"/"+tc.name, func(t *testing.T) {
				s := &keyboardWireService{lines: make(chan string, 8)}
				s.fakeService.list = func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }
				h := newWorkspaceHarness(t, s)
				h.until(func() bool { return h.m.workspace.conn != nil && h.m.workspace.pending == 0 })
				h.m.workspace.focused = mode != "management"
				h.m.workspace.screen.CopyMode = mode == "observed copy mode"
				h.send(tc.key)
				h.until(func() bool { return h.m.workspace.pending == 0 })
				want := tc.wire
				if mode == "management" {
					want = ""
				}
				if want == "" {
					if len(s.lines) != 0 {
						t.Fatal("consumed/no-op event leaked", <-s.lines)
					}
					return
				}
				// Writer receipt follows the actual Pipe write, so a blocking read here
				// also synchronizes the synthetic peer, without timer-based deduplication.
				if got := <-s.lines; got != want {
					t.Fatalf("wire=%q want=%q", got, want)
				}
				// A subsequent named key is a stream barrier for accidental double sends.
				h.send(tea.KeyPressMsg{Code: tea.KeyF12})
				h.until(func() bool { return h.m.workspace.pending == 0 })
				if got := <-s.lines; got != "send-keys -t %7 F12\n" {
					t.Fatal("duplicate or reordered input", got)
				}
			})
		}
	}
}
