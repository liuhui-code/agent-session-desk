//go:build windows

package backend

import (
	"os"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

// Explicit separate gate: the official/legacy native suite must not be relabelled
// as evidence for a compact-capable runtime or silently skip after opt-in.
func TestWindowsCompactRuntimeCopyResizeAndOriginalInput(t *testing.T) {
	if os.Getenv("ASD_COMPACT_TEST") != "1" {
		t.Skip("requires isolated compact runtime and fixture; set ASD_COMPACT_TEST=1")
	}
	if os.Getenv("ASD_PSMUX_TEST_BINARY") == "" {
		t.Fatal("compact test requires explicit backend")
	}
	h := newNativeHarness(t)
	if dir := os.Getenv("ASD_COMPACT_BUNDLE"); dir != "" {
		h.opts.Binary = ""
		h.opts.TerminalBundle = dir
		var err error
		h.b, err = New(h.opts)
		if err != nil {
			t.Fatal(err)
		}
	}
	launch, report := h.launch("Compact native original identity")
	s := h.start(launch)
	fixtureEvent(t, h.ctx, report, "started", "")
	live, err := h.b.OpenTerminal(h.ctx, s, 191, 69)
	if err != nil {
		t.Fatal(err)
	}
	defer live.Close()
	p, ok := live.(*terminal.PSMux)
	if !ok || p.Diagnostics().Mode != "compact-v1" {
		t.Fatal("compact negotiation not exercised")
	}
	if p.Diagnostics().SessionID != string(s.ID) || p.Diagnostics().RunID != string(s.RunID) {
		t.Fatal("diagnostic identity changed")
	}
	waitTerminalScreen(t, h.ctx, live, 191, 69)
	if err = p.EnterCopyMode(h.ctx); err != nil {
		t.Fatal(err)
	}
	for {
		screen, e := p.Next(h.ctx)
		if e != nil {
			t.Fatal(e)
		}
		if screen.CopyMode {
			break
		}
	}
	if err = p.Resize(h.ctx, 500, 200); err != nil {
		t.Fatal(err)
	}
	waitTerminalScreen(t, h.ctx, p, 500, 200)
	if err = p.SendKey(h.ctx, "Escape"); err != nil {
		t.Fatal(err)
	}
	for {
		screen, e := p.Next(h.ctx)
		if e != nil {
			t.Fatal(e)
		}
		if !screen.CopyMode {
			break
		}
	}
	if err = p.Resize(h.ctx, 80, 20); err != nil {
		t.Fatal(err)
	}
	waitTerminalScreen(t, h.ctx, p, 80, 20)
	const text = "ASD_COMPACT_NATIVE 中文 🧪 e\u0301"
	if err = p.Paste(h.ctx, text); err == nil {
		err = p.SendKey(h.ctx, "Enter")
	}
	if err != nil {
		t.Fatal(err)
	}
	fixtureEvent(t, h.ctx, report, "input", text)
	rows, err := h.fresh().List(h.ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = findNativeSession(rows, s); err != nil {
		t.Fatal(err)
	}
	d := p.Diagnostics()
	if d.MaxRecordBytes > terminal.MaxFrameBytes || d.Mode != "compact-v1" {
		t.Fatal("wire budget changed", d)
	}
	t.Logf("compact wire: records=%d max=%d limit=%d; original Session/Run/pane retained", d.Sequence, d.MaxRecordBytes, d.Limit)
}
