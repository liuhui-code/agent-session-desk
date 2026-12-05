//go:build !windows

package terminal_test

import (
	"context"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
	"os"
	"testing"
	"time"
)

func TestNativeCopyContextCapacityRefusesBeforeEffectsWithoutClosingBinding(t *testing.T) {
	binary := os.Getenv("ASD_V2_COPY_CONTEXT_BACKEND")
	if binary == "" {
		t.Skip("set isolated context-pressure build")
	}
	t.Setenv("ASD_V2_COPY_INTERACTION_BACKEND", binary)
	f, receipt := copySpyFixture(t, false)
	c, first := nativeCopyInteractions(t, f)
	v := copyCommandView(t, c, first.Header(), wirev2.CopyCommand{Action: wirev2.CopyEnter})
	defer func() { v.Release() }()
	before := v.Header()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for _, cmd := range []wirev2.CopyCommand{{Action: wirev2.CopyKey, Text: "Down"}, {Action: wirev2.CopyText, Text: "j"}} {
		r, e := c.CopyStateCommand(ctx, cmd)
		if e != nil || r.State != terminal.CommandRejected || r.Reason != "native-capacity" || !r.CreditReturned {
			t.Fatal("pre-effect refusal closed original binding", r, e)
		}
		next, e := c.Checkpoint(ctx)
		if e != nil {
			t.Fatal(e)
		}
		after := next.Header()
		if before.CopyCursor != after.CopyCursor || before.ScrollOffset != after.ScrollOffset || before.Selection != after.Selection {
			t.Fatal("capacity refusal ran native work")
		}
		v.Release()
		v = next
		ackInputClient(t, c, v)
	}
	if spyCount(t, receipt) != 1 {
		t.Fatal("capacity refusal had host effect")
	}
	h := v.Header()
	v.Release()
	v = copyCommandView(t, c, h, wirev2.CopyCommand{Action: wirev2.CopyExit})
	endpointShellMarker(t, f, `test "$$" = "$ASD_COPY_SCOPE_PID" && printf 'COPY_CONTEXT_ORIGINAL_SHELL\n'`, "COPY_CONTEXT_ORIGINAL_SHELL")
}
