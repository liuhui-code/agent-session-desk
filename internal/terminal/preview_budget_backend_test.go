//go:build !windows

package terminal_test

import (
	"context"
	"encoding/json"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Real authenticated auxiliary preview, original shell and normal v2 view.
// Parser contention is tested separately in the actual Rust producer.
func TestNativeWindowPreviewKeepsBoundedStylesSchemaAndOriginalPane(t *testing.T) {
	binary := os.Getenv("ASD_PREVIEW_BUDGET_BACKEND")
	if binary == "" {
		t.Skip("explicit isolated no-fault runtime required")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	f := ownedWriterFixture(t)
	// The owned LANG=C shell is seeded with ASCII; still assert real Unicode
	// output in both the plain capture and the structured preview below.
	endpointShellMarker(t, f, `ASD_PREVIEW_PID=$$; printf '\033[HPREVIEW_\347\225\214\360\237\231\202\n'`, "PREVIEW_界🙂")
	peer, first := viewportClient(t, f)
	scope := first.Header().Scope
	wid := strings.TrimSpace(string(f.command("list-windows", "-t", f.options.Session, "-F", "#{window_id}")))
	if _, err := strconv.Atoi(strings.TrimPrefix(wid, "@")); err != nil {
		t.Fatal("owned window identity absent")
	}
	f.command("set-option", "-g", "-t", f.options.Session, "pane-border-style", "#{p1048576:x}")
	f.command("set-option", "-g", "-t", f.options.Session, "pane-active-border-style", "fg=red")
	raw, err := ownedRawFormatQuery(t, f, "window-dump "+wid+" state")
	if err != nil {
		t.Fatal("owned preview query failed", err)
	}
	var frame struct {
		Layout json.RawMessage `json:"layout"`
		Border string          `json:"pane_border_style"`
		Active string          `json:"pane_active_border_style"`
	}
	if json.Unmarshal(raw, &frame) != nil || frame.Border != "" || frame.Active != "" {
		t.Fatal("bad decoration was not replaced as a complete pair")
	}
	var layout struct {
		ID   int             `json:"id"`
		Rows json.RawMessage `json:"rows_v2"`
	}
	if json.Unmarshal(frame.Layout, &layout) != nil || layout.ID != f.options.Pane || !strings.Contains(string(layout.Rows), "PREVIEW_界🙂") {
		t.Fatal("preview lost original Unicode layout")
	}
	f.command("set-option", "-g", "-t", f.options.Session, "pane-border-style", "fg=blue")
	raw, err = ownedRawFormatQuery(t, f, "window-dump "+wid+" state")
	if err != nil || json.Unmarshal(raw, &frame) != nil || frame.Border != "fg=blue" || frame.Active != "fg=red" {
		t.Fatal("preview did not recover normal styles")
	}
	raw, err = ownedRawFormatQuery(t, f, "window-dump 999999 state")
	if err != nil || strings.TrimSpace(string(raw)) != "{}" {
		t.Fatal("missing window contract changed")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	next, err := peer.Checkpoint(ctx)
	cancel()
	if err != nil {
		t.Fatal("preview prevented original checkpoint", err)
	}
	if next.Header().Scope != scope {
		t.Fatal("preview replaced original pane/Run")
	}
	ackInputClient(t, peer, next)
	next.Release()
	ctx, cancel = context.WithTimeout(context.Background(), 250*time.Millisecond)
	_, err = peer.SubmitText(ctx, "test \"$$\" = \"$ASD_PREVIEW_PID\" && printf '\\033[HPREVIEW_ORIGINAL\\n'\r")
	cancel()
	if err != nil {
		t.Fatal("preview prevented original v2 input", err)
	}
	waitPublicMarker(t, f, "PREVIEW_ORIGINAL")
}
