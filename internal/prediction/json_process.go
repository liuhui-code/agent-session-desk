package prediction

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os/exec"
	"time"
)

// runJSONChild holds the direct process slot until the child exits or is
// reaped. Closing stdin gives the adapter time to retire its own processes.
func runJSONChild(ctx context.Context, cmd *exec.Cmd, maxFrame int, exchange func(*acpStream) error) error {
	cmd.WaitDelay = acpShutdown
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	defer in.Close()
	cmd.Cancel = in.Close
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	defer out.Close()
	if err := cmd.Start(); err != nil {
		return err
	}
	stop := context.AfterFunc(ctx, func() { _ = in.Close(); _ = out.Close() })
	defer stop()

	stream := acpStream{write: json.NewEncoder(in), read: bufio.NewScanner(out), closeRead: out.Close}
	stream.read.Buffer(make([]byte, 4096), maxFrame)
	exchangeErr := exchange(&stream)
	_ = in.Close()
	kill := time.AfterFunc(acpShutdown, func() {
		_ = out.Close()
		_ = cmd.Process.Kill()
	})
	// Stdout can still carry shutdown notifications after the last reply.
	_, _ = io.Copy(io.Discard, out)
	waitErr := cmd.Wait()
	kill.Stop()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if exchangeErr != nil {
		return exchangeErr
	}
	if waitErr != nil {
		return errors.New("prediction subprocess exited unsuccessfully")
	}
	return nil
}
