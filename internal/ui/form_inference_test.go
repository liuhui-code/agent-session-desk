package ui

import (
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"testing"
	"time"
)

func syntheticConfirmation() terminal.Screen {
	return terminal.Screen{Width: 100, Height: 24, Cursor: terminal.Cursor{Y: 1, Visible: true}, Rows: []terminal.Row{{Runs: []terminal.Run{{Text: "Allow the simulated operation? [y/N]", Width: 36}}}}}
}

func TestUnreportedNativeFormPublishesInferredReminder(t *testing.T) {
	h, _ := attentionUIFixture(t)
	var published []session.AttentionItem
	h.m.attentionObserver = func(snapshot session.AttentionSnapshot) {
		items := snapshot.Items
		known := snapshot.Freshness == session.ObservationFresh

		if known {
			published = items
		}
	}
	h.send(workspaceFrame{generation: h.m.workspace.generation, screen: syntheticConfirmation()})
	_ = h.m.pollWorkspace()
	time.Sleep(1050 * time.Millisecond)
	_ = h.m.pollWorkspace()
	if len(published) != 1 || published[0].State != "pending" {
		t.Fatalf("unreported native form produced no reminder: %d", len(published))
	}
}
