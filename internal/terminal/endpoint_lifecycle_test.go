//go:build !windows

package terminal_test

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestEndpointNormalRuntimeDoesNotAdvertiseOrRegisterPartialBase(t *testing.T) {
	binary := os.Getenv("ASD_V2_NORMAL_BACKEND")
	if binary == "" {
		t.Skip("set ASD_V2_NORMAL_BACKEND to normal unregistered candidate")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	f := ownedWriterFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	offer, e := terminal.ProbePSMuxTransport(ctx, f.dial, f.options)
	if e != nil || offer.Protocol != terminal.PSMuxCompact || offer.Features != 0 {
		t.Fatal("partial base was advertised")
	}
	conn, e := f.dial(ctx)
	if e != nil {
		t.Fatal("owned dial failed")
	}
	c, v, e := terminal.OpenPSMuxV2View(ctx, conn, f.options, wirev2.BaseFeatures)
	if c != nil {
		c.Close()
	}
	if v != nil {
		v.Release()
	}
	if e == nil {
		t.Fatal("normal runtime registered incomplete service")
	}
	if got := f.stats(t)["views"]; got != 0 {
		t.Fatal("unsupported entry attached a ghost view")
	}
}

func endpointShellMarker(t *testing.T, f writerFixture, command, marker string) {
	t.Helper()
	args := []string{"send-keys", "-t", f.options.Session, "-H"}
	for _, b := range []byte(command) {
		args = append(args, fmt.Sprintf("%02x", b))
	}
	f.command(args...)
	f.command("send-keys", "-t", f.options.Session, "Enter")
	until := time.Now().Add(3 * time.Second)
	for {
		plain := string(f.command("capture-pane", "-p", "-t", f.options.Session))
		for _, line := range strings.Split(plain, "\n") {
			if strings.HasPrefix(line, marker) {
				return
			}
		}
		if time.Now().After(until) {
			t.Fatal("owned original shell marker missing")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestEndpointAcknowledgedIdleHasNoScreenDeadlineAndOriginalShellStillWorks(t *testing.T) {
	f := endpointFixture(t)
	endpointShellMarker(t, f, `ASD_SERVICE_PID=$$; ASD_SERVICE_TOKEN=kept; printf '\033[2J\033[HIDLE_SERVICE_READY\n'`, "IDLE_SERVICE_READY")
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	conn, e := f.dial(ctx)
	if e != nil {
		t.Fatal("owned dial failed")
	}
	c, first, e := terminal.OpenPSMuxV2View(ctx, conn, f.options, wirev2.BaseFeatures)
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	defer first.Release()
	h := first.Header()
	if e := c.Acknowledge(ctx, h.Epoch, h.Seq); e != nil {
		t.Fatal(e)
	}
	// Longer than upstream AUTH/read timeout and this service's unacked-view
	// timeout. A consumed, unchanged screen must not depend on new PTY output.
	time.Sleep(6 * time.Second)
	next, e := c.Checkpoint(ctx)
	if e != nil {
		t.Fatal(e)
	}
	nh := next.Header()
	next.Release()
	if nh.Scope != h.Scope || nh.Seq != h.Seq+1 {
		t.Fatal("idle replaced the original native scope")
	}
	if e := c.Acknowledge(ctx, nh.Epoch, nh.Seq); e != nil {
		t.Fatal(e)
	}
	// Input intentionally uses the existing independent legacy path. This is
	// process-continuity evidence, not a claim that v2 input is implemented.
	endpointShellMarker(t, f, `test "$$" = "$ASD_SERVICE_PID" && printf '\033[HIDLE_AFTER_%s\n' "$ASD_SERVICE_TOKEN"`, "IDLE_AFTER_kept")
	last, e := c.Checkpoint(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer last.Release()
	if last.Header().Scope != h.Scope {
		t.Fatal("shell continuity changed runtime scope")
	}
	if e := c.Close(); e != nil {
		t.Fatal(e)
	}
	endpointShellMarker(t, f, `test "$$" = "$ASD_SERVICE_PID" && printf '\033[HCLOSED_AFTER_%s\n' "$ASD_SERVICE_TOKEN"`, "CLOSED_AFTER_kept")
	t.Log("six-second acknowledged idle and close preserved original PID/non-exported state; legacy input control only")
}

func TestEndpointMixedLegacyClientRetainsNativeLargestGeometryAndScope(t *testing.T) {
	f := endpointFixture(t)
	f.command("set-option", "-g", "-t", f.options.Session, "window-size", "largest")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	conn, e := f.dial(ctx)
	if e != nil {
		t.Fatal("legacy dial failed")
	}
	opts := f.options
	opts.Width = 200
	opts.Height = 60
	legacy, e := terminal.OpenPSMux(ctx, conn, opts)
	if e != nil {
		t.Fatal(e)
	}
	defer legacy.Close()
	old, e := legacy.Next(ctx)
	for e == nil && (old.Width != opts.Width || old.Height != opts.Height) {
		old, e = legacy.Next(ctx)
	}
	if e != nil {
		t.Fatal(e)
	}
	conn, e = f.dial(ctx)
	if e != nil {
		t.Fatal("service dial failed")
	}
	c, v, e := terminal.OpenPSMuxV2View(ctx, conn, f.options, wirev2.BaseFeatures)
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	defer v.Release()
	h := v.Header()
	if int(h.Cols) != old.Width || int(h.Rows) != old.Height || h.Cols < 200 {
		t.Fatalf("native largest geometry mismatch: legacy=%dx%d bound=%dx%d", old.Width, old.Height, h.Cols, h.Rows)
	}
	if e := c.Acknowledge(ctx, h.Epoch, h.Seq); e != nil {
		t.Fatal(e)
	}
	next, e := c.Checkpoint(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer next.Release()
	if next.Header().Scope != h.Scope {
		t.Fatal("mixed client changed native lifetime")
	}
	if e := legacy.SendText(ctx, `printf '\033[HMIXED_SERVICE_OK\n'`); e != nil {
		t.Fatal(e)
	}
	if e := legacy.SendKey(ctx, "Enter"); e != nil {
		t.Fatal(e)
	}
	for {
		screen, e := legacy.Next(ctx)
		if e != nil {
			t.Fatal(e)
		}
		if writerRowStarts(screen, "MIXED_SERVICE_OK") {
			break
		}
	}
	if e := c.Close(); e != nil {
		t.Fatal(e)
	}
	if e := legacy.Refresh(ctx); e != nil {
		t.Fatal("closing service poisoned legacy client")
	}
}
