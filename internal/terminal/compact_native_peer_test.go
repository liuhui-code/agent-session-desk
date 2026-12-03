//go:build !windows

package terminal_test

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"reflect"
	"strings"
	"testing"
	"time"
)

type legacyNativePeer struct {
	net.Conn
	r *bufio.Reader
}

func openLegacyNativePeer(t *testing.T, port, key string) *legacyNativePeer {
	t.Helper()
	conn, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strings.TrimSpace(port)), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	p := &legacyNativePeer{conn, bufio.NewReader(conn)}
	conn.SetDeadline(time.Now().Add(5 * time.Second))
	fmt.Fprintf(conn, "AUTH %s\n", strings.TrimSpace(key))
	line, err := p.r.ReadString('\n')
	if err != nil || line != "OK\n" {
		t.Fatal("legacy authentication failed")
	}
	fmt.Fprint(conn, "PERSISTENT\nclient-attach\nclient-size 191 69\ndump-state\n")
	return p
}
func (p *legacyNativePeer) frame(t *testing.T, match func(map[string]json.RawMessage) bool) (map[string]json.RawMessage, int) {
	t.Helper()
	p.SetReadDeadline(time.Now().Add(5 * time.Second))
	for {
		// Diagnostic peer alone accepts old native frames up to 32 MiB. Product
		// legacy/compact clients retain their unchanged 2 MiB scanner bound.
		var data []byte
		for {
			part, err := p.r.ReadSlice('\n')
			data = append(data, part...)
			if len(data) > 32<<20 {
				t.Fatal("legacy diagnostic bound")
			}
			if err == bufio.ErrBufferFull {
				continue
			}
			if err != nil {
				t.Fatal("legacy record incomplete", err)
			}
			break
		}
		if strings.TrimSpace(string(data)) == "NC" {
			continue
		}
		var root struct {
			View   string                     `json:"asd_view"`
			Layout map[string]json.RawMessage `json:"layout"`
		}
		if json.Unmarshal(data, &root) != nil || root.View != "" {
			t.Fatal("legacy representation changed")
		}
		if match(root.Layout) {
			return root.Layout, len(data)
		}
	}
}
func assertLayoutSemantics(t *testing.T, a, b map[string]json.RawMessage) {
	t.Helper()
	for _, key := range []string{"id", "rows", "cols", "rows_v2", "copy_mode", "sel_start_row", "sel_start_col", "sel_end_row", "sel_end_col", "sel_mode", "copy_cursor_row", "copy_cursor_col", "copy_hl", "cursor_row", "cursor_col", "hide_cursor", "cursor_shape", "scroll_offset", "view_offset"} {
		var x, y any
		json.Unmarshal(a[key], &x)
		json.Unmarshal(b[key], &y)
		if !reflect.DeepEqual(x, y) {
			t.Fatal("mixed representation mismatch", key)
		}
	}
}
