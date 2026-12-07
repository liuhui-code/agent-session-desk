//go:build !windows

package terminal_test

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Actual authenticated legacy CONTROL writer and v2 on the same owned pane.
// TCP receive-window throttling is a controlled client, not Windows host or
// ConPTY evidence. Only public output is generated; no terminal body is logged.
func TestV2RemainsUsableWhenLegacyControlNotificationConsumerStops(t *testing.T) {
	binary := os.Getenv("ASD_V2_CONTROL_BACKEND")
	if binary == "" {
		t.Skip("explicit fixed native candidate required")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	f := ownedWriterFixture(t)
	endpointShellMarker(t, f, `ASD_CONTROL_PID=$$; printf '\033[2J\033[HCONTROL_IDLE'`, "CONTROL_IDLE")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	slow, e := f.dial(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer slow.Close()
	if tcp, ok := slow.(*net.TCPConn); ok {
		if e = tcp.SetReadBuffer(1024); e != nil {
			t.Fatal(e)
		}
	} else {
		t.Fatal("actual TCP peer required")
	}
	if e = slow.SetDeadline(time.Now().Add(3 * time.Second)); e != nil {
		t.Fatal(e)
	}
	r := bufio.NewReader(slow)
	if _, e = fmt.Fprintf(slow, "AUTH %s\n", f.options.Key); e != nil {
		t.Fatal("auth write failed")
	}
	if ack, e := r.ReadString('\n'); e != nil || ack != "OK\n" {
		t.Fatal("auth failed")
	}
	if _, e = io.WriteString(slow, "CONTROL\n"); e != nil {
		t.Fatal(e)
	}
	if ready, e := r.ReadString('\n'); e != nil || ready != "\n" {
		t.Fatal("CONTROL ready failed")
	}
	core, first := openLineCore(t, f)
	defer core.Close()
	ackFirst(t, core, first)
	first.Release()
	before := f.memoryStats(t)
	// Tight burst output can be overwritten by the upstream legacy ring;
	// explicitly pace the public producer and prove the queue branch instead.
	root := t.TempDir()
	start := filepath.Join(root, "start")
	stopFile := filepath.Join(root, "stop")
	defer os.WriteFile(stopFile, nil, 0600)
	modeReader(t, f, fmt.Sprintf(`    import time
    start=%q
    stop=%q
    while not os.path.exists(start): time.sleep(.001)
    for _ in range(800):
        if os.path.exists(stop): break
        os.write(1,b"x"*16384)
        time.sleep(.01)
    os.write(1,b"\x1b[HCONTROL_OUTPUT_DONE\n")`, start, stopFile))
	if e = os.WriteFile(start, nil, 0600); e != nil {
		t.Fatal(e)
	}
	latencies := make([]int64, 0, 200)
	beforeRefusal := 0
	until := time.Now().Add(3 * time.Second)
	for {
		counts := f.memoryStats(t)
		if counts["control-notify-items"]+counts["control-notify-bytes"] > before["control-notify-items"]+before["control-notify-bytes"] {
			break
		}
		if time.Now().After(until) {
			t.Fatal("actual byte/item queue pressure not established", counts["control-notify-record"], counts["control-notify-shared"])
		}
		at := time.Now()
		probe, stop := context.WithTimeout(ctx, 250*time.Millisecond)
		e = core.Probe(probe, uint64(1000+beforeRefusal))
		stop()
		if e != nil {
			t.Fatal("control stalled during real public output pressure", e)
		}
		latencies = append(latencies, time.Since(at).Microseconds())
		beforeRefusal++
		time.Sleep(10 * time.Millisecond)
	}
	if beforeRefusal == 0 {
		t.Fatal("no same-pane probe was delivered before queue refusal")
	}
	if e = os.WriteFile(stopFile, nil, 0600); e != nil {
		t.Fatal(e)
	}
	for n := range 100 {
		at := time.Now()
		probe, stop := context.WithTimeout(ctx, 250*time.Millisecond)
		e = core.Probe(probe, uint64(n+1))
		stop()
		if e != nil {
			t.Fatal("same-pane control stopped progressing", n, e)
		}
		latencies = append(latencies, time.Since(at).Microseconds())
	}
	// This original TCP read must observe an explicit disconnect, rather than a
	// live stream with dropped notifications. Limit observation to 8MiB of bytes.
	slow.SetReadDeadline(time.Now().Add(2 * time.Second))
	n, e := io.Copy(io.Discard, io.LimitReader(r, 8<<20))
	if e != nil || n >= 8<<20 {
		t.Fatal("slow CONTROL did not terminate after its bounded queue filled", n, e)
	}
	after := f.memoryStats(t)
	if after["control-notify-items"]+after["control-notify-bytes"] <= before["control-notify-items"]+before["control-notify-bytes"] {
		t.Fatal("byte/item queue refusal was not established", after["control-notify-record"], after["control-notify-shared"])
	}
	q := v2Quantiles(latencies)
	t.Logf("same-pane v2 probes before refusal=%d; 100 more after refusal: us=%+v control_bytes_before_close=%d", beforeRefusal, q, n)
	if q.P95 > 50000 || q.P99 > 100000 || q.Max > 250000 {
		t.Fatal("control fairness budget exceeded", q)
	}
	waitPublicMarker(t, f, "CONTROL_OUTPUT_DONE")
	core.Close()
	slow.Close()
	endpointShellMarker(t, f, `test "$$" = "$ASD_CONTROL_PID" && printf '\033[HCONTROL_ORIGINAL_SHELL'`, "CONTROL_ORIGINAL_SHELL")
}

func TestV2AndControlCloseReturnOriginalTransportPool(t *testing.T) {
	binary := os.Getenv("ASD_V2_CONTROL_BACKEND")
	if binary == "" {
		t.Skip("explicit fixed native candidate required")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	f := ownedWriterFixture(t)
	baseline := f.memoryStats(t)["transport-bytes"]
	closed := func() {
		t.Helper()
		until := time.Now().Add(2 * time.Second)
		for {
			s := f.memoryStats(t)
			if s["transport-bytes"] == baseline && s["encoder-phase"] == 0 {
				return
			}
			if time.Now().After(until) {
				t.Fatal("original transport owners did not retire", baseline, s["transport-bytes"], s["encoder-phase"])
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	for range 2 {
		c, first := openLineCore(t, f)
		ackFirst(t, c, first)
		first.Release()
		c.Close()
		closed()
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		peer, e := f.dial(ctx)
		cancel()
		if e != nil {
			t.Fatal(e)
		}
		peer.SetDeadline(time.Now().Add(time.Second))
		r := bufio.NewReader(peer)
		fmt.Fprintf(peer, "AUTH %s\n", f.options.Key)
		if ack, e := r.ReadString('\n'); e != nil || ack != "OK\n" {
			peer.Close()
			t.Fatal("controlled auth failed")
		}
		io.WriteString(peer, "CONTROL\n")
		if ready, e := r.ReadString('\n'); e != nil || ready != "\n" {
			peer.Close()
			t.Fatal("controlled ready failed")
		}
		if s := f.memoryStats(t); s["transport-bytes"] < baseline+(2<<20)+(512<<10) {
			peer.Close()
			t.Fatal("admitted original reader/writer stacks are uncharged")
		}
		peer.Close()
		closed()
	}
	t.Logf("two v2 / CONTROL open-close cycles returned to original query baseline=%d bytes", baseline)
}
