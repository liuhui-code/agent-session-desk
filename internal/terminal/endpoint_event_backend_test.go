//go:build !windows

package terminal_test

import (
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestEndpointProgramClipboardIntentHasNativeScopeAndIndependentConsumption(t *testing.T) {
	f := endpointFixture(t)
	endpointShellMarker(t, f, `ASD_EVENT_PID=$$; ASD_EVENT_TOKEN=kept; printf '\033[2J\033[HEVENT_SOURCE_READY\n'`, "EVENT_SOURCE_READY")
	c, r := endpointSocket(t, f)
	d, bound, view, _ := bindEndpoint(t, f, c, r)
	defer view.Release()
	c.SetDeadline(time.Now().Add(8 * time.Second))
	key := hex.EncodeToString(bound.Scope.Binding[:])
	h := view.Header()
	sendEndpointMessage(t, c, 2, []byte(fmt.Sprintf(`{"schema":1,"type":"view_ack","request_id":2,"binding":"%s","view_epoch":%d,"seq":%d}`, key, h.Epoch, h.Seq)))
	sendEndpointMessage(t, c, 3, []byte(fmt.Sprintf(`{"schema":1,"type":"event_subscribe","request_id":3,"binding":"%s","program_clipboard":true}`, key)))
	m, err := d.NextControl(r)
	if err != nil {
		t.Fatal("native event subscription response missing", err)
	}
	var subscription struct {
		Type, Binding string
		RequestID     uint64 `json:"request_id"`
		Enabled       bool
	}
	if json.Unmarshal(m.Data, &subscription) != nil || subscription.Type != "event_subscription" || subscription.Binding != key || subscription.RequestID != 3 || !subscription.Enabled {
		safe, _ := wirev2.DecodeEndpointFailure(m.Data)
		t.Fatal("native event subscription not confirmed", safe)
	}
	const publicText = "ASD public clipboard fixture"
	encoded := base64.StdEncoding.EncodeToString([]byte(publicText))
	endpointShellMarker(t, f, fmt.Sprintf(`printf '\033]52;c;%s\007'; printf '\033[HEVENT_EMITTED\n'`, encoded), "EVENT_EMITTED")
	m, err = d.Next(r)
	if err != nil || m.Kind != wirev2.Event {
		t.Fatal("actual pane OSC52 was not delivered as a separate event", err)
	}
	var event struct {
		Schema       int
		Type         string
		Binding      string
		BackendEpoch string `json:"backend_epoch"`
		PaneEpoch    string `json:"pane_epoch"`
		EventID      uint64 `json:"event_id"`
		DeliverySeq  uint64 `json:"delivery_seq"`
		Source       string
		Audience     string
		RequestID    uint64 `json:"request_id"`
		Text         string `json:"text_b64"`
	}
	if json.Unmarshal(m.Data, &event) != nil {
		t.Fatal("invalid structural clipboard intent")
	}
	text, err := base64.StdEncoding.Strict().DecodeString(event.Text)
	if err != nil || string(text) != publicText || event.Schema != 1 || event.Type != "clipboard" || event.Binding != key || event.BackendEpoch != hex.EncodeToString(bound.Scope.BackendEpoch[:]) || event.PaneEpoch != hex.EncodeToString(bound.Scope.PaneEpoch[:]) || event.EventID == 0 || event.DeliverySeq != 1 || event.Source != "program_osc52" || event.Audience != "pane_subscribers" || event.RequestID != 0 {
		t.Fatal("native clipboard source/identity/payload contract changed")
	}
	// This test never invokes a clipboard API or emits raw OSC52 to the host.
	// Received is custody only; consumed represents this substitute's rejection.
	sendEndpointMessage(t, c, 4, []byte(fmt.Sprintf(`{"schema":1,"type":"event_received","request_id":4,"binding":"%s","delivery_seq":1}`, key)))
	sendEndpointMessage(t, c, 5, []byte(fmt.Sprintf(`{"schema":1,"type":"event_consumed","request_id":5,"binding":"%s","delivery_seq":1}`, key)))
	sendEndpointMessage(t, c, 6, []byte(fmt.Sprintf(`{"schema":1,"type":"ping","request_id":6,"binding":"%s","nonce":991}`, key)))
	m, err = d.NextControl(r)
	if err != nil {
		t.Fatal("event receipts blocked scoped control", err)
	}
	pong, err := wirev2.DecodePong(m.Data)
	if err != nil || pong.RequestID != 6 || pong.Nonce != 991 || pong.Binding != bound.Scope.Binding {
		t.Fatal("event lifecycle lost input/control ordering")
	}
	c.Close()
	endpointShellMarker(t, f, `test "$$" = "$ASD_EVENT_PID" && printf '\033[HEVENT_AFTER_%s\n' "$ASD_EVENT_TOKEN"`, "EVENT_AFTER_kept")
	t.Log("actual program OSC52 intent scoped to original writer; no host clipboard side effect; original shell kept")
}
