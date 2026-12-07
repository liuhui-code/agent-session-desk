//go:build !windows

package terminal_test

import (
	"context"
	"io"
	"net"
	"os"
	"testing"
	"time"
)

func TestUnauthenticatedReadersHaveBoundedAdmissionAndDoNotStopOriginalV2(t *testing.T) {
	binary := os.Getenv("ASD_CONTROL_RECORDS_BACKEND")
	if binary == "" {
		t.Skip("explicit fixed native runtime required")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	f := ownedWriterFixture(t)
	core, frame := openLineCore(t, f)
	defer core.Close()
	ackFirst(t, core, frame)
	frame.Release()
	before := f.memoryStats(t)
	var sockets []net.Conn
	t.Cleanup(func() {
		for _, c := range sockets {
			c.Close()
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	for range 16 {
		c, err := f.dial(ctx)
		if err != nil {
			t.Fatal("owned pressure connection failed")
		}
		sockets = append(sockets, c)
	}
	// Existing connections remain in AUTH, no requests or bodies are supplied.
	// Refused accepts close immediately. Every observation is bounded.
	refused := 0
	for _, c := range sockets {
		c.SetReadDeadline(time.Now().Add(20 * time.Millisecond))
		var one [1]byte
		_, err := c.Read(one[:])
		if err == io.EOF {
			refused++
		} else if e, ok := err.(net.Error); !ok || !e.Timeout() {
			t.Fatal("unexpected admission observation")
		}
	}
	if refused == 0 {
		t.Fatal("unpaid reader pressure was not established")
	}
	var largest time.Duration
	for n := range 200 {
		at := time.Now()
		probe, stop := context.WithTimeout(ctx, 250*time.Millisecond)
		err := core.Probe(probe, uint64(n+1))
		stop()
		if err != nil {
			t.Fatal("original v2 stopped under AUTH pressure", n, err)
		}
		if elapsed := time.Since(at); elapsed > largest {
			largest = elapsed
		}
	}
	for _, c := range sockets {
		c.Close()
	}
	// EOF wakes the original readers. The next accept reaps native joins.
	time.Sleep(30 * time.Millisecond)
	after := f.memoryStats(t)
	if after["connection-refused"] <= before["connection-refused"] || after["connection-readers"] > 12 {
		t.Fatal("admission owner bounds not observed")
	}
	if after["transport-high"] > 32*1024*1024 || after["transport-bytes"] > before["transport-bytes"]+65536 {
		t.Fatal("paid readers did not retire to the same bounded baseline")
	}
	t.Logf("16 raw peers, refused=%d, 200 original-v2 probes, max=%dus, shared high=%d bytes", refused, largest.Microseconds(), after["transport-high"])
}
