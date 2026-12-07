//go:build !windows

package terminal_test

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"testing"
	"time"
)

func controlRecordsFixture(t *testing.T) (writerFixture, net.Conn, *bufio.Reader) {
	t.Helper()
	binary := os.Getenv("ASD_CONTROL_RECORDS_BACKEND")
	if binary == "" {
		t.Skip("explicit isolated native CONTROL runtime required")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	f := ownedWriterFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	c, err := f.dial(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	c.SetDeadline(time.Now().Add(15 * time.Second))
	r := bufio.NewReader(c)
	if _, err = fmt.Fprintf(c, "AUTH %s\n", f.options.Key); err != nil {
		t.Fatal("auth write failed")
	}
	if ack, err := r.ReadString('\n'); err != nil || ack != "OK\n" {
		t.Fatal("auth did not complete")
	}
	if _, err = io.WriteString(c, "CONTROL\n"); err != nil {
		t.Fatal(err)
	}
	if ready, err := r.ReadString('\n'); err != nil || ready != "\n" {
		t.Fatal("CONTROL not ready")
	}
	return f, c, r
}

func controlBlocks(t *testing.T, r *bufio.Reader, count int) string {
	t.Helper()
	var data strings.Builder
	for data.Len() <= 256*1024 {
		line, err := r.ReadString('\n')
		if err != nil {
			t.Fatalf("complete CONTROL reply missing: %v (%d bytes)", err, data.Len())
		}
		data.WriteString(line)
		if strings.HasPrefix(line, "%error ") {
			t.Fatal("CONTROL command failed")
		}
		if strings.HasPrefix(line, "%end ") {
			count--
			if count == 0 {
				return data.String()
			}
		}
	}
	t.Fatal("CONTROL observation bound exceeded")
	return ""
}

// Actual AUTH, command parser, Main, original PTY and TCP writer. No terminal
// body, authentication material, process endpoint or user data is logged.
func TestControlCompleteRecordsPreserveQuotesAndPartialUnicodeAcrossReadTimeout(t *testing.T) {
	_, c, r := controlRecordsFixture(t)
	const command = "display-message -p 'PUBLIC;QUOTED'; display-message -p 'PUBLIC界🙂'\n"
	at := strings.Index(command, "界") + 1
	if _, err := io.WriteString(c, command[:at]); err != nil {
		t.Fatal(err)
	}
	// The original CONTROL socket's read timeout is five seconds. This delay
	// crosses it once, without extending the new absolute 30s partial deadline.
	time.Sleep(5300 * time.Millisecond)
	if _, err := io.WriteString(c, command[at:]); err != nil {
		t.Fatal("partial record connection was lost")
	}
	text := controlBlocks(t, r, 2)
	for _, value := range []string{"PUBLIC;QUOTED\n", "PUBLIC界🙂\n"} {
		if strings.Count(text, value) != 1 {
			t.Fatal("complete original command reply absent or repeated")
		}
	}
}

func TestControlPartialEOFNeverInjectsIntoOriginalShell(t *testing.T) {
	f, c, r := controlRecordsFixture(t)
	const marker = "PUBLIC_EOF_MUST_NOT_REACH_SHELL"
	if _, err := io.WriteString(c, "send-keys -l '"+marker+"'"); err != nil {
		t.Fatal(err)
	}
	tcp, ok := c.(*net.TCPConn)
	if !ok {
		t.Fatal("real TCP fixture required")
	}
	if err := tcp.CloseWrite(); err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(io.Discard, io.LimitReader(r, 1024*1024)); err != nil {
		t.Fatal("CONTROL did not close at partial EOF")
	}
	// A fresh same-backend command is ordered after CONTROL deregistration.
	text := f.command("capture-pane", "-p", "-t", f.options.Session)
	if strings.Contains(string(text), marker) {
		t.Fatal("unterminated CONTROL command reached original shell")
	}
	f.command("send-keys", "-t", f.options.Session, "-l", "PUBLIC_ORIGINAL_SHELL_STILL_ACCEPTS_INPUT")
	text = f.command("capture-pane", "-p", "-t", f.options.Session)
	if !strings.Contains(string(text), "PUBLIC_ORIGINAL_SHELL_STILL_ACCEPTS_INPUT") {
		t.Fatal("original shell stopped accepting ordinary input")
	}
}

func TestControlOversizedCommandClosesOnlyItsConnection(t *testing.T) {
	f, c, r := controlRecordsFixture(t)
	if _, err := io.WriteString(c, "display-message -p '"+strings.Repeat("x", 64*1024)+"'\n"); err != nil {
		// An immediate reset is also a valid complete-record refusal.
		t.Log("oversized writer observed peer refusal")
	}
	data, err := io.ReadAll(io.LimitReader(r, 256*1024))
	if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
		t.Fatal("oversized command remained connected")
	}
	if strings.Contains(string(data), "%end ") || len(data) >= 256*1024 {
		t.Fatal("oversized command was dispatched or unbounded")
	}
	// No replacement shell or Run is created by rejecting this client.
	output := f.command("display-message", "-p", "-t", f.options.Session, "#{pane_id}")
	if !strings.Contains(string(output), fmt.Sprint(f.options.Pane)) {
		t.Fatal("original pane no longer available")
	}
}
