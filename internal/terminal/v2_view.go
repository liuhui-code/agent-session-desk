package terminal

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

// PSMuxV2View is a serial, read-only checkpoint client candidate. It grants no
// native input/Agent readiness or local Run/deletion authority. Default Dial
// does not call it; real base services must finish before runtime registration.
type PSMuxV2View struct {
	mu                               sync.Mutex
	conn                             net.Conn
	reader                           *bufio.Reader
	decoder                          wirev2.Decoder
	binding                          *wirev2.Binding
	budget                           *wirev2.ViewBudget
	scope                            wirev2.ViewScope
	requestID, messageID, epoch, seq uint64
	geometry                         v2Geometry
	acked, closed                    bool
}
type v2Geometry struct {
	cols, rows      uint16
	alternate, copy bool
	offset          uint64
}

func v2GeometryOf(h wirev2.ViewHeader) v2Geometry {
	return v2Geometry{h.Cols, h.Rows, h.AlternateScreen, h.CopyMode, h.ScrollOffset}
}

// OpenPSMuxV2View owns conn, including failures, authenticates once and uses one
// decoder from bound through all checkpoints. offered must come from discovery;
// passing bits does not prove the peer implements them. Only base is selected.
func OpenPSMuxV2View(ctx context.Context, conn net.Conn, opts PSMuxOptions, offered wirev2.Features) (*PSMuxV2View, *wirev2.DecodedView, error) {
	if conn == nil {
		return nil, nil, errors.New("invalid persistent terminal connection")
	}
	c := &PSMuxV2View{conn: conn, reader: bufio.NewReader(conn), budget: new(wirev2.ViewBudget), requestID: 1, messageID: 1}
	refuse := func(e error) (*PSMuxV2View, *wirev2.DecodedView, error) { return nil, nil, c.fail(e) }
	if !validPSMuxOptions(opts) || len(opts.Key)+6 > 512 {
		return refuse(errors.New("invalid persistent terminal options"))
	}
	request := wirev2.BindRequest{RequestID: 1, Features: wirev2.BaseFeatures, Session: opts.Session, PaneID: uint64(opts.Pane), Cols: uint16(opts.Width), Rows: uint16(opts.Height)}
	b, e := wirev2.NewBinding(request, offered)
	if e != nil {
		return refuse(e)
	}
	c.binding = b
	if e := ctx.Err(); e != nil {
		return refuse(e)
	}
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	if e := v2LineWrite(ctx, conn, []byte(fmt.Sprintf("AUTH %s\n", opts.Key))); e != nil {
		return refuse(e)
	}
	line, e := v2Line(ctx, conn, c.reader)
	if e != nil {
		return refuse(e)
	}
	if string(line) != "OK\n" {
		return refuse(wirev2.NewFailure("auth", "refused", 0, 0, nil))
	}
	if e := v2LineWrite(ctx, conn, []byte(wirev2.TransportStart)); e != nil {
		return refuse(e)
	}
	line, e = v2Line(ctx, conn, c.reader)
	if e != nil {
		return refuse(e)
	}
	if string(line) == "ASD-VIEW-ERROR resource-limit\n" {
		return refuse(producerViewError(line[:len(line)-1]))
	}
	if string(line) != wirev2.TransportAck {
		return refuse(wirev2.NewFailure("start", "invalid-ack", 0, 0, nil))
	}
	data, e := b.Begin()
	if e != nil {
		return refuse(e)
	}
	if e := c.send(ctx, data); e != nil {
		return refuse(e)
	}
	m, e := c.control(ctx, 3*time.Second)
	if e != nil {
		return refuse(e)
	}
	if e := b.AcceptBound(m.Data); e != nil {
		return refuse(e)
	}
	c.scope, _ = b.ExpectedScope()
	v, e := c.view(ctx)
	if e != nil {
		return refuse(e)
	}
	if e := b.AcceptInitialView(v); e != nil {
		v.Release()
		return refuse(e)
	}
	stop()
	if e := ctx.Err(); e != nil {
		v.Release()
		return refuse(e)
	}
	h := v.Header()
	c.epoch, c.seq, c.geometry = h.Epoch, h.Seq, v2GeometryOf(h)
	return c, v, nil
}
func (c *PSMuxV2View) fail(e error) error {
	c.closed = true
	if c.binding != nil {
		c.binding.Close()
	}
	c.budget.Close()
	_ = c.conn.Close()
	return e
}
func (c *PSMuxV2View) send(ctx context.Context, data []byte) error {
	if c.messageID == ^uint64(0) {
		return wirev2.NewFailure("session", "sequence-exhausted", 0, 0, nil)
	}
	parts, e := wirev2.NewFragments(wirev2.Message{Kind: wirev2.Control, ID: c.messageID, Data: data})
	if e != nil {
		return e
	}
	c.messageID++
	end := v2End(ctx, 30*time.Second)
	for {
		part, ok := parts.Next()
		if !ok {
			return nil
		}
		recordEnd := v2End(ctx, 10*time.Second)
		if end.Before(recordEnd) {
			recordEnd = end
		}
		if e := wirev2.WriteRecord(&v2Writer{c.conn, recordEnd}, part); e != nil {
			return v2Failure(ctx, "control-write", e)
		}
	}
}
func (c *PSMuxV2View) control(ctx context.Context, limit time.Duration) (wirev2.Message, error) {
	r := &v2Reader{c: c.conn, r: c.reader, end: v2End(ctx, limit)}
	m, e := c.decoder.NextControl(r)
	if e != nil {
		return wirev2.Message{}, v2Failure(ctx, "control-read", e)
	}
	if failure, ok := wirev2.DecodeEndpointFailure(m.Data); ok {
		return wirev2.Message{}, failure
	}
	return m, nil
}
func (c *PSMuxV2View) view(ctx context.Context) (*wirev2.DecodedView, error) {
	r := &v2Reader{c: c.conn, r: c.reader, end: v2End(ctx, 30*time.Second)}
	m, e := c.decoder.Next(r)
	if e != nil {
		return nil, v2Failure(ctx, "view-read", e)
	}
	if m.Kind != wirev2.View {
		return nil, wirev2.NewFailure("view-read", "unexpected-message", 0, 0, nil)
	}
	return wirev2.DecodeView(m.Data, c.scope, c.budget)
}

// Acknowledge means the consumer applied this complete view, not that its host
// displayed it. It does not release the caller's immutable owner reference.
func (c *PSMuxV2View) Acknowledge(ctx context.Context, epoch, seq uint64) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return wirev2.NewFailure("session", "closed", 0, 0, nil)
	}
	if epoch != c.epoch || seq != c.seq {
		return wirev2.NewFailure("session", "stale-ack", 0, 0, nil)
	}
	if c.acked {
		return nil
	}
	if e := ctx.Err(); e != nil {
		return e
	}
	if c.requestID == ^uint64(0) {
		return c.fail(wirev2.NewFailure("session", "sequence-exhausted", 0, 0, nil))
	}
	c.requestID++
	data, e := wirev2.EncodeViewAcknowledgement(c.requestID, c.scope.Binding, epoch, seq)
	if e != nil {
		return c.fail(e)
	}
	stop := context.AfterFunc(ctx, func() { _ = c.conn.Close() })
	defer stop()
	if e := c.send(ctx, data); e != nil {
		return c.fail(e)
	}
	stop()
	if e := ctx.Err(); e != nil {
		return c.fail(e)
	}
	c.acked = true
	return nil
}
func (c *PSMuxV2View) Checkpoint(ctx context.Context) (*wirev2.DecodedView, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil, wirev2.NewFailure("session", "closed", 0, 0, nil)
	}
	if !c.acked {
		return nil, wirev2.NewFailure("session", "view-credit", 0, 0, nil)
	}
	if e := ctx.Err(); e != nil {
		return nil, e
	}
	if c.requestID == ^uint64(0) {
		return nil, c.fail(wirev2.NewFailure("session", "sequence-exhausted", 0, 0, nil))
	}
	c.requestID++
	data, e := wirev2.EncodeCheckpointRequest(c.requestID, c.scope.Binding)
	if e != nil {
		return nil, c.fail(e)
	}
	stop := context.AfterFunc(ctx, func() { _ = c.conn.Close() })
	defer stop()
	if e := c.send(ctx, data); e != nil {
		return nil, c.fail(e)
	}
	m, e := c.control(ctx, 5*time.Second)
	if e != nil {
		return nil, c.fail(e)
	}
	result, e := wirev2.DecodeCheckpointResult(m.Data)
	if e != nil {
		return nil, c.fail(e)
	}
	if result.Binding != c.scope.Binding || result.RequestID != c.requestID || result.Seq <= c.seq || result.Epoch < c.epoch {
		return nil, c.fail(wirev2.NewFailure("session", "checkpoint-order", 0, 0, nil))
	}
	v, e := c.view(ctx)
	if e != nil {
		return nil, c.fail(e)
	}
	h := v.Header()
	geometry := v2GeometryOf(h)
	if h.Delta || h.Seq != result.Seq || h.Epoch != result.Epoch || geometry != c.geometry && h.Epoch == c.epoch {
		v.Release()
		return nil, c.fail(wirev2.NewFailure("session", "checkpoint-mismatch", 0, 0, nil))
	}
	stop()
	if e := ctx.Err(); e != nil {
		v.Release()
		return nil, c.fail(e)
	}
	c.seq, c.epoch, c.geometry, c.acked = h.Seq, h.Epoch, geometry, false
	return v, nil
}
func (c *PSMuxV2View) Close() error {
	// Interrupt I/O before waiting for its serial owner; never wait for a read
	// deadline merely to close. No terminal process is stopped or input replayed.
	_ = c.conn.Close()
	c.mu.Lock()
	defer c.mu.Unlock()
	c.fail(wirev2.NewFailure("session", "closed", 0, 0, nil))
	return nil
}
