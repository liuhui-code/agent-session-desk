//go:build !windows

package terminal_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestV2CopyStateWaitsForPriorOriginalNativeWrite(t *testing.T) {
	binary := os.Getenv("ASD_V2_COPY_DELAY_BACKEND")
	if binary == "" {
		t.Skip("set ASD_V2_COPY_DELAY_BACKEND to isolated 1500ms native write fixture")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	marker := filepath.Join(t.TempDir(), "native-entered")
	f := ownedWriterFixtureEnv(t, []string{"ASD_TEST_NATIVE_WRITE_ENTERED=" + marker})
	endpointShellMarker(t, f, `ASD_COPY_ORDER_PID=$$; printf '\033[2J\033[HCOPY_ORDER_SHELL\n'`, "COPY_ORDER_SHELL")
	modeReader(t, f, `    got=sys.stdin.buffer.read(1)
    print("COPY_PREFIX_Z" if got==b"Z" else "COPY_PREFIX_BAD",flush=True)`)
	c, initial := copyStateClient(t, f)
	input := make(chan modeInputAnswer, 1)
	go func() { r, e := c.SubmitText(context.Background(), "Z"); input <- modeInputAnswer{r, e} }()
	until := time.Now().Add(time.Second)
	for {
		if _, e := os.Stat(marker); e == nil {
			break
		}
		if time.Now().After(until) {
			t.Fatal("native prefix not entered")
		}
		time.Sleep(time.Millisecond)
	}
	state := make(chan struct {
		r terminal.CopyStateResult
		e error
	}, 1)
	go func() {
		r, e := c.CopyStateCommand(context.Background(), wirev2.CopyCommand{Action: wirev2.CopyEnter})
		state <- struct {
			r terminal.CopyStateResult
			e error
		}{r, e}
	}()
	probe, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	e := c.Probe(probe, 588)
	cancel()
	if e != nil {
		t.Fatal("copy prefix wait blocked control", e)
	}
	select {
	case early := <-state:
		t.Fatal("copy receipt overtook prefix", early.e)
	case <-time.After(250 * time.Millisecond):
	}
	nativeMode := strings.TrimSpace(string(f.command("display-message", "-p", "-t", f.options.Session, "#{pane_in_mode}")))
	if _, e := os.Stat(marker + ".done"); e == nil {
		t.Fatal("probe crossed original write completion")
	}
	if nativeMode != "0" {
		t.Fatal("copy state changed before original native prefix completed")
	}
	written := <-input
	if written.err != nil || written.result.State != terminal.InputWritten {
		t.Fatal("native prefix not completed", written.err)
	}
	applied := <-state
	if applied.e != nil || applied.r.State != terminal.CommandApplied {
		t.Fatal("copy enter did not progress", applied.e)
	}
	copyView, e := c.Checkpoint(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	defer copyView.Release()
	if copyView.Header().Scope != initial.Header().Scope || !copyView.Header().CopyMode {
		t.Fatal("copy binding lost")
	}
	ackInputClient(t, c, copyView)
	live := copyCommandView(t, c, copyView.Header(), wirev2.CopyCommand{Action: wirev2.CopyExit})
	live.Release()
	waitPublicMarker(t, f, "COPY_PREFIX_Z")
	c.Close()
	endpointShellMarker(t, f, `test "$$" = "$ASD_COPY_ORDER_PID" && printf '\033[HCOPY_PREFIX_ORIGINAL\n'`, "COPY_PREFIX_ORIGINAL")
}
