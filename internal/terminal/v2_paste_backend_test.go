//go:build !windows

package terminal_test

import (
	"context"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestV2PasteActualPaneKeepsWholeGestureAndLiveBracketMode(t *testing.T) {
	for _, bracket := range []bool{false, true} {
		for _, large := range []bool{false, true} {
			t.Run(fmt.Sprintf("bracket-%t-large-%t", bracket, large), func(t *testing.T) {
				text, normalized := "public 界🐈\r\nsecond\n\x00\x03", "public 界🐈\rsecond\r\x00\x03"
				if large {
					text = strings.Repeat("X", 65536)
					normalized = text
				}
				v2PasteReader(t, bracket, text, normalized)
			})
		}
	}
	t.Run("normalized-utf8-at-native-boundary", func(t *testing.T) {
		prefix := strings.Repeat("X", 65524)
		v2PasteReader(t, true, prefix+"\r\n界🐈YYY", prefix+"\r界🐈YYY")
	})
}

func v2PasteReader(t *testing.T, bracket bool, text, normalized string) {
	t.Helper()
	f := endpointFixture(t)
	endpointShellMarker(t, f, `ASD_PASTE_PID=$$; ASD_PASTE_TOKEN=kept; printf '\033[2J\033[HPASTE_SHELL\n'`, "PASTE_SHELL")
	mode := "l"
	expected := normalized
	if bracket {
		mode = "h"
		expected = "\x1b[200~" + normalized + "\x1b[201~"
	}
	// A bounded public reader reports only byte counts on failure, never input.
	script := fmt.Sprintf(`import os, termios, tty, select, signal, time
old = termios.tcgetattr(0)
signal.alarm(15)
got = bytearray()
try:
    tty.setraw(0)
    os.write(1, b"\x1b[?2004%s\x1b[2J\x1b[HPASTE_READY\n")
    expected = bytes.fromhex(%q)
    until = time.monotonic() + 5
    while len(got) < len(expected) and time.monotonic() < until:
        if select.select([0], [], [], 0.1)[0]:
            data = os.read(0, len(expected)-len(got))
            if not data: break
            got.extend(data)
    extra = bool(select.select([0], [], [], 0.15)[0])
finally:
    termios.tcsetattr(0, termios.TCSANOW, old)
    os.write(1, b"\x1b[?2004l")
print("PASTE_BYTES_" + str(len(got)), flush=True)
print("PASTE_OK" if got == expected and not extra else "PASTE_BAD", flush=True)
`, mode, hex.EncodeToString([]byte(expected)))
	path := filepath.Join(t.TempDir(), "public_paste_reader.py")
	if e := os.WriteFile(path, []byte(script), 0600); e != nil {
		t.Fatal(e)
	}
	eventShellCommand(t, f, "python3 '"+strings.ReplaceAll(path, "'", "'\\''")+"'")
	waitPublicMarker(t, f, "PASTE_READY")
	ctx, stop := context.WithTimeout(context.Background(), 12*time.Second)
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
	result, e := c.SubmitPaste(ctx, text)
	if e != nil || result.State != terminal.InputWritten || !result.CreditReturned {
		until := time.Now().Add(6 * time.Second)
		count := "unobserved"
		for time.Now().Before(until) {
			plain := f.command("capture-pane", "-p", "-t", f.options.Session)
			if match := regexp.MustCompile(`PASTE_BYTES_([0-9]+)`).FindSubmatch(plain); len(match) == 2 {
				count = string(match[1])
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatalf("native paste incomplete: observed_bytes=%s expected_bytes=%d result=%v error=%v", count, len(expected), result, e)
	}
	waitPublicMarker(t, f, "PASTE_OK")
	items := uint64(1)
	if len(expected) > 65536 {
		items = 2
	}
	if result.QueuedItems != items {
		t.Fatal("native paste item count changed", result)
	}
	t.Logf("content_bytes=%d reader_matched_bytes=%d native_written_items=%d", len(text), len(expected), result.QueuedItems)
	c.Close()
	endpointShellMarker(t, f, `test "$$" = "$ASD_PASTE_PID" && printf '\033[HPASTE_AFTER_%s\n' "$ASD_PASTE_TOKEN"`, "PASTE_AFTER_kept")
}
