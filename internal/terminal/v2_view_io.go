package terminal

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func v2Failure(ctx context.Context, phase string, e error) error {
	var detail *wirev2.Error
	if errors.As(e, &detail) {
		if detail.Unwrap() != nil && ctx.Err() != nil {
			return wirev2.NewFailure(detail.Phase, detail.Reason, detail.Declared, detail.Read, ctx.Err())
		}
		return e
	}
	if ctx.Err() != nil {
		e = ctx.Err()
	}
	return wirev2.NewFailure(phase, "unavailable", 0, 0, e)
}
func v2End(ctx context.Context, after time.Duration) time.Time {
	end := time.Now().Add(after)
	if deadline, ok := ctx.Deadline(); ok && deadline.Before(end) {
		end = deadline
	}
	return end
}
func v2Line(ctx context.Context, c net.Conn, r *bufio.Reader) ([]byte, error) {
	if e := c.SetReadDeadline(v2End(ctx, 3*time.Second)); e != nil {
		return nil, v2Failure(ctx, "line-deadline", e)
	}
	var data [512]byte
	for i := range data {
		b, e := r.ReadByte()
		if e != nil {
			return nil, v2Failure(ctx, "line-read", e)
		}
		data[i] = b
		if b == '\n' {
			return data[:i+1], nil
		}
	}
	return nil, wirev2.NewFailure("line-read", "line-limit", 512, 512, nil)
}
func v2LineWrite(ctx context.Context, c net.Conn, data []byte) error {
	if e := c.SetWriteDeadline(v2End(ctx, 3*time.Second)); e != nil {
		return v2Failure(ctx, "line-deadline", e)
	}
	for sent := 0; sent < len(data); {
		n, e := c.Write(data[sent:])
		if n < 0 || n > len(data)-sent {
			n, e = 0, io.ErrShortWrite
		}
		sent += n
		if e != nil || n == 0 {
			if e == nil {
				e = io.ErrNoProgress
			}
			if ctx.Err() != nil {
				e = ctx.Err()
			}
			return wirev2.NewFailure("line-write", "write-failed", uint32(len(data)), uint32(sent), e)
		}
	}
	return nil
}

// Record start/total and logical message bounds are independent of progress.
// No method is running during ordinary idle; no idle screen deadline is set.
type v2Reader struct {
	c                       net.Conn
	r                       *bufio.Reader
	end, started            time.Time
	prefix                  [4]byte
	nprefix, read, declared int
}

func (r *v2Reader) Read(p []byte) (int, error) {
	end := r.end
	if !r.started.IsZero() && r.started.Add(10*time.Second).Before(end) {
		end = r.started.Add(10 * time.Second)
	}
	if !r.started.IsZero() && time.Now().Add(5*time.Second).Before(end) {
		end = time.Now().Add(5 * time.Second)
	}
	if e := r.c.SetReadDeadline(end); e != nil {
		return 0, e
	}
	n, e := r.r.Read(p)
	if n > 0 {
		if r.started.IsZero() {
			r.started = time.Now()
		}
		if r.nprefix < 4 {
			r.nprefix += copy(r.prefix[r.nprefix:], p[:n])
			if r.nprefix == 4 {
				r.declared = int(binary.BigEndian.Uint32(r.prefix[:]))
			}
		}
		r.read += n
		if r.read == r.declared {
			r.started = time.Time{}
			r.nprefix = 0
			r.read = 0
			r.declared = 0
		}
	}
	return n, e
}

type v2Writer struct {
	c   net.Conn
	end time.Time
}

func (w *v2Writer) Write(p []byte) (int, error) {
	end := w.end
	if limit := time.Now().Add(5 * time.Second); limit.Before(end) {
		end = limit
	}
	if e := w.c.SetWriteDeadline(end); e != nil {
		return 0, e
	}
	return w.c.Write(p)
}
