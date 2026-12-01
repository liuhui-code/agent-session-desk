package terminal_test

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

// Real local TCP RST; synthetic peer, no backend process or ConPTY.
func TestPSMuxTCPResetAfterQuietStreamIsNotReportedAsFrameLimit(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	client, err := (&net.Dialer{}).DialContext(ctx, "tcp", listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	peer, err := listener.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer peer.Close()
	_ = peer.SetDeadline(time.Now().Add(3 * time.Second))
	written := make(chan string, 1)
	go func() {
		r := bufio.NewReader(peer)
		_, _ = r.ReadString('\n')
		_, _ = fmt.Fprintln(peer, "OK")
		for range 4 {
			_, _ = r.ReadString('\n')
		}
		_, _ = fmt.Fprintln(peer, firstFrame)
		a, _ := r.ReadString('\n')
		written <- a
	}()
	live, err := terminal.OpenPSMux(ctx, client, terminal.PSMuxOptions{Key: "synthetic-key", Session: "asd_test", Pane: 7, Width: 8, Height: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer live.Close()
	if _, err = live.Next(ctx); err != nil {
		t.Fatal(err)
	}
	idle, stop := context.WithTimeout(ctx, 20*time.Millisecond)
	if _, err = live.Next(idle); err != context.DeadlineExceeded {
		t.Fatal(err)
	}
	stop()
	if err = live.SendKey(ctx, "Enter"); err != nil {
		t.Fatal(err)
	}
	select {
	case line := <-written:
		if line != "send-keys -t %7 Enter\n" {
			t.Fatal(line)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if err = peer.(*net.TCPConn).SetLinger(0); err != nil {
		t.Fatal(err)
	}
	_ = peer.Close()
	_, err = live.Next(ctx)
	resetCode := uint64(syscall.ECONNRESET)
	if runtime.GOOS == "windows" {
		// Windows uses Winsock 10054, not Go's compatibility errno sentinel.
		resetCode = 10054
	}
	want := fmt.Sprintf("terminal stream read failed (os error %d); Run state is unknown", resetCode)
	if err == nil || err.Error() != want {
		t.Fatalf("actual RST: %v; want %s", err, want)
	}
	if strings.Contains(err.Error(), "frame limit") {
		t.Fatal("RST mistaken for frame size")
	}
	t.Logf("real loopback TCP: quiet Next cancelled, same pane input still written, peer RST -> %s", err)
}
