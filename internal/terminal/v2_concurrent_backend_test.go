//go:build !windows

package terminal_test

import (
	"bytes"
	"context"
	"net"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

type checkpointWritten struct {
	net.Conn
	sent chan struct{}
	once sync.Once
}

func (c *checkpointWritten) Write(p []byte) (int, error) {
	n, e := c.Conn.Write(p)
	if n == len(p) && bytes.Contains(p, []byte(`"type":"checkpoint"`)) {
		c.once.Do(func() { close(c.sent) })
	}
	return n, e
}

func TestEndpointGoProbeProgressesDuringOutstandingCheckpoint(t *testing.T) {
	binary := os.Getenv("ASD_V2_CAPTURE_DELAY_BACKEND")
	if binary == "" {
		t.Skip("set ASD_V2_CAPTURE_DELAY_BACKEND to isolated actual Main-delay fixture")
	}
	t.Setenv("ASD_V2_SESSION_BACKEND", binary)
	f := endpointFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	conn, e := f.dial(ctx)
	if e != nil {
		t.Fatal("owned connection failed")
	}
	wrapped := &checkpointWritten{Conn: conn, sent: make(chan struct{})}
	c, v, e := terminal.OpenPSMuxV2View(ctx, wrapped, f.options, wirev2.BaseFeatures)
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	defer v.Release()
	h := v.Header()
	if e = c.Acknowledge(ctx, h.Epoch, h.Seq); e != nil {
		t.Fatal(e)
	}
	result := make(chan error, 1)
	go func() {
		next, e := c.Checkpoint(ctx)
		if next != nil {
			next.Release()
		}
		result <- e
	}()
	select {
	case <-wrapped.sent:
	case <-ctx.Done():
		t.Fatal("checkpoint not written")
	}
	probeCtx, stop := context.WithTimeout(ctx, 500*time.Millisecond)
	start := time.Now()
	e = c.Probe(probeCtx, 123)
	elapsed := time.Since(start)
	stop()
	checkpointErr := <-result
	if e != nil || elapsed >= 500*time.Millisecond {
		t.Fatal("Go API serialized probe behind native capture", e)
	}
	if checkpointErr != nil {
		t.Fatal("probe displaced checkpoint result", checkpointErr)
	}
	t.Logf("concurrent Go probe=%s while actual Main capture waits 900ms", elapsed)
}

func TestEndpointGoIdleSupervisorProbesWithoutFetchingAnotherView(t *testing.T) {
	f := endpointFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	conn, e := f.dial(ctx)
	if e != nil {
		t.Fatal("owned connection failed")
	}
	c, v, e := terminal.OpenPSMuxV2View(ctx, conn, f.options, wirev2.BaseFeatures)
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	defer v.Release()
	h := v.Header()
	if e = c.Acknowledge(ctx, h.Epoch, h.Seq); e != nil {
		t.Fatal(e)
	}
	before := c.ControlHealth()
	until := time.NewTimer(12 * time.Second)
	defer until.Stop()
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-until.C:
			t.Fatalf("idle supervisor failed: state=%s responses=%d failures=%d cause=%v", c.ControlHealth().State, c.ControlHealth().Responses, c.ControlHealth().Failures, c.ControlHealth().Failure)
		case <-tick.C:
			now := c.ControlHealth()
			if now.Responses > before.Responses {
				if now.State != "ready" || now.ReceivedViewSeq != h.Seq || now.Failures != 0 {
					t.Fatal("pong changed view credit/baseline or falsely failed idle")
				}
				if !now.LastResponse.After(before.LastResponse.Add(9 * time.Second)) {
					t.Fatal("supervisor polled early instead of ten-second control silence")
				}
				t.Log("acknowledged native idle: automatic correlated pong; no new checkpoint or metadata evidence")
				return
			}
		}
	}
}
