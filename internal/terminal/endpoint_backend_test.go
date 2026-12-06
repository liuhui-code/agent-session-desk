//go:build !windows

package terminal_test

import (
	"bufio"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func endpointFixture(t *testing.T) writerFixture {
	t.Helper()
	binary := os.Getenv("ASD_V2_SESSION_BACKEND")
	if binary == "" {
		t.Skip("set ASD_V2_SESSION_BACKEND to isolated entry-registered service build")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	return ownedWriterFixture(t)
}

func TestEndpointGoViewClientRequiresConsumptionBeforeRefreshAndKeepsOldOwner(t *testing.T) {
	f := endpointFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	c, e := f.dial(ctx)
	if e != nil {
		t.Fatal("isolated view client dial failed")
	}
	client, first, e := terminal.OpenPSMuxV2View(ctx, c, f.options, wirev2.BaseFeatures)
	if e != nil {
		t.Fatal(e)
	}
	defer client.Close()
	defer first.Release()
	if _, e := client.Checkpoint(ctx); e == nil {
		t.Fatal("unconsumed view returned producer credit")
	}
	h := first.Header()
	if e := client.Acknowledge(ctx, h.Epoch, h.Seq); e != nil {
		t.Fatal(e)
	}
	if e := client.Acknowledge(ctx, h.Epoch, h.Seq); e != nil {
		t.Fatal("duplicate local acknowledgement failed")
	}
	next, e := client.Checkpoint(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer next.Release()
	if next.Header().Scope != h.Scope || next.Header().Seq != h.Seq+1 || first.Header().Seq != h.Seq {
		t.Fatal("refresh changed native scope or mutated the old owner")
	}
	if e := client.Close(); e != nil {
		t.Fatal(e)
	}
	if _, e := client.Checkpoint(ctx); e == nil {
		t.Fatal("closed view accepted more work")
	}
	if len(first.Rows()) == 0 || len(next.Rows()) == 0 {
		t.Fatal("connection close invalidated retained read-only owners")
	}
}

func TestEndpointAdmissionRefusesFifthBeforeBinaryWithoutPoisoningExistingViews(t *testing.T) {
	f := endpointFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var clients []*terminal.PSMuxV2View
	defer func() {
		for _, c := range clients {
			c.Close()
		}
	}()
	for i := 0; i < 4; i++ {
		conn, e := f.dial(ctx)
		if e != nil {
			t.Fatal("owned admission dial failed")
		}
		c, v, e := terminal.OpenPSMuxV2View(ctx, conn, f.options, wirev2.BaseFeatures)
		if e != nil {
			t.Fatal(e)
		}
		clients = append(clients, c)
		h := v.Header()
		v.Release()
		if e := c.Acknowledge(ctx, h.Epoch, h.Seq); e != nil {
			t.Fatal(e)
		}
	}
	conn, e := f.dial(ctx)
	if e != nil {
		t.Fatal("owned refusal dial failed")
	}
	c, v, e := terminal.OpenPSMuxV2View(ctx, conn, f.options, wirev2.BaseFeatures)
	if c != nil {
		c.Close()
	}
	if v != nil {
		v.Release()
	}
	if e == nil || !strings.Contains(e.Error(), "resource") {
		t.Fatal("fifth view lost its safe pre-binary resource classification")
	}
	next, e := clients[0].Checkpoint(ctx)
	if e != nil {
		t.Fatal("admitted peer poisoned by fifth refusal")
	}
	next.Release()
}

func endpointSocket(t *testing.T, f writerFixture) (net.Conn, *bufio.Reader) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	c, e := f.dial(ctx)
	if e != nil {
		t.Fatal("isolated endpoint dial failed")
	}
	t.Cleanup(func() { c.Close() })
	c.SetDeadline(time.Now().Add(3 * time.Second))
	r := bufio.NewReader(c)
	fmt.Fprintf(c, "AUTH %s\n", f.options.Key)
	if line, e := r.ReadString('\n'); e != nil || line != "OK\n" {
		t.Fatal("isolated endpoint authentication failed")
	}
	fmt.Fprint(c, wirev2.TransportStart)
	if line, e := r.ReadString('\n'); e != nil || line != wirev2.TransportAck {
		t.Fatal("authenticated persistent service entry unavailable")
	}
	return c, r
}

func sendEndpointMessage(t *testing.T, c net.Conn, id uint64, payload []byte) {
	t.Helper()
	parts, e := wirev2.NewFragments(wirev2.Message{Kind: wirev2.Control, ID: id, Data: payload})
	if e != nil {
		t.Fatal(e)
	}
	for {
		part, ok := parts.Next()
		if !ok {
			return
		}
		if e := wirev2.WriteRecord(c, part); e != nil {
			t.Fatal("isolated endpoint record write failed")
		}
	}
}

func bindEndpoint(t *testing.T, f writerFixture, c net.Conn, r *bufio.Reader) (*wirev2.Decoder, wirev2.Bound, *wirev2.DecodedView, *wirev2.ViewBudget) {
	t.Helper()
	return bindEndpointFeatures(t, f, c, r, wirev2.BaseFeatures)
}

func bindEndpointFeatures(t *testing.T, f writerFixture, c net.Conn, r *bufio.Reader, features wirev2.Features) (*wirev2.Decoder, wirev2.Bound, *wirev2.DecodedView, *wirev2.ViewBudget) {
	t.Helper()
	return bindEndpointAt(t, f, c, r, features, 120, 32)
}

func bindEndpointAt(t *testing.T, f writerFixture, c net.Conn, r *bufio.Reader, features wirev2.Features, cols, rows uint16) (*wirev2.Decoder, wirev2.Bound, *wirev2.DecodedView, *wirev2.ViewBudget) {
	t.Helper()
	request := wirev2.BindRequest{RequestID: 1, Features: features,
		Session: f.options.Session, PaneID: uint64(f.options.Pane), Cols: cols, Rows: rows}
	binding, e := wirev2.NewBinding(request, features)
	if e != nil {
		t.Fatal(e)
	}
	data, e := binding.Begin()
	if e != nil {
		t.Fatal(e)
	}
	sendEndpointMessage(t, c, 1, data)
	decoder := new(wirev2.Decoder)
	m, e := decoder.Next(r)
	if e != nil || m.Kind != wirev2.Control || m.ID != 1 {
		t.Fatal("bound record missing or out of order")
	}
	dataFromBound := m.Data
	if e := binding.AcceptBound(m.Data); e != nil {
		t.Fatal(e)
	}
	scope, ok := binding.ExpectedScope()
	if !ok {
		t.Fatal("bound did not establish an expected native scope")
	}
	m, e = decoder.Next(r) // Keep one decoder and its message-id history.
	if e != nil || m.Kind != wirev2.View || m.ID != 2 {
		t.Fatal("first checkpoint missing or out of order")
	}
	budget := new(wirev2.ViewBudget)
	v, e := wirev2.DecodeView(m.Data, scope, budget)
	if e != nil {
		t.Fatal(e)
	}
	if e := binding.AcceptInitialView(v); e != nil || !binding.BaselineReady() {
		t.Fatal("first checkpoint did not match the effective bound geometry")
	}

	ack, e := wirev2.DecodeBound(dataFromBound)
	if e != nil {
		t.Fatal(e)
	}
	return decoder, ack, v, budget
}

func TestEndpointAuthenticatedBindHasRealNativeScopeAndSameCaptureFirstView(t *testing.T) {
	f := endpointFixture(t)
	c, r := endpointSocket(t, f)
	_, _, v, _ := bindEndpoint(t, f, c, r)
	defer v.Release()
	t.Log("authenticated native binding; same-capture first checkpoint; no input permission granted")
}

func TestEndpointViewCreditAcknowledgementAndSecondCheckpointKeepOriginalScope(t *testing.T) {
	f := endpointFixture(t)
	c, r := endpointSocket(t, f)
	decoder, bound, first, budget := bindEndpoint(t, f, c, r)
	defer first.Release()
	binding := hex.EncodeToString(bound.Scope.Binding[:])
	sendEndpointMessage(t, c, 2, []byte(fmt.Sprintf(`{"schema":1,"type":"view_ack","request_id":2,"binding":"%s","view_epoch":%d,"seq":%d}`, binding, first.Header().Epoch, first.Header().Seq)))
	// Update through an independent legacy command, never this view-only service.
	args := []string{"send-keys", "-t", f.options.Session, "-H"}
	for _, b := range []byte(`printf '\033[2J\033[HASD_SYNTHETIC_SERVICE_UPDATE\n'`) {
		args = append(args, fmt.Sprintf("%02x", b))
	}
	f.command(args...)
	f.command("send-keys", "-t", f.options.Session, "Enter")
	until := time.Now().Add(3 * time.Second)
	for {
		plain := string(f.command("capture-pane", "-p", "-t", f.options.Session))
		found := false
		for _, line := range strings.Split(plain, "\n") {
			if strings.HasPrefix(line, "ASD_SYNTHETIC_SERVICE_UPDATE") {
				found = true
			}
		}
		if found {
			break
		}
		if time.Now().After(until) {
			t.Fatal("isolated shell update did not become visible")
		}
		time.Sleep(10 * time.Millisecond)
	}
	sendEndpointMessage(t, c, 3, []byte(fmt.Sprintf(`{"schema":1,"type":"checkpoint","request_id":3,"binding":"%s"}`, binding)))
	m, e := decoder.Next(r)
	if e != nil || m.Kind != wirev2.Control {
		t.Fatal("checkpoint result missing")
	}
	var result struct {
		Type    string `json:"type"`
		Request uint64 `json:"request_id"`
		Epoch   uint64 `json:"view_epoch"`
		Seq     uint64 `json:"seq"`
	}
	if json.Unmarshal(m.Data, &result) != nil || result.Type != "checkpoint_result" || result.Request != 3 || result.Seq != 2 {
		t.Fatal("checkpoint result not correlated")
	}
	m, e = decoder.Next(r)
	if e != nil || m.Kind != wirev2.View {
		t.Fatal("second complete checkpoint missing")
	}
	next, e := wirev2.DecodeView(m.Data, bound.Scope, budget)
	if e != nil {
		t.Fatal(e)
	}
	defer next.Release()
	if next.Header().Seq != 2 || next.Header().Epoch != result.Epoch {
		t.Fatal("second checkpoint identity or sequence changed")
	}
	seen := false
	for _, row := range next.Rows() {
		var line strings.Builder
		for _, run := range row.Runs {
			line.WriteString(run.Text)
		}
		if strings.HasPrefix(line.String(), "ASD_SYNTHETIC_SERVICE_UPDATE") {
			seen = true
		}
	}
	if !seen {
		t.Fatal("service did not capture the real updated native VT")
	}
	t.Log("same authenticated connection, consumed checkpoint credit, original native scope and updated real shell screen")
}
