package updater

import (
	"context"
	"io"
)

// Cooperative cancellation between bounded file reads. This does not start
// abandoned background readers or claim to preempt a blocked kernel syscall.
type inspectionReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r inspectionReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	n, err := r.reader.Read(p)
	if r.ctx.Err() != nil {
		return n, r.ctx.Err()
	}
	return n, err
}
