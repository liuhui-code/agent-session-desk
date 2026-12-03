package formwatch

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

// Captured from the real 0.173.0 executable in an isolated PTY using a local
// credential-free synthetic model. No user prompts/config or cloud response.
func codexScreen(t *testing.T, name string) terminal.Screen {
	t.Helper()
	b, err := os.ReadFile("testdata/codex-0.173.0-" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Layout struct {
			Cols   int            `json:"cols"`
			Height int            `json:"rows"`
			X      int            `json:"cursor_col"`
			Y      int            `json:"cursor_row"`
			Hidden bool           `json:"hide_cursor"`
			Rows   []terminal.Row `json:"rows_v2"`
		} `json:"layout"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	p := f.Layout
	return terminal.Screen{Width: p.Cols, Height: p.Height, Rows: p.Rows, Cursor: terminal.Cursor{X: min(p.X, p.Cols-1), Y: p.Y, Visible: !p.Hidden}}
}

func TestRealCodexQuestionDeduplicatesSelectionAndClearsAfterCancel(t *testing.T) {
	s, now := source(1), time.Unix(1000, 0)
	f := codexScreen(t, "question")
	var tr Tracker
	tr.Observe(s, f, now)
	tr.Observe(s, f, now.Add(time.Second))
	items := tr.Items([]session.Session{s})
	if len(items) != 1 {
		t.Fatalf("real question missed: %+v", items)
	}
	id := items[0].ID
	// Change the actual selector, keeping its visible column and row width.
	f.Rows[16].Runs[0].Text = strings.Replace(f.Rows[16].Runs[0].Text, "  › 1.", "    1.", 1)
	f.Rows[17].Runs[0].Text = strings.Replace(f.Rows[17].Runs[0].Text, "    2.", "  › 2.", 1)
	for i := 2; i < 100; i++ {
		tr.Observe(s, f, now.Add(time.Duration(i)*time.Second))
	}
	items = tr.Items([]session.Session{s})
	if len(items) != 1 || items[0].ID != id {
		t.Fatal("selection movement changed form identity", items)
	}
	f = codexScreen(t, "question-after")
	tr.Observe(s, f, now.Add(101*time.Second))
	tr.Observe(s, f, now.Add(102*time.Second))
	if len(tr.Items([]session.Session{s})) != 0 {
		t.Fatal("real canceled form remained pending")
	}
}

func TestRealCodexFormFalsePositiveAndObservationBoundaries(t *testing.T) {
	for _, name := range []string{"idle", "after", "question-after", "question-answered"} {
		if _, found, known := detect(codexScreen(t, name)); found || !known {
			t.Fatal("ordinary real Codex screen became a form", name, found, known)
		}
	}
	for _, kind := range []string{"quoted", "fenced", "example", "later output", "indented", "no selection", "copy", "scroll", "partial"} {
		t.Run(kind, func(t *testing.T) {
			f := codexScreen(t, "approval")
			switch kind {
			case "quoted":
				for i := 13; i <= 26; i++ {
					f.Rows[i].Runs[0].Text = "> " + strings.TrimSpace(f.Rows[i].Runs[0].Text)
				}
			case "fenced":
				f.Rows[12].Runs[0].Text = "```text"
			case "example":
				f.Rows[12].Runs[0].Text = "Example of a form:"
			case "later output":
				f.Rows[28].Runs[0].Text = "PS> "
			case "indented":
				for i := 13; i <= 26; i++ {
					f.Rows[i].Runs[0].Text = "    " + f.Rows[i].Runs[0].Text
				}
			case "no selection":
				f.Rows[22].Runs[0].Text = strings.Replace(f.Rows[22].Runs[0].Text, "› ", "  ", 1)
			case "copy":
				f.CopyMode = true
			case "scroll":
				f.ScrollbackOffset = 1
			case "partial":
				f.Rows[26].Runs[0].Text = "Press enter to conf"
			}
			if _, found, _ := detect(f); found {
				t.Fatal("ambiguous/quoted form became pending")
			}
		})
	}
}

func TestRealCodexApprovalBecomesStableInferredItem(t *testing.T) {
	f := codexScreen(t, "approval")
	if f.Cursor.Visible {
		t.Fatal("real selector no longer has a hidden cursor")
	}
	s, now := source(1), time.Unix(1000, 0)
	var tr Tracker
	tr.Observe(s, f, now)
	tr.Observe(s, f, now.Add(time.Second))
	items := tr.Items([]session.Session{s})
	if len(items) != 1 || !items[0].Inferred {
		t.Fatalf("real Codex approval missed before Attention: %+v", items)
	}
}

func TestPassiveVisibleFormScanIsBoundedAndNotSilenceDetection(t *testing.T) {
	f := codexScreen(t, "question")
	var b strings.Builder
	for _, row := range f.Rows {
		for _, r := range row.Runs {
			b.WriteString(r.Text)
		}
		b.WriteByte('\n')
	}
	if v := ScanVisible(b.String()); !v.Found || !v.Known {
		t.Fatal("real visible question missed", v)
	}
	for _, ordinary := range []string{"", "no output", "Working...", "Why is this slow?", "Allow the operation? [y/N]"} {
		if v := ScanVisible(ordinary); v.Found || !v.Known {
			t.Fatal("silence/plain output/unknown input edge became a form", ordinary, v)
		}
	}
	for _, bad := range []string{strings.Repeat("x", MaxScanBytes+1), strings.Repeat("\n", terminal.MaxHeight+2), "\x1b[2J", string([]byte{0xff})} {
		if v := ScanVisible(bad); v.Known || v.Found {
			t.Fatal("incomplete grid was treated as absence", v)
		}
	}
}
