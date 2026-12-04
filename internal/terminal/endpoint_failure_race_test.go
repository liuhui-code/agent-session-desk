//go:build !windows

package terminal_test

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestEndpointNativeRefusalSurvivesWriterSupervisorHandoff(t *testing.T) {
	binary := os.Getenv("ASD_V2_FAILURE_RACE_BACKEND")
	if binary == "" {
		t.Skip("set ASD_V2_FAILURE_RACE_BACKEND to isolated failure-handoff fixture")
	}
	t.Setenv("ASD_V2_SESSION_BACKEND", binary)
	f := endpointFixture(t)
	c, r := endpointSocket(t, f)
	d, bound, view, _ := bindEndpoint(t, f, c, r)
	defer view.Release()
	key := hex.EncodeToString(bound.Scope.Binding[:])
	h := view.Header()
	sendEndpointMessage(t, c, 2, []byte(fmt.Sprintf(`{"schema":1,"type":"view_ack","request_id":2,"binding":"%s","view_epoch":%d,"seq":%d}`, key, h.Epoch, h.Seq)))
	// Let the fixture's 300ms scheduling delay settle into acknowledged idle.
	// Only this owned pane is deliberately replaced to create a real stale scope.
	time.Sleep(550 * time.Millisecond)
	f.command("set-option", "-g", "-t", f.options.Session, "default-shell", "/bin/sh")
	target := fmt.Sprintf("%s:.%%%d", f.options.Session, f.options.Pane)
	f.command("respawn-pane", "-k", "-E", "-t", target)
	f.command("respawn-pane", "-k", "-t", target)
	endpointShellMarker(t, f, `ASD_RACE_PID=$$; ASD_RACE_TOKEN=kept; printf '\033[2J\033[HNATIVE_RACE_READY\n'`, "NATIVE_RACE_READY")
	c.SetDeadline(time.Now().Add(5 * time.Second))
	sendEndpointMessage(t, c, 3, []byte(fmt.Sprintf(`{"schema":1,"type":"checkpoint","request_id":3,"binding":"%s"}`, key)))
	m, err := d.NextControl(r)
	if err != nil {
		t.Fatal("native refusal record missing", err)
	}
	var result struct{ Type, Phase, Reason string }
	if json.Unmarshal(m.Data, &result) != nil || result.Type != "failed" {
		t.Fatal("stale lifetime obtained a nonterminal result")
	}
	if result.Phase != "identity" || result.Reason != "stale-scope" {
		safe, _ := wirev2.DecodeEndpointFailure(m.Data)
		t.Fatal("native refusal overwritten after original writer observed it", safe)
	}
	c.Close()
	endpointShellMarker(t, f, `test "$$" = "$ASD_RACE_PID" && printf '\033[HNATIVE_RACE_%s\n' "$ASD_RACE_TOKEN"`, "NATIVE_RACE_kept")
	t.Log("original native stale-scope preserved across delayed completion; replacement owned shell remains usable")
}

func TestEndpointBindingRefusalSurvivesReaderSupervisorHandoff(t *testing.T) {
	binary := os.Getenv("ASD_V2_INGRESS_RACE_BACKEND")
	if binary == "" {
		t.Skip("set ASD_V2_INGRESS_RACE_BACKEND to isolated Main/failure-handoff fixture")
	}
	t.Setenv("ASD_V2_SESSION_BACKEND", binary)
	f := endpointFixture(t)
	endpointShellMarker(t, f, `ASD_INGRESS_PID=$$; ASD_INGRESS_TOKEN=kept; printf '\033[2J\033[HINGRESS_RACE_READY\n'`, "INGRESS_RACE_READY")
	c, r := endpointSocket(t, f)
	d, bound, view, _ := bindEndpoint(t, f, c, r)
	defer view.Release()
	key := hex.EncodeToString(bound.Scope.Binding[:])
	h := view.Header()
	c.SetDeadline(time.Now().Add(7 * time.Second))
	sendEndpointMessage(t, c, 2, []byte(fmt.Sprintf(`{"schema":1,"type":"view_ack","request_id":2,"binding":"%s","view_epoch":%d,"seq":%d}`, key, h.Epoch, h.Seq)))
	sendEndpointMessage(t, c, 3, []byte(fmt.Sprintf(`{"schema":1,"type":"checkpoint","request_id":3,"binding":"%s"}`, key)))
	// Actual Main remains in its controlled 4000ms wait. The reader observes
	// a binding refusal first, then its outer completion is paused 1000ms.
	time.Sleep(2500 * time.Millisecond)
	foreign := bound.Scope.Binding
	foreign[0] ^= 0x80
	sendEndpointMessage(t, c, 4, []byte(fmt.Sprintf(`{"schema":1,"type":"ping","request_id":4,"binding":"%s","nonce":4}`, hex.EncodeToString(foreign[:]))))
	m, err := d.NextControl(r)
	if err != nil {
		t.Fatal("original binding refusal record missing", err)
	}
	var result struct{ Type, Phase, Reason string }
	if json.Unmarshal(m.Data, &result) != nil || result.Type != "failed" {
		t.Fatal("foreign binding obtained a successful result")
	}
	// The fixed parser classifies a valid but foreign binding as control-order;
	// control-binding is reserved for malformed identity encoding.
	if result.Phase != "endpoint" || result.Reason != "control-order" {
		safe, _ := wirev2.DecodeEndpointFailure(m.Data)
		t.Fatal("binding refusal overwritten after original reader observed it", safe)
	}
	c.Close()
	endpointShellMarker(t, f, `test "$$" = "$ASD_INGRESS_PID" && printf '\033[HINGRESS_RACE_%s\n' "$ASD_INGRESS_TOKEN"`, "INGRESS_RACE_kept")
	t.Log("original binding refusal preserved across reader completion delay and capture deadline; original shell usable")
}
