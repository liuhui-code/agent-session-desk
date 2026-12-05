//go:build !windows

package terminal_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func notifyFixture(t *testing.T) writerFixture {
	t.Helper()
	binary := os.Getenv("ASD_V2_NOTIFY_BACKEND")
	if binary == "" {
		t.Skip("set isolated change-notification candidate")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	f := ownedWriterFixture(t)
	f.options.Width, f.options.Height = 191, 69
	return f
}
func openNotify(t *testing.T, f writerFixture) (*terminal.PSMuxV2Connection, *terminal.PSMuxV2View, terminal.ViewTarget) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	offer, err := terminal.ProbePSMuxTransport(ctx, f.dial, f.options)
	features := wirev2.BaseFeatures | wirev2.InputReceipt | wirev2.CopyState | wirev2.ViewNotify
	if err != nil || !offer.Features.Supports(features) {
		t.Fatal("missing negotiated notify contract", offer, err)
	}
	socket, err := f.dial(ctx)
	if err != nil {
		t.Fatal(err)
	}
	core, first, err := terminal.OpenPSMuxV2CopyState(ctx, socket, f.options, features)
	if err != nil {
		t.Fatal(err)
	}
	c, err := terminal.NewPSMuxV2Connection(core, first, "owned-notify-s", "owned-notify-r")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	target := terminal.ViewTarget{SessionID: "owned-notify-s", RunID: "owned-notify-r", Generation: 5, DeletionGeneration: 3}
	if err = c.BindViewTarget(target); err != nil {
		t.Fatal(err)
	}
	s, err := c.Next(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Release()
	if err = c.ApplyViewTarget(s, target); err != nil {
		t.Fatal(err)
	}
	return c, core, target
}
func notifyCommand(f writerFixture, command string) {
	args := []string{"send-keys", "-t", f.options.Session, "-H"}
	for _, b := range []byte(command) {
		args = append(args, fmt.Sprintf("%02x", b))
	}
	f.command(args...)
	f.command("send-keys", "-t", f.options.Session, "Enter")
}
func notifyNext(t *testing.T, c *terminal.PSMuxV2Connection, target terminal.ViewTarget, marker string) terminal.Screen {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	for {
		s, err := c.Next(ctx)
		if err != nil {
			t.Fatal("no output-driven checkpoint", err)
		}
		if err = c.ApplyViewTarget(s, target); err != nil {
			s.Release()
			t.Fatal(err)
		}
		if marker == "" || notifyStarts(s, marker) {
			return s
		}
		s.Release()
	}
}
func notifyStarts(s terminal.Screen, prefix string) bool {
	for i := 0; i < s.RowCount(); i++ {
		r := s.RowAt(i)
		var line strings.Builder
		for j := 0; j < r.RunCount(); j++ {
			line.WriteString(r.RunAt(j).Text)
		}
		if strings.HasPrefix(line.String(), prefix) {
			return true
		}
	}
	return false
}
func quietNotify(t *testing.T, c *terminal.PSMuxV2Connection, target terminal.ViewTarget) {
	t.Helper()
	for i := 0; i < 8; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		s, err := c.Next(ctx)
		cancel()
		if errors.Is(err, context.DeadlineExceeded) {
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		if err = c.ApplyViewTarget(s, target); err != nil {
			s.Release()
			t.Fatal(err)
		}
		s.Release()
	}
	t.Fatal("fixture never reached unchanged view")
}
func notifyStats(t *testing.T, f writerFixture) map[string]uint64 {
	return f.structuralStats(t, "ASD-VIEW-WORK", "ASD-WORK-UNSUPPORTED")
}

func TestNativeViewNotificationsCoalesceOutputWithoutScanningOrPolling(t *testing.T) {
	f := notifyFixture(t)
	endpointShellMarker(t, f, `ASD_NOTIFY_PID=$$; printf '\033[2J\033[HNOTIFY_READY\n'`, "NOTIFY_READY")
	c, core, target := openNotify(t, f)
	quietNotify(t, c, target)
	before := notifyStats(t, f)
	// The UI deliberately does not read frames during 150 output batches. The
	// original Main may sample revisions, but must not construct 150 snapshots.
	notifyCommand(f, `i=0; while [ "$i" -lt 150 ]; do printf '\033[HNOTIFY_BATCH_%04d\n' "$i"; i=$((i+1)); sleep 0.002; done; printf '\033[HNOTIFY_FINAL\n'`)
	until := time.Now().Add(4 * time.Second)
	for {
		if time.Now().After(until) {
			t.Fatal("finite synthetic output did not finish")
		}
		text := string(f.command("capture-pane", "-p", "-t", f.options.Session))
		if len(text) >= len("NOTIFY_FINAL") && text[:len("NOTIFY_FINAL")] == "NOTIFY_FINAL" {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	after := notifyStats(t, f)
	if after["notify-captures"] != before["notify-captures"] || after["notify-sent"] != before["notify-sent"]+1 {
		t.Fatal("slow consumer accumulated views/notices", before, after)
	}
	frame := notifyNext(t, c, target, "NOTIFY_FINAL")
	frame.Release()
	quietNotify(t, c, target)
	stable := notifyStats(t, f)
	quietNotify(t, c, target)
	if got := notifyStats(t, f); got["notify-captures"] != stable["notify-captures"] || got["notify-sent"] != stable["notify-sent"] {
		t.Fatal("idle rebuilt or sent snapshots", stable, got)
	}
	c.Close()
	if err := core.Close(); err != nil {
		t.Fatal(err)
	}
	endpointShellMarker(t, f, `test "$$" = "$ASD_NOTIFY_PID" && printf '\033[HNOTIFY_ORIGINAL\n'`, "NOTIFY_ORIGINAL")
	t.Logf("191x69; 150 output batches; slow UI deltas: changes=%d captures=%d notices=%d wire-bytes=%d; idle capture/notice delta=0/0", after["notify-changes"]-before["notify-changes"], after["notify-captures"]-before["notify-captures"], after["notify-sent"]-before["notify-sent"], after["notify-wire-bytes"]-before["notify-wire-bytes"])
}

func TestNativeViewNotificationsKeepFrozenCopyQuietAndLegacyPeerLive(t *testing.T) {
	f := notifyFixture(t)
	copyHistory(t, f)
	c, _, target := openNotify(t, f)
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	legacy, err := terminal.DialPSMux(ctx, f.dial, f.options)
	if err != nil {
		t.Fatal(err)
	}
	defer legacy.Close()
	notifyCommand(f, `sleep 0.6; printf '\033[HLIVE_BEHIND_FROZEN_COPY\n'`)
	if err = c.EnterCopyMode(ctx); err != nil {
		t.Fatal(err)
	}
	s := notifyNext(t, c, target, "")
	if !s.CopyMode {
		s.Release()
		t.Fatal("copy checkpoint missing")
	}
	s.Release()
	quietNotify(t, c, target)
	before := notifyStats(t, f)
	timer := time.NewTimer(800 * time.Millisecond)
	defer timer.Stop()
	select {
	case <-timer.C:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	quietNotify(t, c, target)
	after := notifyStats(t, f)
	if before["notify-captures"] != after["notify-captures"] || before["notify-sent"] != after["notify-sent"] {
		t.Fatal("hidden live output dirtied frozen view", before, after)
	}
	if err = legacy.Refresh(ctx); err != nil {
		t.Fatal(err)
	}
	if err = legacy.SendKey(ctx, "Escape"); err != nil {
		t.Fatal(err)
	}
	frame := notifyNext(t, c, target, "")
	if frame.CopyMode {
		frame.Release()
		t.Fatal("legacy exit did not invalidate v2 copy baseline")
	}
	frame.Release()
	c.RevokeViewTarget()
	if err = c.SendKey(ctx, "Enter"); err == nil {
		t.Fatal("notification revived deleted Run")
	}
	t.Log("frozen native copy ignores live output; legacy compact peer stays attached; deleted generation stays revoked")
}

func TestNativeViewNotificationsIncludeStatusOnlyChangesAndExpiry(t *testing.T) {
	f := notifyFixture(t)
	endpointShellMarker(t, f, `printf '\033[2J\033[HNOTIFY_METADATA_READY\n'`, "NOTIFY_METADATA_READY")
	c, _, target := openNotify(t, f)
	quietNotify(t, c, target)
	f.command("display-message", "-t", f.options.Session, "-d", "1500", "NOTIFY_STATUS_ONLY")
	s := notifyNext(t, c, target, "")
	if s.Status != "NOTIFY_STATUS_ONLY" {
		s.Release()
		t.Fatal("metadata-only change missing")
	}
	s.Release()
	s = notifyNext(t, c, target, "")
	defer s.Release()
	if s.Status != "" {
		t.Fatal("status expiry did not notify unchanged parser")
	}
}

func TestNativeViewNotificationOwnersRetireAcrossRepeatedViewClose(t *testing.T) {
	f := notifyFixture(t)
	endpointShellMarker(t, f, `ASD_NOTIFY_PID=$$; printf '\033[2J\033[HNOTIFY_CLOSE_READY\n'`, "NOTIFY_CLOSE_READY")
	var baseline uint64
	for i := 0; i < 8; i++ {
		c, core, target := openNotify(t, f)
		quietNotify(t, c, target)
		c.Close()
		core.Close()
		until := time.Now().Add(3 * time.Second)
		var used uint64
		for {
			views := f.stats(t)["views"]
			used = f.memoryStats(t)["transport-bytes"]
			if views == 0 && (i == 0 || used == baseline) {
				break
			}
			if time.Now().After(until) {
				t.Fatalf("cycle %d retained native watch/owner: views=%d used=%d baseline=%d", i, views, used, baseline)
			}
			time.Sleep(10 * time.Millisecond)
		}
		if i == 0 {
			baseline = used
		}
	}
	endpointShellMarker(t, f, `test "$$" = "$ASD_NOTIFY_PID" && printf '\033[HNOTIFY_CLOSE_ORIGINAL\n'`, "NOTIFY_CLOSE_ORIGINAL")
	t.Logf("8 view lifetimes; native logical pool returns to %d bytes; original shell retained (not RSS/OS resource acceptance)", baseline)
}

func TestNativeViewNotificationsIsolateSlowAndFastClientsOfSamePane(t *testing.T) {
	f := notifyFixture(t)
	endpointShellMarker(t, f, `printf '\033[2J\033[HNOTIFY_PEERS_READY\n'`, "NOTIFY_PEERS_READY")
	slow, _, slowTarget := openNotify(t, f)
	fast, _, fastTarget := openNotify(t, f)
	quietNotify(t, slow, slowTarget)
	quietNotify(t, fast, fastTarget)
	before := notifyStats(t, f)
	notifyCommand(f, `i=0; while [ "$i" -lt 80 ]; do printf '\033[HNOTIFY_PEER_%04d\n' "$i"; i=$((i+1)); sleep 0.003; done; printf '\033[HNOTIFY_PEERS_FINAL\n'`)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	count := uint64(0)
	for {
		s, err := fast.Next(ctx)
		if err != nil {
			t.Fatal("slow subscriber stalled fast peer", err)
		}
		count++
		if err = fast.ApplyViewTarget(s, fastTarget); err != nil {
			s.Release()
			t.Fatal(err)
		}
		finished := notifyStarts(s, "NOTIFY_PEERS_FINAL")
		s.Release()
		if finished {
			break
		}
	}
	after := notifyStats(t, f)
	if after["notify-captures"]-before["notify-captures"] != count {
		t.Fatal("unread slow peer also built screens", before, after, count)
	}
	s := notifyNext(t, slow, slowTarget, "NOTIFY_PEERS_FINAL")
	s.Release()
	slow.Close()
	if err := fast.SendText(ctx, "printf '\\033[HNOTIFY_FAST_SURVIVES\\n'"); err != nil {
		t.Fatal(err)
	}
	if err := fast.SendKey(ctx, "Enter"); err != nil {
		t.Fatal(err)
	}
	s = notifyNext(t, fast, fastTarget, "NOTIFY_FAST_SURVIVES")
	s.Release()
	t.Logf("same pane: fast consumed %d checkpoints, slow built zero until read; slow close preserves fast input", count)
}
