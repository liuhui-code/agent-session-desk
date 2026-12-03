package wirev2_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func jsonRustPeer(t *testing.T, data []byte, args ...string) ([]byte, error) {
	t.Helper()
	path := os.Getenv("ASD_V2_JSON_BINARY")
	if path == "" {
		t.Skip("set ASD_V2_JSON_BINARY to the isolated Rust json_probe executable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Stdin = bytes.NewReader(data)
	var output, diagnostic bytes.Buffer
	cmd.Stdout, cmd.Stderr = &output, &diagnostic
	err := cmd.Run()
	if ctx.Err() != nil || diagnostic.Len() != 0 {
		t.Fatal("JSON peer timed out or emitted unexpected diagnostic bytes")
	}
	return output.Bytes(), err
}

func TestJSONGoRustGoldenMatrix(t *testing.T) {
	cases := jsonCases()
	var input bytes.Buffer
	for _, tc := range cases {
		input.WriteByte(byte(tc.kind))
		var size [4]byte
		binary.BigEndian.PutUint32(size[:], uint32(len(tc.data)))
		input.Write(size[:])
		input.Write(tc.data)
	}
	output, err := jsonRustPeer(t, input.Bytes())
	if err != nil {
		t.Fatal("independent inspector peer failed", err)
	}
	scan := bufio.NewScanner(bytes.NewReader(output))
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if !scan.Scan() {
				t.Fatal("peer omitted a result")
			}
			goUsage, goErr := wirev2.InspectJSON(tc.kind, tc.data)
			if tc.reason != "" {
				var phase, reason string
				var declared, read uint32
				n, e := fmt.Sscanf(scan.Text(), "ERR %s %s %d %d", &phase, &reason, &declared, &read)
				var problem *wirev2.Error
				if e != nil || n != 4 || !errors.As(goErr, &problem) || phase != problem.Phase || reason != tc.reason || declared != problem.Declared || read != problem.Read {
					t.Fatalf("cross-language refusal differs: Go=%v peer=%s", goErr, scan.Text())
				}
				return
			}
			var peer wirev2.JSONUsage
			n, e := fmt.Sscanf(scan.Text(), "OK %d %d %d %d %d %d %d %d %d %d", &peer.Nodes, &peer.Objects, &peer.Arrays, &peer.Fields, &peer.Strings, &peer.DecodedBytes, &peer.BudgetBytes, &peer.Depth, &peer.Rows, &peer.Runs)
			if e != nil || n != 10 || goErr != nil || peer != goUsage {
				t.Fatalf("cross-language budget differs: Go=%+v peer=%+v err=%v", goUsage, peer, e)
			}
		})
	}
	if scan.Scan() || scan.Err() != nil {
		t.Fatal("unexpected trailing peer result")
	}
}

func TestJSONGoRustPhysicalMessagesAndFailClosed(t *testing.T) {
	for _, bad := range []bool{false, true} {
		t.Run(fmt.Sprint(bad), func(t *testing.T) {
			var wire bytes.Buffer
			body := []byte(`{"x":"` + strings.Repeat("界", 30000) + `"}`)
			parts, _ := wirev2.NewFragments(wirev2.Message{Kind: wirev2.View, ID: 1, Data: body})
			first, _ := parts.Next()
			_ = wirev2.WriteRecord(&wire, first)
			control := []byte(`{}`)
			if bad {
				control = []byte(`{`)
			}
			_ = wirev2.WriteRecord(&wire, wirev2.Record{Kind: wirev2.Control, ID: 2, Flags: wirev2.First | wirev2.Last, Total: uint32(len(control)), Data: control})
			for part, more := parts.Next(); more; part, more = parts.Next() {
				_ = wirev2.WriteRecord(&wire, part)
			}
			output, err := jsonRustPeer(t, wire.Bytes(), "--records")
			if bad {
				if err == nil || !bytes.HasPrefix(output, []byte("ERR json invalid-json ")) || bytes.Count(output, []byte{'\n'}) != 1 {
					t.Fatal("malformed JSON resumed a live decoder")
				}
				return
			}
			if err != nil || bytes.Count(output, []byte{'\n'}) != 2 || !bytes.HasPrefix(output, []byte("OK 1 1 0 ")) {
				t.Fatal("valid interleaved control or fragmented view lost")
			}
		})
	}
}
