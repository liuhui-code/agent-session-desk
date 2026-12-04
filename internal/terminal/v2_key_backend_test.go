//go:build !windows

package terminal_test

import (
	"context"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestV2GoKeysReachOriginalForegroundReaderInLiveCursorModes(t *testing.T) {
	for _, application := range []bool{false, true} {
		t.Run(fmt.Sprintf("application-%t", application), func(t *testing.T) {
			f := endpointFixture(t)
			endpointShellMarker(t, f, `ASD_KEYS_PID=$$; ASD_KEYS_TOKEN=kept; printf '\033[2J\033[HKEYS_SHELL\n'`, "KEYS_SHELL")
			cases := v2KeyCases(application)
			var expected strings.Builder
			for _, tc := range cases {
				expected.WriteString(tc.bytes)
			}
			mode := "l"
			if application {
				mode = "h"
			}
			script := fmt.Sprintf(`import os, sys, termios, tty, select, signal
old = termios.tcgetattr(0)
signal.alarm(15)
try:
    tty.setraw(0)
    os.write(1, b"\x1b[?1%s\x1b[2J\x1b[HKEYS_READY\n")
    expected = bytes.fromhex(%q)
    got = sys.stdin.buffer.read(len(expected))
    extra = bool(select.select([0], [], [], 0.15)[0])
finally:
    termios.tcsetattr(0, termios.TCSANOW, old)
    os.write(1, b"\x1b[?1l")
print("KEYS_BYTES_OK" if got == expected and not extra else "KEYS_BYTES_BAD", flush=True)
`, mode, hex.EncodeToString([]byte(expected.String())))
			path := filepath.Join(t.TempDir(), "public_keys_reader.py")
			if e := os.WriteFile(path, []byte(script), 0600); e != nil {
				t.Fatal(e)
			}
			eventShellCommand(t, f, "python3 '"+strings.ReplaceAll(path, "'", "'\\''")+"'")
			waitPublicMarker(t, f, "KEYS_READY")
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
			for i, tc := range cases {
				result, e := c.SubmitKey(ctx, tc.event)
				if e != nil || result.State != terminal.InputWritten || result.Sequence != uint64(i+1) || !result.CreditReturned {
					t.Fatal("native public key case failed", tc.name, result, e)
				}
			}
			waitPublicMarker(t, f, "KEYS_BYTES_OK")
			c.Close()
			endpointShellMarker(t, f, `test "$$" = "$ASD_KEYS_PID" && printf '\033[HKEYS_AFTER_%s\n' "$ASD_KEYS_TOKEN"`, "KEYS_AFTER_kept")
		})
	}
}
