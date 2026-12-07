//go:build !windows

package terminal_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func waitEncoderMarker(t *testing.T, path string) {
	t.Helper()
	until := time.Now().Add(time.Second)
	for {
		if _, err := os.Stat(path); err == nil {
			return
		}
		if time.Now().After(until) {
			t.Fatal("fixture phase not established", filepath.Base(path))
		}
		time.Sleep(time.Millisecond)
	}
}

// A client still inside its original pong Write must not hold Main or the
// shared encoder while another client requests its own complete view.
func TestV2SlowControlWriterCannotOwnAnotherClientsEncoderTurn(t *testing.T) {
	binary := os.Getenv("ASD_V2_ENCODE_CONTROL_BACKEND")
	if binary == "" {
		t.Skip("set ASD_V2_ENCODE_CONTROL_BACKEND to targeted 900ms pong-return fixture")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	root := t.TempDir()
	control, ready := filepath.Join(root, "control-entered"), filepath.Join(root, "job-ready")
	f := ownedWriterFixtureEnv(t, []string{"ASD_TEST_CONTROL_WRITE_ENTERED=" + control, "ASD_TEST_JOB_READY=" + ready})
	endpointShellMarker(t, f, `ASD_RUNNABLE_PID=$$; printf '\033[2J\033[HRUNNABLE_READY\n'`, "RUNNABLE_READY")
	slow, a := openLineCore(t, f)
	defer slow.Close()
	ackFirst(t, slow, a)
	a.Release()
	fast, b := openLineCore(t, f)
	defer fast.Close()
	ackFirst(t, fast, b)
	b.Release()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := slow.Probe(ctx, 7813); err != nil {
		t.Fatal(err)
	}
	waitEncoderMarker(t, control)
	completed := make(chan error, 1)
	go func() {
		v, err := slow.Update(ctx)
		if err == nil {
			err = slow.Acknowledge(ctx, v.Header().Epoch, v.Header().Seq)
			v.Release()
		}
		completed <- err
	}()
	waitEncoderMarker(t, ready) // Slow source really captured FIRST.
	at := time.Now()
	v, err := fast.Update(ctx)
	if err != nil {
		t.Fatal("runnable client stalled", err)
	}
	ackFirst(t, fast, v)
	v.Release()
	if _, err := os.Stat(control + ".done"); err == nil {
		t.Fatal("runnable client waited for another client's original Write", time.Since(at))
	}
	t.Logf("runnable complete view+ACK before original slow control returned: %s", time.Since(at))
	if err := <-completed; err != nil {
		t.Fatal("slow original view failed", err)
	}
	fast.Close()
	slow.Close()
	endpointShellMarker(t, f, `test "$$" = "$ASD_RUNNABLE_PID" && printf '\033[HRUNNABLE_ORIGINAL_KEPT\n'`, "RUNNABLE_ORIGINAL_KEPT")
}
