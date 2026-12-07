//go:build !windows

package terminal_test

import (
	"context"
	"fmt"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Actual owned PTY/view: bounded sync frame, idle expiry and original shell.
// No Windows Terminal, physical input, long soak or real Agent claim.
func TestNativeSynchronizedOutputPreservesAtomicFrameIdleFlushAndShell(t *testing.T) {
	binary := os.Getenv("ASD_SYNC_GATE_BACKEND")
	if binary == "" {
		t.Skip("explicit isolated synchronized-output runtime required")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	f := ownedWriterFixture(t)
	endpointShellMarker(t, f, `stty -echo; ASD_SYNC_PID=$$; printf '\033[2J\033[HSYNC_BASELINE'`, "SYNC_BASELINE")
	c, first := viewportClient(t, f)
	scope := first.Header().Scope
	root := t.TempDir()
	entered := filepath.Join(root, "entered")
	submit := func(command string) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if receipt, err := c.SubmitText(ctx, command+"\r"); err != nil || receipt.State != terminal.InputWritten {
			t.Fatalf("owned native input failed: state=%v error=%v", receipt.State, err)
		}
	}
	waitEntered := func(path string) {
		until := time.Now().Add(time.Second)
		for {
			if _, err := os.Stat(path); err == nil {
				return
			}
			if time.Now().After(until) {
				t.Fatal("controlled native phase not reached")
			}
			time.Sleep(time.Millisecond)
		}
	}
	submit(fmt.Sprintf(`printf '\033[?2026h\033[2J\033[HSYNC_ATOMIC'; printf X > %s; sleep 0.2; printf '_\347\225\214\360\237\220\210\033[?2026l'`, entered))
	waitEntered(entered)
	time.Sleep(30 * time.Millisecond)
	if text := string(f.command("capture-pane", "-p", "-t", f.options.Session)); strings.Contains(text, "SYNC_ATOMIC") {
		t.Fatal("incomplete synchronized frame became visible")
	}
	waitPublicMarker(t, f, "SYNC_ATOMIC_界🐈")
	entered = filepath.Join(root, "idle-entered")
	submit(fmt.Sprintf(`printf '\033[?2026h\033[2J\033[HSYNC_IDLE_TIMEOUT'; printf X > %s`, entered))
	waitEntered(entered)
	at := time.Now()
	waitPublicMarker(t, f, "SYNC_IDLE_TIMEOUT")
	elapsed := time.Since(at)
	if elapsed < 750*time.Millisecond || elapsed > 2500*time.Millisecond {
		t.Fatalf("idle sync timeout not preserved: %s", elapsed)
	}
	submit(`printf '\033[?2026l'; test "$$" = "$ASD_SYNC_PID" && printf '\033[HSYNC_ORIGINAL_%s' ALIVE`)
	waitPublicMarker(t, f, "SYNC_ORIGINAL_ALIVE")
	next, err := c.Checkpoint(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer next.Release()
	if next.Header().Scope != scope {
		t.Fatal("sync boundary replaced original scope")
	}
	ackInputClient(t, c, next)
	t.Logf("atomic_frame=true unicode=true idle_timeout_ms=%d original_scope_and_shell=true", elapsed.Milliseconds())
}
