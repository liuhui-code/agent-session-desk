//go:build windows

package hostclipboard_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/liuhui-code/agent-session-desk/internal/backend"
	"github.com/liuhui-code/agent-session-desk/internal/hostclipboard"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"golang.org/x/sys/windows"
)

type layoutProbeTick struct{}
type layoutProbe struct {
	root                 string
	width, height, phase int
	before               uint32
}

func (m layoutProbe) Init() tea.Cmd {
	return tea.Tick(50*time.Millisecond, func(time.Time) tea.Msg { return layoutProbeTick{} })
}
func (m layoutProbe) content() string {
	width, height := max(40, m.width), max(8, m.height)
	left := 20
	if m.phase == 3 {
		left = 12
	}
	rows := make([]string, height)
	for y := range rows {
		label := ""
		if y == 0 {
			label = "Sessions"
		} else if m.phase != 1 && y <= 3 {
			label = fmt.Sprintf("item-%c", 'A'+y-1)
		}
		right := fmt.Sprintf("OUT_%d_ROW_%02d", m.phase, y)
		rows[y] = label + strings.Repeat(" ", left-len(label)) + "|" + right + strings.Repeat(" ", width-left-1-len(right))
	}
	return strings.Join(rows, "\n")
}
func (m layoutProbe) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case layoutProbeTick:
		if _, e := os.Stat(filepath.Join(m.root, "quit")); e == nil {
			return m, tea.Quit
		}
		if b, e := os.ReadFile(filepath.Join(m.root, "phase")); e == nil {
			if n, e := strconv.Atoi(strings.TrimSpace(string(b))); e == nil {
				m.phase = n
			}
		}
		var during uint32
		if e := windows.GetConsoleMode(windows.Handle(os.Stdout.Fd()), &during); e != nil {
			panic(e)
		}
		raw, _ := json.Marshal(struct {
			Phase          int
			Before, During uint32
			Content        string
		}{m.phase, m.before, during, m.content()})
		// One complete observation per phase, published to a fresh name. Readers
		// never contend with a replacement of their currently open Windows file.
		path := filepath.Join(m.root, fmt.Sprintf("observation-%d.json", m.phase))
		if _, e := os.Stat(path); os.IsNotExist(e) {
			tmp := path + ".tmp"
			if e := os.WriteFile(tmp, raw, 0600); e != nil {
				panic(e)
			}
			if e := os.Rename(tmp, path); e != nil {
				panic(e)
			}
		}
		return m, tea.Tick(50*time.Millisecond, func(time.Time) tea.Msg { return layoutProbeTick{} })
	}
	return m, nil
}
func (m layoutProbe) View() tea.View {
	view := tea.NewView(m.content())
	view.AltScreen = true
	view.Cursor = tea.NewCursor(25, 2)
	return view
}

// Invoked only as an owned child of the native backend below. The parent test
// observes the real Windows console mode and independently captured pane cells.
func TestWindowsObservedOutputHelper(t *testing.T) {
	root := os.Getenv("ASD_LAYOUT_HELPER_ROOT")
	if root == "" {
		t.Skip("native subprocess helper only")
	}
	var before uint32
	if e := windows.GetConsoleMode(windows.Handle(os.Stdout.Fd()), &before); e != nil {
		t.Fatal(e)
	}
	observer := hostclipboard.NewOutput(os.Stdout)
	p := tea.NewProgram(layoutProbe{root: root, before: before}, tea.WithOutput(observer.Writer()), tea.WithoutSignalHandler())
	_, e := p.Run()
	observer.Close()
	var after uint32
	_ = windows.GetConsoleMode(windows.Handle(os.Stdout.Fd()), &after)
	raw, _ := json.Marshal(struct {
		Before, After uint32
		Error         string
	}{before, after, fmt.Sprint(e)})
	_ = os.WriteFile(filepath.Join(root, "exit.json"), raw, 0600)
	if e != nil {
		os.Exit(1)
	}
	os.Exit(0)
}

func TestWindowsObservedOutputInitializesConsoleAndRepaintsWholeRows(t *testing.T) {
	bundle := os.Getenv("ASD_LAYOUT_PSMUX_BUNDLE")
	if bundle == "" {
		t.Skip("explicit isolated pinned Windows bundle required")
	}
	root := t.TempDir()
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	b, e := backend.New(backend.Options{TerminalBundle: bundle, RuntimeDir: filepath.Join(root, "runtime"), Namespace: "asd-layout-probe"})
	if e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	s, e := b.Start(ctx, session.Launch{Name: "layout-probe", Executable: exe, Args: []string{"-test.run=^TestWindowsObservedOutputHelper$"}, Dir: root, Env: []string{"ASD_LAYOUT_HELPER_ROOT=" + root, "USERPROFILE=" + root, "APPDATA=" + root, "LOCALAPPDATA=" + root}})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		stop, done := context.WithTimeout(context.Background(), 5*time.Second)
		defer done()
		if e := b.Stop(stop, s); e != nil {
			t.Error(e)
		}
	})
	normalize := func(raw string) string {
		lines := strings.Split(strings.ReplaceAll(ansi.Strip(raw), "\r", ""), "\n")
		for i := range lines {
			lines[i] = strings.TrimRight(lines[i], " ")
		}
		return strings.TrimRight(strings.Join(lines, "\n"), "\n")
	}
	for phase := 0; phase < 4; phase++ {
		if e := os.WriteFile(filepath.Join(root, "phase"), []byte(strconv.Itoa(phase)), 0600); e != nil {
			t.Fatal(e)
		}
		deadline := time.Now().Add(6 * time.Second)
		var observation struct {
			Phase          int
			Before, During uint32
			Content        string
		}
		var actual string
		matched := false
		for time.Now().Before(deadline) {
			raw, e := os.ReadFile(filepath.Join(root, fmt.Sprintf("observation-%d.json", phase)))
			if e == nil && json.Unmarshal(raw, &observation) == nil && observation.Phase == phase {
				if snapshot, e := b.CaptureVisible(ctx, s); e == nil {
					actual = normalize(snapshot.Text)
					if actual == normalize(observation.Content) {
						matched = true
						break
					}
				}
			}
			time.Sleep(30 * time.Millisecond)
		}
		t.Logf("phase=%d before=%#x during=%#x exact_cells=%t", phase, observation.Before, observation.During, matched)
		if observation.During&(windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING|windows.DISABLE_NEWLINE_AUTO_RETURN) != (windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING | windows.DISABLE_NEWLINE_AUTO_RETURN) {
			t.Errorf("phase %d: real console output was not initialized", phase)
		}
		if !matched {
			t.Errorf("phase %d: final screen differs\nactual:\n%s\nexpected:\n%s", phase, actual, normalize(observation.Content))
		}
	}
	if e := os.WriteFile(filepath.Join(root, "quit"), nil, 0600); e != nil {
		t.Fatal(e)
	}
	deadline := time.Now().Add(5 * time.Second)
	var exit struct {
		Before, After uint32
		Error         string
	}
	for time.Now().Before(deadline) {
		if raw, e := os.ReadFile(filepath.Join(root, "exit.json")); e == nil && json.Unmarshal(raw, &exit) == nil {
			if exit.Before != exit.After || exit.Error != "<nil>" {
				t.Fatal("original output mode not restored", exit)
			}
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("helper did not confirm original console mode restoration")
}
