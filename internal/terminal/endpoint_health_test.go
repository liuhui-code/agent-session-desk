//go:build !windows

package terminal_test

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"os"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestEndpointPingDoesNotConsumeViewCredit(t *testing.T) {
	f := endpointFixture(t)
	c, r := endpointSocket(t, f)
	d, b, v, _ := bindEndpoint(t, f, c, r)
	defer v.Release()
	key := hex.EncodeToString(b.Scope.Binding[:])
	sendEndpointMessage(t, c, 2, []byte(fmt.Sprintf(`{"schema":1,"type":"ping","request_id":2,"binding":"%s","nonce":7}`, key)))
	m, e := d.NextControl(r)
	if e != nil {
		t.Fatal(e)
	}
	var pong struct {
		Type    string
		Request uint64 `json:"request_id"`
		Nonce   uint64
	}
	if json.Unmarshal(m.Data, &pong) != nil || pong.Type != "pong" || pong.Request != 2 || pong.Nonce != 7 {
		t.Fatal("pending view credit prevented correlated health response")
	}
	h := v.Header()
	sendEndpointMessage(t, c, 3, []byte(fmt.Sprintf(`{"schema":1,"type":"view_ack","request_id":3,"binding":"%s","view_epoch":%d,"seq":%d}`, key, h.Epoch, h.Seq)))
	sendEndpointMessage(t, c, 4, []byte(fmt.Sprintf(`{"schema":1,"type":"checkpoint","request_id":4,"binding":"%s"}`, key)))
	if m, e = d.NextControl(r); e != nil {
		t.Fatal(e)
	}
	result, e := wirev2.DecodeCheckpointResult(m.Data)
	if e != nil || result.RequestID != 4 {
		t.Fatal("ping changed checkpoint request ordering")
	}
	if m, e = d.Next(r); e != nil || m.Kind != wirev2.View {
		t.Fatal("ping consumed checkpoint credit")
	}
	c.SetReadDeadline(time.Now().Add(time.Second))
}

func TestEndpointGoProbeKeepsViewCreditAndNativeScope(t *testing.T) {
	f := endpointFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	conn, e := f.dial(ctx)
	if e != nil {
		t.Fatal("isolated dial failed")
	}
	c, v, e := terminal.OpenPSMuxV2View(ctx, conn, f.options, wirev2.BaseFeatures)
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	defer v.Release()
	if e = c.Probe(ctx, 91); e != nil {
		t.Fatal(e)
	}
	if _, e = c.Checkpoint(ctx); e == nil {
		t.Fatal("probe restored unconsumed credit")
	}
	h := v.Header()
	if e = c.Acknowledge(ctx, h.Epoch, h.Seq); e != nil {
		t.Fatal(e)
	}
	if e = c.Probe(ctx, 92); e != nil {
		t.Fatal(e)
	}
	next, e := c.Checkpoint(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer next.Release()
	if next.Header().Scope != h.Scope {
		t.Fatal("health changed native scope")
	}
}

func TestEndpointPongProgressesWhileActualMainCaptureWaits(t *testing.T) {
	binary := os.Getenv("ASD_V2_CAPTURE_DELAY_BACKEND")
	if binary == "" {
		t.Skip("set ASD_V2_CAPTURE_DELAY_BACKEND to isolated Main-delay fixture")
	}
	t.Setenv("ASD_V2_SESSION_BACKEND", binary)
	f := endpointFixture(t)
	c, r := endpointSocket(t, f)
	d, b, v, _ := bindEndpoint(t, f, c, r)
	defer v.Release()
	key := hex.EncodeToString(b.Scope.Binding[:])
	h := v.Header()
	sendEndpointMessage(t, c, 2, []byte(fmt.Sprintf(`{"schema":1,"type":"view_ack","request_id":2,"binding":"%s","view_epoch":%d,"seq":%d}`, key, h.Epoch, h.Seq)))
	start := time.Now()
	sendEndpointMessage(t, c, 3, []byte(fmt.Sprintf(`{"schema":1,"type":"checkpoint","request_id":3,"binding":"%s"}`, key)))
	// The fixture stalls real Main for 900ms after it receives this request.
	// TCP control is independent of that wait, not a fake replacement capture.
	sendEndpointMessage(t, c, 4, []byte(fmt.Sprintf(`{"schema":1,"type":"ping","request_id":4,"binding":"%s","nonce":94}`, key)))
	m, e := d.NextControl(r)
	if e != nil {
		t.Fatal(e)
	}
	pong, e := wirev2.DecodePong(m.Data)
	latency := time.Since(start)
	if e != nil || pong.RequestID != 4 || pong.Nonce != 94 || pong.Binding != b.Scope.Binding {
		t.Fatal("native capture blocked correlated control response")
	}
	if latency > 500*time.Millisecond {
		t.Fatal("control response waited for stalled capture")
	}
	m, e = d.NextControl(r)
	if e != nil {
		t.Fatal(e)
	}
	result, e := wirev2.DecodeCheckpointResult(m.Data)
	elapsed := time.Since(start)
	if e != nil || result.RequestID != 3 || result.Binding != b.Scope.Binding || elapsed < 850*time.Millisecond {
		t.Fatal("fixture did not prove actual delayed capture and same binding")
	}
	m, e = d.Next(r)
	if e != nil || m.Kind != wirev2.View {
		t.Fatal("delayed complete view did not follow result")
	}
	t.Logf("actual Main injected wait 900ms; pong=%s checkpoint_result=%s", latency, elapsed)
}

func TestEndpointHealthTrafficCannotRenewUnconsumedViewDeadline(t *testing.T) {
	f := endpointFixture(t)
	c, r := endpointSocket(t, f)
	d, b, v, _ := bindEndpoint(t, f, c, r)
	defer v.Release()
	c.SetDeadline(time.Now().Add(8 * time.Second))
	start := time.Now()
	key := hex.EncodeToString(b.Scope.Binding[:])
	id := uint64(2)
	for {
		data := []byte(fmt.Sprintf(`{"schema":1,"type":"ping","request_id":%d,"binding":"%s","nonce":%d}`, id, key, id))
		// A deadline may close the peer between pong and the next control write.
		// Still read its already buffered terminal record; never retry the operation.
		_ = wirev2.WriteRecord(c, wirev2.Record{Kind: wirev2.Control, Flags: wirev2.First | wirev2.Last, ID: id, Total: uint32(len(data)), Data: data})
		m, e := d.NextControl(r)
		if e != nil {
			t.Fatal("unconsumed view lost its terminal reason", e)
		}
		var result struct{ Type, Phase, Reason string }
		if json.Unmarshal(m.Data, &result) != nil {
			t.Fatal("invalid terminal control")
		}
		if result.Type == "failed" {
			if result.Phase != "endpoint" || result.Reason != "consumer-stalled" {
				t.Fatal("ACK deadline confused with connection/native health")
			}
			break
		}
		p, e := wirev2.DecodePong(m.Data)
		if e != nil || p.RequestID != id || p.Nonce != id {
			t.Fatal("health response lost correlation")
		}
		id++
		time.Sleep(200 * time.Millisecond)
	}
	elapsed := time.Since(start)
	if elapsed < 4500*time.Millisecond || elapsed > 7*time.Second {
		t.Fatal("health renewed or prematurely expired view credit")
	}
	endpointShellMarker(t, f, `printf '\033[HUNACKED_HEALTH_SHELL_OK\n'`, "UNACKED_HEALTH_SHELL_OK")
	t.Logf("health responses=%d; unconsumed view terminated after %s; original shell usable", id-2, elapsed)
}

func TestEndpointPingRejectsWrongBindingWithoutTouchingOriginalShell(t *testing.T) {
	f := endpointFixture(t)
	c, r := endpointSocket(t, f)
	d, _, v, _ := bindEndpoint(t, f, c, r)
	defer v.Release()
	sendEndpointMessage(t, c, 2, []byte(`{"schema":1,"type":"ping","request_id":2,"binding":"01000000000000000000000000000000","nonce":7}`))
	m, e := d.NextControl(r)
	if e != nil {
		t.Fatal(e)
	}
	failure, ok := wirev2.DecodeEndpointFailure(m.Data)
	if !ok || failure == nil {
		t.Fatal("foreign binding obtained control evidence")
	}
	endpointShellMarker(t, f, `printf '\033[HFOREIGN_HEALTH_SHELL_OK\n'`, "FOREIGN_HEALTH_SHELL_OK")
}
