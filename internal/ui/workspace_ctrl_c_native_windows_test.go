//go:build windows

package ui

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/backend"
	"github.com/liuhui-code/agent-session-desk/internal/manager"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/store"
)

func TestWindowsNativeCtrlCIsOneInterruptAndKeepsView(t *testing.T) {
	if os.Getenv("ASD_CTRL_C_BUNDLE") == "" || os.Getenv("ASD_CTRL_C_FIXTURE") == "" {
		t.Skip("explicit isolated Ctrl+C counter and runtime required")
	}
	for _, mode := range []string{"notify", "raw", "exit-two"} {
		t.Run(mode, func(t *testing.T) { nativeCtrlCCounter(t, mode) })
	}
}

func nativeCtrlCCounter(t *testing.T, mode string) {
	bundle, fixture := os.Getenv("ASD_CTRL_C_BUNDLE"), os.Getenv("ASD_CTRL_C_FIXTURE")
	if bundle == "" || fixture == "" {
		t.Skip("explicit isolated Ctrl+C counter and runtime required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	root := t.TempDir()
	id, _ := session.NewID()
	opts := backend.Options{TerminalBundle: bundle, RuntimeDir: filepath.Join(root, "runtime"), Namespace: "asd-int-" + id[:12]}
	b, e := backend.New(opts)
	if e != nil {
		t.Fatal(e)
	}
	kind, location, e := backend.Location(opts)
	if e != nil {
		t.Fatal(e)
	}
	db, e := store.Open(ctx, filepath.Join(root, "state", "metadata.sqlite3"), strings.ToLower(kind+":"+location))
	if e != nil {
		t.Fatal(e)
	}
	mgr := manager.New(b, db)
	report := filepath.Join(root, "interrupts.jsonl")
	original, e := mgr.Start(ctx, session.Launch{Name: "Interrupt Counter", Executable: fixture, Args: []string{report, mode}, Dir: root})
	if e != nil {
		db.Close()
		t.Fatal(e)
	}
	var h *workspaceHarness
	defer func() {
		if h != nil {
			h.m.Close()
		}
		c, x := context.WithTimeout(context.Background(), 15*time.Second)
		defer x()
		if err := mgr.Stop(c, original); err != nil {
			t.Error(err)
		}
		db.Close()
	}()
	h = newWorkspaceHarness(t, mgr)
	until := func(check func() bool) {
		t.Helper()
		timer := time.NewTimer(15 * time.Second)
		defer timer.Stop()
		for !check() {
			select {
			case msg := <-h.messages:
				h.send(msg)
			case <-timer.C:
				t.Fatalf("native counter timeout: %v", h.m.workspace.err)
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
		}
	}
	until(func() bool {
		return h.m.workspace.conn != nil && !h.m.workspace.busy && h.m.workspace.pending == 0 && strings.Contains(h.m.View().Content, "INTERRUPT_PROBE_READY")
	})
	read := func() ([]map[string]any, error) {
		raw, err := os.ReadFile(report)
		if err != nil {
			return nil, err
		}
		var rows []map[string]any
		for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
			var row map[string]any
			if e := json.Unmarshal([]byte(line), &row); e != nil {
				return nil, e
			}
			rows = append(rows, row)
		}
		return rows, nil
	}
	before, e := read()
	if e != nil {
		t.Fatal(e)
	}
	t.Logf("original mode=%v focus=%v transition=%v", before[0]["mode"], h.m.workspace.focused, h.m.workspace.transition)
	h.send(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	until(func() bool { return h.m.workspace.pending == 0 || h.m.workspace.err != nil })
	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()
sampling:
	for {
		select {
		case msg := <-h.messages:
			h.send(msg)
		case <-timer.C:
			break sampling
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
	rows, e := read()
	if e != nil {
		t.Fatal(e)
	}
	count, etx := 0, 0
	for _, row := range rows {
		if row["event"] == "interrupt" {
			count++
		}
		if row["event"] == "byte" && row["value"] == float64(3) {
			etx++
		}
	}
	t.Logf("one Ctrl+C actual interrupt count=%d ETX bytes=%d; view error=%v", count, etx, h.m.workspace.err)
	if mode == "raw" {
		if etx != 1 || count != 0 {
			t.Fatalf("raw terminal got %d ETX bytes and %d signals", etx, count)
		}
	} else if count != 1 || etx != 0 {
		t.Fatalf("cooked terminal got %d signals and %d ETX bytes", count, etx)
	}
	if h.m.workspace.err != nil || h.m.workspace.conn == nil || h.m.closed {
		t.Fatal("Ctrl+C revoked a still-running counter view")
	}
	if mode == "exit-two" {
		h.send(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
		until(func() bool { return h.m.workspace.err != nil })
		rows, e = read()
		if e != nil {
			t.Fatal(e)
		}
		exited := false
		for _, row := range rows {
			if row["event"] == "exit-after-two" {
				exited = true
			}
		}
		if !exited {
			t.Fatal("counter did not exit after exactly two distinct interrupts")
		}
		for n := 0; n < 30; n++ {
			h.send(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl, IsRepeat: n > 0})
		}
		if h.m.closed || h.m.workspace.transition == workspaceQuit {
			t.Fatal("read-only Ctrl+C quit the manager")
		}
		h.send(tea.KeyPressMsg{Code: 'q', Text: "q"})
		if !h.m.closed {
			t.Fatal("explicit q did not close the read-only manager")
		}
	}
}
