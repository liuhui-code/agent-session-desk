//go:build !windows

package terminal_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func TestWriterBackendFirstReplyFrameLimitClosesBeforeAnyPushBaseline(t *testing.T) {
	f := ownedWriterFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	marker := func(prefix string) string {
		t.Helper()
		for ctx.Err() == nil {
			for _, row := range strings.Split(string(f.command("capture-pane", "-p", "-t", f.options.Session)), "\n") {
				if strings.HasPrefix(row, prefix) {
					return strings.TrimSpace(strings.TrimPrefix(row, prefix))
				}
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("owned reply marker missing")
		return ""
	}
	send := func(command string) {
		t.Helper()
		f.command("send-keys", "-t", f.options.Session, "-l", command)
		f.command("send-keys", "-t", f.options.Session, "Enter")
	}
	send("ASD_REPLY_OWNER=owned_reply; printf '\\033[2J\\033[HREPLY_BEFORE:%s:%s\\n' \"$$\" \"$ASD_REPLY_OWNER\"")
	original := marker("REPLY_BEFORE:")
	pid, token, ok := strings.Cut(original, ":")
	n, err := strconv.Atoi(pid)
	if !ok || err != nil || n <= 0 || token != "owned_reply" {
		t.Fatal("owned reply shell identity invalid")
	}
	raw, err := f.dial(ctx)
	if err != nil {
		t.Fatal("owned first-reply peer unavailable")
	}
	defer raw.Close()
	if err = raw.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	scan := writerRecordScanner(raw)
	fmt.Fprintf(raw, "AUTH %s\n", f.options.Key)
	if !scan.Scan() || scan.Text() != "OK" {
		t.Fatal("owned first-reply auth failed")
	}
	fmt.Fprintln(raw, "PERSISTENT ASD-VIEW-1")
	if !scan.Scan() || scan.Text() != "ASD-VIEW compact-v1 2097152" {
		t.Fatal("owned first-reply negotiation failed")
	}
	// No dump-state yet: first_frame_ready is false. Therefore no pushed
	// snapshot/refusal may reach this peer, isolating the command reply path.
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(t.TempDir(), "owned-frame-limit.py")
	body := `import sys
parts = ['\x1b[2J\x1b[H\x1b]8;;https://example.invalid/' + 'x'*700 + '\x07']
for row in range(24):
    parts.append('\x1b[%d;1H' % (row+1))
    parts.extend('\x1b[31mx' if col%2==0 else '\x1b[32mx' for col in range(120))
parts.append('\x1b]8;;\x07\x1b[0m\x1b[30;1HREADY_OWNED_REPLY')
sys.stdout.write(''.join(parts))
sys.stdout.flush()
`
	if err = os.WriteFile(script, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	quote := func(value string) string { return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'" }
	send(quote(python) + " " + quote(script))
	marker("READY_OWNED_REPLY")
	if err = raw.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	fmt.Fprintln(raw, "dump-state")
	if !scan.Scan() {
		t.Fatal("owned first reply missing")
	}
	fields := strings.Fields(scan.Text())
	if len(fields) != 4 || fields[0] != "ASD-VIEW-ERROR" || fields[1] != "frame-limit" || fields[3] != "2097152" {
		t.Fatal("fixture did not isolate encoded frame-limit refusal")
	}
	declared, err := strconv.Atoi(fields[2])
	if err != nil || declared <= terminal.MaxFrameBytes {
		t.Fatal("fixture did not exceed unchanged wire limit")
	}
	if scan.Scan() || scan.Err() != nil {
		t.Fatalf("first command refusal did not close before a push baseline: extra_record=%t read_failed=%t", scan.Err() == nil, scan.Err() != nil)
	}
	// This explicit fixture-only recovery preserves the same shell; the product
	// must not auto-clear, restart, reconnect, or replay uncertain input.
	send("printf '\\033]8;;\\007\\033[0m\\033[2J\\033[HREPLY_AFTER:%s:%s\\n' \"$$\" \"$ASD_REPLY_OWNER\"")
	if marker("REPLY_AFTER:") != original {
		t.Fatal("first reply refusal replaced original shell")
	}
	live, err := terminal.DialPSMux(ctx, f.dial, f.options)
	if err != nil {
		t.Fatal("explicit reopen of original shell failed", err)
	}
	defer live.Close()
	if err = live.SendText(ctx, "printf '\\033[HFRESH_REPLY_INPUT_OK\\n'"); err == nil {
		err = live.SendKey(ctx, "Enter")
	}
	if err != nil {
		t.Fatal("fresh input after explicit reopen failed", err)
	}
	for {
		frame, e := live.Next(ctx)
		if e != nil {
			t.Fatal(e)
		}
		if writerRowStarts(frame, "FRESH_REPLY_INPUT_OK") {
			break
		}
	}
	t.Logf("first command reply: frame-limit declared=%d limit=%d; complete refusal then EOF, no push baseline; original shell and fresh input retained", declared, terminal.MaxFrameBytes)
}
