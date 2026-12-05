package terminal_test

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

var syntheticV2Scope = wirev2.ViewScope{Binding: [16]byte{1}, BackendEpoch: [16]byte{2}, PaneEpoch: [16]byte{3}, Session: "owned", PaneID: 0}

func syntheticV2View(seq uint64, text string) []byte {
	return []byte(fmt.Sprintf(`{"schema":1,"type":"checkpoint","binding":"%x","backend_epoch":"%x","pane_epoch":"%x","session_name":"owned","pane_id":0,"view_epoch":1,"seq":%d,"base_seq":0,"cols":1,"rows":1,"cursor_row":0,"cursor_col":0,"hide_cursor":true,"cursor_shape":255,"alternate_screen":false,"wants_mouse":false,"copy_mode":false,"scroll_offset":0,"rows_v2":[{"runs":[{"text":%q,"fg":"default","bg":"default","flags":0,"width":1}]}]}`, syntheticV2Scope.Binding, syntheticV2Scope.BackendEpoch, syntheticV2Scope.PaneEpoch, seq, text))
}
func writeSyntheticV2(w io.Writer, kind wirev2.Kind, id uint64, data []byte) error {
	f, e := wirev2.NewFragments(wirev2.Message{Kind: kind, ID: id, Data: data})
	if e != nil {
		return e
	}
	for {
		p, ok := f.Next()
		if !ok {
			return nil
		}
		if e = wirev2.WriteRecord(w, p); e != nil {
			return e
		}
	}
}

type syntheticV2Control struct {
	Type    string
	Request uint64 `json:"request_id"`
	Nonce   uint64
}

func readSyntheticV2(d *wirev2.Decoder, r io.Reader) (syntheticV2Control, error) {
	var c syntheticV2Control
	m, e := d.NextControl(r)
	if e != nil {
		return c, e
	}
	e = json.Unmarshal(m.Data, &c)
	return c, e
}
func openSyntheticV2(t *testing.T, wrap func(net.Conn) net.Conn, script func(net.Conn, *wirev2.Decoder, *bufio.Reader) error) (*terminal.PSMuxV2View, *wirev2.DecodedView) {
	return openSyntheticV2Features(t, wrap, wirev2.BaseFeatures, script)
}
func openSyntheticV2Features(t *testing.T, wrap func(net.Conn) net.Conn, features wirev2.Features, script func(net.Conn, *wirev2.Decoder, *bufio.Reader) error) (*terminal.PSMuxV2View, *wirev2.DecodedView) {
	t.Helper()
	return openSyntheticV2FeaturesFrame(t, wrap, features, syntheticV2View(1, "x"), script)
}
func openSyntheticV2FeaturesFrame(t *testing.T, wrap func(net.Conn) net.Conn, features wirev2.Features, first []byte, script func(net.Conn, *wirev2.Decoder, *bufio.Reader) error) (*terminal.PSMuxV2View, *wirev2.DecodedView) {
	t.Helper()
	conn, peer := net.Pipe()
	done := make(chan error, 1)
	peer.SetDeadline(time.Now().Add(35 * time.Second))
	go func() {
		done <- func() error {
			defer peer.Close()
			r := bufio.NewReader(peer)
			if s, e := r.ReadString('\n'); e != nil || s != "AUTH synthetic\n" {
				return errors.New("synthetic auth read")
			}
			if _, e := io.WriteString(peer, "OK\n"); e != nil {
				return e
			}
			if s, e := r.ReadString('\n'); e != nil || s != wirev2.TransportStart {
				return errors.New("synthetic selector read")
			}
			if _, e := io.WriteString(peer, wirev2.TransportAck); e != nil {
				return e
			}
			d := new(wirev2.Decoder)
			m, e := d.NextControl(r)
			if e != nil {
				return e
			}
			request, e := wirev2.DecodeBindRequest(m.Data)
			if e != nil {
				return e
			}
			b, e := wirev2.EncodeBound(wirev2.Bound{RequestID: request.RequestID, Features: features, Scope: syntheticV2Scope, Cols: 1, Rows: 1})
			if e != nil {
				return e
			}
			if e = writeSyntheticV2(peer, wirev2.Control, 1, b); e != nil {
				return e
			}
			if e = writeSyntheticV2(peer, wirev2.View, 2, first); e != nil {
				return e
			}
			return script(peer, d, r)
		}()
	}()
	if wrap != nil {
		conn = wrap(conn)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	open := terminal.OpenPSMuxV2View
	if features&wirev2.InputReceipt != 0 {
		open = terminal.OpenPSMuxV2Input
	}
	if features&wirev2.Viewport != 0 {
		open = terminal.OpenPSMuxV2Viewport
	}
	if features&wirev2.CopyState != 0 {
		open = terminal.OpenPSMuxV2CopyState
	}
	if features&wirev2.ProgramMouse != 0 {
		open = terminal.OpenPSMuxV2Mouse
	}
	if features&wirev2.CopyInteraction != 0 {
		open = terminal.OpenPSMuxV2CopyInteraction
	}
	if features&wirev2.CopyPointer != 0 {
		open = terminal.OpenPSMuxV2CopyPointer
	}
	if features&wirev2.LineDelta != 0 {
		open = terminal.OpenPSMuxV2LineDelta
	}
	c, v, e := open(ctx, conn, terminal.PSMuxOptions{Key: "synthetic", Session: "owned", Pane: 0, Width: 1, Height: 1}, features)
	cancel()
	if e != nil {
		conn.Close()
		t.Fatal(e)
	}
	t.Cleanup(func() {
		c.Close()
		v.Release()
		select {
		case e := <-done:
			if e != nil {
				t.Error("synthetic peer failed", e)
			}
		case <-time.After(2 * time.Second):
			t.Error("synthetic peer not reaped")
		}
	})
	return c, v
}
func untilSyntheticClose(d *wirev2.Decoder, r io.Reader) error {
	for {
		_, e := d.NextControl(r)
		if errors.Is(e, io.EOF) {
			return nil
		}
		if e != nil {
			return e
		}
	}
}
