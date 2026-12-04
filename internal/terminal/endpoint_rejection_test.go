//go:build !windows

package terminal_test

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestEndpointControlRefusesForbiddenNullFieldsBeforeAnotherCapture(t *testing.T) {
	f := endpointFixture(t)
	c, r := endpointSocket(t, f)
	decoder, bound, first, _ := bindEndpoint(t, f, c, r)
	defer first.Release()
	key := hex.EncodeToString(bound.Scope.Binding[:])
	sendEndpointMessage(t, c, 2, []byte(fmt.Sprintf(`{"schema":1,"type":"view_ack","request_id":2,"binding":"%s","view_epoch":%d,"seq":%d}`, key, first.Header().Epoch, first.Header().Seq)))
	sendEndpointMessage(t, c, 3, []byte(fmt.Sprintf(`{"schema":1,"type":"checkpoint","request_id":3,"binding":"%s","view_epoch":null}`, key)))
	m, e := decoder.Next(r)
	if e != nil || m.Kind != wirev2.Control {
		t.Fatal("structured control refusal missing")
	}
	var result struct {
		Type string `json:"type"`
	}
	if json.Unmarshal(m.Data, &result) != nil || result.Type != "failed" {
		t.Fatal("forbidden null field was accepted as absent")
	}
}

func TestEndpointGoClientReportsStaleNativeLifetimeAndNewViewUsesNewScope(t *testing.T) {
	f := endpointFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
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
	old := first.Header()
	if e := c.Acknowledge(ctx, old.Epoch, old.Seq); e != nil {
		t.Fatal(e)
	}
	f.command("set-option", "-g", "-t", f.options.Session, "default-shell", "/bin/sh")
	target := fmt.Sprintf("%s:.%%%d", f.options.Session, f.options.Pane)
	f.command("respawn-pane", "-k", "-E", "-t", target)
	f.command("respawn-pane", "-k", "-t", target)
	if v, e := c.Checkpoint(ctx); e == nil || !strings.Contains(e.Error(), "stale-scope") {
		if v != nil {
			v.Release()
		}
		t.Fatal("old view lost the safe native-lifetime refusal stage")
	}
	conn, e = f.dial(ctx)
	if e != nil {
		t.Fatal("owned rebind dial failed")
	}
	next, view, e := terminal.OpenPSMuxV2View(ctx, conn, f.options, wirev2.BaseFeatures)
	if e != nil {
		t.Fatal(e)
	}
	defer next.Close()
	defer view.Release()
	h := view.Header()
	if h.Scope.BackendEpoch != old.Scope.BackendEpoch || h.Scope.PaneEpoch == old.Scope.PaneEpoch || h.Scope.Binding == old.Scope.Binding {
		t.Fatal("new connection reused the ended writer lifetime or replaced the original backend")
	}
}

func TestEndpointBadTargetCannotAttachResizeOrPublishFirstView(t *testing.T) {
	f := endpointFixture(t)
	before := string(f.command("list-panes", "-t", f.options.Session, "-F", "#{pane_id}:#{pane_width}:#{pane_height}"))
	c, r := endpointSocket(t, f)
	data, e := wirev2.EncodeBindRequest(wirev2.BindRequest{RequestID: 1, Features: wirev2.BaseFeatures, Session: "wrong-target", PaneID: uint64(f.options.Pane), Cols: 500, Rows: 200})
	if e != nil {
		t.Fatal(e)
	}
	sendEndpointMessage(t, c, 1, data)
	m, e := new(wirev2.Decoder).NextControl(r)
	if e != nil {
		t.Fatal("missing structured bind refusal")
	}
	failure, ok := wirev2.DecodeEndpointFailure(m.Data)
	if !ok || failure == nil || !strings.Contains(failure.Error(), "target-mismatch") {
		t.Fatal("bad target published a bound or lost its refusal")
	}
	if after := string(f.command("list-panes", "-t", f.options.Session, "-F", "#{pane_id}:#{pane_width}:#{pane_height}")); after != before {
		t.Fatal("bad target changed original pane geometry")
	}
}

func TestEndpointUnconsumedCheckpointFailsOnlyThatConnection(t *testing.T) {
	f := endpointFixture(t)
	c, r := endpointSocket(t, f)
	decoder, bound, first, _ := bindEndpoint(t, f, c, r)
	defer first.Release()
	key := hex.EncodeToString(bound.Scope.Binding[:])
	sendEndpointMessage(t, c, 2, []byte(fmt.Sprintf(`{"schema":1,"type":"checkpoint","request_id":2,"binding":"%s"}`, key)))
	m, e := decoder.NextControl(r)
	if e != nil {
		t.Fatal("credit refusal missing")
	}
	failure, ok := wirev2.DecodeEndpointFailure(m.Data)
	if !ok || failure == nil || !strings.Contains(failure.Error(), "view-credit") {
		t.Fatal("unconsumed view was replaced")
	}
	endpointShellMarker(t, f, `printf '\033[HCREDIT_PEER_OK\n'`, "CREDIT_PEER_OK")
}
