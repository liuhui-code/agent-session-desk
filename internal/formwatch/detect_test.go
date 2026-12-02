package formwatch

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

const fixturePrompt = "Allow the simulated operation? [y/N]"

func screen(lines ...string) terminal.Screen {
	s := terminal.Screen{Width: 120, Height: 32, Cursor: terminal.Cursor{Visible: true, Y: len(lines)}}
	for _, text := range lines {
		s.Rows = append(s.Rows, terminal.Row{Runs: []terminal.Run{{Text: text, Width: ansi.StringWidth(text)}}})
	}
	return s
}
func source(n int) session.Session {
	return session.Session{ID: fmt.Sprintf("%032x", n), RunID: fmt.Sprintf("%032x", n+100), BackendID: fmt.Sprintf("pane-%d", n), TerminalState: session.TerminalAvailable}
}

func TestRecognizableLiveConfirmationAndFalsePositives(t *testing.T) {
	tests := []struct {
		name         string
		s            terminal.Screen
		found, known bool
	}{
		{"public fixture", screen(fixturePrompt), true, true},
		{"unicode question", screen("Allow 修改文档 🧪? [y/N]"), true, true},
		{"continue", screen("Continue? [Y/n]"), true, true},
		{"proceed", screen("Proceed with update? [y/n]"), true, true},
		{"ordinary question", screen("Why is this slow?"), false, true},
		{"ordinary output", screen("Finished: 100%"), false, true},
		{"protocol text isn't event", screen(`{"state":"waiting_user","form":true}`), false, true},
		{"quote", screen("> " + fixturePrompt), false, true},
		{"indented quote", screen("    " + fixturePrompt), false, true},
		{"example heading", screen("Example:", fixturePrompt), false, true},
		{"code fence", screen("```text", fixturePrompt), false, true},
		{"closed code fence", screen("```text", fixturePrompt, "```"), false, false},
		{"old output", screen(fixturePrompt, "Done", "PS> "), false, true},
		{"editing answer unknown", screen(fixturePrompt, "y"), false, false},
		{"previous full row", func() terminal.Screen { s := screen(strings.Repeat("x", 120), fixturePrompt); return s }(), false, false},
		{"truncated marker", screen("Allow the operation? [y/"), false, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, f, k := detect(tc.s)
			if f != tc.found || k != tc.known {
				t.Fatalf("got found=%v known=%v", f, k)
			}
		})
	}
	for name, edit := range map[string]func(*terminal.Screen){
		"copy history":   func(s *terminal.Screen) { s.CopyMode = true },
		"scroll offset":  func(s *terminal.Screen) { s.ScrollbackOffset = 1 },
		"hidden cursor":  func(s *terminal.Screen) { s.Cursor.Visible = false },
		"not input edge": func(s *terminal.Screen) { s.Cursor.Y = 0; s.Cursor.X = 2 },
		"full width":     func(s *terminal.Screen) { s.Width = ansi.StringWidth(fixturePrompt) },
		"hidden cells":   func(s *terminal.Screen) { s.Rows[0].Runs[0].Flags = 64 },
		"output below cursor": func(s *terminal.Screen) {
			s.Rows = append(s.Rows, terminal.Row{}, terminal.Row{Runs: []terminal.Run{{Text: "done", Width: 4}}})
		},
		"budget": func(s *terminal.Screen) { s.Rows[0].Runs[0].Text = strings.Repeat("x", MaxScanBytes+1) },
	} {
		t.Run(name, func(t *testing.T) {
			s := screen(fixturePrompt)
			edit(&s)
			if _, f, k := detect(s); f || k {
				t.Fatal("ambiguous screen became an observation")
			}
		})
	}
	s := screen(fixturePrompt)
	s.Cursor.Y, s.Cursor.X = 0, ansi.StringWidth(fixturePrompt)
	if _, f, _ := detect(s); !f {
		t.Fatal("inline input edge rejected")
	}
}

func TestInferredIdentityStableClearAndNoPromptRetention(t *testing.T) {
	var tr Tracker
	s, now := source(1), time.Unix(1000, 0)
	f := screen(fixturePrompt)
	tr.Observe(s, f, now)
	if len(tr.Items([]session.Session{s})) != 0 {
		t.Fatal("single transient frame notified")
	}
	tr.Observe(s, f, now.Add(StableFor-time.Millisecond))
	if len(tr.Items([]session.Session{s})) != 0 {
		t.Fatal("unstable frame notified")
	}
	tr.Observe(s, f, now.Add(time.Second))
	items := tr.Items([]session.Session{s})
	if len(items) != 1 || !items[0].Inferred || !items[0].TerminalAvailable || items[0].Kind != "question" {
		t.Fatalf("inference %+v", items)
	}
	id := items[0].ID
	if !session.ValidID(id) {
		t.Fatal("bad identity")
	}
	for i := 2; i < 100; i++ {
		tr.Observe(s, f, now.Add(time.Duration(i)*time.Second))
	}
	if got := tr.Items([]session.Session{s}); len(got) != 1 || got[0].ID != id {
		t.Fatal("duplicate")
	}
	if strings.Contains(fmt.Sprintf("%+v", tr), fixturePrompt) {
		t.Fatal("tracker retained prompt text")
	}
	tr.View(id, now)
	tr.Snooze(id, 10*time.Minute, now)
	if tr.Items([]session.Session{s})[0].ReminderDue(now.Add(time.Minute)) {
		t.Fatal("local snooze lost")
	}
	// Browsing is uncertainty, not completion or a different form.
	copy := f
	copy.CopyMode = true
	tr.Observe(s, copy, now.Add(101*time.Second))
	tr.Observe(s, f, now.Add(102*time.Second))
	if tr.Items([]session.Session{s})[0].ID != id {
		t.Fatal("copy mode changed pending identity")
	}
	tr.Observe(s, screen("Done", "PS> "), now.Add(103*time.Second))
	if len(tr.Items([]session.Session{s})) != 1 {
		t.Fatal("one absence cleared")
	}
	tr.Observe(s, screen("Done", "PS> "), now.Add(104*time.Second))
	if len(tr.Items([]session.Session{s})) != 0 {
		t.Fatal("confirmed disappearance retained")
	}
	tr.Observe(s, f, now.Add(105*time.Second))
	tr.Observe(s, f, now.Add(106*time.Second))
	if tr.Items([]session.Session{s})[0].ID == id {
		t.Fatal("new form occurrence reused tombstone identity")
	}
}

func TestRunIsolationUncertaintyAndCapacity(t *testing.T) {
	var tr Tracker
	now := time.Unix(1000, 0)
	var sources []session.Session
	for n := 1; n <= MaxForms+1; n++ {
		s := source(n)
		sources = append(sources, s)
		tr.Observe(s, screen(fixturePrompt), now)
		tr.Observe(s, screen(fixturePrompt), now.Add(time.Second))
	}
	if len(tr.Items(sources)) != MaxForms || cap(tr.entries) > MaxForms {
		t.Fatalf("unbounded entries %d/%d", len(tr.entries), cap(tr.entries))
	}
	tr.Reconcile(nil)
	if len(tr.Items(nil)) != MaxForms || tr.Items(nil)[0].TerminalAvailable {
		t.Fatal("missing discovery claimed completion/reachability")
	}
	changed := sources[0]
	changed.RunID = "replacement"
	tr.Reconcile([]session.Session{changed})
	if len(tr.Items(sources)) != MaxForms-1 {
		t.Fatal("new Run retained old inference")
	}
	ended := sources[1]
	ended.TerminalState = session.TerminalExited
	tr.Reconcile([]session.Session{ended})
	if len(tr.Items(sources)) != MaxForms-2 {
		t.Fatal("ended Run retained inference")
	}
}

func BenchmarkBoundedFormScan(b *testing.B) {
	for _, size := range [][2]int{{120, 32}, {160, 50}, {500, 200}} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			s := screen(fixturePrompt)
			s.Width, s.Height = size[0], size[1]
			s.Rows = nil
			for y := 0; y < s.Height-2; y++ {
				var row terminal.Row
				for x := 0; x < s.Width; x += 4 {
					row.Runs = append(row.Runs, terminal.Run{Text: "log ", Width: 4})
				}
				s.Rows = append(s.Rows, row)
			}
			s.Rows = append(s.Rows, screen(fixturePrompt).Rows[0])
			s.Cursor.Y = s.Height - 1
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				detect(s)
			}
		})
	}
}
