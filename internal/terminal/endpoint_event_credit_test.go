//go:build !windows

package terminal_test

import (
	"bufio"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

type eventPeer struct {
	conn    net.Conn
	reader  *bufio.Reader
	decoder *wirev2.Decoder
	scope   wirev2.ViewScope
	binding string
	request uint64
}

func subscribedEventPeer(t *testing.T, f writerFixture) *eventPeer {
	t.Helper()
	return eventPeerForPolicy(t, f, true)
}
func eventPeerForPolicy(t *testing.T, f writerFixture, enabled bool) *eventPeer {
	t.Helper()
	c, r := endpointSocket(t, f)
	d, b, v, _ := bindEndpoint(t, f, c, r)
	h := v.Header()
	v.Release()
	p := &eventPeer{c, r, d, b.Scope, hex.EncodeToString(b.Scope.Binding[:]), 3}
	c.SetDeadline(time.Now().Add(12 * time.Second))
	sendEndpointMessage(t, c, 2, []byte(fmt.Sprintf(`{"schema":1,"type":"view_ack","request_id":2,"binding":"%s","view_epoch":%d,"seq":%d}`, p.binding, h.Epoch, h.Seq)))
	sendEndpointMessage(t, c, 3, []byte(fmt.Sprintf(`{"schema":1,"type":"event_subscribe","request_id":3,"binding":"%s","program_clipboard":true}`, p.binding)))
	m, e := d.NextControl(r)
	if e != nil {
		t.Fatal("subscription failed", e)
	}
	var s struct {
		Type, Binding string
		Enabled       bool
		Request       uint64 `json:"request_id"`
	}
	if json.Unmarshal(m.Data, &s) != nil || s.Type != "event_subscription" || s.Enabled != enabled || s.Request != 3 || s.Binding != p.binding {
		t.Fatal("unconfirmed native event subscription")
	}
	return p
}
func (p *eventPeer) receipt(t *testing.T, kind string, seq uint64) {
	t.Helper()
	p.request++
	sendEndpointMessage(t, p.conn, p.request, []byte(fmt.Sprintf(`{"schema":1,"type":"%s","request_id":%d,"binding":"%s","delivery_seq":%d}`, kind, p.request, p.binding, seq)))
}
func (p *eventPeer) ping(t *testing.T) {
	t.Helper()
	p.request++
	sendEndpointMessage(t, p.conn, p.request, []byte(fmt.Sprintf(`{"schema":1,"type":"ping","request_id":%d,"binding":"%s","nonce":71}`, p.request, p.binding)))
	m, e := p.decoder.NextControl(p.reader)
	if e != nil {
		t.Fatal(e)
	}
	v, e := wirev2.DecodePong(m.Data)
	if e != nil || v.RequestID != p.request || v.Nonce != 71 || v.Binding != p.scope.Binding {
		t.Fatal("receipt barrier lost control order")
	}
}
func (p *eventPeer) event(t *testing.T, seq uint64, want string) uint64 {
	t.Helper()
	m, e := p.decoder.Next(p.reader)
	if e != nil || m.Kind != wirev2.Event {
		t.Fatal("native source event missing", e)
	}
	var v struct {
		Type, Binding, Source, Audience, Selector string
		EventID                                   uint64 `json:"event_id"`
		Seq                                       uint64 `json:"delivery_seq"`
		Text                                      string `json:"text_b64"`
		Backend                                   string `json:"backend_epoch"`
		Pane                                      string `json:"pane_epoch"`
	}
	if json.Unmarshal(m.Data, &v) != nil {
		t.Fatal("invalid event structure")
	}
	text, e := base64.StdEncoding.Strict().DecodeString(v.Text)
	if e != nil || string(text) != want || v.Seq != seq || v.EventID == 0 || v.Binding != p.binding || v.Backend != hex.EncodeToString(p.scope.BackendEpoch[:]) || v.Pane != hex.EncodeToString(p.scope.PaneEpoch[:]) || v.Type != "clipboard" || v.Source != "program_osc52" || v.Audience != "pane_subscribers" || v.Selector != "c" {
		t.Fatal("event identity/order/payload mismatch")
	}
	return v.EventID
}
func eventShellCommand(t *testing.T, f writerFixture, command string) {
	t.Helper()
	args := []string{"send-keys", "-t", f.options.Session, "-H"}
	for _, b := range []byte(command) {
		args = append(args, fmt.Sprintf("%02x", b))
	}
	if output, err := f.attempt(args...); err != nil {
		t.Fatalf("synthetic source command refused: %v bytes=%d args=%d limit=%t arguments=%t hex=%t", err, len(output), len(args), strings.Contains(string(output), "limit"), strings.Contains(string(output), "argument"), strings.Contains(string(output), "hex"))
	}
	f.command("send-keys", "-t", f.options.Session, "Enter")
}
func eventOSC(text string) string {
	return `\033]52;c;` + base64.StdEncoding.EncodeToString([]byte(text)) + `\007`
}

func TestEndpointEventBurstInFrozenCopyKeepsCreditAndIsolatesSlowSubscriber(t *testing.T) {
	f := endpointFixture(t)
	endpointShellMarker(t, f, `ASD_BURST_PID=$$; ASD_BURST_TOKEN=kept; printf '\033[2J\033[HBURST_READY\n'`, "BURST_READY")
	slow, fast := subscribedEventPeer(t, f), subscribedEventPeer(t, f)
	t.Log("two native subscriptions established")
	defer slow.conn.Close()
	defer fast.conn.Close()
	gate := filepath.Join(t.TempDir(), "release")
	quote := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\"'\"'") + "'" }
	var burst strings.Builder
	for i := 1; i <= 64; i++ {
		burst.WriteString(eventOSC(fmt.Sprintf("public burst %d 界", i)))
	}
	eventShellCommand(t, f, fmt.Sprintf("while [ ! -f %s ]; do sleep 0.01; done; printf '%s'", quote(gate), burst.String()))
	t.Log("synthetic source queued before copy freeze")
	f.command("copy-mode", "-t", f.options.Session)
	if strings.TrimSpace(string(f.command("display-message", "-t", f.options.Session, "-p", "#{pane_in_mode}"))) != "1" {
		t.Fatal("native frozen copy not established")
	}
	if e := os.WriteFile(gate, nil, 0600); e != nil {
		t.Fatal(e)
	}
	var last uint64
	for i := uint64(1); i <= 64; i++ {
		want := fmt.Sprintf("public burst %d 界", i)
		a, b := slow.event(t, i, want), fast.event(t, i, want)
		if a != b || a <= last {
			t.Fatal("source fanout changed source identity/order")
		}
		last = a
	}
	slow.receipt(t, "event_received", 64)
	slow.ping(t)
	fast.receipt(t, "event_received", 64)
	fast.receipt(t, "event_consumed", 64)
	fast.ping(t)
	// Clear frozen copy, then emit one more actual OSC52. Custody alone must not
	// release slow's 64 slots; fast's explicit rejection did release its credit.
	f.command("send-keys", "-t", f.options.Session, "Escape")
	eventShellCommand(t, f, "printf '"+eventOSC("public post-credit")+"'")
	if fast.event(t, 65, "public post-credit") <= last {
		t.Fatal("source sequence did not advance")
	}
	m, e := slow.decoder.NextControl(slow.reader)
	if e != nil {
		t.Fatal("reliable queue overflow lost terminal cause", e)
	}
	cause, ok := wirev2.DecodeEndpointFailure(m.Data)
	if !ok || !strings.Contains(cause.Error(), "peer-event: capacity") {
		t.Fatal("slow consumer failure lost its precise event stage", cause)
	}
	fast.receipt(t, "event_received", 65)
	fast.receipt(t, "event_consumed", 65)
	fast.receipt(t, "event_received", 64)
	fast.receipt(t, "event_consumed", 64)
	fast.ping(t)
	fast.conn.Close()
	slow.conn.Close()
	endpointShellMarker(t, f, `test "$$" = "$ASD_BURST_PID" && printf '\033[HBURST_AFTER_%s\n' "$ASD_BURST_TOKEN"`, "BURST_AFTER_kept")
	t.Log("64 source events survive frozen copy; custody retains credit; consumed frees it; only slow binding fails; duplicate cumulative receipts safe")
}
