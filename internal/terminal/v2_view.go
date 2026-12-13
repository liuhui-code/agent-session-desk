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

// PSMuxV2View is a checkpoint/control candidate. OpenPSMuxV2View is read-only;
// explicit OpenPSMuxV2Input selects the partial native input API. Neither grants
// Agent readiness or local Run/deletion authority. Default Dial does not use v2.
type PSMuxV2View struct {
	programObservation                         bool
	viewResync, syncing                        bool
	resyncAttempts                             uint8
	abandoned                                  [2]v2ExpiredView
	ackEpoch, ackSeq, goodUpdateSeq            uint64
	lineDelta                                  bool
	baseline                                   *wirev2.DecodedView
	viewStats                                  ViewTransferStats
	coreMemory                                 *wirev2.ViewLease
	progressBudget                             *wirev2.ViewBudget
	coreWorkers                                int
	yankOrigins                                [wirev2.MaxPendingEvents]v2YankOrigin
	gestures                                   [2]*v2MouseGesture
	copyGesture                                *v2CopyGesture
	connectionAttached                         bool
	mu                                         sync.Mutex
	conn                                       net.Conn
	reader                                     *bufio.Reader
	decoder                                    wirev2.Decoder
	owned                                      *wirev2.OwnedDecoder
	binding                                    *wirev2.Binding
	budget                                     *wirev2.ViewBudget
	scope                                      wirev2.ViewScope
	requestID, messageID, epoch, seq           uint64
	geometry                                   v2Geometry
	acked, closed                              bool
	firstErr                                   error
	ops                                        [v2OwnerSlots + v2InputOwners]*v2Operation
	pendingView, pendingAck                    *v2Operation
	outgoing                                   chan *v2Operation
	done, wake, readDone, writeDone, watchDone chan struct{}
	lastControl                                time.Time
	probe                                      *v2Operation
	healthWake                                 chan struct{}
	healthState                                string
	responses                                  uint64
	probeMisses                                uint8
	retired                                    [2]v2ExpiredProbe
	retiredNext                                uint8
	events                                     v2Events
	inputs                                     v2Inputs
	mutationPending                            *v2Operation
	needsView, mutationCapture                 bool
	viewNotifications                          bool
	viewWake                                   chan struct{}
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
	return openPSMuxV2(ctx, conn, opts, offered, wirev2.BaseFeatures)
}
func openPSMuxV2(ctx context.Context, conn net.Conn, opts PSMuxOptions, offered, selected wirev2.Features) (*PSMuxV2View, *wirev2.DecodedView, error) {
	// Only explicit interactive candidates opt into invalidation-driven
	// checkpoints. Read-only/manual cores retain their original contract.
	if selected&wirev2.LineDelta != 0 {
		selected |= offered & wirev2.ViewResync
	}
	if selected&wirev2.InputReceipt != 0 {
		selected |= offered & (wirev2.ViewNotify | wirev2.ProgramState)
	}
	if conn == nil {
		return nil, nil, errors.New("invalid persistent terminal connection")
	}
	if !validPSMuxOptions(opts) || len(opts.Key)+6 > 512 {
		conn.Close()
		return nil, nil, errors.New("invalid persistent terminal options")
	}
	c, e := newPSMuxV2Core(conn, opts)
	if e != nil {
		conn.Close()
		return nil, nil, e
	}
	refuse := func(e error) (*PSMuxV2View, *wirev2.DecodedView, error) { return nil, nil, c.fail(e) }
	request := wirev2.BindRequest{RequestID: 1, Features: selected, Session: opts.Session, PaneID: uint64(opts.Pane), Cols: uint16(opts.Width), Rows: uint16(opts.Height)}
	b, e := wirev2.NewBinding(request, offered)
	if e != nil {
		return refuse(e)
	}
	c.binding = b
	c.lineDelta = selected&wirev2.LineDelta != 0
	c.viewResync = selected&wirev2.ViewResync != 0
	c.viewNotifications = selected&wirev2.ViewNotify != 0
	c.programObservation = selected&wirev2.ProgramState != 0
	c.inputs.enabled = selected&wirev2.InputReceipt != 0
	c.inputs.viewport = selected&wirev2.Viewport != 0
	c.inputs.copyState = selected&wirev2.CopyState != 0
	c.inputs.copyInteraction = selected&wirev2.CopyInteraction != 0
	c.inputs.copyPointer = selected&wirev2.CopyPointer != 0
	c.inputs.wheel = selected&wirev2.Wheel != 0
	c.inputs.mouse = selected&wirev2.ProgramMouse != 0
	if e := ctx.Err(); e != nil {
		return refuse(e)
	}
	c.owned, e = c.decoder.Owned(c.budget)
	if e != nil {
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
	if e := func() error { defer m.Release(); return b.AcceptBound(m.Borrow().Data) }(); e != nil {
		return refuse(e)
	}
	c.lastControl = time.Now() // actual validated bound, not later view decode/paint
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
	if h.Program.Available != c.programObservation {
		v.Release()
		return refuse(wirev2.NewFailure("view", "program-capability", 0, 0, nil))
	}
	if c.lineDelta {
		v.Retain()
		c.baseline = v
	}
	c.viewStats = ViewTransferStats{Checkpoints: 1, JSONBytes: uint64(v.EncodedBytes())}
	c.epoch, c.seq, c.geometry = h.Epoch, h.Seq, v2GeometryOf(h)
	c.startDispatcher()
	return c, v, nil
}
func (c *PSMuxV2View) send(ctx context.Context, data []byte) error {
	return c.sendKind(ctx, wirev2.Control, data)
}
func (c *PSMuxV2View) sendKind(ctx context.Context, kind wirev2.Kind, data []byte) error {
	if c.messageID == ^uint64(0) {
		return wirev2.NewFailure("session", "sequence-exhausted", 0, 0, nil)
	}
	parts, e := wirev2.NewFragments(wirev2.Message{Kind: kind, ID: c.messageID, Data: data})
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
			phase := "control-write"
			if kind == wirev2.Input {
				phase = "input-write"
			}
			return v2Failure(ctx, phase, e)
		}
	}
}
func (c *PSMuxV2View) control(ctx context.Context, limit time.Duration) (*wirev2.OwnedMessage, error) {
	r := &v2Reader{c: c.conn, r: c.reader, end: v2End(ctx, limit)}
	m, e := c.owned.NextControl(r)
	if e != nil {
		return nil, v2Failure(ctx, "control-read", e)
	}
	if failure, ok := wirev2.DecodeEndpointFailure(m.Borrow().Data); ok {
		m.Release()
		return nil, failure
	}
	return m, nil
}
func (c *PSMuxV2View) view(ctx context.Context) (*wirev2.DecodedView, error) {
	r := &v2Reader{c: c.conn, r: c.reader, end: v2End(ctx, 30*time.Second)}
	owner, e := c.owned.NextPresentation(r)
	if e != nil {
		return nil, v2Failure(ctx, "view-read", e)
	}
	defer owner.Release()
	if owner.Borrow().Kind != wirev2.View {
		return nil, wirev2.NewFailure("view-read", "unexpected-message", 0, 0, nil)
	}
	return owner.View(c.scope)
}
