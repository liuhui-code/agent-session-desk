//go:build !windows

package terminal_test

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func TestWriterBackendReadBurstIsBoundedAndOtherClientSurvives(t *testing.T) {
	f := ownedWriterFixture(t)
	ctx, stop := context.WithTimeout(context.Background(), 10*time.Second)
	defer stop()
	fast, err := terminal.DialPSMux(ctx, f.dial, f.options)
	if err != nil {
		t.Fatal(err)
	}
	defer fast.Close()
	c, err := f.dial(ctx)
	if err != nil {
		t.Fatal("owned burst peer could not connect")
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(3 * time.Second))
	if tcp, ok := c.(*net.TCPConn); ok {
		if err := tcp.SetReadBuffer(1024); err != nil {
			t.Fatal("owned slow reader setup failed")
		}
	}
	scan := bufio.NewScanner(c)
	scan.Buffer(make([]byte, 4096), terminal.MaxFrameBytes)
	fmt.Fprintf(c, "AUTH %s\n", f.options.Key)
	if !scan.Scan() || scan.Text() != "OK" {
		t.Fatal("burst peer auth failed")
	}
	fmt.Fprintln(c, "PERSISTENT ASD-VIEW-1")
	if !scan.Scan() || scan.Text() != "ASD-VIEW compact-v1 2097152" {
		t.Fatal("burst peer negotiation failed")
	}
	fmt.Fprintln(c, "client-attach\nclient-size 120 32\ndump-state")
	ready := false
	for scan.Scan() {
		if strings.HasPrefix(scan.Text(), "{") {
			ready = true
			break
		}
	}
	if !ready {
		t.Fatal("burst peer initial view failed")
	}
	// Finite read-only burst; no terminal input is queued on this connection.
	// Do not replay a partial write when the backend rejects this consumer.
	c.SetWriteDeadline(time.Now().Add(2 * time.Second))
	const requests = 16_384
	written, writeErr := fmt.Fprint(c, strings.Repeat("dump-state\n", requests))
	c.SetReadDeadline(time.Now().Add(3 * time.Second))
	var wireBytes uint64
	records, refused := 0, false
	for scan.Scan() {
		records++
		wireBytes += uint64(len(scan.Bytes()) + 1)
		if wireBytes > 64*1024*1024 {
			t.Fatal("read burst exceeded structural observation budget")
		}
		if scan.Text() == "ASD-VIEW-ERROR resource-limit" {
			refused = true
			break
		}
		if records >= requests {
			break
		}
	}
	if scan.Err() != nil && !refused {
		t.Fatalf("burst observer ended with %T; structural work=%v", scan.Err(), f.stats(t))
	}
	if !refused && (writeErr != nil || written != requests*len("dump-state\n") || records < requests) {
		t.Fatal("finite healthy burst did not complete")
	}
	c.Close()
	until := time.Now().Add(time.Second)
	for {
		s := f.stats(t)
		if refused && s["pending-refused"] == 0 {
			t.Fatal("unattributed refusal", s)
		}
		if s["pending-high"] > 64 || s["pending-limit"] != 64 {
			t.Fatal("pending count crossed budget", s)
		}
		if s["pending"] == 0 {
			break
		}
		if time.Now().After(until) {
			t.Fatal("rejected consumer retained pending work", s)
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err = fast.SendText(ctx, "printf '\\033[HWRITER_PEER_OK\\n'"); err == nil {
		err = fast.SendKey(ctx, "Enter")
	}
	if err != nil {
		t.Fatal("other client lost input", err)
	}
	for {
		frame, e := fast.Next(ctx)
		if e != nil {
			t.Fatal(e)
		}
		if writerRowStarts(frame, "WRITER_PEER_OK") {
			break
		}
	}
	t.Logf("finite queries<=%d receive_buffer_requested=1024 refused=%t observed_wire_bytes=%d; peer/shell interactive", requests, refused, wireBytes)
}
