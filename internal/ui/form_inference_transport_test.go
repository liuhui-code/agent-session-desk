package ui

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

// Public synthetic psmux rows_v2, no Agent event/report/credential. Uses the
// actual fixed adapter decoder; no console/window/user state or TCP listener.
func TestUnreportedFormPSMuxDecoderToWorkbenchObserver(t *testing.T) {
	client, server := net.Pipe()
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	commands := make(chan string, 8)
	go func() {
		r := bufio.NewReader(server)
		_, _ = r.ReadString('\n')
		_, _ = fmt.Fprint(server, "OK\n")
		for range 4 {
			_, _ = r.ReadString('\n')
		}
		_, _ = fmt.Fprintln(server, `{"session_name":"synthetic-form","layout":{"type":"leaf","id":7,"rows":24,"cols":100,"cursor_row":1,"cursor_col":0,"active":true,"hide_cursor":false,"rows_v2":[{"runs":[{"text":"Allow the simulated operation? [y/N]","width":36,"flags":0}]}]}}`)
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			select {
			case commands <- line:
			case <-ctx.Done():
				return
			}
		}
	}()
	conn, err := terminal.OpenPSMux(ctx, client, terminal.PSMuxOptions{Key: "synthetic", Session: "synthetic-form", Pane: 7, Width: 100, Height: 24})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	f, err := conn.Next(ctx)
	if err != nil {
		t.Fatal(err)
	}
	h, _ := attentionUIFixture(t)
	var published []session.AttentionItem
	h.m.attentionObserver = func(snapshot session.AttentionSnapshot) { published = snapshot.Items }
	slot := new(workspaceDelivery)
	slot.publish(workspaceFrame{generation: h.m.workspace.generation, screen: f})
	h.send(workspaceDeliveredFrame{slot})
	now := time.Now()
	h.m.pollForms(now)
	h.m.pollForms(now.Add(time.Second))
	if len(published) != 1 || !published[0].Inferred || published[0].Detail == "" {
		t.Fatal("decoded unreported form didn't traverse existing observer")
	}
	// No automatic terminal action goes back down the native adapter.
	select {
	case line := <-commands:
		t.Fatalf("passive detection wrote %q", strings.TrimSpace(line))
	default:
	}
}
