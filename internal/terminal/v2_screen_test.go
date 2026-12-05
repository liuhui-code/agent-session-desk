package terminal

import (
	"fmt"
	"strings"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func projectionFixture(t *testing.T, edit ...func([]byte) []byte) (*wirev2.DecodedView, *wirev2.ViewBudget) {
	t.Helper()
	b := new(wirev2.ViewBudget)
	s := wirev2.ViewScope{Binding: [16]byte{1}, BackendEpoch: [16]byte{2}, PaneEpoch: [16]byte{3}, Session: "owned", PaneID: 0}
	p := []byte(fmt.Sprintf(`{"schema":1,"type":"checkpoint","binding":"%x","backend_epoch":"%x","pane_epoch":"%x","session_name":"owned","pane_id":0,"view_epoch":1,"seq":1,"base_seq":0,"cols":4,"rows":1,"cursor_row":0,"cursor_col":1,"hide_cursor":false,"cursor_shape":255,"alternate_screen":false,"wants_mouse":false,"copy_mode":false,"scroll_offset":0,"rows_v2":[{"runs":[{"text":"界x","fg":"rgb:1,2,3","bg":"idx:4","flags":2,"width":3,"link":"file:///public.md","ul":3,"ulc":"idx:5"}]}]}`, s.Binding, s.BackendEpoch, s.PaneEpoch))
	for _, f := range edit {
		p = f(p)
	}
	v, e := wirev2.DecodeView(p, s, b)
	if e != nil {
		t.Fatal(e)
	}
	return v, b
}

func TestProjectedScreenRetainsTypedStorageUntilLastUIOwner(t *testing.T) {
	v, b := projectionFixture(t)
	s, e := ProjectV2Screen(v)
	if e != nil {
		t.Fatal(e)
	}
	v.Release()
	if s.Width != 4 || s.Height != 1 || s.Cursor.Shape != 255 || s.RowAt(0).RunAt(0).Text != "界x" || *s.RowAt(0).RunAt(0).Link != "file:///public.md" {
		t.Fatal("projection lost native content")
	}
	if !s.Retain() {
		t.Fatal("cannot retain UI owner")
	}
	copy := s
	s.Release()
	if b.Used() == 0 || copy.RowAt(0).RunAt(0).Text != "界x" {
		t.Fatal("released storage while UI still owns it")
	}
	copy.Release()
	if b.Used() != 0 {
		t.Fatal("last UI owner did not return budget", b.Used())
	}
}

func TestProjectedScreenRendersValidatedUnderlineStyleAndColour(t *testing.T) {
	v, _ := projectionFixture(t)
	s, e := ProjectV2Screen(v)
	v.Release()
	if e != nil {
		t.Fatal(e)
	}
	defer s.Release()
	out := s.Render(4, 1)
	if !strings.Contains(out, "4:3") || !strings.Contains(out, "58;5;5") {
		t.Fatal("typed underline presentation lost", out)
	}
	if strings.Contains(out, "file://") {
		t.Fatal("explicit link metadata was emitted as host OSC8")
	}
}

func TestDenseScreensRetainOldAndNewWithinOriginalViewBudget(t *testing.T) {
	v, budget := projectionFixture(t)
	h := v.Header()
	v.Release()
	run := `{"text":"x","fg":"default","bg":"default","flags":0,"width":1}`
	row := `{"runs":[` + strings.TrimSuffix(strings.Repeat(run+",", 160), ",") + `]}`
	data := []byte(fmt.Sprintf(`{"schema":1,"type":"checkpoint","binding":"%x","backend_epoch":"%x","pane_epoch":"%x","session_name":"owned","pane_id":0,"view_epoch":1,"seq":1,"base_seq":0,"cols":500,"rows":200,"cursor_row":0,"cursor_col":0,"hide_cursor":false,"cursor_shape":0,"alternate_screen":false,"wants_mouse":false,"copy_mode":false,"scroll_offset":0,"rows_v2":[%s]}`, h.Scope.Binding, h.Scope.BackendEpoch, h.Scope.PaneEpoch, strings.TrimSuffix(strings.Repeat(row+",", 200), ",")))
	var screens [2]Screen
	defer func() {
		for i := range screens {
			screens[i].Release()
		}
	}()
	for i := range screens {
		decoded, err := wirev2.DecodeView(data, h.Scope, budget)
		if err != nil {
			t.Fatalf("decode %d: %v", i, err)
		}
		screens[i], err = ProjectV2Screen(decoded)
		decoded.Release()
		if err != nil {
			t.Fatalf("project %d (%d wire bytes): %v", i, len(data), err)
		}
		if !strings.Contains(screens[i].Render(500, 200), strings.Repeat("x", 160)) {
			t.Fatal("lost dense rows")
		}
	}
	t.Logf("two dense screens: wire=%d retained=%d", len(data), budget.Used())
	for i := range screens {
		screens[i].Release()
	}
	if budget.Used() != 0 {
		t.Fatal("dense owners leaked", budget.Used())
	}
}

func TestProjectedSnapshotIsIndependentAndCopyOverlayOverridesPackedColour(t *testing.T) {
	v, budget := projectionFixture(t)
	s, err := ProjectV2Screen(v)
	v.Release()
	if err != nil {
		t.Fatal(err)
	}
	snapshot, ok := s.Snapshot()
	if !ok {
		t.Fatal("snapshot refused")
	}
	defer snapshot.Release()
	s.Release()
	if _, live := snapshot.FrameIdentity(); live {
		t.Fatal("snapshot retained live frame authority")
	}
	run := snapshot.RowAt(0).RunAt(0)
	if run.Text != "界x" || run.Link == nil || *run.Link != "file:///public.md" {
		t.Fatal("snapshot lost borrowed data")
	}
	snapshot.CopyMode = true
	snapshot.Selection = &Selection{StartRow: 0, EndRow: 0, StartCol: 0, EndCol: 2}
	out := snapshot.RenderWithCopyStyles(4, 1, CopyStyles{Selection: Run{Foreground: "default", Background: "idx:1"}})
	if !strings.Contains(out, "48;5;1") || strings.Contains(out, "38;2;1;2;3") {
		t.Fatal("copy overlay did not override packed source colours", out)
	}
	snapshot.Release()
	if budget.Used() != 0 {
		t.Fatal("snapshot retained typed owner or leaked quota", budget.Used())
	}
}

func TestProjectedScreenDoesNotGrantLiveCursorWhileCopyingOrBrowsing(t *testing.T) {
	for _, key := range []string{"copy_mode", "scroll_offset"} {
		t.Run(key, func(t *testing.T) {
			v, _ := projectionFixture(t, func(data []byte) []byte {
				if key == "copy_mode" {
					return []byte(strings.Replace(string(data), `"copy_mode":false`, `"copy_mode":true`, 1))
				}
				return []byte(strings.Replace(string(data), `"scroll_offset":0`, `"scroll_offset":2`, 1))
			})
			s, err := ProjectV2Screen(v)
			v.Release()
			if err != nil {
				t.Fatal(err)
			}
			defer s.Release()
			if s.Cursor.Visible {
				t.Fatal("live shell cursor leaked into historical view")
			}
		})
	}
}

func TestScreenProjectionCannotTreatSparseDeltaAsACompleteCheckpoint(t *testing.T) {
	v, budget := projectionFixture(t, func(data []byte) []byte {
		return []byte(strings.NewReplacer(`"type":"checkpoint"`, `"type":"delta"`, `"seq":1`, `"seq":2`, `"base_seq":0`, `"base_seq":1`, `"rows_v2":[{"runs":`, `"changes":[{"row":0,"runs":`).Replace(string(data)))
	})
	s, err := ProjectV2Screen(v)
	s.Release()
	v.Release()
	if err == nil {
		t.Fatal("partial view gained complete Screen authority before delta reconstruction")
	}
	if budget.Used() != 0 {
		t.Fatal("refused partial view leaked owner")
	}
}
