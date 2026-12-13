package ui

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

type hostMouseInput struct {
	first, second string
	part          int
	delay         time.Duration
}

func (r *hostMouseInput) Read(p []byte) (int, error) {
	r.part++
	switch r.part {
	case 1:
		return copy(p, r.first), nil
	case 2:
		time.Sleep(r.delay)
		return copy(p, r.second), nil
	default:
		return 0, io.EOF
	}
}

type hostInputRecorder struct {
	text  string
	mouse int
}

func (m *hostInputRecorder) Init() tea.Cmd { return nil }
func (m *hostInputRecorder) View() tea.View {
	v := tea.NewView("input probe")
	v.MouseMode = tea.MouseModeAllMotion
	return v
}
func (m *hostInputRecorder) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case tea.MouseMotionMsg:
		m.mouse++
	case tea.PasteMsg:
		m.text += v.Content
	case tea.KeyPressMsg:
		m.text += v.Text
		if v.Text == "Z" {
			return m, tea.Quit
		}
	}
	return m, nil
}
func recordHostInput(t *testing.T, r io.Reader) *hostInputRecorder {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	m := &hostInputRecorder{}
	p := tea.NewProgram(m, tea.WithInput(r), tea.WithOutput(io.Discard), tea.WithoutRenderer(), tea.WithoutSignalHandler(), tea.WithEnvironment([]string{"TERM=xterm-256color"}), tea.WithWindowSize(120, 32), tea.WithContext(ctx))
	if _, err := p.Run(); err != nil {
		t.Fatal(err)
	}
	return m
}
func TestDelayedHostMouseNeverBecomesTerminalKeyboardInput(t *testing.T) {
	m := recordHostInput(t, &hostMouseInput{first: "echo\x1b[<35;", second: "7;10MZ", delay: 70 * time.Millisecond})
	if m.text != "echoZ" || m.mouse != 1 {
		t.Fatalf("mouse protocol became keyboard input: text=%q mouse=%d", m.text, m.mouse)
	}
}
func TestHostLookalikeCommandTextAndPasteStayLiteral(t *testing.T) {
	text := "7;10M M[<35;20;9M 中文"
	for _, paste := range []bool{false, true} {
		input := text + "Z"
		if paste {
			input = "\x1b[200~" + text + "\x1b[201~Z"
		}
		m := recordHostInput(t, strings.NewReader(input))
		if m.text != text+"Z" {
			t.Fatalf("ordinary input filtered: %q", m.text)
		}
	}
}
