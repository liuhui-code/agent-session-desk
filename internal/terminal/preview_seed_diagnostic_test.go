//go:build !windows

package terminal_test

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// Public synthetic ingress/output distinction. No private terminal bytes logged.
func TestNativePreviewUnicodeSeedDiagnostic(t *testing.T) {
	binary := os.Getenv("ASD_PREVIEW_SEED_DIAGNOSTIC")
	if binary == "" {
		t.Skip("explicit isolated seed diagnostic required")
	}
	for _, item := range []struct{ name, command string }{
		{"literal_utf8_ingress", `printf '\033[HPREVIEW_界🙂\n'`},
		{"hex_utf8_ingress", `printf '\033[HPREVIEW_界🙂\n'`},
		{"ascii_octal_output", `printf '\033[HPREVIEW_\347\225\214\360\237\231\202\n'`},
	} {
		t.Run(item.name, func(t *testing.T) {
			t.Setenv("ASD_WRITER_BACKEND", binary)
			f := ownedWriterFixture(t)
			if item.name == "hex_utf8_ingress" {
				args := []string{"send-keys", "-t", f.options.Session, "-H"}
				for _, b := range []byte(item.command) {
					args = append(args, fmt.Sprintf("%02x", b))
				}
				f.command(args...)
			} else {
				f.command("send-keys", "-t", f.options.Session, "-l", item.command)
			}
			f.command("send-keys", "-t", f.options.Session, "Enter")
			until := time.Now().Add(500 * time.Millisecond)
			ascii, exact, valid := false, false, false
			for {
				raw := f.command("capture-pane", "-p", "-t", f.options.Session)
				valid = utf8.Valid(raw)
				for _, line := range strings.Split(string(raw), "\n") {
					ascii = ascii || strings.HasPrefix(line, "PREVIEW_")
					exact = exact || strings.HasPrefix(line, "PREVIEW_界🙂")
				}
				if exact || time.Now().After(until) {
					break
				}
				time.Sleep(10 * time.Millisecond)
			}
			t.Logf("public_seed=%s ascii_prefix=%t exact_unicode=%t valid_capture_utf8=%t", item.name, ascii, exact, valid)
			if item.name == "ascii_octal_output" && !exact {
				t.Fatal("controlled Unicode output did not reach capture")
			}
		})
	}
}
