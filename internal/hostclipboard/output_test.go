package hostclipboard

import (
	"errors"
	"io"
	"strings"
	"sync"
	"testing"
)

type outputGate struct {
	entered, resume chan struct{}
	n               int
	err             error
}

func (g *outputGate) Write(p []byte) (int, error) {
	close(g.entered)
	<-g.resume
	if g.n < 0 {
		return len(p), g.err
	}
	return g.n, g.err
}
func TestOutputFenceWaitsForOriginalWriteAndMatchesAcrossChunks(t *testing.T) {
	g := &outputGate{make(chan struct{}), make(chan struct{}), -1, nil}
	out := NewOutput(g)
	ticket, err := out.Prepare("public 中文")
	if err != nil {
		t.Fatal(err)
	}
	seq := ticket.Sequence()
	if _, err = out.Prepare("second"); err == nil {
		t.Fatal("unbounded output admission")
	}
	done := make(chan struct{})
	go func() { out.Write([]byte("frame" + seq)); close(done) }()
	<-g.entered
	select {
	case <-ticket.Done():
		t.Fatal("completed before Write returned")
	default:
	}
	close(g.resume)
	<-done
	if err = ticket.Wait(); err != nil {
		t.Fatal(err)
	}
	if out.Pending() {
		t.Fatal("retired request still pending")
	}
	var sink strings.Builder
	out = NewOutput(&sink)
	ticket, err = out.Prepare("public 中文")
	if err != nil {
		t.Fatal(err)
	}
	seq = ticket.Sequence()
	for _, b := range []byte("prefix" + seq + "tail") {
		if _, err = out.Write([]byte{b}); err != nil {
			t.Fatal(err)
		}
	}
	if err = ticket.Wait(); err != nil {
		t.Fatal(err)
	}
	if sink.String() != "prefix"+seq+"tail" {
		t.Fatal("output changed")
	}
}
func TestOutputFailureIsSafeAndNeverReplayed(t *testing.T) {
	for _, mode := range []string{"short", "error", "close"} {
		t.Run(mode, func(t *testing.T) {
			g := &outputGate{make(chan struct{}), make(chan struct{}), 1, errors.New("private sink body")}
			out := NewOutput(g)
			ticket, e := out.Prepare("private clipboard")
			if e != nil {
				t.Fatal(e)
			}
			if mode == "close" {
				out.Close()
			} else {
				close(g.resume)
				if mode == "short" {
					g.err = nil
				}
				_, e = out.Write([]byte(ticket.Sequence()))
				if mode == "short" && !errors.Is(e, io.ErrShortWrite) {
					t.Fatal(e)
				}
			}
			e = ticket.Wait()
			if e == nil || strings.Contains(e.Error(), "private") {
				t.Fatal("missing or unsafe failure", e)
			}
			if _, e = out.Prepare("again"); e == nil {
				t.Fatal("failed output accepted another attempt")
			}
			out.Close()
		})
	}
}
func TestOutputCloseDoesNotRetireInFlightWrite(t *testing.T) {
	g := &outputGate{make(chan struct{}), make(chan struct{}), -1, nil}
	out := NewOutput(g)
	ticket, _ := out.Prepare("owned")
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { defer wg.Done(); out.Write([]byte(ticket.Sequence())) }()
	<-g.entered
	out.Close()
	select {
	case <-ticket.Done():
		t.Fatal("released while Write still owns bytes")
	default:
	}
	close(g.resume)
	wg.Wait()
	if ticket.Wait() != nil {
		t.Fatal("actual successful write was overwritten")
	}
}

type descriptorSink struct{ strings.Builder }

func (*descriptorSink) Fd() uintptr { return 1234 }
func TestOutputPreservesDescriptorAndNeverInventsOne(t *testing.T) {
	original := &descriptorSink{}
	writer := NewOutput(original).Writer()
	f, ok := writer.(interface{ Fd() uintptr })
	if !ok || f.Fd() != original.Fd() {
		t.Fatal("lost original terminal descriptor")
	}
	if _, ok = NewOutput(io.Discard).Writer().(interface{ Fd() uintptr }); ok {
		t.Fatal("invented a descriptor for a nonterminal")
	}
}
