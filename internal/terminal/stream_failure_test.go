package terminal_test

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

type streamFaultConn struct {
	net.Conn
	cause error
}

func (c streamFaultConn) Read(p []byte) (int, error) {
	n, err := c.Conn.Read(p)
	if errors.Is(err, io.EOF) && c.cause != nil {
		return n, c.cause
	}
	return n, err
}

func TestPSMuxStreamFailureReasonsStayDistinct(t *testing.T) {
	for _, tc := range []struct {
		name   string
		cause  error
		excess bool
		want   string
	}{
		{"EOF", io.EOF, false, "terminal stream ended (EOF); Run state is unknown"},
		{"local closed", net.ErrClosed, false, "terminal stream closed; Run state is unknown"},
		{"timeout", os.ErrDeadlineExceeded, false, "terminal stream read timed out; Run state is unknown"},
		{"reset", syscall.ECONNRESET, false, fmt.Sprintf("terminal stream read failed (os error %d); Run state is unknown", syscall.ECONNRESET)},
		{"Windows reset code", syscall.Errno(10054), false, "terminal stream read failed (os error 10054); Run state is unknown"},
		{"private read error", errors.New("secret payload 127.0.0.1:12345"), false, "terminal stream read failed; Run state is unknown"},
		{"frame limit", nil, true, fmt.Sprintf("terminal frame exceeds %d-byte stream limit; Run state is unknown", terminal.MaxFrameBytes)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			live, peer, _ := diagnosticStream(t, func(c net.Conn) net.Conn { return streamFaultConn{c, tc.cause} })
			if tc.excess {
				go func() { _, _ = io.WriteString(peer, strings.Repeat("x", terminal.MaxFrameBytes+1)+"\n") }()
			} else {
				_ = peer.Close()
			}
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			_, err := live.Next(ctx)
			if err == nil || err.Error() != tc.want {
				t.Fatalf("got %v; want %s", err, tc.want)
			}
			if err := live.SendText(ctx, "must-not-replay"); err == nil || err.Error() != tc.want {
				t.Fatalf("failed stream regained write authority: %v", err)
			}
			t.Logf("%s -> %s; later input refused", tc.name, err)
		})
	}
}

func TestPSMuxRequiresCompleteNewlineDelimitedFrame(t *testing.T) {
	client, peer := net.Pipe()
	t.Cleanup(func() { _ = peer.Close() })
	go func() {
		defer peer.Close()
		r := bufio.NewReader(peer)
		_, _ = r.ReadString('\n')
		_, _ = fmt.Fprintln(peer, "OK")
		for range 4 {
			_, _ = r.ReadString('\n')
		}
		// Valid JSON without LF must not establish an interactive connection.
		_, _ = io.WriteString(peer, firstFrame)
	}()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	live, err := terminal.OpenPSMux(ctx, client, terminal.PSMuxOptions{Key: "synthetic-key", Session: "asd_test", Pane: 7, Width: 8, Height: 2})
	if live != nil {
		_ = live.Close()
		t.Fatal("unterminated frame granted connection authority")
	}
	if err == nil || err.Error() != "terminal stream ended mid-frame; Run state is unknown" {
		t.Fatal(err)
	}
}

func TestPSMuxFrameLimitAndFragmentedCRLFStayBounded(t *testing.T) {
	live, peer, _ := diagnosticStream(t, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	// Largest accepted record includes its delimiter; no larger buffer or
	// relaxed screen/text/control validation is introduced by the split fix.
	base := strings.TrimSuffix(firstFrame, "}") + `,"ignored_synthetic_padding":"`
	for _, ending := range []string{"\n", "\r\n"} {
		frame := base + strings.Repeat("x", terminal.MaxFrameBytes-len(base)-2-len(ending)) + `"}` + ending
		if len(frame) != terminal.MaxFrameBytes {
			t.Fatal("incorrect boundary fixture", len(frame))
		}
		gate, sent := make(chan struct{}), make(chan error, 1)
		go func() {
			if _, e := io.WriteString(peer, frame[:len(frame)/2]); e != nil {
				sent <- e
				return
			}
			select {
			case <-gate:
			case <-ctx.Done():
				sent <- ctx.Err()
				return
			}
			_, e := io.WriteString(peer, frame[len(frame)/2:])
			sent <- e
		}()
		short, stop := context.WithTimeout(ctx, 15*time.Millisecond)
		if _, err := live.Next(short); err != context.DeadlineExceeded {
			t.Fatal("fragment published before LF", err)
		}
		stop()
		close(gate)
		screen, err := live.Next(ctx)
		if err != nil || screen.Width != 8 {
			t.Fatal(screen, err)
		}
		if err := <-sent; err != nil {
			t.Fatal(err)
		}
	}
}
