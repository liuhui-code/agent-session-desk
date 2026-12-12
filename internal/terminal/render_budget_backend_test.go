//go:build !windows

package terminal_test

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
)

// Actual no-fault runtime. A refused decoration must neither kill Main nor
// change the pane/Run that receives the following terminal input.
func TestNativeInternalDecorationRefusalPreservesOriginalPane(t *testing.T) {
	binary := os.Getenv("ASD_RENDER_BUDGET_BACKEND")
	if binary == "" {
		t.Skip("explicit isolated no-fault runtime required")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	f := ownedWriterFixture(t)
	endpointShellMarker(t, f, `ASD_RENDER_PID=$$; printf '\033[HRENDER_BASE\n'`, "RENDER_BASE")
	peer, first := viewportClient(t, f)
	scope := first.Header().Scope
	for _, name := range []string{"status-left", "window-status-current-format"} {
		f.command("set-option", "-g", "-t", f.options.Session, name, "#{p1048576:#{l:x}}")
		at := time.Now()
		f.command("dump-state", "-t", f.options.Session)
		ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
		next, err := peer.Checkpoint(ctx)
		cancel()
		if err != nil {
			t.Fatal("rejected decoration blocked live pane", err)
		}
		if next.Header().Scope != scope {
			t.Fatal("decoration changed original scope")
		}
		ackInputClient(t, peer, next)
		next.Release()
		t.Logf("decoration=%s checkpoint_us=%d", name, time.Since(at).Microseconds())
		out := string(f.command("display-message", "-p", "-t", f.options.Session, "PUBLIC_CONTROL"))
		if !strings.Contains(out, "PUBLIC_CONTROL") {
			t.Fatal("Main exited after rejected decoration")
		}
		f.command("set-option", "-g", "-t", f.options.Session, name, "public 界🙂")
	}
	endpointShellMarker(t, f, `test "$$" = "$ASD_RENDER_PID" && printf '\033[HRENDER_ORIGINAL\n'`, "RENDER_ORIGINAL")
}
