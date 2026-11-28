//go:build windows

package backend

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/session"
)

func TestWindowsPsmuxNativeRangeRead(t *testing.T) {
	h := newNativeHarness(t)
	product := os.Getenv("ASD_PRODUCT_TEST_BINARY")
	if product == "" {
		t.Fatal("range read requires ASD_PRODUCT_TEST_BINARY")
	}
	if bundle := os.Getenv("ASD_TERMINAL_BUNDLE_TEST_DIR"); bundle != "" {
		h.opts.TerminalBundle = bundle
		h.opts.Binary = ""
		var err error
		h.b, err = New(h.opts)
		if err != nil {
			t.Fatal(err)
		}
		h.opts.Binary = h.b.bin // CLI control calls target this already-running backend.
	}
	state := filepath.Join(h.dir, "state")
	call := func(args ...string) []byte {
		t.Helper()
		global := []string{"--state-dir", state}
		out, err := h.productCommand(product, append(global, args...)...)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	var originals []session.Session
	var handles []syscall.Handle
	var reports []string
	for _, name := range []string{"RANGE_A", "RANGE_B"} {
		launch, report := h.launch(name, name)
		s := h.start(launch)
		originals = append(originals, s)
		reports = append(reports, report)
		event := fixtureEvent(t, h.ctx, report, "started", "")
		handle, err := syscall.OpenProcess(syscall.SYNCHRONIZE, false, uint32(event.PID))
		if err != nil {
			t.Fatal(err)
		}
		handles = append(handles, handle)
		defer syscall.CloseHandle(handle)
		live, err := h.b.OpenTerminal(h.ctx, s, 120, 32)
		if err != nil {
			t.Fatal(err)
		}
		var seed strings.Builder
		for i := 0; i < 80; i++ {
			fmt.Fprintf(&seed, "%s_%03d\r", name, i)
		}
		err = live.SendText(h.ctx, seed.String())
		closeErr := live.Close()
		if err != nil || closeErr != nil {
			t.Fatalf("one seed write/close: %v %v", err, closeErr)
		}
		fixtureEvent(t, h.ctx, report, "input", name+"_079")
		h.waitPreview(s, name+"_079")
	}
	var before []session.Session
	if err := json.Unmarshal(call("list", "--json"), &before); err != nil || len(before) != 2 {
		t.Fatalf("original list: %+v %v", before, err)
	}
	a := originals[0]
	history, err := h.b.CaptureRange(h.ctx, a, -10, -1)
	if err != nil {
		t.Fatal(err)
	}
	visible, err := h.b.CaptureRange(h.ctx, a, 0, 3)
	if err != nil {
		t.Fatal(err)
	}
	crossed, err := h.b.CaptureRange(h.ctx, a, -2, 1)
	if err != nil {
		t.Fatal(err)
	}
	rows := func(text string) []string { return strings.Split(strings.TrimSuffix(text, "\n"), "\n") }
	hr, vr, cr := rows(history.Text), rows(visible.Text), rows(crossed.Text)
	if len(hr) != 10 || len(vr) != 4 || len(cr) != 4 {
		t.Fatalf("range rows: %d/%d/%d", len(hr), len(vr), len(cr))
	}
	want := strings.Join(append(append([]string{}, hr[len(hr)-2:]...), vr[:2]...), "\n") + "\n"
	if crossed.Text != want || !strings.Contains(crossed.Text, "RANGE_A") || strings.Contains(crossed.Text, "RANGE_B") {
		t.Fatalf("history/screen crossing: got %q want %q", crossed.Text, want)
	}
	var captures []json.RawMessage
	for i := 0; i < 2; i++ {
		raw := call("read", "--start-line", "-2", "--end-line", "1", a.ID)
		captures = append(captures, raw)
		var r struct {
			session.OutputRecord
			StartLine int `json:"start_line"`
			EndLine   int `json:"end_line"`
			Requested struct {
				Start int `json:"start_line"`
				End   int `json:"end_line"`
			} `json:"requested_range"`
		}
		if err := json.Unmarshal(raw, &r); err != nil {
			t.Fatal(err)
		}
		if r.Text != crossed.Text || r.SessionID != a.ID || r.RunID != a.RunID || r.Complete || r.Truncated || r.Requested.Start != -2 || r.Requested.End != 1 || r.StartLine != 1 || r.EndLine != 5 {
			t.Fatalf("CLI range response: %s", raw)
		}
		var saved []session.OutputRecord
		if err := json.Unmarshal(call("output", a.RunID), &saved); err != nil || len(saved) == 0 || saved[0].ID != r.ID || saved[0].Text != r.Text {
			t.Fatalf("offline saved range: %+v %v", saved, err)
		}
	}
	legacy := call("read", "--lines", "60", a.ID)
	if !bytes.Contains(legacy, []byte("RANGE_A_079")) || bytes.Contains(legacy, []byte("requested_range")) {
		t.Fatalf("legacy read changed: %s", legacy)
	}
	var after []session.Session
	if err := json.Unmarshal(call("list", "--json"), &after); err != nil {
		t.Fatal(err)
	}
	for i, s := range originals {
		if _, err := findNativeSession(after, s); err != nil {
			t.Fatal(err)
		}
		events, err := readNativeEvents(reports[i])
		if err != nil {
			t.Fatal(err)
		}
		inputs := 0
		for _, e := range events {
			if e.Event == "input" {
				inputs++
				if e.Text != fmt.Sprintf("%s_%03d", []string{"RANGE_A", "RANGE_B"}[i], inputs-1) {
					t.Fatalf("input changed: %+v", e)
				}
			}
		}
		if inputs != 80 {
			t.Fatalf("read injected input: %d", inputs)
		}
	}
	evidence := struct {
		Originals                 []session.Session `json:"originals"`
		History, Visible, Crossed session.Preview
		Reads                     []json.RawMessage `json:"reads"`
		InputCounts               []int             `json:"input_counts"`
	}{originals, history, visible, crossed, captures, []int{80, 80}}
	if destination := os.Getenv("ASD_NATIVE_EVIDENCE_DIR"); destination != "" {
		data, _ := json.MarshalIndent(evidence, "", "  ")
		if err := os.WriteFile(filepath.Join(destination, "range-observations.json"), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	for i, s := range originals {
		call("stop", s.ID)
		delete(h.owned, s.BackendID)
		waitNative(t, h.ctx, "original fixture ended", func(context.Context) error {
			status, err := syscall.WaitForSingleObject(handles[i], 0)
			if err != nil {
				return err
			}
			if status != syscall.WAIT_OBJECT_0 {
				return fmt.Errorf("original fixture still running")
			}
			return nil
		})
	}
	if items, err := h.b.List(h.ctx); err != nil || len(items) != 0 {
		t.Fatalf("private backend remains: %+v %v", items, err)
	}
	t.Log("2 original Runs, 160 seed inputs, 10/4/4 history/screen/crossing rows, two unchanged reads, offline records and normal stops passed")
}
