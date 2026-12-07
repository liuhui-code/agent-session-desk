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
)

func TestLegacyPersistentMaximumPasteKeepsOriginalShellAndExactBytes(t *testing.T) {
	binary := os.Getenv("ASD_LEGACY_PASTE_BACKEND")
	if binary == "" {
		t.Skip("explicit isolated legacy paste runtime required")
	}
	for _, bracket := range []bool{false, true} {
		t.Run(fmt.Sprint(bracket), func(t *testing.T) {
			t.Setenv("ASD_WRITER_BACKEND", binary)
			f := ownedWriterFixture(t)
			endpointShellMarker(t, f, `ASD_LEGACY_PASTE_PID=$$; printf '\033[HLEGACY_PASTE_SHELL'`, "LEGACY_PASTE_SHELL")
			text := strings.Repeat("X", 65524) + "\r\n界🐈YYY"
			if len(text) != terminal.MaxInputBytes {
				t.Fatal("fixture does not exercise maximum supported paste")
			}
			expected, mode := strings.ReplaceAll(text, "\r\n", "\r"), "l"
			if bracket {
				expected, mode = "\x1b[200~"+expected+"\x1b[201~", "h"
			}
			path := filepath.Join(t.TempDir(), "public_legacy_paste_reader.py")
			script := fmt.Sprintf(`import os, termios, tty, select, signal, time
old=termios.tcgetattr(0);signal.alarm(15);got=bytearray()
try:
 tty.setraw(0)
 os.write(1,b"\x1b[?2004%s\x1b[2J\x1b[HLEGACY_PASTE_READY\n")
 expected=bytes.fromhex(%q);until=time.monotonic()+5
 while len(got)<len(expected) and time.monotonic()<until:
  if select.select([0],[],[],.1)[0]:
   data=os.read(0,len(expected)-len(got))
   if not data:break
   got.extend(data)
 extra=bool(select.select([0],[],[],.15)[0])
finally:
 termios.tcsetattr(0,termios.TCSANOW,old);os.write(1,b"\x1b[?2004l")
print("LEGACY_PASTE_OK" if got==expected and not extra else "LEGACY_PASTE_BAD",flush=True)
`, mode, hex.EncodeToString([]byte(expected)))
			if err := os.WriteFile(path, []byte(script), 0600); err != nil {
				t.Fatal(err)
			}
			eventShellCommand(t, f, "python3 '"+strings.ReplaceAll(path, "'", "'\\''")+"'")
			waitPublicMarker(t, f, "LEGACY_PASTE_READY")
			ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
			defer cancel()
			conn, err := f.dial(ctx)
			if err != nil {
				t.Fatal(err)
			}
			client, err := terminal.OpenPSMux(ctx, conn, f.options)
			if err != nil {
				t.Fatal(err)
			}
			defer client.Close()
			if err = client.Paste(ctx, text); err != nil {
				t.Fatal("supported legacy paste was not written", err)
			}
			waitPublicMarker(t, f, "LEGACY_PASTE_OK")
			if err = client.SendText(ctx, "test \"$$\" = \"$ASD_LEGACY_PASTE_PID\" && printf '\\033[HLEGACY_PASTE_ORIGINAL_%s\\n' PID\r"); err != nil {
				t.Fatal(err)
			}
			waitPublicMarker(t, f, "LEGACY_PASTE_ORIGINAL_PID")
		})
	}
}
