//go:build !windows

package terminal_test

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestEndpointInputTextWaitsForNativeFenceAndKeepsOriginalShell(t *testing.T) {
	f := endpointFixture(t)
	endpointShellMarker(t, f, `ASD_V2_INPUT_PID=$$; ASD_V2_INPUT_TOKEN=kept; ASD_V2_INPUT_COUNT=0; printf '\033[2J\033[HINPUT_READY\n'`, "INPUT_READY")
	c, r := endpointSocket(t, f)
	d, b, v, _ := bindEndpointFeatures(t, f, c, r, wirev2.BaseFeatures|wirev2.InputReceipt)
	defer v.Release()
	binding := hex.EncodeToString(b.Scope.Binding[:])
	sendEndpointMessage(t, c, 2, []byte(fmt.Sprintf(`{"schema":1,"type":"view_ack","request_id":2,"binding":"%s","view_epoch":%d,"seq":%d}`, binding, v.Header().Epoch, v.Header().Seq)))
	command := `ASD_V2_INPUT_COUNT=$((ASD_V2_INPUT_COUNT+1)); printf '\033[HINPUT_ONCE_%s_%s_%s\n' "$ASD_V2_INPUT_COUNT" "$ASD_V2_INPUT_TOKEN" "$([ "$$" = "$ASD_V2_INPUT_PID" ] && printf same)"` + "\r"
	payload := []byte(fmt.Sprintf(`{"schema":1,"type":"input","request_id":3,"binding":"%s","input_seq":1,"operation":"text","payload_b64":"%s"}`, binding, base64.StdEncoding.EncodeToString([]byte(command))))
	parts, e := wirev2.NewFragments(wirev2.Message{Kind: wirev2.Input, ID: 3, Data: payload})
	if e != nil {
		t.Fatal(e)
	}
	for {
		p, ok := parts.Next()
		if !ok {
			break
		}
		if e = wirev2.WriteRecord(c, p); e != nil {
			t.Fatal("input record write", e)
		}
	}
	for _, stage := range []string{"received", "input_written", "input_credit"} {
		m, e := d.Next(r)
		if e != nil {
			t.Fatal("native receipt missing", stage, e)
		}
		var got struct {
			Type     string `json:"type"`
			Binding  string `json:"binding"`
			Request  uint64 `json:"request_id"`
			Seq      uint64 `json:"input_seq"`
			Items    uint64 `json:"queued_items"`
			Through  uint64 `json:"through_input_seq"`
			Released uint64 `json:"released_bytes"`
		}
		if stage == "input_credit" {
			if m.Kind != wirev2.Control || json.Unmarshal(m.Data, &got) != nil || got.Type != stage || got.Binding != binding || got.Through != 1 || got.Released != uint64(len(payload)) {
				t.Fatal("retired native input credit missing or mismatched")
			}
			continue
		}
		if m.Kind != wirev2.Control || json.Unmarshal(m.Data, &got) != nil || got.Type != stage || got.Binding != binding || got.Request != 3 || got.Seq != 1 || stage == "input_written" && got.Items != 1 {
			t.Fatal("native input stage or identity changed", string(m.Data))
		}
	}
	until := time.Now().Add(3 * time.Second)
	for {
		plain := string(f.command("capture-pane", "-p", "-t", f.options.Session))
		if strings.Contains(plain, "INPUT_ONCE_1_kept_same") {
			break
		}
		if time.Now().After(until) {
			t.Fatal("original shell did not execute input once with retained state")
		}
		time.Sleep(10 * time.Millisecond)
	}
	c.Close()
	endpointShellMarker(t, f, `printf '\033[HINPUT_AFTER_%s_%s\n' "$ASD_V2_INPUT_COUNT" "$ASD_V2_INPUT_TOKEN"`, "INPUT_AFTER_1_kept")
}

func TestEndpointInputFragmentsPermitControlWithoutReorderingCapture(t *testing.T) {
	f := endpointFixture(t)
	endpointShellMarker(t, f, `stty -icanon -echo; printf "INPUT_RAW_READY\n"`, "INPUT_RAW_READY")
	c, r := endpointSocket(t, f)
	c.SetDeadline(time.Now().Add(8 * time.Second))
	d, b, v, budget := bindEndpointFeatures(t, f, c, r, wirev2.BaseFeatures|wirev2.InputReceipt)
	defer v.Release()
	binding := hex.EncodeToString(b.Scope.Binding[:])
	sendEndpointMessage(t, c, 2, []byte(fmt.Sprintf(`{"schema":1,"type":"view_ack","request_id":2,"binding":"%s","view_epoch":%d,"seq":%d}`, binding, v.Header().Epoch, v.Header().Seq)))
	text := "#" + strings.Repeat("a", 65534) + "\r" // Public comment; no filesystem or Agent.
	payload := []byte(fmt.Sprintf(`{"schema":1,"type":"input","request_id":3,"binding":"%s","input_seq":1,"operation":"text","payload_b64":"%s"}`, binding, base64.StdEncoding.EncodeToString([]byte(text))))
	fragments, e := wirev2.NewFragments(wirev2.Message{Kind: wirev2.Input, ID: 3, Data: payload})
	if e != nil {
		t.Fatal(e)
	}
	first, ok := fragments.Next()
	if !ok || first.Flags&wirev2.Last != 0 {
		t.Fatal("probe did not require fragmentation")
	}
	if e = wirev2.WriteRecord(c, first); e != nil {
		t.Fatal(e)
	}
	sendEndpointMessage(t, c, 4, []byte(fmt.Sprintf(`{"schema":1,"type":"ping","request_id":4,"binding":"%s","nonce":44}`, binding)))
	sendEndpointMessage(t, c, 5, []byte(fmt.Sprintf(`{"schema":1,"type":"checkpoint","request_id":5,"binding":"%s"}`, binding)))
	m, e := d.Next(r)
	if e != nil || !strings.Contains(string(m.Data), `"type":"pong"`) {
		t.Fatal("partial input blocked independent control", e)
	}
	last, ok := fragments.Next()
	if !ok {
		t.Fatal("missing last input fragment")
	}
	if e = wirev2.WriteRecord(c, last); e != nil {
		t.Fatal(e)
	}
	received, written, captured, view, credited := false, false, false, false, false
	for !(received && written && captured && view && credited) {
		m, e = d.Next(r)
		if e != nil {
			t.Fatal("input/capture after fragment barrier failed", e)
		}
		if m.Kind == wirev2.View {
			next, e := wirev2.DecodeView(m.Data, b.Scope, budget)
			if e != nil {
				t.Fatal(e)
			}
			next.Release()
			view = true
			continue
		}
		var got struct {
			Type string `json:"type"`
			ID   uint64 `json:"request_id"`
		}
		if json.Unmarshal(m.Data, &got) != nil {
			t.Fatal("bad control")
		}
		switch got.Type {
		case "received":
			if got.ID != 3 {
				t.Fatal("wrong origin")
			}
			received = true
		case "input_written":
			if !received {
				t.Fatal("result overtook admission")
			}
			written = true
		case "input_credit":
			credit, e := wirev2.DecodeInputCredit(m.Data)
			if e != nil || credit.ThroughSequence != 1 || credit.ReleasedBytes != uint64(len(payload)) {
				t.Fatal("fragment input credit mismatch", e)
			}
			credited = true
		case "checkpoint_result":
			if got.ID != 5 {
				t.Fatal("capture lost sequence")
			}
			captured = true
		default:
			t.Fatal("unexpected control after valid fragment interleave", string(m.Data))
		}
	}
}

func sendRawInput(t *testing.T, c net.Conn, id, seq uint64, binding, text string) {
	t.Helper()
	data := []byte(fmt.Sprintf(`{"schema":1,"type":"input","request_id":%d,"binding":"%s","input_seq":%d,"operation":"text","payload_b64":"%s"}`, id, binding, seq, base64.StdEncoding.EncodeToString([]byte(text))))
	parts, e := wirev2.NewFragments(wirev2.Message{Kind: wirev2.Input, ID: id, Data: data})
	if e != nil {
		t.Fatal(e)
	}
	for {
		part, ok := parts.Next()
		if !ok {
			return
		}
		if e = wirev2.WriteRecord(c, part); e != nil {
			t.Fatal("private input write", e)
		}
	}
}
func TestEndpointInputDuplicateNeverReplaysAndModeRefusalDoesNotDisconnect(t *testing.T) {
	for _, mode := range []string{"duplicate", "copy", "sync"} {
		t.Run(mode, func(t *testing.T) {
			f := endpointFixture(t)
			endpointShellMarker(t, f, `ASD_DUP_COUNT=0; printf '\033[2J\033[HDUP_READY\n'`, "DUP_READY")
			c, r := endpointSocket(t, f)
			d, b, v, _ := bindEndpointFeatures(t, f, c, r, wirev2.BaseFeatures|wirev2.InputReceipt)
			defer v.Release()
			binding := hex.EncodeToString(b.Scope.Binding[:])
			sendEndpointMessage(t, c, 2, []byte(fmt.Sprintf(`{"schema":1,"type":"view_ack","request_id":2,"binding":"%s","view_epoch":%d,"seq":%d}`, binding, v.Header().Epoch, v.Header().Seq)))
			command := `ASD_DUP_COUNT=$((ASD_DUP_COUNT+1)); printf '\033[HDUP_ONCE_%s\n' "$ASD_DUP_COUNT"` + "\r"
			if mode == "copy" {
				f.command("copy-mode", "-t", f.options.Session)
			}
			if mode == "sync" {
				f.command("set-window-option", "-t", f.options.Session, "synchronize-panes", "on")
			}
			sendRawInput(t, c, 3, 1, binding, command)
			for i := 0; i < 2; i++ {
				m, e := d.Next(r)
				if e != nil {
					t.Fatal(e)
				}
				if mode != "duplicate" {
					if !strings.Contains(string(m.Data), `"reason":"mode-refused"`) {
						t.Fatal("unsafe original route not refused", string(m.Data))
					}
					break
				}
				if !strings.Contains(string(m.Data), `"type":"`+[]string{"received", "input_written"}[i]+`"`) {
					t.Fatal("native input stage lost", string(m.Data))
				}
			}
			message, e := d.Next(r)
			if e != nil {
				t.Fatal("post-result credit missing", e)
			}
			credit, e := wirev2.DecodeInputCredit(message.Data)
			if e != nil || credit.ThroughSequence != 1 {
				t.Fatal("result did not retire input", e)
			}
			if mode == "duplicate" {
				sendRawInput(t, c, 4, 1, binding, command)
				m, e := d.Next(r)
				if e != nil || !strings.Contains(string(m.Data), `"reason":"order-or-binding"`) {
					t.Fatal("duplicate sequence not terminally rejected", e)
				}
			} else {
				sendEndpointMessage(t, c, 4, []byte(fmt.Sprintf(`{"schema":1,"type":"ping","request_id":4,"binding":"%s","nonce":45}`, binding)))
				m, e := d.Next(r)
				if e != nil || !strings.Contains(string(m.Data), `"type":"pong"`) {
					t.Fatal("ordinary refusal disconnected control", e)
				}
				if mode == "copy" {
					f.command("send-keys", "-t", f.options.Session, "-X", "cancel")
				}
				if mode == "sync" {
					f.command("set-window-option", "-t", f.options.Session, "synchronize-panes", "off")
				}
			}
			c.Close()
			count := "0"
			if mode == "duplicate" {
				count = "1"
			}
			endpointShellMarker(t, f, `printf '\033[HDUP_AFTER_%s\n' "$ASD_DUP_COUNT"`, "DUP_AFTER_"+count)
		})
	}
}

func TestEndpointInputNativeStallIsIndependentOfControlAndOriginalShell(t *testing.T) {
	f := endpointFixture(t)
	endpointShellMarker(t, f, `ASD_STALL_PID=$$; ASD_STALL_TOKEN=kept; stty -icanon -echo; printf '\033[2J\033[HSTALL_SLEEPING\n'; sleep 5`, "STALL_SLEEPING")
	ctx, stop := context.WithTimeout(context.Background(), 10*time.Second)
	defer stop()
	other, _ := nativeEventClient(t, f, ctx)
	c, r := endpointSocket(t, f)
	c.SetDeadline(time.Now().Add(6 * time.Second))
	d, b, v, _ := bindEndpointFeatures(t, f, c, r, wirev2.BaseFeatures|wirev2.InputReceipt)
	defer v.Release()
	binding := hex.EncodeToString(b.Scope.Binding[:])
	sendEndpointMessage(t, c, 2, []byte(fmt.Sprintf(`{"schema":1,"type":"view_ack","request_id":2,"binding":"%s","view_epoch":%d,"seq":%d}`, binding, v.Header().Epoch, v.Header().Seq)))
	sendRawInput(t, c, 3, 1, binding, "#"+strings.Repeat("a", 65534)+"\r")
	m, e := d.Next(r)
	if e != nil || !strings.Contains(string(m.Data), `"type":"received"`) {
		t.Fatal("native operation never queued", e)
	}
	probeCtx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	if e = other.Probe(probeCtx, 711); e != nil {
		cancel()
		t.Fatal("native writer stall blocked another client's control", e)
	}
	cancel()
	m, e = d.Next(r)
	if e != nil || !strings.Contains(string(m.Data), `"reason":"input-native-timeout"`) {
		t.Fatal("native stage timeout not identified", e, string(m.Data))
	}
	c.Close()
	time.Sleep(2200 * time.Millisecond) // Owned sleep must end before checking retained shell state.
	endpointShellMarker(t, f, `test "$$" = "$ASD_STALL_PID" && printf '\033[HSTALL_AFTER_%s\n' "$ASD_STALL_TOKEN"`, "STALL_AFTER_kept")
	if e = other.Probe(ctx, 712); e != nil {
		t.Fatal("late native finish revoked another binding", e)
	}
}
