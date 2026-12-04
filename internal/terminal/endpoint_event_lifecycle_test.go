//go:build !windows

package terminal_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestEndpointEventLargePayloadFragmentsAndInvalidSourceDoesNotPublish(t *testing.T) {
	f := endpointFixture(t)
	p := subscribedEventPeer(t, f)
	defer p.conn.Close()
	// Generate 64KiB inside the original shell, without oversized CLI argv,
	// private files, an editor or any clipboard API. This crosses 64KiB wire.
	eventShellCommand(t, f, `printf '\033]52;c;'; j=0; while [ "$j" -lt 21845 ]; do printf 'QUFB'; j=$((j+1)); done; printf 'QQ==\007'`)
	p.event(t, 1, strings.Repeat("A", 65536))
	p.receipt(t, "event_received", 1)
	p.receipt(t, "event_consumed", 1)
	p.ping(t)
	endpointShellMarker(t, f, `printf '\033]52;c;YQ=\007\033]52;c;AA==\007\033]52;c;/w==\007'; printf '\033[HINVALID_EVENT_DONE\n'`, "INVALID_EVENT_DONE")
	p.ping(t) // A malformed source must not leave an Event before this Control.
	eventShellCommand(t, f, "printf '"+eventOSC("public valid after invalid")+"'")
	if p.event(t, 2, "public valid after invalid") != 2 {
		t.Fatal("invalid source consumed event identity")
	}
	p.receipt(t, "event_received", 2)
	p.receipt(t, "event_consumed", 2)
	p.ping(t)
	t.Log("64KiB program payload traversed actual physical fragments; malformed padding/NUL/UTF8 produced no event")
}

func TestEndpointEventPolicyAndLiveParserRebuildPreserveOnlyNewIntent(t *testing.T) {
	f := endpointFixture(t)
	p := subscribedEventPeer(t, f)
	defer p.conn.Close()
	eventShellCommand(t, f, "printf '"+eventOSC("public before rebuild")+"'")
	p.event(t, 1, "public before rebuild")
	p.receipt(t, "event_received", 1)
	p.receipt(t, "event_consumed", 1)
	p.ping(t)
	f.command("set-option", "-t", f.options.Session, "set-clipboard", "off")
	if strings.TrimSpace(string(f.command("show-options", "-t", f.options.Session, "-v", "set-clipboard"))) != "off" {
		t.Fatal("source policy was not disabled")
	}
	endpointShellMarker(t, f, "printf '"+eventOSC("public disabled source")+`'; printf '\033[HPOLICY_OFF_DONE\n'`, "POLICY_OFF_DONE")
	p.ping(t)
	f.command("set-option", "-t", f.options.Session, "set-clipboard", "on")
	f.command("clear-history", "-t", f.options.Session)
	eventShellCommand(t, f, "printf '"+eventOSC("public after rebuild")+"'")
	if p.event(t, 2, "public after rebuild") != 2 {
		t.Fatal("parser rebuild replayed old output or detached its live observer")
	}
	p.receipt(t, "event_received", 2)
	p.receipt(t, "event_consumed", 2)
	p.ping(t)
	t.Log("policy-off blocks source; live parser rebuild preserves observer without historical replay")
}

func TestEndpointEventFutureReceiptFailsOnlyOriginalBinding(t *testing.T) {
	for _, kind := range []string{"event_received", "event_consumed"} {
		t.Run(kind, func(t *testing.T) {
			f := endpointFixture(t)
			p := subscribedEventPeer(t, f)
			defer p.conn.Close()
			peer := subscribedEventPeer(t, f)
			defer peer.conn.Close()
			p.receipt(t, kind, 1) // No event has been emitted or sent.
			m, e := p.decoder.NextControl(p.reader)
			if e != nil {
				t.Fatal("future receipt lost bounded terminal failure", e)
			}
			cause, ok := wirev2.DecodeEndpointFailure(m.Data)
			if !ok || !strings.Contains(cause.Error(), "peer-event: ack-order") {
				t.Fatal("future event receipt did not revoke binding", cause)
			}
			peer.ping(t)
			endpointShellMarker(t, f, fmt.Sprintf(`printf '\033[HFUTURE_%s_KEPT\n'`, kind), "FUTURE_"+kind+"_KEPT")
		})
	}
}

func TestEndpointEventWriterReplacementRevokesOldSourceAndNewBindingStartsFresh(t *testing.T) {
	f := endpointFixture(t)
	old := subscribedEventPeer(t, f)
	defer old.conn.Close()
	eventShellCommand(t, f, "printf '"+eventOSC("public original source")+"'")
	old.event(t, 1, "public original source")
	old.receipt(t, "event_received", 1)
	old.receipt(t, "event_consumed", 1)
	old.ping(t)
	// Exercise the fixed backend's real configured-shell respawn path in this
	// disposable fixture only, retaining its numeric pane but replacing writer.
	f.command("set-option", "-g", "-t", f.options.Session, "default-shell", "/bin/sh")
	target := fmt.Sprintf("%s:.%%%d", f.options.Session, f.options.Pane)
	f.command("respawn-pane", "-k", "-E", "-t", target)
	f.command("respawn-pane", "-k", "-t", target)
	m, e := old.decoder.NextControl(old.reader)
	if e != nil {
		t.Fatal("original source retirement lost identity cause", e)
	}
	cause, ok := wirev2.DecodeEndpointFailure(m.Data)
	if !ok || !strings.Contains(cause.Error(), "peer-identity: stale-scope") {
		t.Fatal("original source survived its native writer", cause)
	}
	next := subscribedEventPeer(t, f)
	defer next.conn.Close()
	if next.scope.BackendEpoch != old.scope.BackendEpoch || next.scope.PaneEpoch == old.scope.PaneEpoch || next.scope.Binding == old.scope.Binding {
		t.Fatal("replacement source reused old native identity")
	}
	eventShellCommand(t, f, "printf '"+eventOSC("public replacement source")+"'")
	if next.event(t, 1, "public replacement source") != 1 {
		t.Fatal("replacement source inherited old event stream")
	}
	next.receipt(t, "event_received", 1)
	next.receipt(t, "event_consumed", 1)
	next.ping(t)
}

func TestEndpointEventBindingCloseDoesNotExhaustSourceAudience(t *testing.T) {
	f := endpointFixture(t)
	var last uint64
	for i := 0; i < 6; i++ {
		p := subscribedEventPeer(t, f)
		eventShellCommand(t, f, "printf '"+eventOSC("public rebind fixture")+"'")
		id := p.event(t, 1, "public rebind fixture")
		if id <= last {
			t.Fatal("binding close reset the original source identity")
		}
		last = id
		p.receipt(t, "event_received", 1)
		p.receipt(t, "event_consumed", 1)
		p.ping(t)
		p.conn.Close()
		endpointShellMarker(t, f, fmt.Sprintf(`printf '\033[HREBIND_%d_DONE\n'`, i), fmt.Sprintf("REBIND_%d_DONE", i))
	}
	t.Log("six sequential bindings reused original writer without exhausting four audience slots; per-binding delivery restarted, source ID did not")
}

func TestEndpointEventDisabledSubscriptionCanBeEnabledOnOriginalBinding(t *testing.T) {
	f := endpointFixture(t)
	f.command("set-option", "-t", f.options.Session, "set-clipboard", "off")
	p := eventPeerForPolicy(t, f, false)
	defer p.conn.Close()
	p.ping(t)
	f.command("set-option", "-t", f.options.Session, "set-clipboard", "on")
	p.request++
	sendEndpointMessage(t, p.conn, p.request, []byte(fmt.Sprintf(`{"schema":1,"type":"event_subscribe","request_id":%d,"binding":"%s","program_clipboard":true}`, p.request, p.binding)))
	m, e := p.decoder.NextControl(p.reader)
	if e != nil {
		t.Fatal("original binding could not enable event policy", e)
	}
	var s struct {
		Type, Binding string
		Enabled       bool
	}
	if json.Unmarshal(m.Data, &s) != nil || s.Type != "event_subscription" || !s.Enabled || s.Binding != p.binding {
		cause, _ := wirev2.DecodeEndpointFailure(m.Data)
		t.Fatal("policy enable demanded a replacement binding", cause)
	}
	eventShellCommand(t, f, "printf '"+eventOSC("public newly allowed source")+"'")
	p.event(t, 1, "public newly allowed source")
	p.receipt(t, "event_received", 1)
	p.receipt(t, "event_consumed", 1)
	p.ping(t)
}
