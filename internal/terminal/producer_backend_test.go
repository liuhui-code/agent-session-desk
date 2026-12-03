//go:build !windows

package terminal_test

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

// This explicit, process-env-gated bridge exercises the real AppState/VT
// producer and wire writer. Its public fixture epochs never authorize input;
// it is not a negotiated v2 endpoint or a substitute for binding acceptance.
func producerSnapshot(t *testing.T, f writerFixture, pane int) (*wirev2.DecodedView, int) {
	t.Helper()
	ctx, stop := context.WithTimeout(context.Background(), 5*time.Second)
	defer stop()
	c, err := f.dial(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(5 * time.Second))
	if _, err = fmt.Fprintf(c, "AUTH %s\nASD-TRANSPORT-SNAPSHOT-PROBE 1 %d\n", f.options.Key, pane); err != nil {
		t.Fatal(err)
	}
	r := bufio.NewReader(c)
	ack, err := r.ReadString('\n')
	if err != nil || ack != "OK\n" {
		t.Fatal("probe authentication failed")
	}
	line, err := r.ReadString('\n')
	if err != nil || line != "ASD-TRANSPORT-SNAPSHOT-PROBE 1\n" {
		if strings.HasPrefix(line, "ASD-PROBE-ERROR ") && len(line) < 128 {
			t.Fatalf("isolated structural producer refusal: %s", strings.TrimSpace(line))
		}
		t.Fatalf("probe response invalid: read_error=%v response_bytes=%d", err, len(line))
	}
	var decoder wirev2.Decoder
	m, err := decoder.Next(r)
	if err != nil {
		t.Fatal(err)
	}
	if m.Kind != wirev2.View || m.ID != 1 {
		t.Fatal("probe did not send one view")
	}
	if _, err = decoder.Next(r); err != io.EOF {
		t.Fatal("probe did not terminate after complete record", err)
	}
	scope := wirev2.ViewScope{Session: f.options.Session, PaneID: uint64(pane)}
	for i := range scope.Binding {
		scope.Binding[i], scope.BackendEpoch[i], scope.PaneEpoch[i] = 1, 2, 3
	}
	budget := new(wirev2.ViewBudget)
	v, err := wirev2.DecodeView(m.Data, scope, budget)
	if err != nil {
		t.Fatal("real producer failed Go typed schema", err)
	}
	t.Cleanup(func() {
		v.Release()
		if budget.Used() != 0 {
			t.Error("typed view lease retained")
		}
	})
	return v, len(m.Data)
}

func TestProducerActualPaneCheckpointSemantics(t *testing.T) {
	binary := os.Getenv("ASD_V2_PRODUCER_BACKEND")
	if binary == "" {
		t.Skip("set ASD_V2_PRODUCER_BACKEND to isolated candidate")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	f := ownedWriterFixtureEnv(t, []string{"ASD_TRANSPORT_PROBE=1"})
	ctx, stop := context.WithTimeout(context.Background(), 25*time.Second)
	defer stop()
	live, err := terminal.DialPSMux(ctx, f.dial, f.options)
	if err != nil {
		t.Fatal(err)
	}
	defer live.Close()
	wait := func(test func(terminal.Screen) bool) terminal.Screen {
		for {
			s, e := live.Next(ctx)
			if e != nil {
				t.Fatal(e)
			}
			if test(s) {
				return s
			}
		}
	}
	input := func(text string) {
		if e := live.SendText(ctx, text); e != nil {
			t.Fatal(e)
		}
		if e := live.SendKey(ctx, "Enter"); e != nil {
			t.Fatal(e)
		}
	}
	input(`ASD_PRODUCER_TOKEN=kept; ASD_PRODUCER_PID=$$; printf '\033[2J\033[HPRODUCER_READY\n\033]4;1;rgb:12/34/56\007\033[31m\033[4:3m\033]8;;file:///C:/owned/notes.md\007\347\225\214e\314\201\360\237\231\202\033]8;;\007\033[0m end\n'`)
	base := wait(func(s terminal.Screen) bool {
		return writerRowStarts(s, "PRODUCER_READY") && writerRowStarts(s, "界")
	})
	assertSame := func(s terminal.Screen) *wirev2.DecodedView {
		v, n := producerSnapshot(t, f, f.options.Pane)
		h := v.Header()
		if int(h.Cols) != s.Width || int(h.Rows) != s.Height || h.CopyMode != s.CopyMode || len(v.Rows()) != len(s.Rows) {
			t.Fatal("native geometry/mode changed")
		}
		if int(h.Cursor.Shape) != s.Cursor.Shape || int(h.Cursor.Row) != s.Cursor.Y || min(int(h.Cursor.Col), s.Width-1) != s.Cursor.X || h.ScrollOffset != s.ScrollbackOffset {
			t.Fatal("native cursor/scroll projection changed")
		}
		if h.HasCopyCursor != (s.CopyCursor != nil) || h.HasPrompt != (s.CopyPrompt != nil) {
			t.Fatal("native copy decoration presence changed")
		}
		if s.CopyPrompt != nil && (h.Status != s.CopyPrompt.Text || int(h.StatusLabel) != s.CopyPrompt.LabelBytes || int(h.StatusCursor) != s.CopyPrompt.CursorBytes) {
			t.Fatal("native prompt byte offsets changed")
		}
		if s.CopyCursor != nil && (int(h.CopyCursor.Row) != s.CopyCursor.Y || int(h.CopyCursor.Col) != s.CopyCursor.X) {
			t.Fatal("native copy cursor changed")
		}
		if h.HasSelection != (s.Selection != nil) {
			t.Fatal("selection presence changed")
		}
		if s.Selection != nil {
			a, b := h.Selection, s.Selection
			if int(a.StartRow) != b.StartRow || int(a.StartCol) != b.StartCol || int(a.EndRow) != b.EndRow || int(a.EndCol) != b.EndCol || a.Mode != b.Mode {
				t.Fatal("native selection coordinates changed")
			}
		}
		if len(v.Highlights()) != len(s.CopyHighlights) {
			t.Fatal("highlight count changed")
		}
		for i, a := range v.Highlights() {
			b := s.CopyHighlights[i]
			if int(a.Row) != b.Row || int(a.Start) != b.Start || int(a.End) != b.End || int(a.Kind) != b.Kind {
				t.Fatal("highlight coordinates/kind changed")
			}
		}
		for i, row := range v.Rows() {
			if len(row.Runs) != len(s.Rows[i].Runs) {
				t.Fatalf("native style-run grouping differs at row %d", i)
			}
			var got, want strings.Builder
			for j, r := range row.Runs {
				n := s.Rows[i].Runs[j]
				if int(r.Width) != n.Width || r.Flags != n.Flags || r.HasLink != (n.Link != nil) || (n.Link != nil && r.Link != *n.Link) {
					t.Fatalf("native run width/style/link differs at row %d run %d", i, j)
				}
				got.WriteString(r.Text)
			}
			for _, r := range s.Rows[i].Runs {
				want.WriteString(r.Text)
			}
			if got.String() != want.String() {
				t.Fatalf("native row text differs at row %d", i)
			}
		}
		t.Logf("actual pane checkpoint: %dx%d copy=%t payload_bytes=%d", h.Cols, h.Rows, h.CopyMode, n)
		return v
	}
	v := assertSame(base)
	found := false
	for _, row := range v.Rows() {
		for _, r := range row.Runs {
			if r.HasLink && r.Link == "file:///C:/owned/notes.md" && r.Text == "界e\u0301🙂" {
				if r.Width != 5 || r.Underline != 3 {
					t.Fatal("Unicode/style projection lost")
				}
				found = true
			}
		}
	}
	if !found {
		t.Fatal("explicit linked native run missing")
	}
	if err = live.BeginCopyDrag(ctx, 0, 0, 4, 0); err != nil {
		t.Fatal(err)
	}
	selected := wait(func(s terminal.Screen) bool { return s.CopyMode && s.Selection != nil })
	copied := assertSame(selected).Header()
	if !copied.HasSelection || copied.Selection.StartCol != uint16(selected.Selection.StartCol) || copied.Selection.EndCol != uint16(selected.Selection.EndCol) {
		t.Fatal("selection projection changed")
	}
	if err = live.SendKey(ctx, "/"); err != nil {
		t.Fatal(err)
	}
	prompt := wait(func(s terminal.Screen) bool { return s.CopyPrompt != nil })
	if !assertSame(prompt).Header().HasPrompt {
		t.Fatal("search prompt lost")
	}
	if err = live.SendText(ctx, "PRODUCER_READY"); err != nil {
		t.Fatal(err)
	}
	if err = live.SendKey(ctx, "Enter"); err != nil {
		t.Fatal(err)
	}
	searched := wait(func(s terminal.Screen) bool { return len(s.CopyHighlights) > 0 && s.CopyPrompt == nil })
	if len(assertSame(searched).Highlights()) != len(searched.CopyHighlights) {
		t.Fatal("search highlight projection changed")
	}
	if err = live.Resize(ctx, 191, 69); err != nil {
		t.Fatal(err)
	}
	assertSame(wait(func(s terminal.Screen) bool { return s.Width == 191 && s.Height == 69 }))
	if err = live.Resize(ctx, 500, 200); err != nil {
		t.Fatal(err)
	}
	assertSame(wait(func(s terminal.Screen) bool { return s.Width == 500 && s.Height == 200 }))
	if err = live.SendKey(ctx, "Escape"); err != nil {
		t.Fatal(err)
	}
	wait(func(s terminal.Screen) bool { return !s.CopyMode })
	input(`test "$$" = "$ASD_PRODUCER_PID" && printf '\033[HPRODUCER_AFTER_%s\n' "$ASD_PRODUCER_TOKEN"`)
	assertSame(wait(func(s terminal.Screen) bool { return writerRowStarts(s, "PRODUCER_AFTER_kept") }))
	t.Log("original shell non-exported state retained after copy/search/resize; real VT to Rust wire to Go typed decoder")
}

func TestProducerBridgeRequiresOptInAndOriginalTarget(t *testing.T) {
	binary := os.Getenv("ASD_V2_PRODUCER_BACKEND")
	if binary == "" {
		t.Skip("set ASD_V2_PRODUCER_BACKEND to isolated candidate")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	for _, enabled := range []bool{false, true} {
		t.Run(fmt.Sprintf("opt_in_%t", enabled), func(t *testing.T) {
			var env []string
			if enabled {
				env = []string{"ASD_TRANSPORT_PROBE=1"}
			}
			f := ownedWriterFixtureEnv(t, env)
			ctx, stop := context.WithTimeout(context.Background(), 5*time.Second)
			defer stop()
			c, err := f.dial(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()
			_ = c.SetDeadline(time.Now().Add(5 * time.Second))
			if _, err = fmt.Fprintf(c, "AUTH %s\nASD-TRANSPORT-SNAPSHOT-PROBE 1 %d\n", f.options.Key, f.options.Pane+1000); err != nil {
				t.Fatal(err)
			}
			r := bufio.NewReader(c)
			if ack, e := r.ReadString('\n'); e != nil || ack != "OK\n" {
				t.Fatal("probe authentication failed")
			}
			line, e := r.ReadString('\n')
			if e != nil && (enabled || e != io.EOF) {
				t.Fatal("probe refusal unreadable")
			}
			if enabled {
				if line != "ASD-PROBE-ERROR target-mismatch\n" {
					t.Fatal("wrong pane was not refused")
				}
			} else if line != "" && !strings.HasPrefix(line, "ERROR: unknown command:") {
				t.Fatal("diagnostic command produced a response without opt-in")
			}
			if string(f.command("list-panes", "-t", f.options.Session, "-F", "#{pane_id}")) != "%"+fmt.Sprint(f.options.Pane)+"\n" {
				t.Fatal("probe changed original target")
			}
		})
	}
}
