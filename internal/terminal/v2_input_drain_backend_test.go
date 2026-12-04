//go:build !windows

package terminal_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func TestV2NativeInputDrainDeadlineRetainsOriginalInputAndShell(t *testing.T) {
	f := viewReturnFixture(t, "ASD_V2_VIEW_RETURN_BACKEND")
	startViewReturnReader(t, f)
	c, _ := modeClient(t, f)
	answer := make(chan drainInputAnswer, 1)
	started := time.Now()
	go func() { r, e := c.SubmitText(context.Background(), "Z"); answer <- drainInputAnswer{r, e} }()
	visible := nativeVisibleWhileWritePaused(t, f, started)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Millisecond)
	e := c.DrainInputs(ctx)
	cancel()
	if !errors.Is(e, context.DeadlineExceeded) {
		t.Fatal("drain observer did not respect independent deadline", e)
	}
	select {
	case <-answer:
		t.Fatal("drain deadline completed or canceled original native input")
	default:
	}
	if e = c.DrainInputs(context.Background()); e != nil {
		t.Fatal("original input lost after drain deadline", e)
	}
	got := <-answer
	if got.err != nil || got.result.State != terminal.InputWritten || !got.result.CreditReturned || time.Since(started) < 700*time.Millisecond {
		t.Fatal("drain changed original native result/fence", got)
	}
	t.Logf("native_marker_ms=%d drained_ms=%d", visible.Milliseconds(), time.Since(started).Milliseconds())
	c.Close()
	endpointShellMarker(t, f, `test "$$" = "$ASD_VIEW_PID" && printf '\033[HVIEW_DRAIN_AFTER_KEPT\n'`, "VIEW_DRAIN_AFTER_KEPT")
}
