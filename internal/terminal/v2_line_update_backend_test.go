//go:build !windows

package terminal_test

import (
	"context"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestNativeLineUpdateUsesAcknowledgedBaseAndCompleteConnection(t *testing.T) {
	binary := os.Getenv("ASD_V2_LINE_BACKEND")
	if binary == "" {
		t.Skip("set isolated negotiated line-delta backend")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	f := ownedWriterFixture(t)
	f.options.Width, f.options.Height = 191, 69
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	offer, err := terminal.ProbePSMuxTransport(ctx, f.dial, f.options)
	if err != nil || !offer.Features.Supports(wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.CopyState|wirev2.LineDelta) {
		t.Fatal("line capability unavailable", offer, err)
	}
	socket, err := f.dial(ctx)
	if err != nil {
		t.Fatal(err)
	}
	core, first, err := terminal.OpenPSMuxV2LineDelta(ctx, socket, f.options, offer.Features)
	if err != nil {
		t.Fatal(err)
	}
	c, err := terminal.NewPSMuxV2Connection(core, first, "line-s", "line-r")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	target := terminal.ViewTarget{SessionID: "line-s", RunID: "line-r", Generation: 1}
	if err = c.BindViewTarget(target); err != nil {
		t.Fatal(err)
	}
	s, err := c.Next(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err = c.ApplyViewTarget(s, target); err != nil {
		t.Fatal(err)
	}
	s.Release()
	notifyCommand(f, `stty -echo; printf '\033[2J\033[H'; i=0; while [ "$i" -lt 60 ]; do printf '%0191d' "$i"; i=$((i+1)); done; printf '\033[1;1HLINE_BASE'`)
	s = notifyNext(t, c, target, "LINE_BASE")
	s.Release()
	before := core.ViewTransferStats()
	notifyCommand(f, `printf '\033[1;1HLINE_NEW'`)
	s = notifyNext(t, c, target, "LINE_NEW")
	if s.RowCount() != 69 {
		t.Fatal("delta escaped as partial screen")
	}
	s.Release()
	after := core.ViewTransferStats()
	if after.Deltas <= before.Deltas || after.JSONBytes <= before.JSONBytes {
		t.Fatal("actual update did not use delta", before, after)
	}
	t.Logf("actual PTY 191x69 before=%+v after=%+v", before, after)
}

func lineFixture(t *testing.T, cols, rows int) (writerFixture, *terminal.PSMuxV2View, *wirev2.DecodedView) {
	t.Helper()
	binary := os.Getenv("ASD_V2_LINE_BACKEND")
	if binary == "" {
		t.Skip("set isolated line-delta backend")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	f := ownedWriterFixture(t)
	f.options.Width, f.options.Height = cols, rows
	c, v := openLineCore(t, f)
	return f, c, v
}
func openLineCore(t *testing.T, f writerFixture) (*terminal.PSMuxV2View, *wirev2.DecodedView) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	offer, err := terminal.ProbePSMuxTransport(ctx, f.dial, f.options)
	if err != nil {
		t.Fatal(err)
	}
	socket, err := f.dial(ctx)
	if err != nil {
		t.Fatal(err)
	}
	c, v, err := terminal.OpenPSMuxV2LineDelta(ctx, socket, f.options, offer.Features)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close(); v.Release() })
	return c, v
}
func lineACK(t *testing.T, c *terminal.PSMuxV2View, v *wirev2.DecodedView) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	h := v.Header()
	if err := c.Acknowledge(ctx, h.Epoch, h.Seq); err != nil {
		t.Fatal(err)
	}
}
func lineWrite(t *testing.T, f writerFixture, c *terminal.PSMuxV2View, command, marker string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	r, err := c.SubmitText(ctx, command+"\n")
	if err != nil || r.State != terminal.InputWritten || !r.CreditReturned {
		t.Fatal("original input not delivered", r, err)
	}
	var last string
	for attempt := 0; attempt < 64; attempt++ {
		last = string(f.command("capture-pane", "-p", "-t", f.options.Session))
		for _, line := range strings.Split(last, "\n") {
			if strings.HasPrefix(line, marker) {
				return
			}
		}
		if ctx.Err() != nil {
			break
		}
	}
	t.Fatalf("public output marker not observed: bytes=%d ascii_suffix=%t cjk=%t emoji=%t", len(last), strings.Contains(last, "LINE"), strings.Contains(last, "界"), strings.Contains(last, "🙂"))
}
func TestNativeLineUpdateMatchesForcedCheckpointAndPreservesOSC8(t *testing.T) {
	f, c, first := lineFixture(t, 191, 69)
	lineACK(t, c, first)
	lineWrite(t, f, c, `stty -echo; printf '\033[2J\033[H'; i=0; while [ "$i" -lt 60 ]; do printf '%0191d' "$i"; i=$((i+1)); done; printf '\033[1;1HGRID_BASE'`, "GRID_BASE")
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	base, err := c.Checkpoint(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer base.Release()
	lineACK(t, c, base)
	lineWrite(t, f, c, `printf '\033[1;1H\033]8;;file:///C:/owned/line.md\007\347\225\214\360\237\231\202\033]8;;\007LINE'`, "界🙂LINE")
	before := c.ViewTransferStats()
	next, err := c.Update(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer next.Release()
	lineACK(t, c, next)
	after := c.ViewTransferStats()
	full, err := c.Checkpoint(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer full.Release()
	last := c.ViewTransferStats()
	if next.Header().Delta || !reflect.DeepEqual(next.Rows(), full.Rows()) || !strings.HasPrefix(base.Rows()[0].Runs[0].Text, "GRID_BASE") {
		t.Fatal("composed rows or old immutable owner changed")
	}
	found := false
	for _, r := range next.Rows()[0].Runs {
		if r.HasLink && r.Link == "file:///C:/owned/line.md" && r.Text == "界🙂" && r.Width == 4 {
			found = true
		}
	}
	if !found || after.Deltas != before.Deltas+1 || last.Checkpoints != after.Checkpoints+1 {
		t.Fatal("link/width or forced full route lost", before, after, last)
	}
	deltaBytes, fullBytes := after.JSONBytes-before.JSONBytes, last.JSONBytes-after.JSONBytes
	if deltaBytes*5 >= fullBytes {
		t.Fatal("single-row update did not save 80% logical bytes", deltaBytes, fullBytes)
	}
	t.Logf("actual 191x69 single-row update JSON=%d forced checkpoint JSON=%d; source shell kept", deltaBytes, fullBytes)
	lineACK(t, c, full)
}

func TestNativeLineResizeAndCopyTransitionsForceCompleteEpoch(t *testing.T) {
	f, c, first := lineFixture(t, 191, 69)
	lineACK(t, c, first)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	r, err := c.ResizeViewport(ctx, 500, 200)
	if err != nil || r.State != terminal.ViewportApplied {
		t.Fatal(r, err)
	}
	before := c.ViewTransferStats()
	large, err := c.Update(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer large.Release()
	lineACK(t, c, large)
	after := c.ViewTransferStats()
	if large.Header().Cols != 500 || large.Header().Rows != 200 || large.Header().Epoch <= first.Header().Epoch || after.Checkpoints != before.Checkpoints+1 {
		t.Fatal("resize crossed epoch with delta", large.Header(), before, after)
	}
	for _, action := range []wirev2.CopyAction{wirev2.CopyEnter, wirev2.CopyExit} {
		old := c.ViewTransferStats()
		result, err := c.CopyStateCommand(ctx, wirev2.CopyCommand{Action: action})
		if err != nil || result.State != terminal.CommandApplied {
			t.Fatal(result, err)
		}
		v, err := c.Update(ctx)
		if err != nil {
			t.Fatal(err)
		}
		lineACK(t, c, v)
		if c.ViewTransferStats().Checkpoints != old.Checkpoints+1 || v.Header().CopyMode != (action == wirev2.CopyEnter) {
			t.Fatal("copy transition was partial")
		}
		v.Release()
	}
	lineWrite(t, f, c, `printf '\033[1;1HAFTER_COPY'`, "AFTER_COPY")
}

func TestNativeLineClientsKeepSeparateAcknowledgedBaselines(t *testing.T) {
	f, fast, first := lineFixture(t, 191, 69)
	lineACK(t, fast, first)
	slow, slowFirst := openLineCore(t, f)
	lineACK(t, slow, slowFirst)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for _, marker := range []string{"PEER_A", "PEER_B", "PEER_C"} {
		lineWrite(t, f, fast, `printf '\033[1;1H`+marker+`'`, marker)
		v, err := fast.Update(ctx)
		if err != nil {
			t.Fatal(err)
		}
		lineACK(t, fast, v)
		v.Release()
	}
	v, err := slow.Update(ctx)
	if err != nil {
		t.Fatal("slow baseline used fast seq", err)
	}
	defer v.Release()
	lineACK(t, slow, v)
	if !strings.HasPrefix(v.Rows()[0].Runs[0].Text, "PEER_C") || slow.ViewTransferStats().Deltas != 1 {
		t.Fatal("peer update did not match its own ACKed image")
	}
	slow.Close()
	lineWrite(t, f, fast, `printf '\033[1;1HPEER_ALIVE'`, "PEER_ALIVE")
	v2, err := fast.Update(ctx)
	if err != nil {
		t.Fatal("closing other client broke original", err)
	}
	lineACK(t, fast, v2)
	v2.Release()
	budget := v.ProjectionBudget()
	v.Release()
	slowFirst.Release()
	slow.Close()
	if budget.Used() != 0 {
		t.Fatal("closed line client retained baseline", budget.Used())
	}
}

func TestNativeLineUpdateChoosesFullWhenEveryPhysicalRowChanges(t *testing.T) {
	f, c, first := lineFixture(t, 120, 32)
	lineACK(t, c, first)
	lineWrite(t, f, c, `stty -echo; printf '\033[2J\033[H'; i=0; while [ "$i" -lt 31 ]; do printf '%0119d\n' "$i"; i=$((i+1)); done; printf 'ALL_CHANGED'`, "ALL_CHANGED")
	before := c.ViewTransferStats()
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	v, err := c.Update(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Release()
	lineACK(t, c, v)
	after := c.ViewTransferStats()
	if after.Checkpoints != before.Checkpoints+1 || after.Deltas != before.Deltas || v.Header().Epoch != first.Header().Epoch {
		t.Fatal("full-cost fallback did not preserve epoch", before, after)
	}
	t.Logf("all 32 rows changed: full fallback JSON=%d", after.JSONBytes-before.JSONBytes)
}

func TestNativeUnselectedLineCapabilityRetainsCheckpointProtocol(t *testing.T) {
	f, owner, first := lineFixture(t, 120, 32)
	lineACK(t, owner, first)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	offer, err := terminal.ProbePSMuxTransport(ctx, f.dial, f.options)
	if err != nil {
		t.Fatal(err)
	}
	socket, err := f.dial(ctx)
	if err != nil {
		t.Fatal(err)
	}
	old, initial, err := terminal.OpenPSMuxV2CopyState(ctx, socket, f.options, offer.Features)
	if err != nil {
		t.Fatal(err)
	}
	defer old.Close()
	defer initial.Release()
	lineACK(t, old, initial)
	v, err := old.Update(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Release()
	lineACK(t, old, v)
	if old.ViewTransferStats().Deltas != 0 || old.ViewTransferStats().Checkpoints != 2 {
		t.Fatal("offered-only capability was silently selected")
	}
}
