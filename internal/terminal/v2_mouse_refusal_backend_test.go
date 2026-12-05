//go:build !windows

package terminal_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestV2RefusedRealReleaseCannotRearmWrittenGesture(t *testing.T) {
	binary := os.Getenv("ASD_V2_MOUSE_REFUSED_BACKEND")
	if binary == "" {
		t.Skip("set isolated real-release refusal fixture")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	f := ownedWriterFixture(t)
	endpointShellMarker(t, f, `ASD_REFUSAL_PID=$$; printf '\033[2J\033[HGO_REFUSAL_SHELL\n'`, "GO_REFUSAL_SHELL")
	path := filepath.Join(t.TempDir(), "public_refusal_reader.py")
	script := `import os,sys,termios,tty
old=termios.tcgetattr(0)
got=b""
try:
    tty.setraw(0)
    os.write(1,b"\x1b[?1003h\x1b[?1006h\x1b[2J\x1b[HGO_REFUSAL_READY\n")
    while len(got)<=4096:
        ch=os.read(0,1)
        if not ch or ch==b"X": break
        got+=ch
finally:
    os.write(1,b"\x1b[?1003l\x1b[?1006l")
    termios.tcsetattr(0,termios.TCSANOW,old)
print("GO_NO_SYNTHETIC_RELEASE" if got==b"\x1b[<0;1;1M" else "GO_REFUSAL_BAD",flush=True)
`
	if e := os.WriteFile(path, []byte(script), 0600); e != nil {
		t.Fatal(e)
	}
	eventShellCommand(t, f, "python3 '"+strings.ReplaceAll(path, "'", "'\\''")+"'")
	waitPublicMarker(t, f, "GO_REFUSAL_READY")
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	socket, e := f.dial(ctx)
	if e != nil {
		t.Fatal(e)
	}
	c, v, e := terminal.OpenPSMuxV2Mouse(ctx, socket, f.options, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.ProgramMouse)
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	defer v.Release()
	h := v.Header()
	if e = c.Acknowledge(ctx, h.Epoch, h.Seq); e != nil {
		t.Fatal(e)
	}
	if r, e := c.SubmitMouse(ctx, wirev2.MouseCommand{Action: wirev2.MousePress}); e != nil || r.State != terminal.InputWritten {
		t.Fatal(r, e)
	}
	_, e = c.SubmitMouse(ctx, wirev2.MouseCommand{Action: wirev2.MouseRelease})
	var failure *wirev2.Error
	if !errors.As(e, &failure) || failure.Phase != "peer-input" || failure.Reason != "mouse-release-unconfirmed" {
		t.Fatal("refused real up silently rearmed binding", e)
	}
	if _, e = c.SubmitMouse(ctx, wirev2.MouseCommand{Action: wirev2.MousePress}); e == nil {
		t.Fatal("old binding accepted another press")
	}
	// Explicit test control only, not a product fallback/replay. Original shell
	// must remain alive; the application never invents or retries a mouseup.
	eventShellCommand(t, f, "X")
	waitPublicMarker(t, f, "GO_NO_SYNTHETIC_RELEASE")
	endpointShellMarker(t, f, `test "$$" = "$ASD_REFUSAL_PID" && printf '\033[HGO_REFUSAL_SAME_SHELL\n'`, "GO_REFUSAL_SAME_SHELL")
}
