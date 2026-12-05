package ui

import (
	"context"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func TestWorkspaceUnchangedMotionHasBoundedViewWork(t *testing.T) {
	h, _ := newCopyPointerHarness(t)
	h.until(func() bool { return h.m.workspace.pending == 0 })
	g := h.m.workspaceGeometry()
	want := h.m.View()
	motion := tea.MouseMotionMsg{X: g.x + 4, Y: g.y + 3, Button: tea.MouseNone}
	allocs := testing.AllocsPerRun(20, func() {
		h.m.Update(motion)
		got := h.m.View()
		if got.Content != want.Content || got.MouseMode != want.MouseMode {
			t.Fatal("inert movement changed the visible terminal")
		}
	})
	if allocs > 100 {
		t.Fatalf("unchanged motion rebuilt the full view: %.0f allocations/event, budget 100", allocs)
	}
	// A real hover change and a new screen must still become visible immediately.
	h.m.Update(tea.MouseMotionMsg{X: g.bodyX + g.left, Y: g.bodyY + 2, Button: tea.MouseNone})
	if h.m.View().Content == want.Content {
		t.Fatal("divider hover did not invalidate the view")
	}
	screen := h.m.workspace.screen
	screen.Rows[0].Runs[0].Text = "presentation-new-frame"
	h.m.Update(workspaceFrame{generation: h.m.workspace.generation, screen: screen})
	if !strings.Contains(h.m.View().Content, "presentation-new-frame") {
		t.Fatal("a new screen reused the old terminal")
	}
}

type presentationReadSpy struct {
	*workspaceStream
	called chan struct{}
}

func (s presentationReadSpy) Next(context.Context) (terminal.Screen, error) {
	close(s.called)
	return terminal.Screen{Width: 10, Height: 2}, nil
}

func TestWorkspaceFrameReaderYieldsAfterExpensiveView(t *testing.T) {
	for _, cancelEarly := range []bool{false, true} {
		t.Run(map[bool]string{false: "read", true: "cancel"}[cancelEarly], func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			m := New(ctx, &workspaceFixture{})
			defer m.Close()
			called := make(chan struct{})
			m.workspace.ctx = ctx
			m.workspace.conn = presentationReadSpy{&workspaceStream{closed: make(chan struct{})}, called}
			m.workspace.generation = 42
			m.presentation.cost = 40 * time.Millisecond
			cmd := m.readWorkspace()
			done := make(chan tea.Msg, 1)
			go func() { done <- cmd() }()
			if cancelEarly {
				cancel()
			} else {
				select {
				case <-called:
					t.Fatal("next snapshot consumed immediately; no input/render yield budget")
				case <-time.After(20 * time.Millisecond):
				}
			}
			select {
			case msg := <-done:
				frame, live := msg.(workspaceDeliveredFrame).slot.take()
				if !live {
					t.Fatal("missing in-flight frame owner")
				}
				if frame.generation != 42 || (frame.err != nil) != cancelEarly {
					t.Fatalf("read identity/cancellation changed: %+v", frame)
				}
				if cancelEarly {
					select {
					case <-called:
						t.Fatal("cancelled yield still read the old connection")
					default:
					}
				}
			case <-time.After(2 * time.Second):
				t.Fatal("frame budget blocked indefinitely")
			}
		})
	}
}
