//go:build !windows

package terminal_test

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

func TestWriterBackendLegacyRefusalKeepsCompactPeerAndOriginalShell(t *testing.T) {
	f := ownedWriterFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	options := f.options
	options.Width, options.Height = 500, 200
	live, err := terminal.DialPSMux(ctx, f.dial, options)
	if err != nil {
		t.Fatal(err)
	}
	defer live.Close()
	identity := func(marker string) string {
		t.Helper()
		for {
			frame, e := live.Next(ctx)
			if e != nil {
				t.Fatal("owned compact identity unavailable", e)
			}
			for _, row := range frame.Rows {
				var line strings.Builder
				for _, run := range row.Runs {
					line.WriteString(run.Text)
				}
				text := strings.TrimSpace(line.String())
				if !strings.HasPrefix(text, marker) {
					continue
				}
				pid, token, ok := strings.Cut(strings.TrimPrefix(text, marker), ":")
				n, parseErr := strconv.Atoi(pid)
				if !ok || parseErr != nil || n <= 0 || token != "owned_slot" {
					t.Fatal("owned compact identity invalid")
				}
				return pid
			}
		}
	}
	send := func(command string) {
		t.Helper()
		if err := live.SendText(ctx, command); err != nil {
			t.Fatal(err)
		}
		if err := live.SendKey(ctx, "Enter"); err != nil {
			t.Fatal(err)
		}
	}
	send("ASD_SLOT_OWNER=owned_slot; printf '\\033[2J\\033[HSLOT_BEFORE:%s:%s\\n' \"$$\" \"$ASD_SLOT_OWNER\"")
	pid := identity("SLOT_BEFORE:")

	raw, err := f.dial(ctx)
	if err != nil {
		t.Fatal("owned legacy peer unavailable")
	}
	defer raw.Close()
	if err = raw.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	scan := writerRecordScanner(raw)
	fmt.Fprintf(raw, "AUTH %s\n", options.Key)
	if !scan.Scan() || scan.Text() != "OK" {
		t.Fatal("owned legacy auth failed")
	}
	// Do not attach or resize the second observer: both representations must
	// observe the same 500x200 pane owned by the accepted compact connection.
	fmt.Fprintln(raw, "PERSISTENT\ndump-state")
	if !scan.Scan() || !strings.HasPrefix(scan.Text(), "{") {
		t.Fatal("owned legacy first baseline missing")
	}
	// A uniform 500x200 copy page has small rows_v2, while its obsolete per-cell
	// content exceeds the fixed producer allowance. Only legacy is refused.
	f.command("copy-mode", "-t", options.Session)
	for {
		frame, e := live.Next(ctx)
		if e != nil {
			t.Fatal("legacy refusal disconnected healthy compact peer", e)
		}
		if frame.CopyMode && frame.Width == 500 && frame.Height == 200 {
			break
		}
	}
	refusals := 0
	for scan.Scan() {
		if scan.Text() == "ASD-VIEW-ERROR resource-limit" {
			refusals++
		} else if refusals != 0 {
			t.Fatal("legacy peer received a post-terminal record")
		}
	}
	if scan.Err() != nil || refusals != 1 {
		t.Fatalf("legacy producer refusal must close only that peer: refusals=%d read_failed=%t", refusals, scan.Err() != nil)
	}
	if err = live.SendKey(ctx, "Escape"); err != nil {
		t.Fatal("healthy compact peer could not leave copy mode", err)
	}
	for {
		frame, e := live.Next(ctx)
		if e != nil {
			t.Fatal(e)
		}
		if !frame.CopyMode {
			break
		}
	}
	send("printf '\\033[2J\\033[HSLOT_AFTER:%s:%s\\n' \"$$\" \"$ASD_SLOT_OWNER\"")
	if identity("SLOT_AFTER:") != pid {
		t.Fatal("legacy refusal replaced original shell")
	}
	t.Log("500x200 legacy refusal: one complete error and EOF; compact copy/exit/fresh input and original shell PID retained")
}

func writerRecordScanner(reader io.Reader) *bufio.Scanner {
	scan := bufio.NewScanner(reader)
	scan.Buffer(make([]byte, 4096), terminal.MaxFrameBytes)
	// Scanner's default ScanLines accepts a final token without LF. This raw
	// observer must prove the writer sent the whole record before it closed.
	scan.Split(func(data []byte, atEOF bool) (int, []byte, error) {
		if n := bytes.IndexByte(data, '\n'); n >= 0 {
			return n + 1, data[:n], nil
		}
		if atEOF && len(data) != 0 {
			return 0, nil, io.ErrUnexpectedEOF
		}
		return 0, nil, nil
	})
	return scan
}

func TestWriterRawObserverDoesNotAcceptAnUnterminatedRefusal(t *testing.T) {
	scan := writerRecordScanner(strings.NewReader("ASD-VIEW-ERROR resource-limit"))
	if scan.Scan() || scan.Err() != io.ErrUnexpectedEOF {
		t.Fatal("raw probe would count an unterminated terminal refusal as complete")
	}
	scan = writerRecordScanner(strings.NewReader("ASD-VIEW-ERROR resource-limit\n"))
	if !scan.Scan() || scan.Text() != "ASD-VIEW-ERROR resource-limit" || scan.Scan() || scan.Err() != nil {
		t.Fatal("raw probe rejected a complete refusal and clean EOF")
	}
}
