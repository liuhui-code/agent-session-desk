package terminal_test

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func TestKeyboardAltShiftUsesActualCharacter(t *testing.T) {
	for _, tc := range []struct {
		e    terminal.KeyEvent
		want string
	}{
		{terminal.KeyEvent{Key: "b", ShiftedCode: 'B', Mod: terminal.KeyAlt | terminal.KeyShift}, "M-B"},
		{terminal.KeyEvent{Key: "b", Mod: terminal.KeyAlt | terminal.KeyShift}, "M-B"},
		{terminal.KeyEvent{Key: "1", ShiftedCode: '?', Mod: terminal.KeyAlt | terminal.KeyShift}, "M-?"},
	} {
		got, err := terminal.EncodeKey(tc.e)
		if err != nil || got.Name != tc.want {
			t.Fatalf("%+v -> %+v %v, want %q", tc.e, got, err, tc.want)
		}
	}
	for _, e := range []terminal.KeyEvent{
		{Key: "b", Mod: terminal.KeyCtrl | terminal.KeyAlt | terminal.KeyShift},
		{Key: "1", Mod: terminal.KeyAlt | terminal.KeyShift},
	} {
		if _, err := terminal.EncodeKey(e); !errors.Is(err, terminal.ErrUnsupportedKey) {
			t.Fatalf("ambiguous/unsupported modifier combination was silently corrupted: %+v %v", e, err)
		}
	}
}

func TestKeyboardEncodingCompatibilityMatrix(t *testing.T) {
	for _, tc := range []struct {
		name string
		e    terminal.KeyEvent
		want terminal.KeyEncoding
	}{
		{"tab", terminal.KeyEvent{Key: "Tab"}, terminal.KeyEncoding{Name: "Tab"}},
		{"backtab locks", terminal.KeyEvent{Key: "Tab", Mod: terminal.KeyShift | terminal.KeyCapsLock | terminal.KeyNumLock}, terminal.KeyEncoding{Name: "BTab"}},
		{"ctrl-tab unchanged", terminal.KeyEvent{Key: "Tab", Mod: terminal.KeyCtrl}, terminal.KeyEncoding{Name: "C-Tab"}},
		{"plain ETX path", terminal.KeyEvent{Key: "c", Mod: terminal.KeyCtrl}, terminal.KeyEncoding{Name: "C-c"}},
		{"upper ctrl normalized", terminal.KeyEvent{Key: "C", Mod: terminal.KeyCtrl | terminal.KeyCapsLock}, terminal.KeyEncoding{Name: "C-c"}},
		{"shift ctrl correct letter", terminal.KeyEvent{Key: "C", Mod: terminal.KeyCtrl | terminal.KeyShift}, terminal.KeyEncoding{Name: "C-S-c", SingleKey: true}},
		{"slash", terminal.KeyEvent{Key: "/", Mod: terminal.KeyCtrl}, terminal.KeyEncoding{Name: "C-/"}},
		{"backslash", terminal.KeyEvent{Key: "\\", Mod: terminal.KeyCtrl}, terminal.KeyEncoding{Name: "C-\\"}},
		{"ctrl-alt", terminal.KeyEvent{Key: "b", Mod: terminal.KeyCtrl | terminal.KeyAlt}, terminal.KeyEncoding{Name: "C-M-b"}},
		{"ctrl-left", terminal.KeyEvent{Key: "Left", Mod: terminal.KeyCtrl}, terminal.KeyEncoding{Name: "C-Left"}},
		{"shift-enter unchanged", terminal.KeyEvent{Key: "Enter", Mod: terminal.KeyShift}, terminal.KeyEncoding{Name: "S-Enter"}},
		{"escape", terminal.KeyEvent{Key: "Escape"}, terminal.KeyEncoding{Name: "Escape"}},
		{"F12 repeat", terminal.KeyEvent{Key: "F12", Phase: terminal.KeyRepeat}, terminal.KeyEncoding{Name: "F12"}},
		{"unicode composition", terminal.KeyEvent{Key: "中", Text: "中文é👩‍💻"}, terminal.KeyEncoding{Text: "中文é👩‍💻"}},
		{"shift hint", terminal.KeyEvent{Key: "1", ShiftedCode: '!', Mod: terminal.KeyShift}, terminal.KeyEncoding{Text: "!"}},
		{"no base to VK guessing", terminal.KeyEvent{Key: "ф", Text: "ф", BaseCode: 'a'}, terminal.KeyEncoding{Text: "ф"}},
		{"release ignored", terminal.KeyEvent{Key: "c", Mod: terminal.KeyCtrl, Phase: terminal.KeyRelease}, terminal.KeyEncoding{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := terminal.EncodeKey(tc.e)
			if err != nil || got != tc.want {
				t.Fatalf("got %+v %v, want %+v", got, err, tc.want)
			}
		})
	}
}

func TestKeyboardRejectsLossyOrInjectableInput(t *testing.T) {
	for _, e := range []terminal.KeyEvent{
		{Key: "c", Text: "c", Mod: terminal.KeyOtherModifier},
		{Key: "c", Mod: terminal.KeyMod(1 << 15)},
		{Key: "ф", BaseCode: 'a', Mod: terminal.KeyCtrl},
		{Key: "F13"}, {Key: "F1\nkill-session"}, {Key: "Enter;kill-session"},
		{Key: "c", Text: "\x03"}, {Key: "x", Text: string([]byte{0xff})},
		{Key: string([]byte{0xff})},
		{Key: "x", Text: strings.Repeat("x", terminal.MaxInputBytes+1)},
		{Key: "x", Phase: terminal.KeyPhase(99)},
	} {
		if _, err := terminal.EncodeKey(e); !errors.Is(err, terminal.ErrUnsupportedKey) {
			t.Fatalf("invalid input accepted: key=%q phase=%d mod=%d err=%v", e.Key, e.Phase, e.Mod, err)
		}
	}
}

func TestKeyboardDoesNotGuessShiftedPunctuationLayout(t *testing.T) {
	if _, err := terminal.EncodeKey(terminal.KeyEvent{Key: "1", Mod: terminal.KeyShift}); !errors.Is(err, terminal.ErrUnsupportedKey) {
		t.Fatal("Shift+1 without text/layout information became a bare digit:", err)
	}
	got, err := terminal.EncodeKey(terminal.KeyEvent{Key: "1", Text: "!", Mod: terminal.KeyShift})
	if err != nil || got.Text != "!" {
		t.Fatal(got, err)
	}
}

func TestKeyboardModifiedEscapeDoesNotBecomeALetter(t *testing.T) {
	for _, mods := range []terminal.KeyMod{terminal.KeyCtrl, terminal.KeyShift, terminal.KeyCtrl | terminal.KeyAlt} {
		if _, err := terminal.EncodeKey(terminal.KeyEvent{Key: "Escape", Mod: mods}); !errors.Is(err, terminal.ErrUnsupportedKey) {
			t.Fatalf("unsupported Escape combination could reach a generic character arm: %d %v", mods, err)
		}
	}
	got, err := terminal.EncodeKey(terminal.KeyEvent{Key: "Escape", Mod: terminal.KeyAlt})
	if err != nil || got.Name != "M-Escape" || !got.SingleKey {
		t.Fatal(got, err)
	}
}

// Real adapter over a synthetic control peer; no psmux/ConPTY process.
func TestPSMuxKeyEventsWriteOnceAndDoNotReplay(t *testing.T) {
	client, server := net.Pipe()
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	lines := make(chan string, 32)
	go func() {
		r := bufio.NewReader(server)
		_, _ = r.ReadString('\n')
		_, _ = fmt.Fprintln(server, "OK")
		for range 4 {
			_, _ = r.ReadString('\n')
		}
		_, _ = fmt.Fprintln(server, firstFrame)
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			lines <- line
		}
	}()
	live, err := terminal.OpenPSMux(ctx, client, terminal.PSMuxOptions{Key: "synthetic-key", Session: "asd_test", Pane: 7, Width: 8, Height: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer live.Close()
	for _, tc := range []struct {
		e    terminal.KeyEvent
		want string
	}{
		{terminal.KeyEvent{Key: "Tab", Mod: terminal.KeyShift}, "send-keys -t %7 BTab\n"},
		{terminal.KeyEvent{Key: "c", Mod: terminal.KeyCtrl}, "send-keys -t %7 C-c\n"},
		{terminal.KeyEvent{Key: "c", Mod: terminal.KeyCtrl, Phase: terminal.KeyRepeat}, "send-keys -t %7 C-c\n"},
		{terminal.KeyEvent{Key: "c", Mod: terminal.KeyCtrl | terminal.KeyShift}, "send-key -t %7 C-S-c\n"},
		{terminal.KeyEvent{Key: "Space", Mod: terminal.KeyCtrl}, "send-key -t %7 C-Space\n"},
		{terminal.KeyEvent{Key: "Escape", Mod: terminal.KeyAlt}, "send-key -t %7 M-Escape\n"},
		{terminal.KeyEvent{Key: "x", Text: "x"}, "send-keys -t %7 -H 78\n"},
	} {
		if err = live.SendKeyEvent(ctx, tc.e); err != nil {
			t.Fatal(err)
		}
		select {
		case got := <-lines:
			if got != tc.want {
				t.Fatalf("got %q want %q", got, tc.want)
			}
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
	if err = live.SendKeyEvent(ctx, terminal.KeyEvent{Key: "c", Mod: terminal.KeyCtrl, Phase: terminal.KeyRelease}); err != nil {
		t.Fatal(err)
	}
	if err = live.SendKeyEvent(ctx, terminal.KeyEvent{Key: "c", Mod: terminal.KeyOtherModifier}); !errors.Is(err, terminal.ErrUnsupportedKey) {
		t.Fatal(err)
	}
	// A final accepted operation is an ordering barrier: no extra command can
	// hide before it. Failed/cancelled writes are never resent.
	if err = live.SendKeyEvent(ctx, terminal.KeyEvent{Key: "Enter"}); err != nil {
		t.Fatal(err)
	}
	if got := <-lines; got != "send-keys -t %7 Enter\n" {
		t.Fatal(got)
	}
	stopped, stop := context.WithCancel(ctx)
	stop()
	if err = live.SendKeyEvent(stopped, terminal.KeyEvent{Key: "c", Mod: terminal.KeyCtrl}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if err = live.SendKeyEvent(ctx, terminal.KeyEvent{Key: "Tab"}); err != nil {
		t.Fatal(err)
	}
	if got := <-lines; got != "send-keys -t %7 Tab\n" {
		t.Fatal("cancelled input replayed:", got)
	}
}

func TestKeyboardSpaceIsNotTheLetterS(t *testing.T) {
	for _, e := range []terminal.KeyEvent{{Key: "Space", Mod: terminal.KeyCtrl}, {Key: " ", Mod: terminal.KeyCtrl}} {
		got, err := terminal.EncodeKey(e)
		if err != nil || got.Name != "C-Space" || !got.SingleKey {
			t.Fatalf("Ctrl+Space must use the actual case-sensitive single-key arm: %+v %v", got, err)
		}
	}
	got, err := terminal.EncodeKey(terminal.KeyEvent{Key: "Space"})
	if err != nil || got.Text != " " {
		t.Fatalf("plain Space must not type the word Space: %+v %v", got, err)
	}
}
