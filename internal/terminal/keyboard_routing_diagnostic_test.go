package terminal_test

import (
	"bufio"
	"context"
	"fmt"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"net"
	"testing"
	"time"
)

func TestNamedKeyboardControlWireCharacterization(t *testing.T) {
	client, server := net.Pipe()
	defer server.Close()
	received := make(chan []string, 1)
	names := []string{"S-Tab", "C-c", "C-Left", "M-b", "S-Enter", "C-S-c"}
	go func() {
		r := bufio.NewReader(server)
		_, _ = r.ReadString('\n')
		_, _ = fmt.Fprint(server, "OK\n")
		for range 4 {
			_, _ = r.ReadString('\n')
		}
		_, _ = fmt.Fprintln(server, firstFrame)
		lines := []string{}
		for range names {
			line, e := r.ReadString('\n')
			if e != nil {
				return
			}
			lines = append(lines, line)
		}
		received <- lines
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	live, e := terminal.OpenPSMux(ctx, client, terminal.PSMuxOptions{Key: "synthetic-key", Session: "asd_test", Pane: 7, Width: 8, Height: 2})
	if e != nil {
		t.Fatal(e)
	}
	defer live.Close()
	for _, name := range names {
		if e = live.SendKey(ctx, name); e != nil {
			t.Fatal(e)
		}
	}
	select {
	case lines := <-received:
		for i, line := range lines {
			if line != "send-keys -t %7 "+names[i]+"\n" {
				t.Fatal(line)
			}
			t.Logf("control wire: %q", line)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
}
