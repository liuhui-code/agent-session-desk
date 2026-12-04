//go:build !windows

package terminal_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestV2GoInputWaitsForWrittenAndRetiredCreditOnOriginalShell(t *testing.T) {
	f := endpointFixture(t)
	endpointShellMarker(t, f, `ASD_GO_INPUT_PID=$$; ASD_GO_INPUT_TOKEN=kept; ASD_GO_INPUT_COUNT=0; printf '\033[2J\033[HGO_INPUT_READY\n'`, "GO_INPUT_READY")
	ctx, stop := context.WithTimeout(context.Background(), 10*time.Second)
	defer stop()
	conn, e := f.dial(ctx)
	if e != nil {
		t.Fatal(e)
	}
	c, v, e := terminal.OpenPSMuxV2Input(ctx, conn, f.options, wirev2.BaseFeatures|wirev2.InputReceipt)
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	defer v.Release()
	h := v.Header()
	if e = c.Acknowledge(ctx, h.Epoch, h.Seq); e != nil {
		t.Fatal(e)
	}
	result, e := c.SubmitText(ctx, `ASD_GO_INPUT_COUNT=$((ASD_GO_INPUT_COUNT+1)); printf '\033[HGO_INPUT_%s_%s_ASCII\n' "$ASD_GO_INPUT_COUNT" "$ASD_GO_INPUT_TOKEN"`+"\r")
	if e != nil || result.State != terminal.InputWritten || result.Sequence != 1 || result.QueuedItems != 1 || !result.CreditReturned {
		t.Fatal("native Go input result/credit incomplete", result, e)
	}
	if e = c.Probe(ctx, 883); e != nil {
		t.Fatal("Go input consumed control capacity", e)
	}
	c.Close()
	endpointShellMarker(t, f, `test "$$" = "$ASD_GO_INPUT_PID" && printf '\033[HGO_AFTER_%s_%s\n' "$ASD_GO_INPUT_COUNT" "$ASD_GO_INPUT_TOKEN"`, "GO_AFTER_1_kept")
}

func TestV2GoInputUnicodeReachesControlledForegroundReader(t *testing.T) {
	f := endpointFixture(t)
	endpointShellMarker(t, f, `ASD_GO_UTF8_PID=$$; ASD_GO_UTF8_TOKEN=kept; printf '\033[2J\033[HGO_UTF8_SHELL\n'`, "GO_UTF8_SHELL")
	path := filepath.Join(t.TempDir(), "public_reader.py")
	script := `import os, sys, termios, tty
old = termios.tcgetattr(0)
try:
    tty.setraw(0)
    os.write(1, b"\x1b[2J\x1b[HGO_UTF8_READY\n")
    got = sys.stdin.buffer.read(7)
finally:
    termios.tcsetattr(0, termios.TCSANOW, old)
print("GO_UTF8_OK" if got == bytes.fromhex("e7958cf09f9088") else "GO_UTF8_BAD", flush=True)
`
	if e := os.WriteFile(path, []byte(script), 0600); e != nil {
		t.Fatal(e)
	}
	eventShellCommand(t, f, "python3 '"+strings.ReplaceAll(path, "'", "'\\''")+"'")
	waitPublicMarker(t, f, "GO_UTF8_READY")
	ctx, stop := context.WithTimeout(context.Background(), 10*time.Second)
	defer stop()
	conn, e := f.dial(ctx)
	if e != nil {
		t.Fatal(e)
	}
	c, v, e := terminal.OpenPSMuxV2Input(ctx, conn, f.options, wirev2.BaseFeatures|wirev2.InputReceipt)
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	defer v.Release()
	h := v.Header()
	if e = c.Acknowledge(ctx, h.Epoch, h.Seq); e != nil {
		t.Fatal(e)
	}
	result, e := c.SubmitText(ctx, "界🐈")
	if e != nil || result.State != terminal.InputWritten || !result.CreditReturned {
		t.Fatal("controlled UTF8 input incomplete", result, e)
	}
	waitPublicMarker(t, f, "GO_UTF8_OK")
	c.Close()
	endpointShellMarker(t, f, `test "$$" = "$ASD_GO_UTF8_PID" && printf '\033[HGO_UTF8_AFTER_%s\n' "$ASD_GO_UTF8_TOKEN"`, "GO_UTF8_AFTER_kept")
}
func waitPublicMarker(t *testing.T, f writerFixture, marker string) {
	t.Helper()
	until := time.Now().Add(3 * time.Second)
	for {
		plain := string(f.command("capture-pane", "-p", "-t", f.options.Session))
		if strings.Contains(plain, marker) {
			return
		}
		if time.Now().After(until) {
			t.Fatal("controlled public marker absent")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestV2GoInputExplicitModeRefusalIsNotConnectionFailure(t *testing.T) {
	f := endpointFixture(t)
	endpointShellMarker(t, f, `ASD_GO_REFUSED=0; printf '\033[2J\033[HGO_REFUSAL_READY\n'`, "GO_REFUSAL_READY")
	ctx, stop := context.WithTimeout(context.Background(), 8*time.Second)
	defer stop()
	conn, e := f.dial(ctx)
	if e != nil {
		t.Fatal(e)
	}
	c, v, e := terminal.OpenPSMuxV2Input(ctx, conn, f.options, wirev2.BaseFeatures|wirev2.InputReceipt)
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	defer v.Release()
	h := v.Header()
	if e = c.Acknowledge(ctx, h.Epoch, h.Seq); e != nil {
		t.Fatal(e)
	}
	f.command("copy-mode", "-t", f.options.Session)
	result, e := c.SubmitText(ctx, "ASD_GO_REFUSED=99\r")
	if e != nil || result.State != terminal.InputRejected || result.Reason != "mode-refused" || !result.CreditReturned || c.ControlHealth().State != "ready" {
		t.Fatal("ordinary mode refusal failed transport", result, e)
	}
	result, e = c.SubmitKey(ctx, terminal.KeyEvent{Identity: terminal.IdentityEnter})
	if e != nil || result.State != terminal.InputRejected || result.Reason != "mode-refused" || result.Sequence != 2 || !result.CreditReturned {
		t.Fatal("copy mode key was forwarded or consumed by copy UI", result, e)
	}
	result, e = c.SubmitPaste(ctx, "ASD_GO_REFUSED=98\r")
	if e != nil || result.State != terminal.InputRejected || result.Reason != "mode-refused" || result.Sequence != 3 || !result.CreditReturned {
		t.Fatal("copy mode paste was forwarded or consumed by copy UI", result, e)
	}
	if e = c.Probe(ctx, 885); e != nil {
		t.Fatal(e)
	}
	f.command("send-keys", "-t", f.options.Session, "-X", "cancel")
	c.Close()
	endpointShellMarker(t, f, `printf '\033[HGO_REFUSED_%s\n' "$ASD_GO_REFUSED"`, "GO_REFUSED_0")
}
