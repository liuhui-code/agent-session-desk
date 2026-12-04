//go:build !windows

package terminal_test

import (
	"bufio"
	"context"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

// Authenticated diagnostic header supplies expected runtime scope separately
// from terminal JSON. This bridge is not an input-authorizing v2 binding.
func producerProbeMessage(t *testing.T, f writerFixture, pane, version int) (wirev2.Message, wirev2.ViewScope) {
	t.Helper()
	ctx, stop := context.WithTimeout(context.Background(), 5*time.Second)
	defer stop()
	c, err := f.dial(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(5 * time.Second))
	if _, err = fmt.Fprintf(c, "AUTH %s\nASD-TRANSPORT-SNAPSHOT-PROBE %d %d\n", f.options.Key, version, pane); err != nil {
		t.Fatal(err)
	}
	r := bufio.NewReader(c)
	if ack, err := r.ReadString('\n'); err != nil || ack != "OK\n" {
		t.Fatal("probe authentication failed")
	}
	// Fixed bounded header: never use unbounded ReadString for untrusted IDs.
	var header strings.Builder
	for header.Len() < 160 {
		b, e := r.ReadByte()
		if e != nil {
			t.Fatal("probe header incomplete")
		}
		header.WriteByte(b)
		if b == '\n' {
			break
		}
	}
	line := header.String()
	scope := wirev2.ViewScope{Session: f.options.Session, PaneID: uint64(pane)}
	if version == 1 {
		if line != "ASD-TRANSPORT-SNAPSHOT-PROBE 1\n" {
			t.Fatal("fixture probe header refused or invalid")
		}
		for i := range scope.Binding {
			scope.Binding[i], scope.BackendEpoch[i], scope.PaneEpoch[i] = 1, 2, 3
		}
	} else {
		const prefix = "ASD-TRANSPORT-SNAPSHOT-PROBE 2 "
		if !strings.HasPrefix(line, prefix) || !strings.HasSuffix(line, "\n") {
			t.Fatal("native identity header refused or invalid")
		}
		fields := strings.Split(strings.TrimSuffix(strings.TrimPrefix(line, prefix), "\n"), " ")
		if len(fields) != 3 {
			t.Fatal("native identity header field count")
		}
		for i, id := range []*[16]byte{&scope.Binding, &scope.BackendEpoch, &scope.PaneEpoch} {
			data, err := hex.DecodeString(fields[i])
			if err != nil || len(data) != 16 || fields[i] != strings.ToLower(fields[i]) {
				t.Fatal("noncanonical native identity")
			}
			copy(id[:], data)
			if *id == [16]byte{} {
				t.Fatal("zero native identity")
			}
		}
	}
	var decoder wirev2.Decoder
	m, err := decoder.Next(r)
	if err != nil {
		t.Fatal(err)
	}
	if m.Kind != wirev2.View || m.ID != 1 {
		t.Fatal("probe did not send one view")
	}
	if _, err = decoder.Next(r); err != io.EOF {
		t.Fatal("probe did not terminate after complete view", err)
	}
	return m, scope
}

func TestProducerNativeRuntimeEpochsFollowOriginalWriterNotView(t *testing.T) {
	binary := os.Getenv("ASD_V2_PRODUCER_BACKEND")
	if binary == "" {
		t.Skip("set ASD_V2_PRODUCER_BACKEND to isolated candidate")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	f := ownedWriterFixtureEnv(t, []string{"ASD_TRANSPORT_PROBE=1"})
	ctx, stop := context.WithTimeout(context.Background(), 20*time.Second)
	defer stop()
	live, err := terminal.DialPSMux(ctx, f.dial, f.options)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if live != nil {
			live.Close()
		}
	}()
	read := func() (wirev2.Message, wirev2.ViewScope) {
		m, scope := producerProbeMessage(t, f, f.options.Pane, 2)
		budget := new(wirev2.ViewBudget)
		v, e := wirev2.DecodeView(m.Data, scope, budget)
		if e != nil {
			t.Fatal("native scope disagrees with producer", e)
		}
		v.Release()
		if budget.Used() != 0 {
			t.Fatal("native scope probe leaked view lease")
		}
		return m, scope
	}
	_, first := read()
	_, second := read()
	if first.Binding == second.Binding || first.BackendEpoch != second.BackendEpoch || first.PaneEpoch != second.PaneEpoch {
		t.Fatal("view rebind changed native process lifetime or reused binding")
	}
	if err = live.BeginCopyDrag(ctx, 0, 0, 4, 0); err != nil {
		t.Fatal(err)
	}
	if err = live.Resize(ctx, 191, 69); err != nil {
		t.Fatal(err)
	}
	_, copyScope := read()
	if copyScope.PaneEpoch != first.PaneEpoch {
		t.Fatal("copy or resize replaced native lifetime")
	}
	if err = live.SendKey(ctx, "Escape"); err != nil {
		t.Fatal(err)
	}
	live.Close()
	live = nil
	// Pane numbers are only unique within a backend. Qualify the session;
	// the portable fixture does not rely on CLI global-recency discovery.
	// Fixed upstream's string-command respawn uses its Windows shell finder
	// even on Unix. Exercise real writer replacement through its supported
	// empty -> configured default-shell path, without patching that launcher.
	f.command("set-option", "-g", "-t", f.options.Session, "default-shell", "/bin/sh")
	target := fmt.Sprintf("%s:.%%%d", f.options.Session, f.options.Pane)
	f.command("respawn-pane", "-k", "-E", "-t", target)
	if output, err := f.attempt("respawn-pane", "-k", "-t", target); err != nil {
		t.Fatalf("owned respawn refused: missing_session=%t missing_pane=%t launch_failure=%t bytes=%d", strings.Contains(string(output), "no server running"), strings.Contains(string(output), "can't find pane"), strings.Contains(string(output), "respawn pane failed"), len(output))
	}
	m, replaced := read()
	if replaced.PaneEpoch == first.PaneEpoch || replaced.BackendEpoch != first.BackendEpoch {
		t.Fatal("same numeric pane reused old native lifetime")
	}
	stale := replaced
	stale.PaneEpoch = first.PaneEpoch
	budget := new(wirev2.ViewBudget)
	if v, e := wirev2.DecodeView(m.Data, stale, budget); e == nil {
		v.Release()
		t.Fatal("old native lifetime accepted replacement screen")
	}
	if budget.Used() != 0 {
		t.Fatal("stale scope retained memory")
	}
	other := ownedWriterFixtureEnv(t, []string{"ASD_TRANSPORT_PROBE=1"})
	_, otherScope := producerProbeMessage(t, other, other.options.Pane, 2)
	if otherScope.BackendEpoch == first.BackendEpoch {
		t.Fatal("new backend process reused instance identity")
	}
	t.Log("authenticated runtime scope: per-connection binding, stable native writer through copy/resize, replaced pane and backend epochs rejected; no input permission from probe")
}
