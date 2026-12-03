package updater

import (
	"context"
	"errors"
	"io"
	"sync"
	"time"
)

// A single watchdog per open response, never a goroutine/timer per Read. Only
// positive bytes advance freshness; EOF ends the network-idle interval. The
// enclosing total deadline still bounds subsequent hashing and publication.
type downloadBody struct {
	raw            io.ReadCloser
	ctx            context.Context
	cancel         context.CancelCauseFunc
	stage, host    string
	attempt        int
	expected, read int64
	idle           time.Duration
	mu             sync.Mutex
	last           time.Time
	finished       bool
	timer          *time.Timer
	stopClose      func() bool
	once           sync.Once
	closeErr       error
	cleanup        func()
}

func watchDownloadBody(ctx context.Context, cancel context.CancelCauseFunc, raw io.ReadCloser, stage, host string, attempt int, expected int64, idle time.Duration, cleanup func()) *downloadBody {
	b := &downloadBody{raw: raw, ctx: ctx, cancel: cancel, stage: stage, host: host, attempt: attempt, expected: expected, idle: idle, last: time.Now(), cleanup: cleanup}
	b.timer = time.AfterFunc(idle, b.checkIdle)
	b.stopClose = context.AfterFunc(ctx, func() { b.closeRaw() })
	return b
}
func (b *downloadBody) checkIdle() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.finished {
		return
	}
	remaining := b.idle - time.Since(b.last)
	if remaining <= 0 {
		b.cancel(errDownloadIdle)
	} else {
		b.timer.Reset(remaining)
	}
}
func (b *downloadBody) fail(phase, kind string, cause error) *DownloadError {
	return failure(b.stage, phase, b.host, kind, b.attempt, 200, cause)
}
func (b *downloadBody) Read(p []byte) (int, error) {
	if b.ctx.Err() != nil {
		return 0, b.readFailure(b.ctx.Err())
	}
	n, err := b.raw.Read(p)
	b.mu.Lock()
	if n > 0 {
		b.read += int64(n)
		b.last = time.Now()
		if !b.finished && b.ctx.Err() == nil {
			b.timer.Reset(b.idle)
		}
	}
	if err != nil {
		b.finished = true
		b.timer.Stop()
	}
	count := b.read
	b.mu.Unlock()
	if b.ctx.Err() != nil {
		return n, b.readFailure(err)
	}
	if b.expected >= 0 && count > b.expected {
		return n, b.fail("verify", "response exceeds declared size", nil)
	}
	if err == io.EOF && b.expected >= 0 && count < b.expected {
		return n, b.fail("body", "unexpected EOF", io.ErrUnexpectedEOF)
	}
	if err != nil && err != io.EOF {
		return n, b.readFailure(err)
	}
	return n, err
}
func (b *downloadBody) readFailure(err error) *DownloadError {
	if b.ctx.Err() != nil {
		e := requestFailure(b.ctx, b.stage, "body", b.host, b.attempt, err)
		e.Status = 200
		return e
	}
	if errors.Is(err, io.ErrUnexpectedEOF) {
		return b.fail("body", "unexpected EOF", io.ErrUnexpectedEOF)
	}
	e := requestFailure(b.ctx, b.stage, "body", b.host, b.attempt, err)
	e.Status = 200
	return e
}
func (b *downloadBody) closeRaw() { b.once.Do(func() { b.closeErr = b.raw.Close(); b.cleanup() }) }
func (b *downloadBody) Close() error {
	b.mu.Lock()
	b.finished = true
	b.timer.Stop()
	b.mu.Unlock()
	b.stopClose()
	b.cancel(context.Canceled)
	b.closeRaw()
	if b.closeErr != nil {
		return b.fail("body", "response close failed", nil)
	}
	return nil
}
