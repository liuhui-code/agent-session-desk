//go:build !windows

package terminal_test

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

// The complete first frame is visible but its ORIGINAL Write has not returned.
// The existing contract fences the next capture behind that original owner;
// a timed out queued view must not reset it, grant input, or replace the shell.
func TestV2PendingCaptureKeepsPriorViewWriteFenceAndOriginalShell(t *testing.T) {
	binary := os.Getenv("ASD_V2_ENCODE_WIRE_RETURN_BACKEND")
	if binary == "" {
		t.Skip("set ASD_V2_ENCODE_WIRE_RETURN_BACKEND to 4000ms original-view-return fixture")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	f := ownedWriterFixture(t)
	endpointShellMarker(t, f, `ASD_ENCODER_WIRE_PID=$$; ASD_ENCODER_WIRE_COUNT=0; printf '\033[2J\033[HWIRE_ENCODE_READY\n'`, "WIRE_ENCODE_READY")
	core, _ := modeClient(t, f)
	defer core.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	at := time.Now()
	v, err := core.Checkpoint(ctx)
	if v != nil {
		v.Release()
	}
	if err == nil || !strings.Contains(err.Error(), "producer-timeout") || time.Since(at) < 3*time.Second {
		t.Fatal("queued capture lost its original producer deadline/fence", err, time.Since(at))
	}
	r, sendErr := core.SubmitText(ctx, "ASD_ENCODER_WIRE_COUNT=99\r")
	if sendErr == nil || r.State != terminal.InputNotSent {
		t.Fatal("timed out binding regained input authority", r, sendErr)
	}
	core.Close()
	endpointShellMarker(t, f, `test "$$" = "$ASD_ENCODER_WIRE_PID" && test "$ASD_ENCODER_WIRE_COUNT" = 0 && printf '\033[HWIRE_ORIGINAL_KEPT\n'`, "WIRE_ORIGINAL_KEPT")
	t.Logf("queued capture refused behind original writer; shell/input identity retained: %s", time.Since(at))
}
