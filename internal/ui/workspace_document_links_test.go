package ui

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func markdownClick(t *testing.T, x, y int) tea.MouseClickMsg {
	t.Helper()
	var decoder uv.EventDecoder
	raw := fmt.Sprintf("\x1b[<16;%d;%dM", x+1, y+1)
	n, event := decoder.Decode([]byte(raw))
	mouse, ok := event.(uv.MouseClickEvent)
	if !ok || n != len(raw) || mouse.X != x || mouse.Y != y || mouse.Mod != uv.ModCtrl {
		t.Fatalf("SGR decode: %T %+v", event, event)
	}
	return tea.MouseClickMsg(mouse)
}

// Replay a frame emitted by the fixed backend parser/serializer. The control
// peer and document service are synthetic; neither ConPTY nor an editor runs.
func markdownFrame(t *testing.T, name string) terminal.Screen {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "terminal", "testdata", "markdown", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	client, server := net.Pipe()
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	go func() {
		r := bufio.NewReader(server)
		_, _ = r.ReadString('\n')
		_, _ = fmt.Fprintln(server, "OK")
		for range 4 {
			_, _ = r.ReadString('\n')
		}
		_, _ = server.Write(data)
		<-ctx.Done()
	}()
	c, err := terminal.OpenPSMux(ctx, client, terminal.PSMuxOptions{Key: "fixture", Session: "asd_diag", Pane: 7, Width: 100, Height: 3})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	s, err := c.Next(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestMarkdownFullWidthBorderOpensCompleteInteriorPath(t *testing.T) {
	h, _, opened := documentHarness(t, nil)
	g := h.m.workspaceGeometry()
	prefix, suffix := "| docs/plan.md ", " |"
	text := prefix + strings.Repeat(" ", g.width-len(prefix)-len(suffix)) + suffix
	h.m.workspace.screen.Width = g.width
	h.m.workspace.screen.Rows = []terminal.Row{{Runs: []terminal.Run{{Text: text, Width: g.width}}}}
	h.send(tea.MouseClickMsg{X: g.x + 7, Y: g.y, Button: tea.MouseLeft, Mod: tea.ModCtrl})
	if h.m.workspace.document == nil {
		t.Fatal("complete path inside a full-width border was rejected")
	}
	h.until(func() bool { return opened.Load() == 1 && h.m.workspace.document == nil })
}

func TestMarkdownOSC8FrameOpensTargetNotLabel(t *testing.T) {
	h, s, opened := documentHarness(t, nil)
	h.m.workspace.screen = markdownFrame(t, "osc8-label")
	g := h.m.workspaceGeometry()
	h.send(markdownClick(t, g.x+1, g.y))
	if h.m.workspace.document == nil {
		t.Fatal("OSC 8 label lost its explicit target before document resolution")
	}
	h.until(func() bool { return opened.Load() == 1 && h.m.workspace.document == nil })
	s.docMu.Lock()
	defer s.docMu.Unlock()
	if len(s.refs) != 1 || s.refs[0] != "file:///C:/synthetic/docs/plan.md" {
		t.Fatal(s.refs)
	}
}
