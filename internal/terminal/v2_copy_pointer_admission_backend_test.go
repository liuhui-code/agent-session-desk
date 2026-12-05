//go:build !windows

package terminal_test

import (
	"context"
	"fmt"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNativeCopyFullEventQueueRefusesBeforePressAndRecovers(t *testing.T) {
	f, receipt := copySpyFixture(t, false)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	socket, e := f.dial(ctx)
	if e != nil {
		t.Fatal(e)
	}
	c, first, e := terminal.OpenPSMuxV2CopyPointer(ctx, socket, f.options, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.CopyState|wirev2.CopyInteraction|wirev2.CopyPointer)
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	defer first.Release()
	enableEventClient(t, c, first)
	gate := filepath.Join(t.TempDir(), "owned-release")
	quote := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\"'\"'") + "'" }
	var burst strings.Builder
	for i := 0; i < 64; i++ {
		burst.WriteString(eventOSC(fmt.Sprintf("public capacity %d", i)))
	}
	eventShellCommand(t, f, fmt.Sprintf("while [ ! -f %s ]; do sleep 0.01; done; printf '%s'", quote(gate), burst.String()))
	v := copyCommandView(t, c, first.Header(), wirev2.CopyCommand{Action: wirev2.CopyEnter})
	defer func() { v.Release() }()
	before := v.Header()
	if e = os.WriteFile(gate, nil, 0600); e != nil {
		t.Fatal(e)
	}
	events := make([]*wirev2.ClipboardEvent, 0, 64)
	defer func() {
		for _, event := range events {
			event.Release()
		}
	}()
	for range 64 {
		event, e := c.NextEvent(ctx)
		if e != nil {
			t.Fatal(e)
		}
		events = append(events, event)
	}
	x, y := int16((before.CopyCursor.Col+1)%before.Cols), int16(before.CopyCursor.Row)
	r, e := c.CopyPointerCommand(ctx, wirev2.CopyCommand{Action: wirev2.CopyPointerDown, X: x, Y: y})
	if e != nil || r.State != terminal.CommandRejected || r.Reason != "native-capacity" || !r.CreditReturned {
		t.Fatal("full event queue did not refuse safely", r, e)
	}
	next, e := c.Checkpoint(ctx)
	if e != nil {
		t.Fatal("pre-press refusal ended stream", e)
	}
	v.Release()
	v = next
	ackInputClient(t, c, v)
	if v.Header().CopyCursor != before.CopyCursor || v.Header().HasSelection != before.HasSelection {
		t.Fatal("press mutated native selection before reserving future yank")
	}
	for _, event := range events {
		if e = c.ConsumeEvent(ctx, event, terminal.EventRejected); e != nil {
			t.Fatal(e)
		}
	}
	for _, action := range []wirev2.CopyAction{wirev2.CopyPointerDown, wirev2.CopyPointerUp} {
		r, e = c.CopyPointerCommand(ctx, wirev2.CopyCommand{Action: action, X: x, Y: y})
		if e != nil || r.State != terminal.CommandApplied {
			t.Fatal("capacity release did not restore new gesture", r, e)
		}
		next, e = c.Checkpoint(ctx)
		if e != nil {
			t.Fatal(e)
		}
		v.Release()
		v = next
		ackInputClient(t, c, v)
	}
	if !v.Header().CopyMode || spyCount(t, receipt) != 1 {
		t.Fatal("empty click synthesized yank or native host effect")
	}
	t.Log("64 real source events retained; press refused before mutation, stream/checkpoint/new empty gesture recover; no native or host clipboard action")
}
