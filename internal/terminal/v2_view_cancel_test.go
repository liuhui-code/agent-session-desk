package terminal_test

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

type cancelAtRead struct {
	net.Conn
	left   int
	cancel context.CancelFunc
}

func (c *cancelAtRead) Read(p []byte) (int, error) {
	n, e := c.Conn.Read(p)
	c.left -= n
	if c.left <= 0 {
		c.cancel()
	}
	return n, e
}

func TestV2ViewCancellationAtBufferedLastByteCannotPublishSuccessfulBinding(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	client, peer := net.Pipe()
	defer peer.Close()
	scope := wirev2.ViewScope{Binding: [16]byte{1}, BackendEpoch: [16]byte{2}, PaneEpoch: [16]byte{3}, Session: "owned", PaneID: 0}
	bound, e := wirev2.EncodeBound(wirev2.Bound{RequestID: 1, Features: wirev2.BaseFeatures, Scope: scope, Cols: 1, Rows: 1})
	if e != nil {
		t.Fatal(e)
	}
	view := []byte(fmt.Sprintf(`{"schema":1,"type":"checkpoint","binding":"%x","backend_epoch":"%x","pane_epoch":"%x","session_name":"owned","pane_id":0,"view_epoch":1,"seq":1,"base_seq":0,"cols":1,"rows":1,"cursor_row":0,"cursor_col":0,"hide_cursor":true,"cursor_shape":255,"alternate_screen":false,"wants_mouse":false,"copy_mode":false,"scroll_offset":0,"rows_v2":[{"runs":[]}]}`, scope.Binding, scope.BackendEpoch, scope.PaneEpoch))
	// Make the final physical body larger than the reader's prefetch buffer.
	// Cancellation then happens in the last body read, with no later deadline
	// syscall accidentally detecting it before typed decoding/return.
	text := "x" + strings.Repeat("\u0301", 20000)
	rows := fmt.Sprintf(`"rows_v2":[{"runs":[{"text":%q,"fg":"default","bg":"default","flags":0,"width":1}]}]}`, text)
	view = []byte(strings.Replace(string(view), `"rows_v2":[{"runs":[]}]}`, rows, 1))
	var wire bytes.Buffer
	for i, payload := range [][]byte{bound, view} {
		kind := wirev2.Control
		if i == 1 {
			kind = wirev2.View
		}
		parts, e := wirev2.NewFragments(wirev2.Message{Kind: kind, ID: uint64(i + 1), Data: payload})
		if e != nil {
			t.Fatal(e)
		}
		for {
			part, ok := parts.Next()
			if !ok {
				break
			}
			if e := wirev2.WriteRecord(&wire, part); e != nil {
				t.Fatal(e)
			}
		}
	}
	wrapped := &cancelAtRead{Conn: client, left: len("OK\n") + len(wirev2.TransportAck) + wire.Len(), cancel: cancel}
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer peer.Close()
		r := bufio.NewReader(peer)
		if line, e := r.ReadString('\n'); e != nil || line != "AUTH synthetic\n" {
			return
		}
		if _, e := io.WriteString(peer, "OK\n"); e != nil {
			return
		}
		if line, e := r.ReadString('\n'); e != nil || line != wirev2.TransportStart {
			return
		}
		if _, e := io.WriteString(peer, wirev2.TransportAck); e != nil {
			return
		}
		if _, e := new(wirev2.Decoder).NextControl(r); e != nil {
			return
		}
		_, _ = peer.Write(wire.Bytes())
	}()
	c, v, e := terminal.OpenPSMuxV2View(ctx, wrapped, terminal.PSMuxOptions{Key: "synthetic", Session: "owned", Pane: 0, Width: 1, Height: 1}, wirev2.BaseFeatures)
	if c != nil {
		c.Close()
	}
	if v != nil {
		v.Release()
	}
	if !errors.Is(e, context.Canceled) || c != nil || v != nil {
		t.Fatal("cancelled completed bytes published a successful view binding")
	}
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("controlled peer did not finish")
	}
}
