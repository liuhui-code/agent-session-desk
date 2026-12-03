package terminal_test

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func compactStreamingPeer(t *testing.T) (*terminal.PSMux, net.Conn) {
	t.Helper()
	calls := 0
	ready := make(chan net.Conn, 1)
	dial := func(context.Context) (net.Conn, error) {
		a, b := net.Pipe()
		t.Cleanup(func() { b.Close() })
		calls++
		call := calls
		go func() {
			r := bufio.NewReader(b)
			r.ReadString('\n')
			fmt.Fprintln(b, "OK")
			r.ReadString('\n')
			if call == 1 {
				fmt.Fprint(b, compactCapabilityForTest)
				b.Close()
				return
			}
			fmt.Fprintln(b, "ASD-VIEW compact-v1 2097152")
			for range 3 {
				r.ReadString('\n')
			}
			fmt.Fprintln(b, strings.TrimSuffix(firstFrame, "}")+`,"asd_view":"compact-v1"}`)
			ready <- b
		}()
		return a, nil
	}
	live, err := terminal.DialPSMux(context.Background(), dial, terminal.PSMuxOptions{Key: "secret-not-for-logs", Session: "asd_test", SessionID: "session-1", RunID: "run-1", Pane: 7, Width: 8, Height: 2})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { live.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if _, err = live.Next(ctx); err != nil {
		t.Fatal(err)
	}
	return live, <-ready
}

func TestCompactStreamRetainsDamageIdentityAndBudgetGuards(t *testing.T) {
	compact := strings.TrimSuffix(firstFrame, "}") + `,"asd_view":"compact-v1"}`
	for _, tc := range []struct{ name, payload, want string }{
		{"Session", strings.Replace(compact, "asd_test", "other", 1) + "\n", "Session/pane changed"},
		{"pane", strings.Replace(compact, `"id":7`, `"id":8`, 1) + "\n", "Session/pane changed"},
		{"format switch", firstFrame + "\n", "representation changed"},
		{"damaged", "{broken}\n", "invalid persistent"},
		{"partial valid", compact, "mid-frame"},
		{"real overlimit", strings.Repeat("x", terminal.MaxFrameBytes+1) + "\n", "frame exceeds"},
		{"lost boundary", strings.Repeat(compact, terminal.MaxFrameBytes/len(compact)+2), "frame exceeds"},
		{"producer rejection", "ASD-VIEW-ERROR frame-limit 8000000 2097152\n", "producer rejected 8000000-byte"},
		{"bad producer rejection", "ASD-VIEW-ERROR frame-limit 100 2097152\n", "invalid terminal view error"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			live, peer := compactStreamingPeer(t)
			go func() { io.WriteString(peer, tc.payload); peer.Close() }()
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			_, err := live.Next(ctx)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatal(err)
			}
			d := live.Diagnostics()
			if d.SessionID != "session-1" || d.RunID != "run-1" || d.Mode != "compact-v1" || len(d.Recent) > 8 {
				t.Fatal("scope or bound lost", d)
			}
			if live.SendKey(ctx, "Enter") == nil {
				t.Fatal("failed view accepted input")
			}
		})
	}
}

func TestCompactFragmentedMaximumRecordPublishesOnlyAfterLF(t *testing.T) {
	live, peer := compactStreamingPeer(t)
	base := strings.TrimSuffix(firstFrame, "}") + `,"asd_view":"compact-v1","padding":"`
	frame := base + strings.Repeat("x", terminal.MaxFrameBytes-len(base)-3) + `"}` + "\n"
	gate := make(chan struct{})
	sent := make(chan error, 1)
	go func() {
		_, err := io.WriteString(peer, frame[:len(frame)/2])
		if err == nil {
			<-gate
			_, err = io.WriteString(peer, frame[len(frame)/2:])
		}
		sent <- err
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Millisecond)
	if _, err := live.Next(ctx); err != context.DeadlineExceeded {
		t.Fatal("partial became authority", err)
	}
	cancel()
	close(gate)
	ctx, cancel = context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if _, err := live.Next(ctx); err != nil {
		t.Fatal(err)
	}
	if err := <-sent; err != nil {
		t.Fatal(err)
	}
	if live.Diagnostics().MaxRecordBytes != terminal.MaxFrameBytes {
		t.Fatal("record bound changed")
	}
}

func TestCapabilityCancellationNeverAttaches(t *testing.T) {
	a, b := net.Pipe()
	defer b.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	calls := 0
	live, err := terminal.DialPSMux(ctx, func(context.Context) (net.Conn, error) { calls++; return a, nil }, terminal.PSMuxOptions{Key: "private", Session: "own", Pane: 1, Width: 8, Height: 2})
	if live != nil || err == nil || calls > 1 {
		t.Fatal("cancelled probe attached")
	}
}
