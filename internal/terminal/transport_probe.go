package terminal

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

type PSMuxProtocol uint8

const (
	PSMuxUnavailable PSMuxProtocol = iota
	PSMuxLegacy
	PSMuxCompact
	PSMuxV2
)

type PSMuxTransportOffer struct {
	Protocol PSMuxProtocol
	Features wirev2.Features
}

// ProbePSMuxTransport discovers only. It never attaches, resizes or writes
// terminal input, and is not yet called by DialPSMux. Selecting the offered v2
// requires a fully implemented/authenticated endpoint; this API is not proof
// that the client or runtime implements those features.
func ProbePSMuxTransport(ctx context.Context, dial func(context.Context) (net.Conn, error), opts PSMuxOptions) (PSMuxTransportOffer, error) {
	if !validPSMuxOptions(opts) || len(opts.Key)+len("AUTH \n") > wirev2.MaxCapabilityBytes {
		return PSMuxTransportOffer{}, errors.New("invalid persistent terminal options")
	}
	if e := ctx.Err(); e != nil {
		return PSMuxTransportOffer{}, probeError(ctx, "capability-connect", "cancelled", 0, e)
	}
	conn, e := dial(ctx)
	if e != nil {
		return PSMuxTransportOffer{}, probeError(ctx, "capability-connect", "connect-failed", 0, e)
	}
	features, supported, e := probeV2Capability(ctx, conn, opts.Key)
	if e != nil {
		return PSMuxTransportOffer{}, e
	}
	if supported {
		return PSMuxTransportOffer{Protocol: PSMuxV2, Features: features}, nil
	}
	if e = ctx.Err(); e != nil {
		return PSMuxTransportOffer{}, probeError(ctx, "compact-connect", "cancelled", 0, e)
	}
	conn, e = dial(ctx)
	if e != nil {
		return PSMuxTransportOffer{}, probeError(ctx, "compact-connect", "connect-failed", 0, e)
	}
	compact, e := probeCompactView(ctx, conn, opts.Key)
	if e != nil {
		return PSMuxTransportOffer{}, probeError(ctx, "compact-probe", "probe-failed", 0, e)
	}
	if compact {
		return PSMuxTransportOffer{Protocol: PSMuxCompact}, nil
	}
	return PSMuxTransportOffer{Protocol: PSMuxLegacy}, nil
}
func probeV2Capability(ctx context.Context, conn net.Conn, key string) (wirev2.Features, bool, error) {
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	deadline := time.Now().Add(3 * time.Second)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	if e := conn.SetDeadline(deadline); e != nil {
		return 0, false, probeError(ctx, "capability-deadline", "deadline-failed", 0, e)
	}
	r := bufio.NewReaderSize(conn, wirev2.MaxCapabilityBytes)
	if _, e := fmt.Fprintf(conn, "AUTH %s\n", key); e != nil {
		return 0, false, probeError(ctx, "capability-auth-write", "write-failed", 0, e)
	}
	ack, e := probeLine(ctx, r, "capability-auth-read")
	if e != nil {
		return 0, false, e
	}
	if !bytes.Equal(ack, []byte("OK\n")) {
		return 0, false, probeError(ctx, "capability-auth-read", "authentication-failed", len(ack), nil)
	}
	if _, e := fmt.Fprintln(conn, wirev2.CapabilityQuery); e != nil {
		return 0, false, probeError(ctx, "capability-query-write", "write-failed", 0, e)
	}
	line, e := probeLine(ctx, r, "capability-reply-read")
	if e != nil {
		return 0, false, e
	}
	if e = ctx.Err(); e != nil {
		return 0, false, probeError(ctx, "capability-reply-read", "cancelled", len(line), e)
	}
	f, supported, e := wirev2.ParseCapability(line)
	if e != nil {
		var p *wirev2.Error
		reason := "invalid-reply"
		if errors.As(e, &p) {
			reason = p.Reason
		}
		return 0, false, wirev2.NewFailure("capability-reply-parse", reason, 0, uint32(len(line)), e)
	}
	return f, supported, nil
}
func probeLine(ctx context.Context, r *bufio.Reader, phase string) ([]byte, error) {
	line, e := r.ReadSlice('\n')
	if e != nil {
		reason := "read-failed"
		if errors.Is(e, bufio.ErrBufferFull) {
			reason = "line-limit"
		} else if errors.Is(e, io.EOF) {
			reason = "eof"
			if len(line) > 0 {
				reason = "incomplete-line"
			}
		}
		return nil, probeError(ctx, phase, reason, len(line), e)
	}
	if len(line) > wirev2.MaxCapabilityBytes {
		return nil, probeError(ctx, phase, "line-limit", len(line), nil)
	}
	return line, nil
}
func probeError(ctx context.Context, phase, reason string, read int, cause error) error {
	if e := ctx.Err(); e != nil {
		cause = e
		reason = "cancelled"
		if errors.Is(e, context.DeadlineExceeded) {
			reason = "context-deadline"
		}
		return wirev2.NewFailure(phase, reason, 0, uint32(read), cause)
	}
	var timeout net.Error
	if errors.As(cause, &timeout) && timeout.Timeout() {
		reason = "timeout"
	}
	return wirev2.NewFailure(phase, reason, 0, uint32(read), cause)
}
