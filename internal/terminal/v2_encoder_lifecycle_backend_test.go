//go:build !windows

package terminal_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Closing revokes the view immediately, but the original CPU owner must retire
// before its stack credit and worker can be replaced. Main never joins it.
func TestV2EncoderLastCloseJoinsAndReturnsAllCredits(t *testing.T) {
	binary := os.Getenv("ASD_V2_ENCODE_DELAY_BACKEND")
	if binary == "" {
		t.Skip("set ASD_V2_ENCODE_DELAY_BACKEND to verified 900ms encoder fixture")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	marker := filepath.Join(t.TempDir(), "encode-entered")
	f := ownedWriterFixtureEnv(t, []string{"ASD_TEST_ENCODE_ENTERED=" + marker})
	endpointShellMarker(t, f, `ASD_ENCODER_CLOSE_PID=$$; printf '\033[2J\033[HENCODER_CLOSE_READY\n'`, "ENCODER_CLOSE_READY")
	baseline := f.memoryStats(t)
	t.Logf("before any v2 client: %+v", baseline)
	slow, first := openLineCore(t, f)
	defer slow.Close()
	ackFirst(t, slow, first)
	first.Release()
	fast, _ := modeClient(t, f)
	defer fast.Close()
	s := f.memoryStats(t)
	if s["encoder-phase"] != 2 || s["encoder-users"] != 2 {
		t.Fatal("workers not shared", s)
	}
	ctx, stop := context.WithTimeout(context.Background(), 5*time.Second)
	defer stop()
	answer := make(chan error, 1)
	go func() {
		v, e := slow.Update(ctx)
		if e == nil {
			v.Release()
		}
		answer <- e
	}()
	waitEncoderMarker(t, marker)
	slow.Close()
	fast.Close()
	until := time.Now().Add(500 * time.Millisecond)
	for {
		s = f.memoryStats(t)
		if s["encoder-phase"] == 3 {
			break
		}
		if time.Now().After(until) {
			t.Fatal("last reader did not enter original worker join", s)
		}
		time.Sleep(time.Millisecond)
	}
	if s["transport-bytes"] < 512*1024 {
		t.Fatal("active stack credit retired before original worker", s)
	}
	// This is an ordinary command on the SAME Main while its connection worker
	// waits in join. It must finish before the original encoder is done.
	endpointShellMarker(t, f, `test "$$" = "$ASD_ENCODER_CLOSE_PID" && printf '\033[HENCODER_MAIN_NOT_JOINING\n'`, "ENCODER_MAIN_NOT_JOINING")
	if _, e := os.Stat(marker + ".done"); e == nil {
		t.Fatal("Main only advanced after original encoder returned")
	}
	if e := <-answer; e == nil {
		t.Fatal("closed view unexpectedly delivered")
	}
	until = time.Now().Add(3 * time.Second)
	for {
		s = f.memoryStats(t)
		if s["encoder-phase"] == 0 && s["transport-bytes"] == baseline["transport-bytes"] {
			break
		}
		if time.Now().After(until) {
			t.Fatal("original encoder/credit retained", s)
		}
		time.Sleep(10 * time.Millisecond)
	}
	// New binding creates a fresh bounded executor without replacing the pane.
	reopened, view := openLineCore(t, f)
	ackFirst(t, reopened, view)
	view.Release()
	reopened.Close()
	until = time.Now().Add(3 * time.Second)
	for {
		s = f.memoryStats(t)
		if s["encoder-phase"] == 0 && s["transport-bytes"] == baseline["transport-bytes"] {
			break
		}
		if time.Now().After(until) {
			t.Fatal("reopened executor retained", s)
		}
		time.Sleep(10 * time.Millisecond)
	}
	endpointShellMarker(t, f, `test "$$" = "$ASD_ENCODER_CLOSE_PID" && printf '\033[HENCODER_CLOSE_ORIGINAL_KEPT\n'`, "ENCODER_CLOSE_ORIGINAL_KEPT")
	t.Log("last original worker joined twice; native pool returned to pre-v2 query baseline; original pane/shell retained")
}
