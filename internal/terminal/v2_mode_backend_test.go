//go:build !windows

package terminal_test

import (
	"bytes"
	"context"
	"encoding/hex"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

type modeInputWritten struct {
	net.Conn
	sent chan struct{}
	once sync.Once
}

func (c *modeInputWritten) Write(p []byte) (int, error) {
	n, e := c.Conn.Write(p)
	if n == len(p) && bytes.Contains(p, []byte(`"type":"input"`)) {
		c.once.Do(func() { close(c.sent) })
	}
	return n, e
}

type modeInputAnswer struct {
	result terminal.InputResult
	err    error
}

func modeReader(t *testing.T, f writerFixture, body string) {
	t.Helper()
	script := `import os,sys,termios,tty,select,signal
old=termios.tcgetattr(0)
signal.alarm(12)
try:
    tty.setraw(0)
    os.write(1,b"\x1b[2J\x1b[HMODE_QUERY_READY\n")
` + body + `
finally:
    termios.tcsetattr(0,termios.TCSANOW,old)
`
	path := filepath.Join(t.TempDir(), "public_mode_reader.py")
	if e := os.WriteFile(path, []byte(script), 0600); e != nil {
		t.Fatal(e)
	}
	eventShellCommand(t, f, "python3 '"+strings.ReplaceAll(path, "'", "'\\''")+"'")
	waitPublicMarker(t, f, "MODE_QUERY_READY")
}
func modeClient(t *testing.T, f writerFixture) (*terminal.PSMuxV2View, <-chan struct{}) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	conn, e := f.dial(ctx)
	if e != nil {
		t.Fatal(e)
	}
	wrapped := &modeInputWritten{Conn: conn, sent: make(chan struct{})}
	c, v, e := terminal.OpenPSMuxV2Input(ctx, wrapped, f.options, wirev2.BaseFeatures|wirev2.InputReceipt)
	if e != nil {
		t.Fatal(e)
	}
	ackInputClient(t, c, v)
	v.Release()
	t.Cleanup(func() { c.Close() })
	return c, wrapped.sent
}

func TestV2ModePreparationKeepsFollowingInputBehindOriginalKey(t *testing.T) {
	binary := os.Getenv("ASD_V2_MODE_QUERY_BACKEND")
	if binary == "" {
		t.Skip("set ASD_V2_MODE_QUERY_BACKEND to isolated 900ms mode-query fixture")
	}
	t.Setenv("ASD_V2_SESSION_BACKEND", binary)
	f := endpointFixture(t)
	endpointShellMarker(t, f, `ASD_MODE_PID=$$; printf '\033[2J\033[HMODE_SHELL\n'`, "MODE_SHELL")
	modeReader(t, f, `    got=sys.stdin.buffer.read(2)
    print("MODE_ORDER_OK" if got==b"\tX" else "MODE_ORDER_REVERSED" if got==b"X\t" else "MODE_ORDER_OTHER",flush=True)`)
	c, sent := modeClient(t, f)
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	key := make(chan modeInputAnswer, 1)
	text := make(chan modeInputAnswer, 1)
	started := time.Now()
	go func() {
		r, e := c.SubmitKey(ctx, terminal.KeyEvent{Identity: terminal.IdentityTab})
		key <- modeInputAnswer{r, e}
	}()
	select {
	case <-sent:
	case <-ctx.Done():
		t.Fatal("key not transmitted")
	}
	go func() { r, e := c.SubmitText(ctx, "X"); text <- modeInputAnswer{r, e} }()
	probe := time.Now()
	if e := c.Probe(ctx, 331); e != nil || time.Since(probe) > 500*time.Millisecond {
		t.Fatal("mode query blocked control", e)
	}
	probeElapsed := time.Since(probe)
	a, b := <-key, <-text
	t.Logf("controlled query input_ms=%d probe_ms=%d", time.Since(started).Milliseconds(), probeElapsed.Milliseconds())
	if a.err != nil || b.err != nil || a.result.State != terminal.InputWritten || b.result.State != terminal.InputWritten || a.result.Sequence != 1 || b.result.Sequence != 2 || !a.result.CreditReturned || !b.result.CreditReturned {
		t.Fatal("prepared input result mismatch", a, b)
	}
	if time.Since(started) < 700*time.Millisecond {
		t.Fatal("mode query fixture was not exercised")
	}
	until := time.Now().Add(3 * time.Second)
	for {
		screen := string(f.command("capture-pane", "-p", "-t", f.options.Session))
		if strings.Contains(screen, "MODE_ORDER_REVERSED") {
			t.Fatal("public reader observed following text before original key")
		}
		if strings.Contains(screen, "MODE_ORDER_OTHER") {
			t.Fatal("public reader observed unexpected input")
		}
		if strings.Contains(screen, "MODE_ORDER_OK") {
			break
		}
		if time.Now().After(until) {
			t.Fatal("public ordering receipt absent")
		}
		time.Sleep(10 * time.Millisecond)
	}
	c.Close()
	endpointShellMarker(t, f, `test "$$" = "$ASD_MODE_PID" && printf '\033[HMODE_AFTER_KEPT\n'`, "MODE_AFTER_KEPT")
}

func TestV2ModeQueryTimeoutDoesNotWriteLateInputOrRestartOriginalShell(t *testing.T) {
	binary := os.Getenv("ASD_V2_MODE_TIMEOUT_BACKEND")
	if binary == "" {
		t.Skip("set ASD_V2_MODE_TIMEOUT_BACKEND to isolated 4000ms mode-query fixture")
	}
	t.Setenv("ASD_V2_SESSION_BACKEND", binary)
	f := endpointFixture(t)
	endpointShellMarker(t, f, `ASD_MODE_PID=$$; printf '\033[2J\033[HMODE_SHELL\n'`, "MODE_SHELL")
	modeReader(t, f, `    ready=bool(select.select([0],[],[],5.5)[0])
    print("MODE_LATE_INPUT" if ready else "MODE_NO_INPUT",flush=True)`)
	c, _ := modeClient(t, f)
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	started := time.Now()
	result, e := c.SubmitKey(ctx, terminal.KeyEvent{Identity: terminal.IdentityTab})
	classified := e != nil && (strings.Contains(e.Error(), "input-mode-timeout") || strings.Contains(e.Error(), "input-result: timeout"))
	if !classified || result.State == terminal.InputWritten || time.Since(started) > 4500*time.Millisecond {
		t.Fatal("mode deadline was hidden or reset", result, e)
	}
	t.Logf("first observed timeout input_ms=%d: %v", time.Since(started).Milliseconds(), e)
	c.Close()
	waitPublicMarker(t, f, "MODE_NO_INPUT")
	endpointShellMarker(t, f, `test "$$" = "$ASD_MODE_PID" && printf '\033[HMODE_TIMEOUT_AFTER_KEPT\n'`, "MODE_TIMEOUT_AFTER_KEPT")
}

func TestV2ModeQueryBackendReportsItsOwnDeadlineBeforeNativeInput(t *testing.T) {
	binary := os.Getenv("ASD_V2_MODE_TIMEOUT_BACKEND")
	if binary == "" {
		t.Skip("set ASD_V2_MODE_TIMEOUT_BACKEND to isolated 4000ms mode-query fixture")
	}
	t.Setenv("ASD_V2_SESSION_BACKEND", binary)
	f := endpointFixture(t)
	endpointShellMarker(t, f, `ASD_MODE_PID=$$; printf '\033[2J\033[HMODE_SHELL\n'`, "MODE_SHELL")
	modeReader(t, f, `    ready=bool(select.select([0],[],[],5.5)[0])
    print("MODE_LATE_INPUT" if ready else "MODE_NO_INPUT",flush=True)`)
	c, r := endpointSocket(t, f)
	defer c.Close()
	c.SetDeadline(time.Now().Add(6 * time.Second))
	d, b, v, _ := bindEndpointFeatures(t, f, c, r, wirev2.BaseFeatures|wirev2.InputReceipt)
	defer v.Release()
	binding := hex.EncodeToString(b.Scope.Binding[:])
	sendEndpointMessage(t, c, 2, []byte(fmt.Sprintf(`{"schema":1,"type":"view_ack","request_id":2,"binding":"%s","view_epoch":%d,"seq":%d}`, binding, v.Header().Epoch, v.Header().Seq)))
	owner, e := wirev2.NewKeyInput(3, b.Scope.Binding, "Tab", false, new(wirev2.ViewBudget))
	if e != nil {
		t.Fatal(e)
	}
	defer owner.Release()
	if e = owner.AssignSequence(1); e != nil {
		t.Fatal(e)
	}
	parts, e := wirev2.NewFragments(wirev2.Message{Kind: wirev2.Input, ID: 3, Data: owner.Bytes()})
	if e != nil {
		t.Fatal(e)
	}
	started := time.Now()
	for {
		part, ok := parts.Next()
		if !ok {
			break
		}
		if e = wirev2.WriteRecord(c, part); e != nil {
			t.Fatal(e)
		}
	}
	sendEndpointMessage(t, c, 4, []byte(fmt.Sprintf(`{"schema":1,"type":"ping","request_id":4,"binding":"%s","nonce":8}`, binding)))
	m, e := d.Next(r)
	if e != nil || !bytes.Contains(m.Data, []byte(`"type":"pong"`)) {
		t.Fatal("preparation blocked control or claimed input acceptance", e)
	}
	m, e = d.Next(r)
	if e != nil || !bytes.Contains(m.Data, []byte(`"reason":"input-mode-timeout"`)) {
		t.Fatal("backend preparation deadline not identified", e)
	}
	if elapsed := time.Since(started); elapsed < 2600*time.Millisecond || elapsed > 4500*time.Millisecond {
		t.Fatal("backend mode budget reset", elapsed)
	}
	t.Logf("backend mode deadline_ms=%d", time.Since(started).Milliseconds())
	c.Close()
	waitPublicMarker(t, f, "MODE_NO_INPUT")
	endpointShellMarker(t, f, `test "$$" = "$ASD_MODE_PID" && printf '\033[HMODE_BACKEND_AFTER_KEPT\n'`, "MODE_BACKEND_AFTER_KEPT")
}

func TestV2FastModeQueryStillNotifiesAfterPreparingBoxHandoff(t *testing.T) {
	binary := os.Getenv("ASD_V2_MODE_FAST_BACKEND")
	if binary == "" {
		t.Skip("set ASD_V2_MODE_FAST_BACKEND to zero-query/150ms Main-handoff fixture")
	}
	t.Setenv("ASD_V2_SESSION_BACKEND", binary)
	f := endpointFixture(t)
	modeReader(t, f, `    got=sys.stdin.buffer.read(1)
    print("MODE_FAST_OK" if got==b"\t" else "MODE_FAST_BAD",flush=True)`)
	c, _ := modeClient(t, f)
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	started := time.Now()
	r, e := c.SubmitKey(ctx, terminal.KeyEvent{Identity: terminal.IdentityTab})
	if e != nil || r.State != terminal.InputWritten || !r.CreditReturned || time.Since(started) > 1500*time.Millisecond {
		t.Fatal("preparing handoff lost earlier native completion wake", r, e)
	}
	t.Logf("fast query plus delayed Box handoff input_ms=%d", time.Since(started).Milliseconds())
	waitPublicMarker(t, f, "MODE_FAST_OK")
}
