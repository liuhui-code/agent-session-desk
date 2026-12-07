//go:build !windows

package terminal_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

// One pane and one Main: independent Session processes cannot hide a blocking
// encoder here. Pause only seq=2, after the real capture, before real encoding.
func TestV2EncodingDoesNotHoldMainOrInputAdmission(t *testing.T) {
	binary := os.Getenv("ASD_V2_ENCODE_DELAY_BACKEND")
	if binary == "" {
		t.Skip("set ASD_V2_ENCODE_DELAY_BACKEND to verified 900ms encoder fixture")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	marker := filepath.Join(t.TempDir(), "encode-entered")
	f := ownedWriterFixtureEnv(t, []string{"ASD_TEST_ENCODE_ENTERED=" + marker})
	endpointShellMarker(t, f, `ASD_ENCODE_PID=$$; printf '\033[2J\033[HENCODE_READY\n'`, "ENCODE_READY")
	modeReader(t, f, `    expected=b"".join(("%04d|"%n).encode() for n in range(1000))
    got=sys.stdin.buffer.read(len(expected))
    extra=bool(select.select([0],[],[],0.05)[0])
    print("ENCODE_DELIVERY_OK" if got==expected and not extra else "ENCODE_DELIVERY_BAD",flush=True)`)
	slow, first := openLineCore(t, f)
	defer slow.Close()
	ackFirst(t, slow, first)
	first.Release()
	fast, _ := modeClient(t, f)
	defer fast.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	answer := make(chan error, 1)
	go func() {
		v, err := slow.Update(ctx)
		if err == nil {
			err = slow.Acknowledge(ctx, v.Header().Epoch, v.Header().Seq)
			v.Release()
		}
		answer <- err
	}()
	until := time.Now().Add(time.Second)
	for {
		if _, err := os.Stat(marker); err == nil {
			break
		}
		if time.Now().After(until) {
			t.Fatal("original encoder pause not established")
		}
		time.Sleep(time.Millisecond)
	}
	started := time.Now()
	times := make([]int64, 0, 1000)
	for n := range 1000 {
		at := time.Now()
		r, err := fast.SubmitText(ctx, fmt.Sprintf("%04d|", n))
		if err != nil || r.State != terminal.InputWritten || r.Sequence != uint64(n+1) || !r.CreditReturned {
			t.Fatal("original input receipt changed", n, r, err)
		}
		times = append(times, time.Since(at).Microseconds())
		if n == 0 {
			if _, e := os.Stat(marker + ".done"); e == nil {
				t.Fatal("first input waited for original encoder", time.Since(at))
			}
		}
	}
	_, ended := os.Stat(marker + ".done")
	q := v2Quantiles(times)
	t.Logf("1000 exact inputs; first during pause: elapsed=%s all_before_end=%t written_us=%+v", time.Since(started), os.IsNotExist(ended), q)
	if q.P95 > 50000 || q.P99 > 100000 || q.Max > 250000 {
		t.Fatal("input write latency exceeded unchanged ADR budget", q)
	}
	if err := <-answer; err != nil {
		t.Fatal("original view did not finish", err)
	}
	waitPublicMarker(t, f, "ENCODE_DELIVERY_OK")
	fast.Close()
	slow.Close()
	endpointShellMarker(t, f, `test "$$" = "$ASD_ENCODE_PID" && printf '\033[HENCODE_ORIGINAL_KEPT\n'`, "ENCODE_ORIGINAL_KEPT")
}

func TestV2ControlRemainsResponsiveDuringEncoding(t *testing.T) {
	binary := os.Getenv("ASD_V2_ENCODE_DELAY_BACKEND")
	if binary == "" {
		t.Skip("set ASD_V2_ENCODE_DELAY_BACKEND to verified 900ms encoder fixture")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	marker := filepath.Join(t.TempDir(), "encode-entered")
	f := ownedWriterFixtureEnv(t, []string{"ASD_TEST_ENCODE_ENTERED=" + marker})
	endpointShellMarker(t, f, `ASD_ENCODE_CONTROL_PID=$$; printf '\033[2J\033[HENCODE_CONTROL_READY\n'`, "ENCODE_CONTROL_READY")
	core, first := openLineCore(t, f)
	defer core.Close()
	ackFirst(t, core, first)
	first.Release()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	answer := make(chan error, 1)
	go func() {
		v, e := core.Update(ctx)
		if e == nil {
			e = core.Acknowledge(ctx, v.Header().Epoch, v.Header().Seq)
			v.Release()
		}
		answer <- e
	}()
	waitEncoderMarker(t, marker)
	probe, stop := context.WithTimeout(context.Background(), 250*time.Millisecond)
	at := time.Now()
	err := core.Probe(probe, 8821)
	stop()
	if err != nil {
		t.Fatal("encoding blocked independent same-connection control", err)
	}
	if _, e := os.Stat(marker + ".done"); e == nil {
		t.Fatal("control only returned after encoder", time.Since(at))
	}
	t.Logf("same-connection pong during original encoding: %s", time.Since(at))
	if e := <-answer; e != nil {
		t.Fatal(e)
	}
	core.Close()
	endpointShellMarker(t, f, `test "$$" = "$ASD_ENCODE_CONTROL_PID" && printf '\033[HENCODE_CONTROL_KEPT\n'`, "ENCODE_CONTROL_KEPT")
}
