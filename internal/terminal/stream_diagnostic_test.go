package terminal_test

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

// A real PSMux client over net.Pipe. The peer is a protocol fixture, not an
// Agent/ConPTY: only application stream state and wire input are established.
func diagnosticStream(t *testing.T, wrap func(net.Conn) net.Conn) (*terminal.PSMux, net.Conn, *bufio.Reader) {
	t.Helper()
	client, peer := net.Pipe()
	t.Cleanup(func() { _ = peer.Close() })
	if wrap != nil {
		client = wrap(client)
	}
	reader := bufio.NewReader(peer)
	ready := make(chan error, 1)
	go func() {
		if _, err := reader.ReadString('\n'); err != nil {
			ready <- err
			return
		}
		if _, err := fmt.Fprintln(peer, "OK"); err != nil {
			ready <- err
			return
		}
		for range 4 {
			if _, err := reader.ReadString('\n'); err != nil {
				ready <- err
				return
			}
		}
		_, err := fmt.Fprintln(peer, firstFrame)
		ready <- err
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	// Constructor context belongs to the live connection; don't cancel it on
	// this helper's return. Next/Send operations get independent test deadlines.
	live, err := terminal.OpenPSMux(context.Background(), client, terminal.PSMuxOptions{Key: "synthetic-key", Session: "asd_test", Pane: 7, Width: 8, Height: 2})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = live.Close() })
	select {
	case err := <-ready:
		if err != nil {
			t.Fatal(err)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if _, err := live.Next(ctx); err != nil {
		t.Fatal(err)
	}
	return live, peer, reader
}

func TestPSMuxAgentExitAndIdleKeepOriginalTerminalStream(t *testing.T) {
	live, peer, reader := diagnosticStream(t, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	sendFrame := func(frame string) terminal.Screen {
		t.Helper()
		finished := make(chan error, 1)
		go func() { _, e := fmt.Fprintln(peer, frame); finished <- e }()
		screen, err := live.Next(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if err := <-finished; err != nil {
			t.Fatal(err)
		}
		return screen
	}
	agent := strings.Replace(firstFrame, `"active":true`, `"active":true,"alternate_screen":true,"wants_mouse":true,"hide_cursor":true`, 1)
	// Remove the pre-existing hide_cursor key instead of testing duplicate JSON.
	agent = strings.Replace(agent, `"hide_cursor":false,`, "", 1)
	if s := sendFrame(agent); !s.AlternateScreen || !s.WantsMouse || s.Cursor.Visible {
		t.Fatalf("Agent frame state: %+v", s)
	}
	if s := sendFrame(firstFrame); s.AlternateScreen || s.WantsMouse || !s.Cursor.Visible {
		t.Fatalf("shell state not restored: %+v", s)
	}
	// No output and NC responses must not mean EOF or invalidate the connection.
	short, stop := context.WithTimeout(ctx, 30*time.Millisecond)
	if _, err := live.Next(short); err != context.DeadlineExceeded {
		t.Fatal("idle Next", err)
	}
	stop()
	go func() { _, _ = fmt.Fprint(peer, "NC\n\nNC\n") }()
	// Exceed the constructor's fixed three-second handshake deadline. No read
	// deadline is expected after opening; no heartbeat or timer extends it here.
	idle, stop := context.WithTimeout(ctx, 3100*time.Millisecond)
	if _, err := live.Next(idle); err != context.DeadlineExceeded {
		t.Fatal("post-handshake idle", err)
	}
	stop()
	written := make(chan string, 1)
	go func() {
		a, _ := reader.ReadString('\n')
		b, _ := reader.ReadString('\n')
		written <- a + b
	}()
	if err := live.SendText(ctx, "ok"); err != nil {
		t.Fatal(err)
	}
	if err := live.SendKey(ctx, "Enter"); err != nil {
		t.Fatal(err)
	}
	if got := <-written; got != "send-keys -t %7 -H 6f 6b\nsend-keys -t %7 Enter\n" {
		t.Fatal(got)
	}
	if s := sendFrame(strings.Replace(firstFrame, "PS> ", "OK> ", 1)); s.Rows[0].Runs[0].Text != "OK> " {
		t.Fatal(s)
	}
	t.Log("same asd_test / pane 7: Agent flags restored; idle >3s and NC survive; text+Enter target unchanged; final shell frame received")
}
