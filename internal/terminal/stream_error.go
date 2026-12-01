package terminal

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"net"
	"syscall"
)

var errIncompleteFrame = errors.New("terminal record missing LF")

// ScanLines normally accepts a final unterminated token. The persistent wire
// protocol requires LF, so EOF must not turn a partial record into authority.
func scanStreamLine(data []byte, atEOF bool) (int, []byte, error) {
	if atEOF && len(data) > 0 && bytes.IndexByte(data, '\n') < 0 {
		return 0, nil, errIncompleteFrame
	}
	return bufio.ScanLines(data, atEOF)
}

// Keep transport failures distinct without exposing endpoints, keys or frame
// contents. Stream failure never establishes that the original Run exited.
func streamReadError(err error) error {
	if errors.Is(err, bufio.ErrTooLong) {
		return fmt.Errorf("terminal frame exceeds %d-byte stream limit; Run state is unknown", MaxFrameBytes)
	}
	if errors.Is(err, errIncompleteFrame) {
		return errors.New("terminal stream ended mid-frame; Run state is unknown")
	}
	if err == nil {
		return errors.New("terminal stream ended (EOF); Run state is unknown")
	}
	var timeout net.Error
	if errors.As(err, &timeout) && timeout.Timeout() {
		return errors.New("terminal stream read timed out; Run state is unknown")
	}
	if errors.Is(err, net.ErrClosed) {
		return errors.New("terminal stream closed; Run state is unknown")
	}
	var code syscall.Errno
	if errors.As(err, &code) {
		return fmt.Errorf("terminal stream read failed (os error %d); Run state is unknown", uint64(code))
	}
	return errors.New("terminal stream read failed; Run state is unknown")
}
