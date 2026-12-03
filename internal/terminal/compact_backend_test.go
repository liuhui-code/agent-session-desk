//go:build !windows

package terminal_test

import (
	"context"
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

type idleWireConn struct {
	net.Conn
	mu                                                    sync.Mutex
	total, line, records, jsonRecords, ncRecords, maxLine int
	prefix                                                [2]byte
}

func (c *idleWireConn) Read(p []byte) (int, error) {
	n, err := c.Conn.Read(p)
	c.mu.Lock()
	defer c.mu.Unlock()
	c.total += n
	for _, b := range p[:n] {
		if c.line < 2 {
			c.prefix[c.line] = b
		}
		c.line++
		if b == '\n' {
			c.records++
			if c.prefix[0] == '{' {
				c.jsonRecords++
			}
			if c.prefix == [2]byte{'N', 'C'} {
				c.ncRecords++
			}
			c.maxLine = max(c.maxLine, c.line)
			c.line = 0
			c.prefix = [2]byte{}
		}
	}
	return n, err
}
func (c *idleWireConn) stats() map[string]any {
	c.mu.Lock()
	defer c.mu.Unlock()
	return map[string]any{"actual_read_bytes": c.total, "completed_records": c.records, "json_records": c.jsonRecords, "nc_records": c.ncRecords, "max_completed_record_bytes_including_lf": c.maxLine, "incomplete_record_bytes": c.line, "stream_limit": terminal.MaxFrameBytes, "declared_wire_length": nil, "raw_content_retained": false}
}
func TestCompactActualBackend(t *testing.T) {
	binary := os.Getenv("ASD_COMPACT_BACKEND")
	if binary == "" {
		t.Skip("set ASD_COMPACT_BACKEND to an isolated candidate executable")
	}
	root := t.TempDir()
	config := filepath.Join(root, "config")
	if err := os.WriteFile(config, nil, 0600); err != nil {
		t.Fatal(err)
	}
	env := []string{"PATH=/usr/bin:/bin", "HOME=" + root, "USERPROFILE=" + root, "TMPDIR=" + root, "SHELL=/bin/sh", "TERM=xterm-256color", "LANG=C", "PSMUX_NO_WARM=1", "PSMUX_ALLOW_NESTING=1", "PSMUX_DATA_DIR=" + filepath.Join(root, "registry"), "PSMUX_CONFIG_FILE=" + config, "XDG_CONFIG_HOME=" + filepath.Join(root, "config-home"), "XDG_STATE_HOME=" + filepath.Join(root, "state")}
	namespace, session := "asd_idle_probe", "isolated_shell"
	command := func(args ...string) ([]byte, error) {
		ctx, stop := context.WithTimeout(context.Background(), 10*time.Second)
		defer stop()
		c := exec.CommandContext(ctx, binary, append([]string{"-L", namespace}, args...)...)
		c.Dir = root
		c.Env = env
		return c.CombinedOutput()
	}
	if out, err := command("new-session", "-d", "-s", session, "-c", root, "-x", "120", "-y", "32", "--", "/bin/sh", "-i"); err != nil {
		t.Fatalf("owned shell start failed: %v (%d diagnostic bytes omitted)", err, len(out))
	}
	defer func() {
		out, err := command("kill-session", "-t", session)
		t.Logf("owned cleanup command error=%v output_bytes=%d", err, len(out))
	}()
	if out, err := command("set-option", "-g", "mouse", "on"); err != nil {
		t.Fatalf("owned mouse configuration failed: %v (%d bytes omitted)", err, len(out))
	}
	// Direct registry access is confined to this unique test root. Never log keys or endpoints.
	base := filepath.Join(root, "registry") + "\\" + namespace + "__" + session
	key, err := os.ReadFile(base + ".key")
	if err != nil {
		t.Fatal(err)
	}
	port, err := os.ReadFile(base + ".port")
	if err != nil {
		t.Fatal(err)
	}
	out, err := command("list-panes", "-t", session, "-F", "#{pane_id} #{pane_pid} #{pane_dead}")
	if err != nil {
		t.Fatalf("owned pane query failed: %v (%d bytes omitted)", err, len(out))
	}
	fields := strings.Fields(string(out))
	if len(fields) < 1 {
		t.Fatal("unexpected owned identity shape", len(fields))
	}
	pane, e1 := strconv.Atoi(strings.TrimPrefix(fields[0], "%"))
	pid := 0
	if e1 != nil {
		t.Fatal("invalid owned pane identity")
	}
	before := string(out)
	var wire *idleWireConn
	dial := func(ctx context.Context) (net.Conn, error) {
		conn, e := (&net.Dialer{}).DialContext(ctx, "tcp", net.JoinHostPort("127.0.0.1", strings.TrimSpace(string(port))))
		if e != nil {
			return nil, e
		}
		wire = &idleWireConn{Conn: conn}
		return wire, nil
	}
	live, err := terminal.DialPSMux(context.Background(), dial, terminal.PSMuxOptions{Key: strings.TrimSpace(string(key)), Session: session, Pane: pane, Width: 120, Height: 32})
	if err != nil {
		t.Fatal(err)
	}
	defer live.Close()
	// The fixed backend does not expose pane_pid on this platform; ask only
	// our own shell for $$, then retain numeric identity rather than frame text.
	pc, pcancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer pcancel()
	if err = live.SendText(pc, "printf 'ASD_OWNED_PID=%s\\n' $$"); err == nil {
		err = live.SendKey(pc, "Enter")
	}
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(`ASD_OWNED_PID=([0-9]+)`)
	for pid == 0 {
		frame, e := live.Next(pc)
		if e != nil {
			t.Fatal(e)
		}
		for _, row := range frame.Rows {
			var text strings.Builder
			for _, r := range row.Runs {
				text.WriteString(r.Text)
			}
			if m := re.FindStringSubmatch(text.String()); len(m) > 1 {
				pid, _ = strconv.Atoi(m[1])
			}
		}
	}
	var shell *os.Process
	shell, _ = os.FindProcess(pid)
	alive := func() bool { return shell != nil && shell.Signal(syscall.Signal(0)) == nil }

	start := time.Now()
	t.Logf("owned connection session=%s pane=%d shell_pid=%d shell_alive=%t no_Agent=true", session, pane, pid, alive())
	snapshot := func(stage string) {
		b, _ := json.Marshal(map[string]any{"stage": stage, "elapsed_seconds": time.Since(start).Seconds(), "wire": wire.stats(), "session": session, "pane": pane, "shell_pid": pid, "shell_alive": alive(), "asd_run_id": nil})
		t.Log(string(b))
	}
	snapshot("start")
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	seconds := 0
	if value := os.Getenv("ASD_COMPACT_IDLE_SECONDS"); value != "" {
		seconds, _ = strconv.Atoi(value)
	}
	for i := 0; i < seconds; i++ {
		<-ticker.C
		// First 15 seconds are strict silence; thereafter mirror periodic dump-state.
		if i >= 15 {
			c, cancel := context.WithTimeout(context.Background(), time.Second)
			err = live.Refresh(c)
			cancel()
			if err != nil {
				snapshot("first_failure")
				t.Fatal(err)
			}
		}
		c, cancel := context.WithTimeout(context.Background(), time.Millisecond*5)
		_, err = live.Next(c)
		cancel()
		if err != nil && err != context.DeadlineExceeded {
			snapshot("first_failure")
			t.Fatal(err)
		}
		if i == 14 || i == 59 || i == 119 {
			snapshot("idle")
		}
	}
	snapshot("idle_complete")
	c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err = live.SendText(c, "printf 'ASD_IDLE_%s\\n' READY"); err == nil {
		err = live.SendKey(c, "Enter")
	}
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for !found {
		var s terminal.Screen
		s, err = live.Next(c)
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range s.Rows {
			var b strings.Builder
			for _, r := range row.Runs {
				b.WriteString(r.Text)
			}
			found = found || strings.Contains(b.String(), "ASD_IDLE_READY")
		}
	}
	after, e := command("list-panes", "-t", session, "-F", "#{pane_id} #{pane_pid} #{pane_dead}")
	if e != nil || string(after) != before || !alive() {
		t.Fatal("owned shell identity changed after idle")
	}
	snapshot("post_idle_command_accepted_same_shell")
	{
		// A separate control, not the idle scenario: explicit copy mode at a large
		// but product-supported viewport serializes legacy per-cell content.
		cc, closeCC := context.WithTimeout(context.Background(), 8*time.Second)
		defer closeCC()
		if err = live.Resize(cc, 191, 69); err != nil {
			t.Fatal(err)
		}
		for {
			sc, e := live.Next(cc)
			if e != nil {
				t.Fatal(e)
			}
			if sc.Width == 191 && sc.Height == 69 {
				break
			}
		}
		copyStart := time.Now()
		if err = live.EnterCopyMode(cc); err != nil {
			t.Fatal(err)
		}
		var copyScreen terminal.Screen
		for !copyScreen.CopyMode {
			copyScreen, err = live.Next(cc)
			if err != nil {
				t.Fatal("191x69 copy view failed", err)
			}
		}
		failureMS := time.Since(copyStart).Seconds() * 1000
		snapshot("compact_copy_received")
		raw, e := command("dump-state", "-t", session)
		if e != nil {
			t.Fatal("owned dump-state failed", e)
		}
		var meta struct {
			Layout struct {
				Rows, Cols, ID int
				Copy           bool            `json:"copy_mode"`
				Content        json.RawMessage `json:"content"`
				Runs           json.RawMessage `json:"rows_v2"`
			} `json:"layout"`
			Session string `json:"session_name"`
		}
		if json.Unmarshal(raw, &meta) != nil || meta.Session != session || meta.Layout.ID != pane || !meta.Layout.Copy {
			t.Fatal("invalid diagnostic frame metadata")
		}
		backendPIDRaw, _ := os.ReadFile(base + ".pid")
		backendPID, _ := strconv.Atoi(strings.Split(strings.TrimSpace(string(backendPIDRaw)), ":")[0])
		process, _ := os.FindProcess(backendPID)
		details := map[string]any{"scenario": "compact_copy_control_not_idle", "first_complete_copy_ms": failureMS, "independent_dump_finished_since_copy_ms": time.Since(copyStart).Seconds() * 1000, "completed_producer_record_bytes": len(raw), "producer_lf": len(raw) > 0 && raw[len(raw)-1] == '\n', "producer_valid_json": json.Valid(raw), "rows": meta.Layout.Rows, "cols": meta.Layout.Cols, "legacy_content_bytes": len(meta.Layout.Content), "rows_v2_bytes": len(meta.Layout.Runs), "backend_pid": backendPID, "backend_alive": process != nil && process.Signal(syscall.Signal(0)) == nil, "shell_alive": alive(), "copy_mode": copyScreen.CopyMode, "declared_wire_length": nil, "raw_content_retained": false}
		b, _ := json.Marshal(details)
		t.Log(string(b))
		legacy := openLegacyNativePeer(t, string(port), string(key))
		oldLayout, oldBytes := legacy.frame(t, func(m map[string]json.RawMessage) bool { return string(m["copy_mode"]) == "true" })
		var reference struct {
			Layout map[string]json.RawMessage `json:"layout"`
		}
		if json.Unmarshal(raw, &reference) != nil {
			t.Fatal("reference decode")
		}
		assertLayoutSemantics(t, oldLayout, reference.Layout)
		if oldBytes <= terminal.MaxFrameBytes {
			t.Fatal("native legacy copy unexpectedly compact", oldBytes)
		}
		t.Logf("mixed clients: legacy actual copy record=%d bytes; content=%d; same copy geometry/rows/cursor", oldBytes, len(oldLayout["content"]))
		if len(copyScreen.Rows) == 0 || copyScreen.Width != 191 || copyScreen.Height != 69 {
			t.Fatal("copy geometry lost")
		}
		if err = live.SendKey(cc, "Escape"); err != nil {
			t.Fatal(err)
		}
		for copyScreen.CopyMode {
			copyScreen, err = live.Next(cc)
			if err != nil {
				t.Fatal(err)
			}
		}
		if err = live.BeginCopyDrag(cc, 0, 1, 4, 1); err != nil {
			t.Fatal(err)
		}
		for copyScreen.Selection == nil {
			copyScreen, err = live.Next(cc)
			if err != nil {
				t.Fatal(err)
			}
		}
		if copyScreen.Selection.StartCol != 0 || copyScreen.Selection.EndCol != 4 {
			t.Fatal("selection changed", copyScreen.Selection)
		}
		selected, selectedBytes := legacy.frame(t, func(m map[string]json.RawMessage) bool {
			return string(m["sel_start_col"]) == "0" && string(m["sel_end_col"]) == "4"
		})
		fresh, e := command("dump-state", "-t", session)
		if e != nil || json.Unmarshal(fresh, &reference) != nil {
			t.Fatal("selection reference unavailable")
		}
		assertLayoutSemantics(t, selected, reference.Layout)
		t.Logf("mixed clients: identical actual selected rows and metadata; legacy bytes=%d", selectedBytes)
		legacy.Close()
		if err = live.SendKey(cc, "Escape"); err != nil {
			t.Fatal(err)
		}
		for copyScreen.CopyMode {
			copyScreen, err = live.Next(cc)
			if err != nil {
				t.Fatal(err)
			}
		}
		if err = live.SendText(cc, "printf 'ASD_AFTER_COPY_%s\\n' READY"); err == nil {
			err = live.SendKey(cc, "Enter")
		}
		if err != nil {
			t.Fatal(err)
		}
		for {
			copyScreen, err = live.Next(cc)
			if err != nil {
				t.Fatal(err)
			}
			var body strings.Builder
			for _, row := range copyScreen.Rows {
				for _, run := range row.Runs {
					body.WriteString(run.Text)
				}
			}
			if strings.Contains(body.String(), "ASD_AFTER_COPY_READY") {
				break
			}
		}
		t.Log("copy selection, exit and subsequent original shell input passed")
		semanticCtx, semanticCancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer semanticCancel()
		wait := func(test func(terminal.Screen) bool) terminal.Screen {
			t.Helper()
			for {
				value, e := live.Next(semanticCtx)
				if e != nil {
					raw, queryErr := command("dump-state", "-t", session)
					var receipt struct {
						Layout struct {
							Rows []terminal.Row `json:"rows_v2"`
						} `json:"layout"`
					}
					json.Unmarshal(raw, &receipt)
					u, l := false, false
					for _, row := range receipt.Layout.Rows {
						for _, run := range row.Runs {
							u = u || strings.Contains(run.Text, "中文")
							l = l || run.Link != nil
						}
					}
					t.Logf("independent owned frame: err=%v bytes=%d unicode=%t link=%t shell_alive=%t", queryErr, len(raw), u, l, alive())
					t.Fatal(e)
				}
				if test(value) {
					return value
				}
			}
		}
		if err = live.SendText(semanticCtx, `printf '\033]8;;file:///C:/asd-fixture/notes.md\033\\\344\270\255\346\226\207 e\314\201 \360\237\230\200\033]8;;\033\\\n'`); err == nil {
			err = live.SendKey(semanticCtx, "Enter")
		}
		if err != nil {
			t.Fatal(err)
		}
		t.Log("awaiting actual OSC8 / Unicode frame")
		var unicodeSeen, linkSeen bool
		var linkRuns int
		defer func() {
			t.Logf("synthetic observed unicode=%t explicit_link=%t linked_runs_observed=%d", unicodeSeen, linkSeen, linkRuns)
		}()
		linked := wait(func(value terminal.Screen) bool {
			for _, row := range value.Rows {
				for _, run := range row.Runs {
					unicodeSeen = unicodeSeen || strings.Contains(run.Text, "中文")
					if run.Link != nil {
						linkSeen = true
						linkRuns++
					}
					if strings.Contains(run.Text, "中文") && run.Link != nil && *run.Link == "file:///C:/asd-fixture/notes.md" {
						return true
					}
				}
			}
			return false
		})
		if linked.Width != 191 {
			t.Fatal("linked frame geometry")
		}
		if err = live.EnterCopyMode(semanticCtx); err != nil {
			t.Fatal(err)
		}
		wait(func(value terminal.Screen) bool { return value.CopyMode })
		if err = live.SendKey(semanticCtx, "/"); err != nil {
			t.Fatal(err)
		}
		t.Log("awaiting actual copy search prompt")
		prompt := wait(func(value terminal.Screen) bool { return value.CopyPrompt != nil })
		if prompt.Cursor.Visible {
			t.Fatal("search exposed live cursor")
		}
		if err = live.SendText(semanticCtx, "ASD_AFTER_COPY_READY"); err == nil {
			err = live.SendKey(semanticCtx, "Enter")
		}
		if err != nil {
			t.Fatal(err)
		}
		t.Log("awaiting actual search highlights")
		wait(func(value terminal.Screen) bool { return len(value.CopyHighlights) > 0 })
		if err = live.Resize(semanticCtx, 500, 200); err != nil {
			t.Fatal(err)
		}
		large := wait(func(value terminal.Screen) bool { return value.Width == 500 && value.Height == 200 && value.CopyMode })
		if len(large.Rows) != 200 {
			t.Fatal("large viewport rows lost")
		}
		snapshot("unicode_osc8_search_500x200")
		if err = live.SendKey(semanticCtx, "Escape"); err != nil {
			t.Fatal(err)
		}
		wait(func(value terminal.Screen) bool { return !value.CopyMode })
		if err = live.Resize(semanticCtx, 120, 32); err != nil {
			t.Fatal(err)
		}
		wait(func(value terminal.Screen) bool { return value.Width == 120 && value.Height == 32 })
		t.Log("actual Unicode/combining/emoji, OSC 8, search prompt/highlights and resize 191x69 -> 500x200 -> 120x32 passed")

		after, e = command("list-panes", "-t", session, "-F", "#{pane_id} #{pane_pid} #{pane_dead}")
		if e != nil || string(after) != before || !alive() {
			t.Fatal("copy failure ended owned original shell")
		}
		if os.Getenv("ASD_COMPACT_DENSE") == "1" {
			exerciseCompactProducerLimit(t, live, alive)
		}
	}
}
