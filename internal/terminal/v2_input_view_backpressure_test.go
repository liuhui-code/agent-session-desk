//go:build !windows

package terminal_test

import (
	"bytes"
	"context"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func viewReturnFixture(t *testing.T, key string) writerFixture {
	t.Helper()
	binary := os.Getenv(key)
	if binary == "" {
		t.Skip("set " + key + " to isolated complete-view Write-return delay fixture")
	}
	t.Setenv("ASD_V2_SESSION_BACKEND", binary)
	return endpointFixture(t)
}
func startViewReturnReader(t *testing.T, f writerFixture) {
	t.Helper()
	endpointShellMarker(t, f, `ASD_VIEW_PID=$$; printf '\033[2J\033[HVIEW_SHELL_READY\n'`, "VIEW_SHELL_READY")
	script := `import os,sys,termios,tty,select,signal
old=termios.tcgetattr(0)
signal.alarm(12)
try:
    tty.setraw(0)
    os.write(1,b"\x1b[2J\x1b[HVIEW_WRITER_READY\n")
    got=sys.stdin.buffer.read(1)
    extra=bool(select.select([0],[],[],0.05)[0])
    print("VIEW_NATIVE_ONCE" if got==b"Z" and not extra else "VIEW_NATIVE_BAD",flush=True)
finally:
    termios.tcsetattr(0,termios.TCSANOW,old)
`
	path := filepath.Join(t.TempDir(), "public_view_return_reader.py")
	if e := os.WriteFile(path, []byte(script), 0600); e != nil {
		t.Fatal(e)
	}
	eventShellCommand(t, f, "python3 '"+strings.ReplaceAll(path, "'", "'\\''")+"'")
	waitPublicMarker(t, f, "VIEW_WRITER_READY")
}
func nativeVisibleWhileWritePaused(t *testing.T, f writerFixture, started time.Time) time.Duration {
	t.Helper()
	for {
		text := string(f.command("capture-pane", "-p", "-t", f.options.Session))
		if strings.Contains(text, "VIEW_NATIVE_BAD") {
			t.Fatal("original reader received duplicate or changed input")
		}
		if strings.Contains(text, "VIEW_NATIVE_ONCE") {
			return time.Since(started)
		}
		if time.Since(started) > 500*time.Millisecond {
			t.Fatal("native input waited for complete view Write return")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
func TestV2InputReachesOriginalReaderBeforeViewWriteReturns(t *testing.T) {
	f := viewReturnFixture(t, "ASD_V2_VIEW_RETURN_BACKEND")
	startViewReturnReader(t, f)
	c, _ := modeClient(t, f)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	answer := make(chan modeInputAnswer, 1)
	started := time.Now()
	go func() { r, e := c.SubmitText(ctx, "Z"); answer <- modeInputAnswer{r, e} }()
	visible := nativeVisibleWhileWritePaused(t, f, started)
	got := <-answer
	if got.err != nil || got.result.State != terminal.InputWritten || !got.result.CreditReturned || time.Since(started) < 700*time.Millisecond {
		t.Fatal("view/output fence or native receipt changed", got)
	}
	t.Logf("native_marker_ms=%d receipt_ms=%d", visible.Milliseconds(), time.Since(started).Milliseconds())
	c.Close()
	endpointShellMarker(t, f, `test "$$" = "$ASD_VIEW_PID" && printf '\033[HVIEW_AFTER_KEPT\n'`, "VIEW_AFTER_KEPT")
}
func TestV2StalledViewReceiptCannotAuthorizeInputReplay(t *testing.T) {
	f := viewReturnFixture(t, "ASD_V2_VIEW_STALL_BACKEND")
	startViewReturnReader(t, f)
	c, _ := modeClient(t, f)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	answer := make(chan modeInputAnswer, 1)
	started := time.Now()
	go func() { r, e := c.SubmitText(ctx, "Z"); answer <- modeInputAnswer{r, e} }()
	visible := nativeVisibleWhileWritePaused(t, f, started)
	got := <-answer
	if got.err == nil || got.result.State != terminal.InputUncertain || !strings.Contains(got.err.Error(), "input-result: timeout") {
		t.Fatal("stalled receipt was promoted to safe retry or written", got)
	}
	t.Logf("native_marker_ms=%d uncertain_receipt_ms=%d", visible.Milliseconds(), time.Since(started).Milliseconds())
	c.Close()
	endpointShellMarker(t, f, `test "$$" = "$ASD_VIEW_PID" && printf '\033[HVIEW_STALL_AFTER_KEPT\n'`, "VIEW_STALL_AFTER_KEPT")
}
func TestV2IndependentDispatchStillRequiresBaselineAcknowledgement(t *testing.T) {
	f := viewReturnFixture(t, "ASD_V2_VIEW_RETURN_BACKEND")
	endpointShellMarker(t, f, `ASD_VIEW_UNACK=0; printf '\033[2J\033[HVIEW_UNACK_READY\n'`, "VIEW_UNACK_READY")
	c, r := endpointSocket(t, f)
	defer c.Close()
	c.SetDeadline(time.Now().Add(5 * time.Second))
	d, b, v, _ := bindEndpointFeatures(t, f, c, r, wirev2.BaseFeatures|wirev2.InputReceipt)
	defer v.Release()
	sendRawInput(t, c, 3, 1, hex.EncodeToString(b.Scope.Binding[:]), "ASD_VIEW_UNACK=99\r")
	message, e := d.Next(r)
	if e != nil || message.Kind != wirev2.Control || !bytes.Contains(message.Data, []byte(`"reason":"input-baseline"`)) {
		t.Fatal("unacknowledged baseline granted native input", e)
	}
	c.Close()
	endpointShellMarker(t, f, `printf '\033[HVIEW_UNACK_%s\n' "$ASD_VIEW_UNACK"`, "VIEW_UNACK_0")
}
