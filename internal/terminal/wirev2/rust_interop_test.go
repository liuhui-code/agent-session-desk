package wirev2_test

import (
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func rustPeer(t *testing.T, input []byte, args ...string) ([]byte, string, error) {
	t.Helper()
	binary := os.Getenv("ASD_V2_CODEC_BINARY")
	if binary == "" {
		t.Skip("set ASD_V2_CODEC_BINARY to the isolated Rust wire_probe executable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Stdin = bytes.NewReader(input)
	var output, diagnostic bytes.Buffer
	cmd.Stdout, cmd.Stderr = &output, &diagnostic
	err := cmd.Run()
	if ctx.Err() != nil {
		t.Fatal("synthetic Rust peer exceeded bounded runtime")
	}
	return output.Bytes(), diagnostic.String(), err
}

func TestV2GoRustFragmentedUnicodeAndInterleavedControl(t *testing.T) {
	body := []byte(strings.Repeat("中文e\u0301", 20000))
	var wire bytes.Buffer
	parts, _ := wirev2.NewFragments(wirev2.Message{Kind: wirev2.View, ID: 1, Data: body})
	first, _ := parts.Next()
	if err := wirev2.WriteRecord(&wire, first); err != nil {
		t.Fatal(err)
	}
	if err := wirev2.WriteRecord(&wire, wirev2.Record{Kind: wirev2.Control, ID: 2,
		Flags: wirev2.First | wirev2.Last, Total: 4, Data: []byte("ping")}); err != nil {
		t.Fatal(err)
	}
	for part, more := parts.Next(); more; part, more = parts.Next() {
		if err := wirev2.WriteRecord(&wire, part); err != nil {
			t.Fatal(err)
		}
	}
	for _, direction := range []string{"go-rust-go", "rust-go"} {
		t.Run(direction, func(t *testing.T) {
			args := []string{}
			input := wire.Bytes()
			if direction == "rust-go" {
				args, input = []string{"--emit"}, nil
			}
			output, diagnostic, err := rustPeer(t, input, args...)
			if err != nil || diagnostic != "" {
				t.Fatalf("synthetic Rust peer: %v, %s", err, diagnostic)
			}
			var decoder wirev2.Decoder
			reader := bytes.NewReader(output)
			control, err := decoder.Next(reader)
			if err != nil || control.Kind != wirev2.Control || string(control.Data) != "ping" {
				t.Fatalf("control lost or blocked: kind=%d err=%v", control.Kind, err)
			}
			view, err := decoder.Next(reader)
			if err != nil || view.Kind != wirev2.View || !bytes.Equal(view.Data, body) {
				t.Fatalf("view incomplete: kind=%d bytes=%d err=%v", view.Kind, len(view.Data), err)
			}
			if _, err := decoder.Next(reader); err != io.EOF {
				t.Fatalf("boundary EOF: %v", err)
			}
		})
	}
}

func TestV2RustRejectsMalformedWireBeforePayloadAndKeepsSlotBounds(t *testing.T) {
	var one bytes.Buffer
	_ = wirev2.WriteRecord(&one, wirev2.Record{Kind: wirev2.View, Flags: wirev2.First | wirev2.Last,
		ID: 1, Total: 2, Data: []byte("{}")})
	golden := one.Bytes()
	mutate := func(offset int, values ...byte) []byte { p := bytes.Clone(golden); copy(p[offset:], values); return p }
	var pending, bypass bytes.Buffer
	_ = wirev2.WriteRecord(&pending, wirev2.Record{Kind: wirev2.View, Flags: wirev2.First,
		ID: 1, Total: 4, Data: []byte("ab")})
	_ = wirev2.WriteRecord(&bypass, wirev2.Record{Kind: wirev2.View, Flags: wirev2.First | wirev2.Last,
		ID: 2, Total: 2, Data: []byte("{}")})
	over := bytes.Clone(golden[:24])
	binary.BigEndian.PutUint32(over[20:], wirev2.MaxView+1)
	for name, payload := range map[string][]byte{
		"physical-over-limit": {0, 1, 0, 1}, "zero-payload": {0, 0, 0, 24},
		"half-header": golden[:18], "half-body": golden[:25], "wrong-version": mutate(4, 3),
		"unknown-kind": mutate(5, 99), "unknown-flags": mutate(6, 0, 7),
		"zero-id": mutate(8, 0, 0, 0, 0, 0, 0, 0, 0), "logical-over-limit": over,
		"offset-overflow": mutate(16, 255, 255, 255, 255), "missing-last": mutate(7, 1),
		"incomplete-message": pending.Bytes(), "slot-bypass": append(bytes.Clone(pending.Bytes()), bypass.Bytes()...),
	} {
		t.Run(name, func(t *testing.T) {
			output, diagnostic, err := rustPeer(t, payload)
			if err == nil || len(output) != 0 || !strings.HasPrefix(diagnostic, "terminal v2 ") {
				t.Fatalf("unsafe acceptance/output: error=%v bytes=%d diagnostic=%q", err, len(output), diagnostic)
			}
		})
	}
}

func TestV2ExactLogicalLimitsCrossLanguage(t *testing.T) {
	for _, tc := range []struct {
		name  string
		kind  wirev2.Kind
		limit int
	}{{"control", wirev2.Control, wirev2.MaxControl}, {"input", wirev2.Input, wirev2.MaxAction},
		{"event", wirev2.Event, wirev2.MaxAction}, {"view", wirev2.View, wirev2.MaxView}} {
		t.Run(tc.name, func(t *testing.T) {
			body := bytes.Repeat([]byte{'x'}, tc.limit)
			parts, err := wirev2.NewFragments(wirev2.Message{Kind: tc.kind, ID: 1, Data: body})
			if err != nil {
				t.Fatal(err)
			}
			var wire bytes.Buffer
			for part, more := parts.Next(); more; part, more = parts.Next() {
				if err := wirev2.WriteRecord(&wire, part); err != nil {
					t.Fatal(err)
				}
			}
			output, diagnostic, err := rustPeer(t, wire.Bytes())
			if err != nil || diagnostic != "" {
				t.Fatalf("boundary peer: %v %s", err, diagnostic)
			}
			var decoder wirev2.Decoder
			reader := bytes.NewReader(output)
			message, err := decoder.Next(reader)
			if err != nil || message.Kind != tc.kind || !bytes.Equal(message.Data, body) {
				t.Fatalf("logical boundary truncated: bytes=%d err=%v", len(message.Data), err)
			}
			if _, err := decoder.Next(reader); err != io.EOF {
				t.Fatalf("boundary trailing data: %v", err)
			}
		})
	}
}
