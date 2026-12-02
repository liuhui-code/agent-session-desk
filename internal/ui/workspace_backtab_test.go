package ui

import (
	"bufio"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

// Only the server is synthetic: Model, FIFO and OpenPSMux/SendKey are real.
// Codec fixtures are regenerated from the hash-pinned published Rust source.
// No ConPTY, Windows console or target Agent is executed by this test.
type keyboardWireService struct {
	fakeService
	lines chan string
}

func (s *keyboardWireService) OpenTerminal(ctx context.Context, v session.Session, w, h int) (terminal.Connection, error) {
	client, server := net.Pipe()
	go func() {
		defer server.Close()
		r := bufio.NewReader(server)
		if _, err := r.ReadString('\n'); err != nil {
			return
		}
		if _, err := fmt.Fprintln(server, "OK"); err != nil {
			return
		}
		for range 4 {
			if _, err := r.ReadString('\n'); err != nil {
				return
			}
		}
		if _, err := fmt.Fprintf(server, `{"session_name":%q,"layout":{"type":"leaf","id":7,"rows":%d,"cols":%d,"active":true}}`+"\n", v.BackendID, h, w); err != nil {
			return
		}
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			if strings.HasPrefix(line, "send-keys ") || strings.HasPrefix(line, "send-key ") || strings.HasPrefix(line, "send-paste ") {
				select {
				case s.lines <- line:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	live, err := terminal.OpenPSMux(ctx, client, terminal.PSMuxOptions{Key: "synthetic", Session: v.BackendID, Pane: 7, Width: w, Height: h})
	if err != nil {
		return nil, err // Do not return a typed nil Connection during cancellation.
	}
	return live, nil
}

func TestWorkspaceBackTabControlWireAndFixedCodec(t *testing.T) {
	data, err := os.ReadFile("testdata/psmux-key-encodings.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Archive   string `json:"archive_sha256"`
		Encodings map[string]struct {
			VT  string `json:"vt_hex"`
			VTI string `json:"vti_hex"`
		} `json:"encodings"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Archive != "536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767" {
		t.Fatal("codec source changed; revalidate the fixed backend")
	}
	s := &keyboardWireService{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}, lines: make(chan string, 8)}
	h := newWorkspaceHarness(t, s)
	h.until(func() bool { return h.m.workspace.conn != nil && h.m.workspace.pending == 0 })
	for _, tc := range []struct{ host, name, want string }{
		{"\x1b[Z", "BTab", "shift+tab"}, {"\t", "Tab", "tab"},
		{"\x03", "C-c", "ctrl+c"}, {"\x03", "C-c", "ctrl+c"}, {"\x03", "C-c", "ctrl+c"},
	} {
		var decoder uv.EventDecoder
		_, event := decoder.Decode([]byte(tc.host))
		key, ok := event.(uv.KeyPressEvent)
		if !ok {
			t.Fatalf("host input: %T", event)
		}
		h.send(tea.KeyPressMsg(key))
		var line string
		h.until(func() bool {
			select {
			case line = <-s.lines:
				return true
			default:
				return false
			}
		})
		if line != "send-keys -t %7 "+tc.name+"\n" {
			t.Fatalf("actual control wire: %q", line)
		}
		encoded, ok := fixture.Encodings[tc.name]
		if !ok {
			t.Fatal("missing fixed codec", tc.name)
		}
		for _, bytesHex := range []string{encoded.VT, encoded.VTI} {
			bytes, err := hex.DecodeString(bytesHex)
			if err != nil {
				t.Fatal(err)
			}
			// Win32 fixture includes down/up; the first complete event is down.
			var d uv.EventDecoder
			n, result := d.Decode(bytes)
			key, ok := result.(uv.KeyPressEvent)
			if n <= 0 || !ok || tea.KeyPressMsg(key).String() != tc.want {
				t.Fatalf("%s hex=%s decoded=%T %v", tc.name, bytesHex, result, result)
			}
			t.Logf("actual wire=%q fixed codec=%s -> %s", strings.TrimSpace(line), bytesHex, tea.KeyPressMsg(key).String())
		}
		h.until(func() bool { return h.m.workspace.pending == 0 })
	}
}
