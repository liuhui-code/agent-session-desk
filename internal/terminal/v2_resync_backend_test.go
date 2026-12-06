//go:build !windows

package terminal_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"sync/atomic"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

// Changes one complete public-fixture delta's valid base sequence. Neither
// record framing, identities nor output text are changed. No user terminal.
type wrongBaseConnection struct {
	net.Conn
	buffer  bytes.Buffer
	changed atomic.Bool
}

func (c *wrongBaseConnection) Read(p []byte) (int, error) {
	if c.buffer.Len() == 0 {
		record, e := wirev2.ReadRecord(c.Conn)
		if e != nil {
			return 0, e
		}
		if record.Kind == wirev2.View && record.Flags == wirev2.First|wirev2.Last && !c.changed.Load() {
			var h struct {
				Type string
				Base uint64 `json:"base_seq"`
			}
			if json.Unmarshal(record.Data, &h) == nil && h.Type == "delta" && h.Base > 1 {
				before := []byte(fmt.Sprintf(`"base_seq":%d`, h.Base))
				after := []byte(fmt.Sprintf(`"base_seq":%d`, h.Base-1))
				record.Data = bytes.Replace(record.Data, before, after, 1)
				record.Total = uint32(len(record.Data))
				c.changed.Store(true)
			}
		}
		if e = wirev2.WriteRecord(&c.buffer, record); e != nil {
			return 0, e
		}
	}
	return c.buffer.Read(p)
}
func TestNativeLineGapRecoversOriginalPaneWithoutInputReplay(t *testing.T) {
	f, plain, initial := lineFixture(t, 191, 69)
	ackFirst(t, plain, initial)
	lineWrite(t, f, plain, `stty -echo; printf '\033[2J\033[H'; i=0; while [ "$i" -lt 60 ]; do printf '%0191d' "$i"; i=$((i+1)); done; printf '\033[1;1HRESYNC_BASE'`, "RESYNC_BASE")
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	offer, e := terminal.ProbePSMuxTransport(ctx, f.dial, f.options)
	if e != nil {
		t.Fatal(e)
	}
	if !offer.Features.Supports(resyncFeatures) {
		t.Skip("native fixture lacks view-resync-v1")
	}
	// An older line-delta client and the legacy compact client coexist on
	// this same live pane. Neither receives resync controls or changed credit.
	oldSocket, e := f.dial(ctx)
	if e != nil {
		t.Fatal(e)
	}
	old, oldFirst, e := terminal.OpenPSMuxV2LineDelta(ctx, oldSocket, f.options, offer.Features&^wirev2.ViewResync)
	if e != nil {
		t.Fatal(e)
	}
	defer old.Close()
	defer oldFirst.Release()
	ackFirst(t, old, oldFirst)
	legacy, e := terminal.DialPSMux(ctx, f.dial, f.options)
	if e != nil {
		t.Fatal(e)
	}
	defer legacy.Close()
	raw, e := f.dial(ctx)
	if e != nil {
		t.Fatal(e)
	}
	// AUTH/start text must use the original connection. Begin injecting only
	// after the public handshake; the reader wrapper is armed by the first view.
	tap := &wrongBaseAfterHandshake{Conn: raw}
	c, first, e := terminal.OpenPSMuxV2LineDelta(ctx, tap, f.options, offer.Features)
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	defer first.Release()
	ackFirst(t, c, first)
	lineWrite(t, f, c, `printf '\033[1;1HWARM_BASE'`, "WARM_BASE")
	warm, e := c.Update(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer warm.Release()
	ackFirst(t, c, warm)
	lineWrite(t, f, c, `printf '\033[1;1HRECOVERED'`, "RECOVERED")
	v, e := c.Update(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer v.Release()
	if !tap.wire.changed.Load() || c.ViewTransferStats().Resyncs != 1 || v.Header().Scope != first.Header().Scope || v.Header().Epoch <= warm.Header().Epoch || !bytes.HasPrefix([]byte(v.Rows()[0].Runs[0].Text), []byte("RECOVERED")) {
		t.Fatal("original pane not recovered", c.ViewTransferStats())
	}
	ackFirst(t, c, v)
	lineWrite(t, f, c, `printf '\033[1;1HAFTER_RESYNC'`, "AFTER_RESYNC")
	next, e := c.Update(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer next.Release()
	if c.ViewTransferStats().Resyncs != 1 || first.Rows()[0].Runs[0].Text == "AFTER_RESYNC" {
		t.Fatal("repeated recovery or mutated owner")
	}
	oldNext, e := old.Update(ctx)
	if e != nil {
		t.Fatal("old client displaced", e)
	}
	defer oldNext.Release()
	if oldNext.Header().Epoch != oldFirst.Header().Epoch || old.ViewTransferStats().Resyncs != 0 {
		t.Fatal("resync leaked across bindings")
	}
	// Four actual clients remain within their common admission and memory pool.
	memory := f.memoryStats(t)
	if memory["transport-high"] > memory["transport-limit"] {
		t.Fatal("native pool exceeded", memory)
	}
	t.Logf("mixed clients memory=%v", memory)
	t.Logf("actual PTY recovery stats=%+v old_epoch=%d recovered_epoch=%d", c.ViewTransferStats(), warm.Header().Epoch, v.Header().Epoch)
}

// Reads handshake one byte at a time to avoid prefetching binary records.
type wrongBaseAfterHandshake struct {
	net.Conn
	newlines int
	wire     *wrongBaseConnection
}

func (c *wrongBaseAfterHandshake) Read(p []byte) (int, error) {
	if c.newlines < 2 {
		n, e := c.Conn.Read(p[:1])
		if n == 1 && p[0] == '\n' {
			c.newlines++
		}
		return n, e
	}
	if c.wire == nil {
		c.wire = &wrongBaseConnection{Conn: c.Conn}
	}
	return c.wire.Read(p)
}
