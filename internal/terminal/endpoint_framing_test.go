//go:build !windows

package terminal_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestEndpointPipelinedAuthSelectorBindRetainsPrefetchedBinaryBytes(t *testing.T) {
	f := endpointFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	c, e := f.dial(ctx)
	if e != nil {
		t.Fatal("owned pipeline dial failed")
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(3 * time.Second))
	data, e := wirev2.EncodeBindRequest(wirev2.BindRequest{RequestID: 1, Features: wirev2.BaseFeatures, Session: f.options.Session, PaneID: uint64(f.options.Pane), Cols: 120, Rows: 32})
	if e != nil {
		t.Fatal(e)
	}
	var packet bytes.Buffer
	fmt.Fprintf(&packet, "AUTH %s\n%s", f.options.Key, wirev2.TransportStart)
	if e := wirev2.WriteRecord(&packet, wirev2.Record{Kind: wirev2.Control, Flags: wirev2.First | wirev2.Last, ID: 1, Total: uint32(len(data)), Data: data}); e != nil {
		t.Fatal(e)
	}
	if _, e := c.Write(packet.Bytes()); e != nil {
		t.Fatal("owned pipeline write failed")
	}
	r := bufio.NewReader(c)
	for _, want := range []string{"OK\n", wirev2.TransportAck} {
		if line, e := r.ReadString('\n'); e != nil || line != want {
			t.Fatal("pipelined negotiation order changed")
		}
	}
	d := new(wirev2.Decoder)
	m, e := d.NextControl(r)
	if e != nil {
		t.Fatal("prefetched bind was lost")
	}
	b, e := wirev2.DecodeBound(m.Data)
	if e != nil {
		t.Fatal(e)
	}
	m, e = d.Next(r)
	if e != nil || m.Kind != wirev2.View {
		t.Fatal("pipelined first checkpoint missing")
	}
	v, e := wirev2.DecodeView(m.Data, b.Scope, new(wirev2.ViewBudget))
	if e != nil {
		t.Fatal(e)
	}
	v.Release()
}

func TestEndpointHalfHeaderReportsStructuralFailureAndKeepsOriginalShell(t *testing.T) {
	f := endpointFixture(t)
	c, r := endpointSocket(t, f)
	if _, e := c.Write([]byte{0, 0, 0}); e != nil {
		t.Fatal("owned partial header write failed")
	}
	tcp, ok := c.(*net.TCPConn)
	if !ok {
		t.Fatal("owned fixture requires TCP half close")
	}
	if e := tcp.CloseWrite(); e != nil {
		t.Fatal("owned half close failed")
	}
	m, e := new(wirev2.Decoder).NextControl(r)
	if e != nil {
		t.Fatal("partial header refusal missing")
	}
	var failure struct {
		Type, Phase, Reason string
		Declared, Read      uint64
	}
	if json.Unmarshal(m.Data, &failure) != nil || failure.Type != "failed" || failure.Phase != "header" || failure.Reason != "incomplete-header" || failure.Declared != 24 || failure.Read != 3 {
		t.Fatal("partial header was confused with idle/EOF/size limit")
	}
	endpointShellMarker(t, f, `printf '\033[HHALF_HEADER_PEER_OK\n'`, "HALF_HEADER_PEER_OK")
}
