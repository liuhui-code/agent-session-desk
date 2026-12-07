package terminal

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"
)

const viewCapability = "ASD-VIEW-CAPABILITIES ; display-message -p ASD-VIEW-UNSUPPORTED"
const compactCapability = "ASD-VIEW-CAPABILITIES 1 compact-v1 2097152"
const compactAck = "ASD-VIEW compact-v1 2097152"

// DialPSMux probes without attaching or resizing, then opens exactly one view
// on the original validated endpoint. No terminal input is replayed on failure.
func DialPSMux(ctx context.Context, dial func(context.Context) (net.Conn, error), opts PSMuxOptions) (*PSMux, error) {
	if !validPSMuxOptions(opts) {
		return nil, errors.New("invalid persistent terminal options")
	}
	conn, err := dial(ctx)
	if err != nil {
		return nil, errors.New("could not connect to product terminal endpoint")
	}
	compact, err := probeCompactView(ctx, conn, opts.Key)
	if err != nil {
		return nil, err
	}
	if err = ctx.Err(); err != nil {
		return nil, err
	}
	conn, err = dial(ctx)
	if err != nil {
		return nil, errors.New("could not connect to product terminal endpoint")
	}
	opts.compact = compact
	return OpenPSMux(ctx, conn, opts)
}

func validPSMuxOptions(opts PSMuxOptions) bool {
	return validSize(opts.Width, opts.Height) && opts.Pane >= 0 && opts.Session != "" && !strings.ContainsAny(opts.Key, "\r\n") && opts.Key != ""
}

func probeCompactView(ctx context.Context, conn net.Conn, key string) (bool, error) {
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	deadline := time.Now().Add(3 * time.Second)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	_ = conn.SetDeadline(deadline)
	scan := bufio.NewScanner(conn)
	scan.Buffer(make([]byte, 256), 256)
	scan.Split(scanStreamLine)
	if _, err := fmt.Fprintf(conn, "AUTH %s\n", key); err != nil {
		return false, errors.New("terminal capability authentication write failed")
	}
	if !scan.Scan() || scan.Text() != "OK" {
		return false, errors.New("terminal capability authentication failed")
	}
	if _, err := fmt.Fprintln(conn, viewCapability); err != nil {
		return false, errors.New("terminal capability query write failed")
	}
	if !scan.Scan() {
		if ctx.Err() != nil {
			return false, ctx.Err()
		}
		return false, errors.New("terminal capability reply incomplete or unavailable")
	}
	switch scan.Text() {
	case compactCapability:
		return true, nil
	case "ERROR: unknown command: ASD-VIEW-CAPABILITIES":
		return false, nil
	default:
		return false, errors.New("invalid terminal view capability reply")
	}
}

// The producer rejects before writing an oversized compact snapshot. Only this
// fixed complete record is accepted; arbitrary server text never enters errors.
func producerViewError(line []byte) error {
	switch string(line) {
	case "ASD-VIEW-ERROR resource-limit":
		return errors.New("terminal backend resource budget exhausted; Run state is unknown")
	case "ASD-VIEW-ERROR reply-timeout":
		return errors.New("terminal reply wait expired; Run state is unknown")
	case "ASD-VIEW-ERROR reply-ended":
		return errors.New("terminal reply producer ended; Run state is unknown")
	case "ASD-VIEW-ERROR input-write-failed":
		return errors.New("terminal input write failed; result is uncertain, do not replay automatically")
	case "ASD-VIEW-ERROR input-queue-limit":
		return errors.New("terminal input queue budget exhausted; result is uncertain, do not replay automatically")
	case "ASD-VIEW-ERROR input-queue-timeout":
		return errors.New("terminal input queue wait expired; result is uncertain, do not replay automatically")
	case "ASD-VIEW-ERROR input-target-changed":
		return errors.New("terminal input target changed; input permission revoked")
	}
	fields := strings.Fields(string(line))
	if len(fields) != 4 || fields[0] != "ASD-VIEW-ERROR" || fields[1] != "frame-limit" || fields[3] != "2097152" {
		return errors.New("invalid terminal view error record")
	}
	n, err := strconv.ParseUint(fields[2], 10, 64)
	if err != nil || n <= MaxFrameBytes {
		return errors.New("invalid terminal view error record")
	}
	return fmt.Errorf("terminal producer rejected %d-byte snapshot above %d-byte stream limit; Run state is unknown", n, MaxFrameBytes)
}

// DialPSMuxV1Offer opens an already-discovered v1 representation once, on the
// same validated endpoint. The new socket still authenticates and checks the
// first frame identity; a capability offer grants no input authority.
func DialPSMuxV1Offer(ctx context.Context, dial func(context.Context) (net.Conn, error), opts PSMuxOptions, offer PSMuxTransportOffer) (*PSMux, error) {
	if !validPSMuxOptions(opts) || offer.Features != 0 || (offer.Protocol != PSMuxLegacy && offer.Protocol != PSMuxCompact) {
		return nil, errors.New("invalid negotiated v1 terminal offer")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	conn, err := dial(ctx)
	if err != nil {
		return nil, errors.New("could not connect to product terminal endpoint")
	}
	opts.compact = offer.Protocol == PSMuxCompact
	return OpenPSMux(ctx, conn, opts)
}
