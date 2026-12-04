//go:build !windows

package terminal_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestV2GoClientReceivesNativeIntentAndConsumesWithoutHostAction(t *testing.T) {
	f := endpointFixture(t)
	endpointShellMarker(t, f, `ASD_GO_EVENT_PID=$$; ASD_GO_EVENT_TOKEN=kept; printf '\033[2J\033[HGO_EVENT_READY\n'`, "GO_EVENT_READY")
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	conn, err := f.dial(ctx)
	if err != nil {
		t.Fatal("private endpoint dial failed")
	}
	c, first, err := terminal.OpenPSMuxV2View(ctx, conn, f.options, wirev2.BaseFeatures)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	defer first.Release()
	base := first.Header()
	if err = c.Acknowledge(ctx, base.Epoch, base.Seq); err != nil {
		t.Fatal(err)
	}
	enabled, err := c.SubscribeProgramClipboard(ctx)
	if err != nil || !enabled {
		t.Fatal("actual Go event subscription unavailable", err)
	}
	const text = "ASD public Go intent 界"
	eventShellCommand(t, f, "printf '"+eventOSC(text)+"'")
	event, err := c.NextEvent(ctx)
	if err != nil {
		t.Fatal("actual Go native intent missing", err)
	}
	defer event.Release()
	h := event.Header()
	if h.Scope != base.Scope || h.EventID == 0 || h.DeliverySeq != 1 || h.Source != "program_osc52" || h.Audience != "pane_subscribers" || h.RequestID != 0 || h.Selector != "c" || event.Text() != text {
		t.Fatal("typed native event contract changed")
	}
	if strings.Contains(fmt.Sprintf("%v %#v %q", event, event, event), text) {
		t.Fatal("event diagnostic exposed payload")
	}
	// This substitute rejects the intent: there is no OS clipboard call.
	if err = c.ConsumeEvent(ctx, event, terminal.EventRejected); err != nil {
		t.Fatal("explicit event rejection did not return bounded credit", err)
	}
	if err = c.ConsumeEvent(ctx, event, terminal.EventRejected); err != nil {
		t.Fatal("duplicate local consumption was not idempotent", err)
	}
	if err = c.Probe(ctx, 161); err != nil {
		t.Fatal("event consumer blocked control", err)
	}
	next, err := c.Checkpoint(ctx)
	if err != nil {
		t.Fatal("event lifecycle consumed view credit", err)
	}
	defer next.Release()
	if next.Header().Scope != base.Scope {
		t.Fatal("event subscription replaced native scope")
	}
	c.Close()
	if event.Text() != text {
		t.Fatal("close invalidated retained read-only intent")
	}
	endpointShellMarker(t, f, `test "$$" = "$ASD_GO_EVENT_PID" && printf '\033[HGO_EVENT_AFTER_%s\n' "$ASD_GO_EVENT_TOKEN"`, "GO_EVENT_AFTER_kept")
}

func nativeEventClient(t *testing.T, f writerFixture, ctx context.Context) (*terminal.PSMuxV2View, *wirev2.DecodedView) {
	t.Helper()
	conn, e := f.dial(ctx)
	if e != nil {
		t.Fatal("private event dial failed")
	}
	c, v, e := terminal.OpenPSMuxV2View(ctx, conn, f.options, wirev2.BaseFeatures)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { c.Close(); v.Release() })
	h := v.Header()
	if e = c.Acknowledge(ctx, h.Epoch, h.Seq); e != nil {
		t.Fatal(e)
	}
	return c, v
}
func TestV2GoClientNativeBurstSeparatesCustodyFromConsumption(t *testing.T) {
	f := endpointFixture(t)
	endpointShellMarker(t, f, `ASD_GO_BURST_PID=$$; ASD_GO_BURST_TOKEN=kept; printf '\033[2J\033[HGO_BURST_READY\n'`, "GO_BURST_READY")
	ctx, stop := context.WithTimeout(context.Background(), 15*time.Second)
	defer stop()
	slow, _ := nativeEventClient(t, f, ctx)
	fast, _ := nativeEventClient(t, f, ctx)
	for _, c := range []*terminal.PSMuxV2View{slow, fast} {
		if enabled, e := c.SubscribeProgramClipboard(ctx); e != nil || !enabled {
			t.Fatal(e)
		}
	}
	var burst strings.Builder
	for i := 1; i <= 64; i++ {
		burst.WriteString(eventOSC(fmt.Sprintf("public Go burst %d 界", i)))
	}
	eventShellCommand(t, f, "printf '"+burst.String()+"'")
	var retained []*wirev2.ClipboardEvent
	defer func() {
		for _, event := range retained {
			event.Release()
		}
	}()
	for i := uint64(1); i <= 64; i++ {
		event, e := slow.NextEvent(ctx)
		if e != nil {
			t.Fatal(e)
		}
		retained = append(retained, event)
		other, e := fast.NextEvent(ctx)
		if e != nil {
			t.Fatal(e)
		}
		if event.Header().DeliverySeq != i || event.Header().EventID != other.Header().EventID || event.Text() != fmt.Sprintf("public Go burst %d 界", i) {
			other.Release()
			t.Fatal("Go native burst lost identity/order")
		}
		if e = fast.ConsumeEvent(ctx, other, terminal.EventRejected); e != nil {
			other.Release()
			t.Fatal(e)
		}
		other.Release()
	}
	eventShellCommand(t, f, "printf '"+eventOSC("public Go after consumed")+"'")
	last, e := fast.NextEvent(ctx)
	if e != nil {
		t.Fatal("fast Go consumer did not keep source credit", e)
	}
	defer last.Release()
	if last.Header().DeliverySeq != 65 {
		t.Fatal("consumed prefix failed to advance")
	}
	if e = fast.ConsumeEvent(ctx, last, terminal.EventRejected); e != nil {
		t.Fatal(e)
	}
	if event, e := slow.NextEvent(ctx); event != nil || e == nil || !strings.Contains(e.Error(), "peer-event: capacity") {
		if event != nil {
			event.Release()
		}
		t.Fatal("custody alone freed native credit", e)
	}
	slow.Close()
	if retained[0].Text() != "public Go burst 1 界" {
		t.Fatal("slow failure invalidated retained owner")
	}
	if e = fast.Probe(ctx, 962); e != nil {
		t.Fatal("slow consumer poisoned peer", e)
	}
	endpointShellMarker(t, f, `test "$$" = "$ASD_GO_BURST_PID" && printf '\033[HGO_BURST_AFTER_%s\n' "$ASD_GO_BURST_TOKEN"`, "GO_BURST_AFTER_kept")
}
func TestV2GoClientNativeLargeEventAndPolicyRetryKeepOriginalBinding(t *testing.T) {
	f := endpointFixture(t)
	f.command("set-option", "-t", f.options.Session, "set-clipboard", "off")
	ctx, stop := context.WithTimeout(context.Background(), 10*time.Second)
	defer stop()
	c, view := nativeEventClient(t, f, ctx)
	if enabled, e := c.SubscribeProgramClipboard(ctx); e != nil || enabled {
		t.Fatal("disabled source policy misreported", e)
	}
	f.command("set-option", "-t", f.options.Session, "set-clipboard", "on")
	if enabled, e := c.SubscribeProgramClipboard(ctx); e != nil || !enabled {
		t.Fatal("Go policy retry demanded reconnect", e)
	}
	eventShellCommand(t, f, `printf '\033]52;c;'; j=0; while [ "$j" -lt 21845 ]; do printf 'QUFB'; j=$((j+1)); done; printf 'QQ==\007'`)
	event, e := c.NextEvent(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer event.Release()
	if event.Header().Scope != view.Header().Scope || len(event.Text()) != 65536 || event.Text() != strings.Repeat("A", 65536) {
		t.Fatal("Go fragmented event lost exact payload/scope")
	}
	if e = c.ConsumeEvent(ctx, event, terminal.EventRejected); e != nil {
		t.Fatal(e)
	}
	if e = c.Probe(ctx, 963); e != nil {
		t.Fatal(e)
	}
}
