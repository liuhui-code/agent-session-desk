//go:build !windows

package terminal_test

import (
	"context"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestNativeCopyBaselineRejectsPeerABAAndRefreshRecovers(t *testing.T) {
	f, receipt := copySpyFixture(t, false)
	copyHistory(t, f)
	c, initial := nativeCopyInteractions(t, f)
	v := copyCommandView(t, c, initial.Header(), wirev2.CopyCommand{Action: wirev2.CopyEnter})
	defer func() { v.Release() }()
	next := copyCommandView(t, c, v.Header(), wirev2.CopyCommand{Action: wirev2.CopyMove, DX: -500})
	v.Release()
	v = next
	// Real old CONTROL commands modify the same native selection, then restore
	// its original position. Equal visible coordinates are not a new authority.
	f.command("send-keys", "-t", f.options.Session, "-X", "cursor-right")
	f.command("send-keys", "-t", f.options.Session, "-X", "cursor-left")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	r, e := c.CopyStateCommand(ctx, wirev2.CopyCommand{Action: wirev2.CopyMove, DX: 1})
	if e != nil || r.State != terminal.CommandRejected || r.Reason != "mode-stale" || !r.CreditReturned {
		t.Fatalf("stale native selection accepted: state=%v reason=%s credit=%t error=%v", r.State, r.Reason, r.CreditReturned, e)
	}
	if spyCount(t, receipt) != 1 {
		t.Fatal("stale command caused an external clipboard effect")
	}
	next, e = c.Checkpoint(ctx)
	if e != nil {
		t.Fatal("known refusal terminated original stream", e)
	}
	if next.Header().Scope != v.Header().Scope {
		t.Fatal("refusal rebound the original native scope")
	}
	v.Release()
	v = next
	ackInputClient(t, c, v)
	next = copyCommandView(t, c, v.Header(), wirev2.CopyCommand{Action: wirev2.CopyMove, DX: 1})
	v.Release()
	v = next
	next = copyCommandView(t, c, v.Header(), wirev2.CopyCommand{Action: wirev2.CopyExit})
	v.Release()
	v = next
	endpointShellMarker(t, f, `printf 'COPY_AUTHORITY_ORIGINAL_SHELL\n'`, "COPY_AUTHORITY_ORIGINAL_SHELL")
	t.Log("same native pane: peer ABA rejected, checkpoint/new input accepted; original shell retained; no host clipboard API")
}
