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

func TestWriterBackendSnapshotRefusalLeavesTheOriginalShellRecoverable(t *testing.T) {
	f := ownedWriterFixture(t)
	ctx, stop := context.WithTimeout(context.Background(), 20*time.Second)
	defer stop()
	live, err := terminal.DialPSMux(ctx, f.dial, f.options)
	if err != nil {
		t.Fatal(err)
	}
	defer live.Close()
	// The fixed non-Windows backend intentionally has no pane_pid metadata.
	// Observe the actual shell and a non-exported variable instead of accepting
	// an empty PID or treating backend metadata as a process identity proof.
	readIdentity := func(client *terminal.PSMux, prefix string) string {
		t.Helper()
		for {
			frame, e := client.Next(ctx)
			if e != nil {
				t.Fatal("owned shell identity output unavailable", e)
			}
			for _, row := range frame.Rows {
				var line strings.Builder
				for _, run := range row.Runs {
					line.WriteString(run.Text)
				}
				value := strings.TrimSpace(line.String())
				if !strings.HasPrefix(value, prefix) {
					continue
				}
				pid, owner, ok := strings.Cut(strings.TrimPrefix(value, prefix), ":")
				n, e := strconv.Atoi(pid)
				if !ok || e != nil || n <= 0 || owner != "owned_snapshot" {
					t.Fatal("owned shell identity marker invalid")
				}
				return pid
			}
		}
	}
	identityCommand := "ASD_SNAPSHOT_OWNER=owned_snapshot; printf '\\033[2J\\033[HSNAPSHOT_ORIGINAL:%s:%s\\n' \"$$\" \"$ASD_SNAPSHOT_OWNER\""
	if err = live.SendText(ctx, identityCommand); err == nil {
		err = live.SendKey(ctx, "Enter")
	}
	if err != nil {
		t.Fatal("owned identity input failed", err)
	}
	originalPID := readIdentity(live, "SNAPSHOT_ORIGINAL:")
	// Unlike the Go client, this raw peer does not close itself on a producer
	// error. Require the actual backend writer to send one refusal and EOF.
	raw, err := f.dial(ctx)
	if err != nil {
		t.Fatal("owned raw observer unavailable")
	}
	defer raw.Close()
	if err = raw.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	scan := writerRecordScanner(raw)
	fmt.Fprintf(raw, "AUTH %s\n", f.options.Key)
	if !scan.Scan() || scan.Text() != "OK" {
		t.Fatal("owned raw authentication failed")
	}
	fmt.Fprintln(raw, "PERSISTENT ASD-VIEW-1")
	if !scan.Scan() || scan.Text() != "ASD-VIEW compact-v1 2097152" {
		t.Fatal("owned raw negotiation failed")
	}
	fmt.Fprintln(raw, "dump-state")
	if !scan.Scan() || !strings.HasPrefix(scan.Text(), "{") {
		t.Fatal("owned raw first baseline missing")
	}
	if err = raw.SetDeadline(time.Time{}); err != nil {
		t.Fatal(err)
	}

	python, err := exec.LookPath("python3")
	if err != nil {
		t.Fatal("owned emitter requires local Python")
	}
	script := filepath.Join(t.TempDir(), "owned-grid.py")
	body := `import sys
parts = ['\x1b[2J\x1b[H\x1b]8;;https://example.invalid/' + 'x'*4000 + '\x07']
for row in range(24):
    parts.append('\x1b[%d;1H' % (row+1))
    parts.extend('\x1b[31mx' if col%2==0 else '\x1b[32mx' for col in range(120))
parts.append('\x1b]8;;\x07\x1b[0m\x1b[30;1HREADY_SYNTHETIC_GRID')
sys.stdout.write(''.join(parts))
sys.stdout.flush()
`
	if err = os.WriteFile(script, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	quote := func(value string) string { return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'" }
	if err = live.SendText(ctx, quote(python)+" "+quote(script)); err == nil {
		err = live.SendKey(ctx, "Enter")
	}
	if err != nil {
		t.Fatal("owned emitter input failed", err)
	}
	// Plain capture is independent of JSON view generation. Wait for the finite
	// grid to finish, keeping only a known marker boolean, not its terminal body.
	waitMarker := func(marker string) {
		t.Helper()
		for {
			raw := f.command("capture-pane", "-p", "-t", f.options.Session)
			found := false
			for _, row := range strings.Split(string(raw), "\n") {
				found = found || strings.HasPrefix(row, marker)
			}
			if found {
				return
			}
			if ctx.Err() != nil {
				t.Fatal("owned shell marker not observed")
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	waitMarker("READY_SYNTHETIC_GRID")
	output, commandErr := f.attempt("dump-state", "-t", f.options.Session)
	if commandErr == nil || !strings.Contains(string(output), "terminal resource limit") {
		t.Fatal("typed snapshot did not refuse as a native command")
	}
	for {
		_, err = live.Next(ctx)
		if err != nil {
			break
		}
	}
	if !strings.Contains(err.Error(), "resource budget exhausted") && !strings.Contains(err.Error(), "snapshot above") {
		t.Fatal("view failed outside bounded snapshot/frame checks", err)
	}
	if live.SendText(ctx, "MUST_NOT_REPLAY") == nil {
		t.Fatal("failed view kept input permission")
	}
	if err = raw.SetReadDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	refusals := 0
	for scan.Scan() {
		if scan.Text() == "ASD-VIEW-ERROR resource-limit" {
			refusals++
		} else if refusals != 0 {
			t.Fatal("backend sent a record after terminal producer refusal")
		}
	}
	if scan.Err() != nil || refusals != 1 {
		t.Fatalf("backend must terminate raw observer after one complete refusal: refusals=%d read_failed=%t", refusals, scan.Err() != nil)
	}
	t.Log("actual raw observer: one complete resource refusal followed by backend EOF")
	live.Close()
	memory := f.memoryStats(t)
	until := time.Now().Add(2 * time.Second)
	for memory["snapshot-bytes"] != 0 {
		if time.Now().After(until) {
			t.Fatal("closed failed view retained a snapshot", memory)
		}
		time.Sleep(10 * time.Millisecond)
		memory = f.memoryStats(t)
	}
	if memory["snapshot-refused"] == 0 || memory["snapshot-owner-high"] > memory["snapshot-limit"] || memory["snapshot-bytes"] != 0 || memory["transport-high"] > memory["transport-limit"] {
		t.Fatal("typed snapshot escaped capacity or survived failed capture", memory)
	}
	// Explicitly clear only this owned fixture through the existing native CLI.
	// The product never auto-clears, reconnects, restarts or replays user input.
	reset := "printf '\\033]8;;\\007\\033[0m\\033[2J\\033[HSNAPSHOT_RECOVERY_OK\\n'"
	f.command("send-keys", "-t", f.options.Session, "-l", reset)
	f.command("send-keys", "-t", f.options.Session, "Enter")
	waitMarker("SNAPSHOT_RECOVERY_OK")
	reopened, err := terminal.DialPSMux(ctx, f.dial, f.options)
	if err != nil {
		t.Fatal("original pane could not be reopened", err)
	}
	defer reopened.Close()
	if err = reopened.SendText(ctx, "printf '\\033[2J\\033[HAFTER_SNAPSHOT_INPUT_OK:%s:%s\\n' \"$$\" \"$ASD_SNAPSHOT_OWNER\""); err == nil {
		err = reopened.SendKey(ctx, "Enter")
	}
	if err != nil {
		t.Fatal("original shell input failed", err)
	}
	if readIdentity(reopened, "AFTER_SNAPSHOT_INPUT_OK:") != originalPID {
		t.Fatal("snapshot refusal replaced original shell")
	}
	t.Logf("snapshot refusal: owner_high=%d limit=%d transport_high=%d limit=%d; original shell accepts fresh input", memory["snapshot-owner-high"], memory["snapshot-limit"], memory["transport-high"], memory["transport-limit"])
}
