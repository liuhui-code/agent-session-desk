//go:build !windows

package terminal_test

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestEndpointControlHandoffCannotBypassUnconsumedViewDeadline(t *testing.T) {
	binary := os.Getenv("ASD_V2_CONTROL_DELAY_BACKEND")
	if binary == "" {
		t.Skip("set ASD_V2_CONTROL_DELAY_BACKEND to isolated post-control-delay fixture")
	}
	t.Setenv("ASD_V2_SESSION_BACKEND", binary)
	f := endpointFixture(t)
	endpointShellMarker(t, f, `ASD_DEADLINE_PID=$$; ASD_DEADLINE_TOKEN=kept; printf '\033[2J\033[HCONTROL_DEADLINE_READY\n'`, "CONTROL_DEADLINE_READY")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	conn, err := f.dial(ctx)
	if err != nil {
		t.Fatal("owned healthy peer dial failed")
	}
	healthy, initial, err := terminal.OpenPSMuxV2View(ctx, conn, f.options, wirev2.BaseFeatures)
	if err != nil {
		t.Fatal(err)
	}
	defer healthy.Close()
	healthyHeader := initial.Header()
	initial.Release()
	if err = healthy.Acknowledge(ctx, healthyHeader.Epoch, healthyHeader.Seq); err != nil {
		t.Fatal(err)
	}
	c, r := endpointSocket(t, f)
	decoder, bound, v, _ := bindEndpoint(t, f, c, r)
	defer v.Release()
	c.SetDeadline(time.Now().Add(8 * time.Second))
	key := hex.EncodeToString(bound.Scope.Binding[:])
	credit := make(chan struct{}, 1)
	credit <- struct{}{}
	stop := make(chan struct{})
	sent := make(chan error, 1)
	go func() {
		var e error
		defer func() { sent <- e }()
		for id := uint64(2); ; id++ {
			select {
			case <-stop:
				return
			case <-credit:
			}
			data := []byte(fmt.Sprintf(`{"schema":1,"type":"ping","request_id":%d,"binding":"%s","nonce":%d}`, id, key, id))
			e = wirev2.WriteRecord(c, wirev2.Record{Kind: wirev2.Control, Flags: wirev2.First | wirev2.Last, ID: id, Total: uint32(len(data)), Data: data})
			if e != nil {
				return
			}
		}
	}()
	t.Cleanup(func() {
		close(stop)
		c.Close()
		select {
		case <-sent:
		case <-time.After(time.Second):
			t.Error("owned control sender not reaped")
		}
	})
	start := time.Now()
	pongs := uint64(0)
	for {
		m, e := decoder.NextControl(r)
		if e != nil {
			t.Fatal("terminal deadline reason missing", e)
		}
		var failure struct{ Type, Phase, Reason string }
		if json.Unmarshal(m.Data, &failure) != nil {
			t.Fatal("invalid structural response")
		}
		if failure.Type == "failed" {
			if failure.Phase != "endpoint" || failure.Reason != "consumer-stalled" {
				t.Fatal("continuous valid control changed the original expiry class")
			}
			break
		}
		pong, e := wirev2.DecodePong(m.Data)
		if e != nil || pong.Binding != bound.Scope.Binding || pong.RequestID != pongs+2 || pong.Nonce != pong.RequestID {
			t.Fatal("control handoff lost correlation")
		}
		pongs++
		// Exactly one unanswered probe. The fixture delays the original worker 5ms
		// after its complete control record, so the next valid request is queued.
		credit <- struct{}{}
		if time.Since(start) > 6500*time.Millisecond {
			t.Fatal("control handoff kept an unacknowledged view alive past its absolute deadline")
		}
	}
	elapsed := time.Since(start)
	if elapsed < 4500*time.Millisecond || elapsed > 6500*time.Millisecond {
		t.Fatal("view expiry clock was reset or prematurely ended")
	}
	c.Close()
	if err = healthy.Probe(ctx, 771); err != nil {
		t.Fatal("expired peer poisoned healthy same-pane control", err)
	}
	next, err := healthy.Checkpoint(ctx)
	if err != nil {
		t.Fatal("expired peer poisoned healthy same-pane capture", err)
	}
	if next.Header().Scope != healthyHeader.Scope {
		t.Fatal("expired peer replaced healthy native scope")
	}
	next.Release()
	endpointShellMarker(t, f, `test "$$" = "$ASD_DEADLINE_PID" && printf '\033[HCONTROL_DEADLINE_%s\n' "$ASD_DEADLINE_TOKEN"`, "CONTROL_DEADLINE_kept")
	t.Logf("one-unanswered-probe handoff: pongs=%d expiry=%s original_pid_preserved=true", pongs, elapsed)
}

func TestEndpointCaptureDeadlineRemainsIndependentOfControlAndOriginalShell(t *testing.T) {
	testEndpointProducerDeadline(t, "ASD_V2_CAPTURE_TIMEOUT_BACKEND", "native capture")
}

func TestEndpointMetadataAloneCannotRetireResultHandoffDeadline(t *testing.T) {
	testEndpointProducerDeadline(t, "ASD_V2_PUBLISH_DELAY_BACKEND", "result publication")
}

func testEndpointProducerDeadline(t *testing.T, env, stage string) {
	t.Helper()
	binary := os.Getenv(env)
	if binary == "" {
		t.Skip("set " + env + " to isolated 4000ms fixture")
	}
	t.Setenv("ASD_V2_SESSION_BACKEND", binary)
	f := endpointFixture(t)
	endpointShellMarker(t, f, `ASD_CAPTURE_PID=$$; ASD_CAPTURE_TOKEN=kept; printf '\033[2J\033[HCAPTURE_TIMEOUT_READY\n'`, "CAPTURE_TIMEOUT_READY")
	c, r := endpointSocket(t, f)
	d, b, v, _ := bindEndpoint(t, f, c, r)
	defer v.Release()
	c.SetDeadline(time.Now().Add(7 * time.Second))
	key := hex.EncodeToString(b.Scope.Binding[:])
	h := v.Header()
	sendEndpointMessage(t, c, 2, []byte(fmt.Sprintf(`{"schema":1,"type":"view_ack","request_id":2,"binding":"%s","view_epoch":%d,"seq":%d}`, key, h.Epoch, h.Seq)))
	start := time.Now()
	sendEndpointMessage(t, c, 3, []byte(fmt.Sprintf(`{"schema":1,"type":"checkpoint","request_id":3,"binding":"%s"}`, key)))
	var pongs uint64
	for id := uint64(4); ; id++ {
		// A terminal record may already be buffered when this write meets close.
		payload := []byte(fmt.Sprintf(`{"schema":1,"type":"ping","request_id":%d,"binding":"%s","nonce":%d}`, id, key, id))
		_ = wirev2.WriteRecord(c, wirev2.Record{Kind: wirev2.Control, Flags: wirev2.First | wirev2.Last, ID: id, Total: uint32(len(payload)), Data: payload})
		m, e := d.NextControl(r)
		if e != nil {
			t.Fatal("capture deadline reason missing", e)
		}
		var failure struct{ Type, Phase, Reason string }
		if json.Unmarshal(m.Data, &failure) != nil {
			t.Fatal("invalid structural result")
		}
		if failure.Type == "failed" {
			if failure.Phase != "endpoint" || failure.Reason != "producer-timeout" {
				t.Fatal("capture delay misclassified as consumer or probe failure")
			}
			break
		}
		pong, e := wirev2.DecodePong(m.Data)
		if e != nil || pong.Binding != b.Scope.Binding || pong.RequestID != id || pong.Nonce != id {
			t.Fatal("Main wait prevented correlated control evidence")
		}
		pongs++
		time.Sleep(100 * time.Millisecond)
	}
	elapsed := time.Since(start)
	if elapsed < 2500*time.Millisecond || elapsed > 3800*time.Millisecond || pongs == 0 {
		t.Fatal("capture timer waited for Main or control traffic renewed it")
	}
	c.Close()
	// Main eventually returns from the test-only delay. Its late Request must
	// not revive the closed view or replace/restart the original shell.
	endpointShellMarker(t, f, `test "$$" = "$ASD_CAPTURE_PID" && printf '\033[HCAPTURE_TIMEOUT_%s\n' "$ASD_CAPTURE_TOKEN"`, "CAPTURE_TIMEOUT_kept")
	t.Logf("actual %s wait=4000ms capture_expiry=%s pongs=%d original_pid_preserved=true", stage, elapsed, pongs)
}
