package ui

import (
	"context"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"testing"
)

func TestWorkspaceDeliveryRetiresUnappliedOrLateFrameAndTransfersTakenOwner(t *testing.T) {
	for _, order := range []string{"queued", "late", "taken"} {
		t.Run(order, func(t *testing.T) {
			screen, budget := ownedWorkspaceScreen(t)
			slot := new(workspaceDelivery)
			frame := workspaceFrame{generation: 7, screen: screen}
			if order == "late" {
				slot.close()
			}
			slot.publish(frame)
			if order == "taken" {
				received, ok := slot.take()
				if !ok || received.generation != 7 || budget.Used() == 0 {
					t.Fatal("lost original owner")
				}
				slot.close()
				if budget.Used() == 0 {
					t.Fatal("closing slot released transferred owner")
				}
				received.screen.Release()
			} else {
				slot.close()
			}
			if _, ok := slot.take(); ok {
				t.Fatal("revoked or already transferred owner was delivered twice")
			}
			if budget.Used() != 0 {
				t.Fatal("undelivered frame retained budget", budget.Used())
			}
		})
	}
}

func TestWorkspaceCloseRetiresOpenedConnectionWhoseMessageNeverReachedUpdate(t *testing.T) {
	screen, budget := ownedWorkspaceScreen(t)
	fixture := &workspaceFixture{frame: func(session.Session, int, int) terminal.Screen { return screen }}
	m := New(context.Background(), fixture)
	m.width, m.height = 120, 32
	m.workspace.tabs = []workspaceTab{{viewID: 1, session: sampleSessions()[0], live: true}}
	cmd := m.connectWorkspace()
	if cmd == nil {
		t.Fatal("missing isolated open command")
	}
	message := cmd()
	// Cleanup the pre-fix owning message on RED only, without hiding assertions.
	if opened, ok := message.(workspaceOpened); ok {
		defer discardWorkspaceOpened(opened)
	}
	m.Close()
	fixture.mu.Lock()
	stream := fixture.streams["first"]
	fixture.mu.Unlock()
	if stream == nil {
		t.Fatal("no original opened connection")
	}
	select {
	case <-stream.closed:
	default:
		t.Error("unapplied opening connection survived model close")
	}
	if budget.Used() != 0 {
		t.Error("unapplied opening screen retained budget", budget.Used())
	}
	m.Update(message)
	if m.workspace.conn != nil {
		t.Fatal("late opening revived closed workspace")
	}
}
