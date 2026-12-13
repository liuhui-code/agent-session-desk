package terminal

import (
	"context"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

// PSMuxV2Connection is an explicit checkpoint adapter, not the default selector.
// It uses the existing UI read budget; negotiated change notifications wake
// the reader without polling. Complete resource/fairness gates remain open.
type PSMuxV2Connection struct {
	hostReading, hostSubscribed, hostUnavailable bool
	hostConsumer                                 bool
	hostPending                                  *HostClipboardIntent
	memory                                       *wirev2.ViewLease
	writing                                      bool
	selection, copyPrompt                        bool
	ack                                          *v2Operation
	core                                         *PSMuxV2View
	mu                                           sync.Mutex
	first                                        *wirev2.DecodedView
	session, run                                 string
	target                                       ViewTarget
	bound, revoked, reading                      bool
	applied, acked, needsCapture                 bool
	frame                                        FrameIdentity
	gate, wake                                   chan struct{}
	changed                                      chan struct{}
}

var _ Connection = (*PSMuxV2Connection)(nil)
var _ InputDrainConnection = (*PSMuxV2Connection)(nil)
var _ ViewTargetConnection = (*PSMuxV2Connection)(nil)

// NewPSMuxV2Connection transfers both owners, including on error. The local
// IDs must come from the Manager's validated Session/Run, never terminal text.
func NewPSMuxV2Connection(core *PSMuxV2View, first *wirev2.DecodedView, session, run string) (*PSMuxV2Connection, error) {
	if first == nil || !first.Retain() {
		if core != nil {
			core.fail(targetError("identity"))
		}
		return nil, targetError("identity")
	}
	defer first.Release() // temporary validity guard, original owner transfers
	refuse := func(e error) (*PSMuxV2Connection, error) {
		first.Release()
		if core != nil {
			e = core.fail(e)
		}
		return nil, e
	}
	if core == nil || session == "" || run == "" || len(session) > 128 || len(run) > 128 || strings.ContainsAny(session+run, "\r\n\x00") {
		return refuse(targetError("identity"))
	}
	cost := uint64(unsafe.Sizeof(PSMuxV2Connection{})) + 2*uint64(unsafe.Sizeof(v2Operation{})) + 8*256 + uint64(len(session)+len(run))
	memory, e := core.claimConnection(first, cost)
	if e != nil {
		return refuse(e)
	}
	c := &PSMuxV2Connection{memory: memory, core: core, first: first, session: strings.Clone(session), run: strings.Clone(run), gate: make(chan struct{}, 1), wake: make(chan struct{}, 1), changed: make(chan struct{})}
	c.gate <- struct{}{}
	return c, nil
}
func targetError(reason string) error     { return wirev2.NewFailure("view-target", reason, 0, 0, nil) }
func (c *PSMuxV2Connection) pulseLocked() { close(c.changed); c.changed = make(chan struct{}) }
func (c *PSMuxV2Connection) checkLocked() error {
	if c.revoked {
		return targetError("revoked")
	}
	if !c.bound {
		return targetError("unbound")
	}
	c.core.mu.Lock()
	defer c.core.mu.Unlock()
	if c.core.closed {
		return c.core.connectionFailureLocked()
	}
	return nil
}
func (c *PSMuxV2Connection) BindViewTarget(t ViewTarget) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.revoked {
		return targetError("revoked")
	}
	if t.Generation == 0 || t.SessionID != c.session || t.RunID != c.run || c.bound && t != c.target {
		return targetError("identity")
	}
	t.SessionID = c.session
	t.RunID = c.run
	c.target = t
	c.bound = true
	c.pulseLocked()
	return nil
}
func (c *PSMuxV2Connection) ApplyViewTarget(s Screen, t ViewTarget) error {
	frame, live := s.FrameIdentity()
	c.mu.Lock()
	defer c.mu.Unlock()
	if e := c.checkLocked(); e != nil {
		return e
	}
	if t != c.target || !live || frame != c.frame {
		return targetError("stale-frame")
	}
	if c.applied {
		return nil
	}
	c.applied = true
	c.pulseLocked()
	return nil
}
func (c *PSMuxV2Connection) RevokeViewTarget() {
	c.mu.Lock()
	if c.revoked {
		c.mu.Unlock()
		return
	}
	c.revoked = true
	c.revokeHostLocked()
	if c.first != nil {
		c.first.Release()
		c.first = nil
	}
	c.pulseLocked()
	c.mu.Unlock()
	c.core.fail(targetError("revoked"))
	c.mu.Lock()
	c.releaseClosedLocked()
	c.mu.Unlock()
}
func (c *PSMuxV2Connection) Close() error                { c.RevokeViewTarget(); return nil }
func (c *PSMuxV2Connection) InputPolicy() KeyboardPolicy { return c.core.InputPolicy() }
func (c *PSMuxV2Connection) notify() {
	select {
	case c.wake <- struct{}{}:
	default:
	}
}
func (c *PSMuxV2Connection) enter(ctx context.Context, stable bool) error {
	for {
		if e := ctx.Err(); e != nil {
			return e
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-c.core.done:
			return c.core.connectionFailure()
		case <-c.gate:
		}
		c.mu.Lock()
		e := c.checkLocked()
		ready := !stable || c.applied && !c.needsCapture
		changed := c.changed
		c.mu.Unlock()
		if e == nil && ready {
			return nil
		}
		c.leave()
		if e != nil {
			return e
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-c.core.done:
			return c.core.connectionFailure()
		case <-changed:
		}
	}
}
func (c *PSMuxV2Connection) leave() { c.gate <- struct{}{} }
func (c *PSMuxV2Connection) settle(ctx context.Context) error {
	for {
		c.mu.Lock()
		e := c.checkLocked()
		acked, applied := c.acked, c.applied
		ack := c.ack
		changed := c.changed
		c.mu.Unlock()
		if e != nil {
			return e
		}
		if acked {
			return nil
		}
		if !applied {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-c.core.done:
				return c.core.connectionFailure()
			case <-changed:
			}
			continue
		}
		if ack == nil {
			return targetError("ack-unconfirmed")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-c.core.done:
			return c.core.connectionFailure()
		case <-ack.done:
		}
		c.core.mu.Lock()
		e = ack.err
		complete := ack.writeEnded && ack.written && ack.finished && c.core.acked
		c.core.mu.Unlock()
		if e != nil {
			return e
		}
		if !complete {
			return targetError("ack-unconfirmed")
		}
		c.mu.Lock()
		c.acked = true
		c.ack = nil
		c.mu.Unlock()
		return nil
	}
}
func (c *PSMuxV2Connection) Next(ctx context.Context) (Screen, error) {
	if e := ctx.Err(); e != nil {
		return Screen{}, e
	}
	c.mu.Lock()
	if e := c.checkLocked(); e != nil {
		c.mu.Unlock()
		return Screen{}, e
	}
	if c.reading {
		c.mu.Unlock()
		return Screen{}, targetError("reader-pending")
	}
	c.reading = true
	first := c.first
	c.first = nil
	c.mu.Unlock()
	defer func() { c.mu.Lock(); c.reading = false; c.releaseClosedLocked(); c.mu.Unlock() }()
	if first == nil {
		select {
		case <-ctx.Done():
			return Screen{}, ctx.Err()
		case <-c.core.done:
			return Screen{}, c.core.connectionFailure()
		case <-c.wake:
		case <-c.core.viewWake:
		}
	}
	if e := c.enter(ctx, false); e != nil {
		if first != nil {
			c.mu.Lock()
			c.core.mu.Lock()
			if !c.revoked && !c.core.closed {
				c.first = first
			} else {
				first.Release()
			}
			c.core.mu.Unlock()
			c.mu.Unlock()
		}
		return Screen{}, e
	}
	defer c.leave()
	if first == nil {
		if e := c.settle(ctx); e != nil {
			return Screen{}, e
		}
		select {
		case <-c.wake:
		default:
		}
		var e error
		first, e = c.core.Update(ctx)
		if e != nil {
			return Screen{}, e
		}
	}
	s, e := ProjectV2Screen(first)
	first.Release()
	if e != nil {
		return Screen{}, c.core.fail(e)
	}
	frame, _ := s.FrameIdentity()
	c.mu.Lock()
	e = c.checkLocked()
	if e == nil {
		// ProjectV2Screen has atomically validated and retained a complete
		// immutable Screen. Its transport ACK is independent of Model.Update
		// and host paint; local input still requires ApplyViewTarget below.
		c.ack, e = c.core.queueAppliedAck(frame.Epoch, frame.Sequence)
	}
	if e == nil {
		c.frame = frame
		c.selection, c.copyPrompt = s.Selection != nil, s.CopyPrompt != nil
		c.applied = false
		c.acked = c.ack == nil
		c.needsCapture = false
		c.pulseLocked()
	}
	c.mu.Unlock()
	if e != nil {
		s.Release()
		return Screen{}, e
	}
	return s, nil
}
func (c *PSMuxV2Connection) Refresh(ctx context.Context) error {
	if e := ctx.Err(); e != nil {
		return e
	}
	c.mu.Lock()
	e := c.checkLocked()
	c.mu.Unlock()
	if e == nil {
		c.notify()
	}
	return e
}
func (c *PSMuxV2Connection) DrainInputs(ctx context.Context) error {
	if e := c.beginWriting(); e != nil {
		return e
	}
	defer c.endWriting()
	return c.core.DrainInputs(ctx)
}
func (c *PSMuxV2Connection) input(ctx context.Context, perform func(context.Context) (InputResult, error)) error {
	if e := c.beginWriting(); e != nil {
		return e
	}
	defer c.endWriting()
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if e := c.enter(ctx, true); e != nil {
		return c.inputWaitError(e)
	}
	defer c.leave()
	if e := c.settle(ctx); e != nil {
		return c.inputWaitError(e)
	}
	r, e := perform(ctx)
	if e != nil {
		if r.State == InputNotSent && c.core.knownInputRefusal(e) {
			return &inputNotSentError{reason: "mode-or-capacity"}
		}
		return e
	}
	if r.State == InputRejected {
		return &inputNotSentError{reason: r.Reason}
	}
	if r.State == InputNotSent {
		return nil
	}
	if r.State != InputWritten {
		return targetError("input-unconfirmed")
	}
	// Native completion does not prove visible output. A negotiated peer
	// invalidates its actual parser/metadata; retain explicit refresh only
	// for old manual cores. Mutations still call requireStateCapture.
	if !c.core.viewNotifications {
		c.notify()
	}
	return nil
}
func (c *PSMuxV2Connection) SendText(ctx context.Context, text string) error {
	if text == "" {
		return nil
	}
	return c.routeInput(ctx, "text", text)
}
func (c *PSMuxV2Connection) SendKey(ctx context.Context, key string) error {
	if !wirev2.ValidInputKey(key) {
		return ErrUnsupportedKey
	}
	return c.routeInput(ctx, "keys", key)
}
func (c *PSMuxV2Connection) SendKeyEvent(ctx context.Context, key KeyEvent) error {
	plan, e := c.InputPolicy().Plan(key)
	if e != nil {
		return e
	}
	if plan.Disposition != KeyTransmit {
		return nil
	}
	encoded := plan.Encoding
	if encoded.Name == "" {
		return c.routeInput(ctx, "text", encoded.Text)
	}
	operation := "keys"
	if encoded.SingleKey {
		operation = "key"
	}
	return c.routeInput(ctx, operation, encoded.Name)
}
func (c *PSMuxV2Connection) Paste(ctx context.Context, text string) error {
	if text == "" {
		return nil
	}
	return c.routeInput(ctx, "paste", text)
}
