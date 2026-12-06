package terminal

import (
	"context"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

type PSMuxControlHealth struct {
	State                      string
	LastResponse               time.Time
	Responses, ReceivedViewSeq uint64
	Failures                   uint8
	Failure                    error
}

// ControlHealth reports control evidence only, never pane/Agent/input readiness
// or metadata freshness. No response counter or paint grants an input permission.
func (c *PSMuxV2View) ControlHealth() PSMuxControlHealth {
	c.mu.Lock()
	defer c.mu.Unlock()
	return PSMuxControlHealth{c.healthState, c.lastControl, c.responses, c.seq, c.probeMisses, c.firstErr}
}

// HealthChanges coalesces state changes only. Ordinary pongs do not enqueue TUI
// redraws. Consumers must re-read ControlHealth rather than count this channel.
func (c *PSMuxV2View) HealthChanges() <-chan struct{} { return c.healthWake }
func (c *PSMuxV2View) setHealthLocked(state string) {
	if c.syncing && state == "ready" {
		state = "resyncing"
	}
	if c.healthState == state {
		return
	}
	c.healthState = state
	select {
	case c.healthWake <- struct{}{}:
	default:
	}
}
func (c *PSMuxV2View) controlEvidenceLocked(now time.Time) {
	c.lastControl = now
	c.probeMisses = 0
	if c.responses != ^uint64(0) {
		c.responses++
	}
	c.setHealthLocked("ready")
}

type v2ExpiredProbe struct{ id, nonce uint64 }

func (c *PSMuxV2View) acceptExpiredProbeLocked(p wirev2.Pong) bool {
	for i, old := range c.retired {
		if old.id == p.RequestID && old.nonce == p.Nonce {
			c.retired[i] = v2ExpiredProbe{}
			c.controlEvidenceLocked(time.Now())
			return true
		}
	}
	return false
}
func (c *PSMuxV2View) expireProbeLocked(op *v2Operation, now time.Time) error {
	c.retired[c.retiredNext] = v2ExpiredProbe{op.id, op.nonce}
	c.retiredNext ^= 1
	c.finishLocked(op, nil, wirev2.NewFailure("health", "probe-timeout", 0, 0, nil))
	if c.responses != op.evidence {
		return nil
	}
	c.probeMisses++
	if c.probeMisses >= 2 {
		return wirev2.NewFailure("health", "probe-timeout", 0, 0, nil)
	}
	c.setHealthLocked("suspect")
	return nil
}
func (c *PSMuxV2View) watchLoop() {
	defer c.workerStopped(c.watchDone)
	timer := time.NewTimer(time.Hour)
	defer timer.Stop()
	for {
		now := time.Now()
		next := now.Add(time.Hour)
		var fatal error
		probeDue := false
		c.mu.Lock()
		if c.closed {
			c.mu.Unlock()
			return
		}
		for _, op := range c.ops {
			if op == nil {
				continue
			}
			// Socket write ownership, control response and view progress are
			// independent clocks. Neither an early result nor a complete view
			// may erase the original writer's absolute deadline.
			if op.started && !op.writeEnded {
				if !op.writeUntil.After(now) {
					reason := "timeout"
					if op.finished {
						reason = "finalize-timeout"
					}
					phase := "control-write"
					if op.kind == v2Input {
						phase = "input-write"
					}
					fatal = wirev2.NewFailure(phase, reason, 0, 0, nil)
					break
				}
				if op.writeUntil.Before(next) {
					next = op.writeUntil
				}
			}
			if !op.finished && !op.viewUntil.IsZero() {
				if !op.viewUntil.After(now) {
					fatal = wirev2.NewFailure("view-read", "total-timeout", 0, 0, nil)
					break
				}
				if op.viewUntil.Before(next) {
					next = op.viewUntil
				}
			}
			if op.finished || op.deadline.IsZero() {
				continue
			}
			if !op.deadline.After(now) {
				if !op.started {
					if op.automatic || op.internal || op.kind == v2Recovery {
						phase := "health"
						if op.internal {
							phase = "event-control"
						}
						fatal = wirev2.NewFailure(phase, "queue-timeout", 0, 0, nil)
						break
					}
					c.cancelQueuedLocked(op, wirev2.NewFailure("control", "queue-timeout", 0, 0, nil))
					continue
				}
				if op.automatic && op.written {
					fatal = c.expireProbeLocked(op, now)
					if fatal != nil {
						break
					}
					continue
				}
				fatal = wirev2.NewFailure(op.phase, "timeout", 0, 0, nil)
				break
			}
			if op.deadline.Before(next) {
				next = op.deadline
			}
		}
		if fatal == nil {
			next, fatal = c.yankDeadlineLocked(now, next)
		}
		if fatal == nil && c.probe == nil {
			due := c.lastControl.Add(10 * time.Second)
			if c.probeMisses > 0 {
				due = now
			}
			if !due.After(now) {
				probeDue = true
			} else if due.Before(next) {
				next = due
			}
		}
		if fatal != nil {
			fatal = c.failStateLocked(fatal)
		}
		c.mu.Unlock()
		if fatal != nil {
			c.fail(fatal)
			return
		}
		if probeDue {
			_, e := c.reserveOperation(context.Background(), v2Probe, 0, 0, 0, true)
			if e != nil {
				c.mu.Lock()
				pending := c.probe != nil
				closed := c.closed
				c.mu.Unlock()
				if !pending && !closed {
					c.fail(e)
					return
				}
			}
			continue
		}
		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
		timer.Reset(time.Until(next))
		select {
		case <-c.done:
			return
		case <-c.wake:
		case <-timer.C:
		}
	}
}
