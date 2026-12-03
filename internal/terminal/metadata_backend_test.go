//go:build !windows

package terminal_test

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func TestWriterBackendMetadataBaselineDoesNotGiveANewSubscriberNC(t *testing.T) {
	f := ownedWriterFixture(t)
	ctx, stop := context.WithTimeout(context.Background(), 10*time.Second)
	defer stop()
	open := func() (net.Conn, *bufio.Scanner) {
		t.Helper()
		c, e := f.dial(ctx)
		if e != nil {
			t.Fatal("owned metadata peer unavailable")
		}
		t.Cleanup(func() { c.Close() })
		c.SetDeadline(time.Now().Add(3 * time.Second))
		s := bufio.NewScanner(c)
		s.Buffer(make([]byte, 4096), terminal.MaxFrameBytes)
		fmt.Fprintf(c, "AUTH %s\n", f.options.Key)
		if !s.Scan() || s.Text() != "OK" {
			t.Fatal("owned metadata authentication failed")
		}
		fmt.Fprintln(c, "PERSISTENT ASD-VIEW-1")
		if !s.Scan() || s.Text() != "ASD-VIEW compact-v1 2097152" {
			t.Fatal("owned metadata negotiation failed")
		}
		return c, s
	}
	a, scan := open()
	fmt.Fprintln(a, "dump-state")
	if !scan.Scan() || !strings.HasPrefix(scan.Text(), "{") {
		t.Fatal("first observer did not receive full frame")
	}
	// Do not client-attach, resize, or change the shell between observers. They
	// would mark metadata dirty and hide a broken first-frame NC fast path.
	unchanged := false
	for attempts := 0; attempts < 16; attempts++ {
		fmt.Fprintln(a, "dump-state")
		if !scan.Scan() {
			t.Fatal("owned no-change response unavailable")
		}
		if scan.Text() == "NC" {
			unchanged = true
			break
		}
	}
	if !unchanged {
		t.Fatal("fixture did not establish a source no-change baseline")
	}
	b, next := open()
	fmt.Fprintln(b, "dump-state")
	if !next.Scan() || !strings.HasPrefix(next.Text(), "{") {
		t.Fatal("new subscriber received NC without a full baseline")
	}
	var frame struct {
		Session string `json:"session_name"`
		Layout  struct {
			ID         int `json:"id"`
			Rows, Cols int
		} `json:"layout"`
	}
	if e := json.Unmarshal(next.Bytes(), &frame); e != nil {
		t.Fatal("new full baseline not valid JSON")
	}
	if frame.Session != f.options.Session || frame.Layout.ID != f.options.Pane || frame.Layout.Rows <= 0 || frame.Layout.Cols <= 0 {
		t.Fatal("new full baseline lost original scope")
	}
	t.Log("unchanged source proved by NC; new un-attached observer still receives full original pane baseline")
}
