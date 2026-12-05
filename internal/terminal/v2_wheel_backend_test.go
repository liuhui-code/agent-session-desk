//go:build !windows

package terminal_test

import (
	"context"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func wheelFixture(t *testing.T) writerFixture {
	binary := os.Getenv("ASD_V2_WHEEL_BACKEND")
	if binary == "" {
		t.Skip("set isolated semantic wheel backend")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	return ownedWriterFixture(t)
}
func openWheel(t *testing.T, f writerFixture) (*terminal.PSMuxV2View, *wirev2.DecodedView) {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	socket, e := f.dial(ctx)
	if e != nil {
		t.Fatal(e)
	}
	c, first, e := terminal.OpenPSMuxV2Wheel(ctx, socket, f.options, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.CopyState|wirev2.ProgramMouse|wirev2.Wheel)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { c.Close(); first.Release() })
	ackInputClient(t, c, first)
	return c, first
}
func TestNativeWheelUsesHistoryStateAndRejectsStaleCopyAuthority(t *testing.T) {
	f := wheelFixture(t)
	copyHistory(t, f)
	c, first := openWheel(t, f)
	v := first
	first.Retain()
	defer func() { v.Release() }()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	refresh := func() {
		next, e := c.Checkpoint(ctx)
		if e != nil {
			t.Fatal(e)
		}
		v.Release()
		v = next
		ackInputClient(t, c, v)
	}
	for _, up := range []bool{true, false} {
		a := wirev2.MouseWheelDown
		if up {
			a = wirev2.MouseWheelUp
		}
		r, e := c.SubmitWheel(ctx, wirev2.MouseCommand{Action: a, Button: 3, X: 4, Y: 2})
		if e != nil || r.State != terminal.CommandApplied || r.NativeWritten || r.QueuedItems != 0 || !r.CreditReturned {
			t.Fatal("history borrowed PTY receipt", r, e)
		}
		if r.CopyMode != up || up && r.ScrollOffset != 3 || !up && r.ScrollOffset != 0 {
			t.Fatal("actual history state changed", r)
		}
		refresh()
	}
	r, e := c.SubmitWheel(ctx, wirev2.MouseCommand{Action: wirev2.MouseWheelUp, Button: 3, Modifiers: 7, X: 4, Y: 2})
	if e != nil || r.State != terminal.CommandRejected || r.Reason != "mode-ignored" {
		t.Fatal("modified wheel silently lost modifiers", r, e)
	}
	refresh()
	h0 := v.Header()
	v.Release()
	v = copyCommandView(t, c, h0, wirev2.CopyCommand{Action: wirev2.CopyEnter})
	f.command("send-keys", "-t", f.options.Session, "-X", "cursor-right")
	f.command("send-keys", "-t", f.options.Session, "-X", "cursor-left")
	r, e = c.SubmitWheel(ctx, wirev2.MouseCommand{Action: wirev2.MouseWheelUp, Button: 3, X: 4, Y: 2})
	if e != nil || r.State != terminal.CommandRejected || r.Reason != "mode-stale" {
		t.Fatal("stale shared copy authorizes wheel", r, e)
	}
	refresh()
	h := v.Header()
	v.Release()
	v = copyCommandView(t, c, h, wirev2.CopyCommand{Action: wirev2.CopyExit})
	endpointShellMarker(t, f, `printf 'WHEEL_ORIGINAL_SHELL_CONTINUES\n'`, "WHEEL_ORIGINAL_SHELL_CONTINUES")
}
func TestNativeSemanticWheelWritesExactModifiedProgramReportsOnce(t *testing.T) {
	f := wheelFixture(t)
	path := filepath.Join(t.TempDir(), "public_wheel_reader.py")
	script := `import os,termios,tty
old=termios.tcgetattr(0);got=b""
try:
 tty.setraw(0)
 os.write(1,b"\x1b[?1003h\x1b[?1006h\x1b[2J\x1b[HWHEEL_PROGRAM_READY\n")
 while len(got)<4096:
  ch=os.read(0,1)
  if not ch or ch==b"X":break
  got+=ch
finally:
 os.write(1,b"\x1b[?1003l\x1b[?1006l")
 termios.tcsetattr(0,termios.TCSANOW,old)
print("WHEEL_EXACT_ONCE" if got==b"\x1b[<92;5;3M\x1b[<93;5;3M" else "WHEEL_BAD",flush=True)
`
	if e := os.WriteFile(path, []byte(script), 0600); e != nil {
		t.Fatal(e)
	}
	eventShellCommand(t, f, "python3 '"+strings.ReplaceAll(path, "'", "'\\''")+"'")
	waitPublicMarker(t, f, "WHEEL_PROGRAM_READY")
	c, first := openWheel(t, f)
	v := first
	first.Retain()
	defer func() { v.Release() }()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	for _, a := range []wirev2.MouseAction{wirev2.MouseWheelUp, wirev2.MouseWheelDown} {
		r, e := c.SubmitWheel(ctx, wirev2.MouseCommand{Action: a, Button: 3, Modifiers: 7, X: 4, Y: 2})
		if e != nil || r.State != terminal.CommandApplied || !r.NativeWritten || r.QueuedItems != 1 || !r.CreditReturned {
			t.Fatal("program wheel lacks original native fence", r, e)
		}
		next, e := c.Checkpoint(ctx)
		if e != nil {
			t.Fatal(e)
		}
		v.Release()
		v = next
		ackInputClient(t, c, v)
	}
	if r, e := c.SubmitText(ctx, "X"); e != nil || r.State != terminal.InputWritten {
		t.Fatal(e)
	}
	waitPublicMarker(t, f, "WHEEL_EXACT_ONCE")
	c.Close()
	endpointShellMarker(t, f, `printf 'WHEEL_PROGRAM_ORIGINAL_SHELL\n'`, "WHEEL_PROGRAM_ORIGINAL_SHELL")
}

func TestNativeWheelRejectsOldAlternateGridAndDoesNotInventUnrequestedKeys(t *testing.T) {
	f := wheelFixture(t)
	endpointShellMarker(t, f, `printf 'WHEEL_OLD_GRID\n'`, "WHEEL_OLD_GRID")
	c, first := openWheel(t, f)
	v := first
	first.Retain()
	defer func() { v.Release() }()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	endpointShellMarker(t, f, `printf '\033[?1049h\033[2J\033[HWHEEL_NEW_GRID\n'`, "WHEEL_NEW_GRID")
	command := wirev2.MouseCommand{Action: wirev2.MouseWheelUp, Button: 3, X: 4, Y: 2}
	r, e := c.SubmitWheel(ctx, command)
	if e != nil || r.State != terminal.CommandRejected || r.Reason != "mode-stale" {
		t.Fatal("old grid wheel authorized new alternate screen", r, e)
	}
	next, e := c.Checkpoint(ctx)
	if e != nil {
		t.Fatal(e)
	}
	v.Release()
	v = next
	ackInputClient(t, c, v)
	if !v.Header().AlternateScreen {
		t.Fatal("fixture did not change grid")
	}
	r, e = c.SubmitWheel(ctx, command)
	if e != nil || r.State != terminal.CommandRejected || r.Reason != "mode-ignored" || !r.CreditReturned {
		t.Fatal("unnegotiated alternate-scroll fabricated input", r, e)
	}
	endpointShellMarker(t, f, `printf '\033[?1049lWHEEL_LIVE_SHELL_RESTORED\n'`, "WHEEL_LIVE_SHELL_RESTORED")
}
