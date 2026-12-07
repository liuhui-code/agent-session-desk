//go:build !windows

package terminal_test

import (
	"bufio"
	"context"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func (f writerFixture) stats(t *testing.T) map[string]uint64 {
	return f.structuralStats(t, "ASD-REPLY-WORK", "ASD-REPLY-UNSUPPORTED")
}
func (f writerFixture) memoryStats(t *testing.T) map[string]uint64 {
	return f.structuralStats(t, "ASD-MEMORY-WORK", "ASD-MEMORY-UNSUPPORTED")
}
func (f writerFixture) structuralStats(t *testing.T, command, fallback string) map[string]uint64 {
	t.Helper()
	ctx, stop := context.WithTimeout(context.Background(), time.Second)
	defer stop()
	c, err := f.dial(ctx)
	if err != nil {
		t.Fatal("owned structural query could not connect")
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(time.Second))
	// Fixed structural counters now include connection admission. Preserve a
	// finite observation bound; a terminal/data record still cannot enter here.
	r := bufio.NewReaderSize(c, 1024)
	if _, err = fmt.Fprintf(c, "AUTH %s\n", f.options.Key); err != nil {
		t.Fatal("owned auth write failed")
	}
	line, err := r.ReadSlice('\n')
	if err != nil || string(line) != "OK\n" {
		t.Fatal("owned auth unavailable")
	}
	if _, err = fmt.Fprintf(c, "%s ; display-message -p %s\n", command, fallback); err != nil {
		t.Fatal("owned query write failed")
	}
	line, err = r.ReadSlice('\n')
	if err != nil {
		t.Fatalf("owned bounded query incomplete (%d bytes): %v", len(line), err)
	}
	fields := strings.Fields(string(line))
	if len(fields) < 3 || fields[0] != command || fields[1] != "1" {
		t.Fatal("owned backend lacks bounded budget diagnostics")
	}
	values := map[string]uint64{}
	for _, field := range fields[2:] {
		key, value, ok := strings.Cut(field, "=")
		n, e := strconv.ParseUint(value, 10, 64)
		if !ok || e != nil {
			t.Fatal("invalid structural counter")
		}
		values[key] = n
	}
	return values
}

func TestWriterBackendViewCloseReleasesAdmissionWithoutNewRun(t *testing.T) {
	f := ownedWriterFixture(t)
	// The structural query itself owns an Allowance. Compare the same query
	// before/after views instead of treating its own paid descriptor as a leak.
	baseline := f.memoryStats(t)["transport-bytes"]
	ctx, stop := context.WithTimeout(context.Background(), 10*time.Second)
	defer stop()
	var clients []*terminal.PSMux
	defer func() {
		for _, c := range clients {
			c.Close()
		}
	}()
	for i := 0; i < 4; i++ {
		// Mix original PERSISTENT and negotiated compact views in one budget.
		var c *terminal.PSMux
		var err error
		if i%2 == 0 {
			c, err = terminal.DialPSMux(ctx, f.dial, f.options)
		} else {
			conn, e := f.dial(ctx)
			err = e
			if err == nil {
				c, err = terminal.OpenPSMux(ctx, conn, f.options)
			}
		}
		if err != nil {
			t.Fatal(err)
		}
		clients = append(clients, c)
	}
	if s := f.stats(t); s["views"] != 4 || s["view-limit"] != 4 {
		t.Fatal("mixed view admission not shared", s)
	}
	if memory := f.memoryStats(t); memory["transport-bytes"] == 0 || memory["transport-high"] > memory["transport-limit"] {
		t.Fatal("shared view storage not accounted", memory)
	}
	clients[0].Close()
	until := time.Now().Add(2 * time.Second)
	for f.stats(t)["views"] != 3 {
		if time.Now().After(until) {
			t.Fatal("closed view retained admission")
		}
		time.Sleep(10 * time.Millisecond)
	}
	newClient, err := terminal.DialPSMux(ctx, f.dial, f.options)
	if err != nil {
		t.Fatal("released view slot unusable", err)
	}
	clients = append(clients, newClient)
	if s := f.stats(t); s["views"] != 4 || s["views-high"] != 4 {
		t.Fatal("view counter crossed bound", s)
	}
	for _, c := range clients {
		c.Close()
	}
	until = time.Now().Add(2 * time.Second)
	for f.stats(t)["views"] != 0 {
		if time.Now().After(until) {
			t.Fatal("closed views did not release")
		}
		time.Sleep(10 * time.Millisecond)
	}
	until = time.Now().Add(2 * time.Second)
	for {
		memory := f.memoryStats(t)
		if memory["transport-bytes"] == baseline {
			break
		}
		if time.Now().After(until) {
			t.Fatal("closed views retained leased screen or row data", memory)
		}
		time.Sleep(10 * time.Millisecond)
	}
	if got := strings.TrimSpace(string(f.command("list-panes", "-t", f.options.Session, "-F", "#{pane_id}"))); got != "%"+strconv.Itoa(f.options.Pane) {
		t.Fatal("closing views replaced original pane")
	}
}
