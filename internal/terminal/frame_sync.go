package terminal

import (
	"context"
	"errors"
	"fmt"
)

// FrameSynchronizationConnection exposes only authority for a retained complete
// frame, never Agent readiness or host paint. Legacy connections keep their
// existing semantics. No polling or additional worker is required.
type FrameSynchronizationConnection interface {
	FrameSynchronized(FrameIdentity) bool
}

func FrameSynchronized(c Connection, s Screen) bool {
	if observer, ok := c.(FrameSynchronizationConnection); ok {
		frame, _ := s.FrameIdentity()
		return observer.FrameSynchronized(frame)
	}
	return true
}

func (c *PSMuxV2Connection) FrameSynchronized(frame FrameIdentity) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.bound || c.revoked || !c.applied || c.needsCapture || frame != c.frame {
		return false
	}
	c.core.mu.Lock()
	defer c.core.mu.Unlock()
	return !c.core.closed && !c.core.syncing && !c.core.needsView && frame.Binding == c.core.scope.Binding && frame.Epoch == c.core.epoch && frame.Sequence == c.core.seq
}

// SynchronizationPendingConnection distinguishes a bounded rebuild from a hard
// stream failure. A complete old image may remain visible during this state.
type SynchronizationPendingConnection interface{ Synchronizing() bool }

func SynchronizationPending(c Connection) bool {
	observer, ok := c.(SynchronizationPendingConnection)
	return ok && observer.Synchronizing()
}
func (c *PSMuxV2Connection) Synchronizing() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.core.mu.Lock()
	defer c.core.mu.Unlock()
	return c.bound && !c.revoked && !c.core.closed && c.core.syncing
}

// Before perform starts there is no terminal input receipt to retry or mark
// uncertain. Preserve cancellation identity and report NotSent only while the
// binding is live and has no outstanding physical/copy release obligation.
func (c *PSMuxV2Connection) inputWaitError(err error) error {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		c.core.mu.Lock()
		safe := !c.core.closed && !c.core.hasMouseGestureLocked() && c.core.copyGesture == nil
		c.core.mu.Unlock()
		if safe {
			return fmt.Errorf("terminal view wait: %w: %w", ErrInputNotSent, err)
		}
	}
	return err
}
