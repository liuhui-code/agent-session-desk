package ui

import (
	"bytes"
	tea "charm.land/bubbletea/v2"
	"context"
	"encoding/base64"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"testing"
	"time"
)

func TestHostBracketedPasteDecoderToOriginalWireBeforeEnter(t *testing.T) {
	for _, rawCtrlV := range []bool{false, true} {
		s := &keyboardWireService{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}, lines: make(chan string, 8)}
		h := newWorkspaceHarness(t, s)
		h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy })
		text := "中文\r\nline2"
		reads := 0
		h.m.readClipboard = func(context.Context) (string, error) { reads++; return text, nil }
		if rawCtrlV {
			var d uv.EventDecoder
			for _, wire := range []string{"\x1b[17;29;0;1;8;1_", "\x1b[86;47;22;1;8;1_", "\r"} {
				_, event := d.Decode([]byte(wire))
				h.send(tea.KeyPressMsg(event.(uv.KeyPressEvent)))
			}
		} else {
			reader := uv.NewTerminalReader(bytes.NewBufferString("\x1b[200~"+text+"\x1b[201~\r"), "xterm")
			eventc := make(chan uv.Event, 16)
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			if err := reader.StreamEvents(ctx, eventc); err != nil {
				cancel()
				t.Fatal(err)
			}
			cancel()
			close(eventc)
			for event := range eventc {
				switch event := event.(type) {
				case uv.PasteEvent:
					h.send(tea.PasteMsg(event))
				case uv.KeyPressEvent:
					h.send(tea.KeyPressMsg(event))
				case uv.PasteStartEvent:
					h.send(tea.PasteStartMsg{})
				case uv.PasteEndEvent:
					h.send(tea.PasteEndMsg{})
				}
			}
		}
		h.until(func() bool { return h.m.workspace.pending == 0 })
		for _, want := range []string{"send-paste " + base64.StdEncoding.EncodeToString([]byte(text)) + " -t %7\n", "send-keys -t %7 Enter\n"} {
			select {
			case got := <-s.lines:
				if got != want {
					t.Fatalf("raw=%v got %q want %q", rawCtrlV, got, want)
				}
			case <-time.After(time.Second):
				t.Fatal("missing input")
			}
		}
		if len(s.lines) != 0 || (rawCtrlV && reads != 1) || (!rawCtrlV && reads != 0) {
			t.Fatal("duplicate operation or clipboard reread", reads)
		}
	}
}
