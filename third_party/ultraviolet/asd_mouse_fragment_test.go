package uv

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
	"time"
)

func TestASDMouseFragmentsRemainProtocolAfterTimeout(t *testing.T) {
	seq := []byte("\x1b[<35;7;10M")
	for split := 3; split < len(seq); split++ {
		var scanner eventScanner
		n, events := scanner.scanEvents(seq[:split], true)
		if n != 0 || len(events) != 0 {
			t.Fatalf("split %d: incomplete mouse bytes consumed on timeout: n=%d events=%v", split, n, events)
		}
		n, events = scanner.scanEvents(seq, true)
		if n != len(seq) || len(events) != 1 {
			t.Fatalf("split %d: completed report lost: n=%d events=%v", split, n, events)
		}
		if _, ok := events[0].(MouseMotionEvent); !ok {
			t.Fatalf("mouse became %T", events[0])
		}
	}
}

func TestASDInputPacketOutlivesNativeProducerReuse(t *testing.T) {
	before := []byte("\x1b[<35;7;10M")
	var buf bytes.Buffer
	buf.Write(before)
	handoff := make(chan []byte)
	reused := make(chan struct{})
	go func() {
		handoff <- inputPacket(buf.Bytes())
		buf.Reset()
		buf.WriteString("M[<35;20;9M_")
		close(reused)
	}()
	packet := <-handoff
	<-reused
	if !bytes.Equal(packet, before) {
		t.Fatalf("native input changed after channel handoff: %q", packet)
	}
}

type asdSplitInput struct {
	a, b  []byte
	step  int
	delay time.Duration
}

func (r *asdSplitInput) Read(p []byte) (int, error) {
	r.step++
	switch r.step {
	case 1:
		return copy(p, r.a), nil
	case 2:
		time.Sleep(r.delay)
		return copy(p, r.b), nil
	default:
		return 0, io.EOF
	}
}

func asdReadEvents(t *testing.T, r io.Reader) []Event {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	events := make(chan Event, 256)
	done := make(chan error, 1)
	go func() { done <- NewTerminalReader(r, "xterm-256color").StreamEvents(ctx, events) }()
	select {
	case e := <-done:
		if e != nil {
			t.Fatal(e)
		}
	case <-ctx.Done():
		t.Fatal("input reader did not stop")
	}
	close(events)
	var result []Event
	for e := range events {
		result = append(result, e)
	}
	return result
}
func asdKeyText(events []Event) string {
	var s strings.Builder
	for _, e := range events {
		if k, ok := e.(KeyPressEvent); ok {
			s.WriteString(k.Text)
		}
	}
	return s.String()
}

func TestASDDelayedMouseSuffixDoesNotBecomeCommandText(t *testing.T) {
	events := asdReadEvents(t, &asdSplitInput{a: []byte("\x1b[<35;"), b: []byte("7;10Mok"), delay: 70 * time.Millisecond})
	if got := asdKeyText(events); got != "ok" {
		t.Fatalf("mouse coordinates became terminal input: %q", got)
	}
}
func TestASDOrdinaryLookalikeTextAndPasteArePreserved(t *testing.T) {
	text := "7;10M M[<35;20;9M 中文"
	if got := asdKeyText(asdReadEvents(t, strings.NewReader(text))); got != text {
		t.Fatalf("legitimate text filtered: %q", got)
	}
	events := asdReadEvents(t, strings.NewReader("\x1b[200~"+text+"\x1b[201~"))
	count := 0
	for _, event := range events {
		if p, ok := event.(PasteEvent); ok {
			count++
			if p.Content != text {
				t.Fatalf("paste changed: %q", p.Content)
			}
		}
	}
	if count != 1 {
		t.Fatalf("expected one paste payload, got %v", events)
	}
}

func TestASDOverlongMouseRecoveryIsBoundedAndPreservesNextInput(t *testing.T) {
	var d eventScanner
	prefix := []byte("\x1b[<" + strings.Repeat("9", maxSGRMouseFragment))
	n, events := d.scanEvents(prefix, true)
	if n != len(prefix) || len(events) != 0 || !d.mouseDiscard {
		t.Fatalf("overlong report retained or became keys: %d %v", n, events)
	}
	n, events = d.scanEvents([]byte(";7;10Mok"), true)
	if n != len(";7;10Mok") || asdKeyText(events) != "ok" || d.mouseDiscard {
		t.Fatalf("recovery changed ordinary input: %d %v", n, events)
	}
	events = asdReadEvents(t, strings.NewReader("\x1b[<35;7;"))
	if len(events) != 0 {
		t.Fatalf("EOF turned mouse prefix into keys: %v", events)
	}
}
func TestASDCompleteMouseAcrossEveryFastReadBoundary(t *testing.T) {
	seq := []byte("\x1b[<35;7;10M")
	for split := 1; split < len(seq); split++ {
		events := asdReadEvents(t, &asdSplitInput{a: seq[:split], b: append(append([]byte(nil), seq[split:]...), []byte("ok")...)})
		if asdKeyText(events) != "ok" {
			t.Fatalf("split %d: %v", split, events)
		}
	}
	events := asdReadEvents(t, strings.NewReader("\x1b"))
	if len(events) != 1 {
		t.Fatal(events)
	}
	if k, ok := events[0].(KeyPressEvent); !ok || k.Code != KeyEscape {
		t.Fatalf("Escape changed: %v", events)
	}
}
