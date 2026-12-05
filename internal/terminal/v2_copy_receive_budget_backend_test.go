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
	"unsafe"
)

func TestNativeCopyYankReceptionSurvivesFullOrdinaryViewBudget(t *testing.T) {
	nativeCopyYankFullBudget(t, "")
}

func TestNativeCopyReleaseKeepsPrepaidOwnersAtFullNativeAndGoPools(t *testing.T) {
	binary := os.Getenv("ASD_V2_COPY_PRESSURE_BACKEND")
	if binary == "" {
		t.Skip("set isolated copy-pressure candidate")
	}
	t.Setenv("ASD_V2_COPY_INTERACTION_BACKEND", binary)
	nativeCopyYankFullBudget(t, filepath.Join(t.TempDir(), "owned-copy-pressure.txt"))
}

func nativeCopyYankFullBudget(t *testing.T, receipt string) {
	if receipt != "" {
		t.Cleanup(func() {
			data, e := os.ReadFile(receipt)
			if e != nil || len(data) > 256 {
				t.Error("bounded pressure metadata unavailable")
				return
			}
			for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
				var phase string
				var used, limit uint64
				if n, _ := fmt.Sscanf(line, "%s %d %d", &phase, &used, &limit); n != 3 || (phase != "armed" && phase != "release-admit" && phase != "consumed" && phase != "closed") {
					t.Error("invalid pressure metadata structure")
					continue
				}
				t.Logf("retained native metadata %s used=%d limit=%d", phase, used, limit)
			}
		})
	}
	extra := []string{}
	if receipt != "" {
		extra = append(extra, "ASD_COPY_PRESSURE_RECEIPT="+receipt)
	}
	f, _ := copySpyFixture(t, false, extra...)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	socket, e := f.dial(ctx)
	if e != nil {
		t.Fatal(e)
	}
	c, first, e := terminal.OpenPSMuxV2CopyPointer(ctx, socket, f.options, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.CopyState|wirev2.CopyInteraction|wirev2.CopyPointer|wirev2.Viewport)
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	defer first.Release()
	enableEventClient(t, c, first)
	sized, e := c.ResizeViewport(ctx, 191, 69)
	if e != nil || sized.State != terminal.ViewportApplied {
		t.Fatal("resize", e)
	}
	v, e := c.Checkpoint(ctx)
	if e != nil {
		t.Fatal(e)
	}
	ackInputClient(t, c, v)
	defer func() { v.Release() }()
	endpointShellMarker(t, f, `printf '\033[2J\033[H'; i=1; while test "$i" -le 64; do printf '%0190d\n' "$i"; i=$((i+1)); done; printf 'COPY_GO_EVENT_READY\n'`, "COPY_GO_EVENT_READY")
	next := copyCommandView(t, c, v.Header(), wirev2.CopyCommand{Action: wirev2.CopyEnter})
	v.Release()
	v = next
	for _, a := range []wirev2.CopyCommand{{Action: wirev2.CopyPointerDown, X: 0, Y: 1}, {Action: wirev2.CopyPointerDrag, X: 189, Y: 40}} {
		r, e := c.CopyPointerCommand(ctx, a)
		if e != nil || r.State != terminal.CommandApplied {
			t.Fatal("pointer preparation", e)
		}
		next, e = c.Checkpoint(ctx)
		if e != nil {
			t.Fatal(e)
		}
		v.Release()
		v = next
		ackInputClient(t, c, v)
	}
	if e = c.Probe(ctx, 731); e != nil {
		t.Fatal(e)
	}
	if receipt != "" {
		waitCopyPressure(t, receipt, "armed", true)
	}
	budget := v.ProjectionBudget()
	pressure := budget.Reserve(uint64(wirev2.MaxJSONBudget) - budget.Used() - uint64(unsafe.Sizeof(wirev2.ViewLease{})))
	if pressure == nil || budget.Used() != wirev2.MaxJSONBudget {
		t.Fatal("ordinary quota not full")
	}
	defer pressure.Release()
	rejected, e := c.SubmitText(ctx, "PUBLIC_MUST_NOT_REACH_NATIVE")
	if e == nil || rejected.State != terminal.InputNotSent || rejected.RequestID != 0 || budget.Used() != wirev2.MaxJSONBudget {
		t.Fatal("refused text changed original prepaid owners", e)
	}
	replaced, e := c.CopyPointerCommand(ctx, wirev2.CopyCommand{Action: wirev2.CopyPointerDown, X: 2, Y: 1})
	if e == nil || replaced.State != terminal.CommandNotSent || replaced.RequestID != 0 || budget.Used() != wirev2.MaxJSONBudget {
		t.Fatal("refused replacement changed original prepaid owners", e)
	}
	r, e := c.CopyPointerCommand(ctx, wirev2.CopyCommand{Action: wirev2.CopyPointerUp, X: 189, Y: 40})
	if e != nil || r.State != terminal.CommandApplied {
		t.Fatal("prepaid release or reliable reception failed", r.State, e)
	}
	if receipt != "" {
		waitCopyPressure(t, receipt, "release-admit", true)
	}
	event, e := c.NextEvent(ctx)
	if e != nil {
		t.Fatal("future yank receiver borrowed ordinary quota", e)
	}
	defer event.Release()
	if event.Header().RequestID != r.RequestID || len(event.Text()) < 7000 {
		t.Fatal("fixture did not deliver the original large selection")
	}
	if e = c.ConsumeEvent(ctx, event, terminal.EventRejected); e != nil {
		t.Fatal(e)
	}
	if receipt != "" {
		waitCopyPressure(t, receipt, "consumed", false)
	}
	pressure.Release()
	next, e = c.Checkpoint(ctx)
	if e != nil {
		t.Fatal(e)
	}
	v.Release()
	v = next
	ackInputClient(t, c, v)
	t.Log("191x69; >7KiB real selection; ordinary Go quota filled to 8MiB; original up/yank/event receipt progressed; no host action")
}

func waitCopyPressure(t *testing.T, path, phase string, full bool) {
	t.Helper()
	end := time.Now().Add(time.Second)
	for {
		data, e := os.ReadFile(path)
		if e == nil {
			if len(data) > 256 {
				t.Fatal("pressure metadata exceeded bound")
			}
			for _, line := range strings.Split(string(data), "\n") {
				var got string
				var used, limit uint64
				if n, _ := fmt.Sscanf(line, "%s %d %d", &got, &used, &limit); n == 3 && got == phase {
					if limit != 32*1024*1024 || used > limit || full && used != limit {
						t.Fatal("native pressure phase inconsistent", got, used, limit)
					}
					t.Logf("native metadata %s used=%d limit=%d", got, used, limit)
					return
				}
			}
		}
		if time.Now().After(end) {
			t.Fatal("native pressure metadata phase missing", phase)
		}
		time.Sleep(time.Millisecond)
	}
}
