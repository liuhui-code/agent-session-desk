//go:build !windows

package terminal_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func TestV2ViewportWaitsForPriorOriginalNativeWrite(t *testing.T) {
	binary := os.Getenv("ASD_V2_VIEWPORT_DELAY_BACKEND")
	if binary == "" {
		t.Skip("set ASD_V2_VIEWPORT_DELAY_BACKEND to isolated 1500ms native write fixture")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	marker := filepath.Join(t.TempDir(), "native-entered")
	f := ownedWriterFixtureEnv(t, []string{"ASD_TEST_NATIVE_WRITE_ENTERED=" + marker})
	endpointShellMarker(t, f, `ASD_RESIZE_ORDER_PID=$$; printf '\033[2J\033[HORDER_SHELL\n'`, "ORDER_SHELL")
	modeReader(t, f, `    got=sys.stdin.buffer.read(1)
    print("VIEWPORT_ORDER_Z" if got==b"Z" else "VIEWPORT_ORDER_BAD",flush=True)`)
	c, first := viewportClient(t, f)
	input := make(chan modeInputAnswer, 1)
	go func() { r, e := c.SubmitText(context.Background(), "Z"); input <- modeInputAnswer{r, e} }()
	start := time.Now()
	until := start.Add(time.Second)
	for {
		if _, e := os.Stat(marker); e == nil {
			break
		}
		if time.Now().After(until) {
			t.Fatal("original native write not entered")
		}
		time.Sleep(time.Millisecond)
	}
	resize := make(chan struct {
		r terminal.ViewportResult
		e error
	}, 1)
	go func() {
		r, e := c.ResizeViewport(context.Background(), 191, 69)
		resize <- struct {
			r terminal.ViewportResult
			e error
		}{r, e}
	}()
	probeCtx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	e := c.Probe(probeCtx, 938)
	cancel()
	if e != nil {
		t.Fatal("native wait blocked independent control", e)
	}
	select {
	case early := <-resize:
		t.Fatalf("viewport overtook native completion after %s: %+v %v", time.Since(start), early.r, early.e)
	case <-time.After(250 * time.Millisecond):
	}
	dims := strings.TrimSpace(string(f.command("display-message", "-p", "-t", f.options.Session, "#{pane_width}x#{pane_height}")))
	if _, e := os.Stat(marker + ".done"); e == nil {
		t.Fatal("observation crossed original write completion; fixture interval too short")
	}
	if dims != fmt.Sprintf("%dx%d", first.Header().Cols, first.Header().Rows) {
		t.Fatal("native viewport changed while prefix write incomplete")
	}
	written := <-input
	if written.err != nil || written.result.State != terminal.InputWritten {
		t.Fatal("original Z not completed", written.err)
	}
	applied := <-resize
	if applied.e != nil || applied.r.State != terminal.ViewportApplied {
		t.Fatal("resize did not progress after native prefix", applied.e)
	}
	fresh, e := c.Checkpoint(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	defer fresh.Release()
	ackInputClient(t, c, fresh)
	waitPublicMarker(t, f, "VIEWPORT_ORDER_Z")
	c.Close()
	endpointShellMarker(t, f, `test "$$" = "$ASD_RESIZE_ORDER_PID" && printf '\033[HORDER_ORIGINAL_SHELL\n'`, "ORDER_ORIGINAL_SHELL")
	t.Logf("native prefix and viewport completed in %s; original shell retained", time.Since(start))
}
