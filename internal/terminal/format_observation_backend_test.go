//go:build !windows

package terminal_test

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Real owned PTY -> OSC parser -> AUTH/CONTROL format worker -> same shell.
// Public synthetic metadata only; no Agent, user paths or Windows claim.
func TestNativeFormatMetadataPreservesUnicodeRefusesWholeOversizeAndKeepsShell(t *testing.T) {
	binary := os.Getenv("ASD_FORMAT_OBSERVATION_BACKEND")
	if binary == "" {
		t.Skip("explicit isolated format-observation runtime required")
	}
	t.Setenv("ASD_CONTROL_RECORDS_BACKEND", binary)
	f, control, reader := controlRecordsFixture(t)
	endpointShellMarker(t, f, `stty -echo; ASD_OBSERVATION_PID=$$; printf '\033[HOBSERVATION_BASE\n'`, "OBSERVATION_BASE")
	generation := 0
	install := func(path, command string) {
		t.Helper()
		file := filepath.Join(t.TempDir(), "public-osc")
		body := "\x1b]9;9;" + path + "\a\x1b]633;E;" + command + "\a"
		if err := os.WriteFile(file, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		generation++
		marker := fmt.Sprintf("OBSERVATION_INSTALLED_%d", generation)
		quoted := "'" + strings.ReplaceAll(file, "'", "'\\''") + "'"
		endpointShellMarker(t, f, "cat "+quoted+`; printf '\033[2J\033[H`+marker+`\n'`, marker)
	}
	query := func(variable string, failed bool, want string) {
		t.Helper()
		if _, err := fmt.Fprintf(control, "display-message -p '#{%s}'\n", variable); err != nil {
			t.Fatal(err)
		}
		bad, body, err := metadataControlReply(reader)
		if err != nil || bad != failed || !strings.Contains(body, want) {
			t.Fatalf("format metadata outcome mismatch: variable=%s error=%v failed=%t reply_bytes=%d", variable, err, bad, len(body))
		}
	}
	install("/public/界 space/🐈", "PUBLIC_AGENT界")
	query("pane_path", false, "/public/界 space/🐈\n")
	query("pane_current_path", false, "/public/界 space/🐈\n")
	query("pane_current_command", false, "PUBLIC_AGENT界\n")
	install("/public/"+strings.Repeat("p", 128*1024), "PUBLIC_AGENT界")
	query("=1:#{pane_path}", true, "terminal format resource limit")
	query("=1:#{pane_current_path}", true, "terminal format resource limit")
	install("/public/restored", "PUBLIC_AGENT界")
	query("pane_current_path", false, "/public/restored\n")
	if _, err := io.WriteString(control, "display-message -p PUBLIC_CONNECTION_KEPT\n"); err != nil {
		t.Fatal(err)
	}
	if failed, body, err := metadataControlReply(reader); err != nil || failed || !strings.Contains(body, "\nPUBLIC_CONNECTION_KEPT\n") {
		t.Fatal("refusal retired original command connection", err)
	}
	endpointShellMarker(t, f, `test "$$" = "$ASD_OBSERVATION_PID" && printf '\033[HOBSERVATION_ORIGINAL_SHELL\n'`, "OBSERVATION_ORIGINAL_SHELL")
}

// A CONTROL observer also receives raw PTY notifications. Discard only those
// complete records, with bounded total scanning, without retaining their body.
func metadataControlReply(reader *bufio.Reader) (bool, string, error) {
	var result strings.Builder
	start, output := true, false
	for total := 0; total < 2*1024*1024; {
		part, err := reader.ReadSlice('\n')
		total += len(part)
		if total > 2*1024*1024 {
			return false, "", io.ErrShortBuffer
		}
		if start {
			output = bytes.HasPrefix(part, []byte("%output ")) || bytes.HasPrefix(part, []byte("%extended-output "))
		}
		if !output {
			if result.Len()+len(part) > 8192 {
				return false, "", io.ErrShortBuffer
			}
			result.Write(part)
		}
		if err == bufio.ErrBufferFull {
			start = false
			continue
		}
		if err != nil {
			return false, "", err
		}
		if !output && start {
			if bytes.HasPrefix(part, []byte("%error ")) {
				return true, result.String(), nil
			}
			if bytes.HasPrefix(part, []byte("%end ")) {
				return false, result.String(), nil
			}
		}
		start = true
	}
	return false, "", io.ErrShortBuffer
}
