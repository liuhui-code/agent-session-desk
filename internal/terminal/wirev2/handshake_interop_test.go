package wirev2_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func handshakePeer(t *testing.T, mode string, input []byte) ([]byte, error) {
	t.Helper()
	path := os.Getenv("ASD_V2_HANDSHAKE_BINARY")
	if path == "" {
		t.Skip("set ASD_V2_HANDSHAKE_BINARY to isolated Rust handshake peer")
	}
	ctx, stop := context.WithTimeout(context.Background(), 10*time.Second)
	defer stop()
	cmd := exec.CommandContext(ctx, path, mode)
	cmd.Stdin = bytes.NewReader(input)
	var out, diag bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &diag
	e := cmd.Run()
	if ctx.Err() != nil || diag.Len() != 0 {
		t.Fatal("contract peer timed out or emitted diagnostic content")
	}
	return out.Bytes(), e
}
func TestHandshakeGoRustCapabilityMatrix(t *testing.T) {
	data := []string{baseCapability, wirev2.CapabilityUnsupported, "ASD-TRANSPORT-UNSUPPORTED\n", strings.Replace(baseCapability, ",event-v1", "", 1), strings.Replace(baseCapability, "event-v1,health-v1", "health-v1,event-v1", 1), strings.TrimSuffix(baseCapability, "\n"), strings.TrimSuffix(baseCapability, "bounded-control-v1,checkpoint-v1,event-v1,health-v1\n") + "\n", strings.Repeat("x", 513)}
	for _, f := range []wirev2.Features{wirev2.BaseFeatures | wirev2.InputReceipt, wirev2.BaseFeatures | wirev2.LineDelta, 63, 95, 159, 223, 255} {
		line, _ := f.Capability()
		data = append(data, string(line))
	}
	var input bytes.Buffer
	for _, line := range data {
		var size [2]byte
		binary.BigEndian.PutUint16(size[:], uint16(len(line)))
		input.Write(size[:])
		input.WriteString(line)
	}
	out, e := handshakePeer(t, "--caps", input.Bytes())
	if e != nil {
		t.Fatal("capability peer failed", e)
	}
	scan := bufio.NewScanner(bytes.NewReader(out))
	for i, line := range data {
		if !scan.Scan() {
			t.Fatal("missing capability result")
		}
		f, ok, e := wirev2.ParseCapability([]byte(line))
		want := "NO"
		if e != nil {
			p := e.(*wirev2.Error)
			want = "ERR " + p.Phase + " " + p.Reason
		} else if ok {
			want = fmt.Sprintf("OK %d", f)
		}
		if scan.Text() != want {
			t.Fatalf("case %d: independent capability result %q want %q", i, scan.Text(), want)
		}
	}
	if scan.Scan() || scan.Err() != nil {
		t.Fatal("extra capability result")
	}
}
func TestHandshakeGoRustBindRoundTripAndIdentity(t *testing.T) {
	for _, features := range []wirev2.Features{wirev2.BaseFeatures, wirev2.BaseFeatures | wirev2.InputReceipt, 63, 95, 159, 223, 255} {
		req := bindRequest()
		req.Features = features
		binding, e := wirev2.NewBinding(req, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.LineDelta|wirev2.Viewport|wirev2.CopyState)
		if e != nil {
			t.Fatal(e)
		}
		data, e := binding.Begin()
		if e != nil {
			t.Fatal(e)
		}
		var input bytes.Buffer
		appendViewRecords(t, &input, wirev2.Control, 1, data)
		out, e := handshakePeer(t, "--bind", input.Bytes())
		if e != nil {
			t.Fatal("Rust bind refused canonical request", e)
		}
		decoder := new(wirev2.Decoder)
		m, e := decoder.Next(bytes.NewReader(out))
		if e != nil || m.Kind != wirev2.Control || m.ID != 1 {
			t.Fatal("Rust bound framing changed", e)
		}
		if e = binding.AcceptBound(m.Data); e != nil {
			t.Fatal(e)
		}
		scope, ok := binding.ExpectedScope()
		if !ok || binding.BaselineReady() {
			t.Fatal("bound mistaken for initial checkpoint")
		}
		for _, b := range scope.Binding {
			if b != 1 {
				t.Fatal("independent binding golden differs")
			}
		}
		for _, b := range scope.BackendEpoch {
			if b != 2 {
				t.Fatal("independent backend golden differs")
			}
		}
		for _, b := range scope.PaneEpoch {
			if b != 3 {
				t.Fatal("independent pane golden differs")
			}
		}
		ack, e := wirev2.DecodeBound(m.Data)
		if e != nil || ack.RequestID != req.RequestID || ack.Features != req.Features || ack.Scope.Session != req.Session || ack.Scope.PaneID != req.PaneID || ack.Cols != req.Cols || ack.Rows != req.Rows {
			t.Fatal("bound target/selection changed", e)
		}
		encoded, e := wirev2.EncodeBound(ack)
		if e != nil || !bytes.Equal(encoded, m.Data) {
			t.Fatal("canonical encoding differs", e)
		}
		var checkInput bytes.Buffer
		appendViewRecords(t, &checkInput, wirev2.Control, 1, encoded)
		checked, e := handshakePeer(t, "--check-bound", checkInput.Bytes())
		if e != nil {
			t.Fatal("Rust rejected Go bound", e)
		}
		checkDecoder := new(wirev2.Decoder)
		checkedMessage, e := checkDecoder.Next(bytes.NewReader(checked))
		if e != nil || !bytes.Equal(checkedMessage.Data, encoded) {
			t.Fatal("Go-to-Rust bound representation differs", e)
		}
		view := smallView()
		view = editView(view, "binding", fmt.Sprintf("%x", scope.Binding))
		view = editView(view, "backend_epoch", fmt.Sprintf("%x", scope.BackendEpoch))
		view = editView(view, "pane_epoch", fmt.Sprintf("%x", scope.PaneEpoch))
		budget := new(wirev2.ViewBudget)
		v, e := wirev2.DecodeView(view, scope, budget)
		if e != nil {
			t.Fatal(e)
		}
		if e = binding.AcceptInitialView(v); e != nil || !binding.BaselineReady() {
			t.Fatal(e)
		}
		v.Release()
	}
}
func TestHandshakeRustRejectsMalformedRequestsWithoutAck(t *testing.T) {
	canonical, _ := wirev2.EncodeBindRequest(bindRequest())
	for _, data := range [][]byte{editView(canonical, "schema", 2), editView(canonical, "secret", 0), editView(canonical, "cols", 501), editView(canonical, "features", "checkpoint-v1"), []byte(strings.Replace(string(canonical), `"pane_id":0`, `"pane_id":-0`, 1)), []byte(strings.Replace(string(canonical), "owned", `\u006fwned`, 1))} {
		if r, e := wirev2.DecodeBindRequest(data); e == nil || r != (wirev2.BindRequest{}) {
			t.Fatal("Go fixture not a refusal")
		}
		var input bytes.Buffer
		appendViewRecords(t, &input, wirev2.Control, 1, data)
		out, e := handshakePeer(t, "--bind", input.Bytes())
		if e == nil || len(out) != 0 {
			t.Fatal("Rust invalid bind emitted an ack")
		}
	}
}
