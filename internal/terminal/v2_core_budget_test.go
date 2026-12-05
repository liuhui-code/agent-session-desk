package terminal_test

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
	"net"
	"sync"
	"testing"
	"time"
	"unsafe"
)

func TestV2CorePrepaysItsPersistentDescriptorInAdditionToDecoder(t *testing.T) {
	core, first := openSyntheticV2Features(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt, func(_ net.Conn, d *wirev2.Decoder, r *bufio.Reader) error { return untilSyntheticClose(d, r) })
	budget := first.ProjectionBudget()
	ackInputClient(t, core, first)
	first.Release()
	minimum := uint64(unsafe.Sizeof(*core)) + uint64(unsafe.Sizeof(wirev2.OwnedDecoder{}))
	if budget.Used() < minimum {
		t.Fatalf("persistent core descriptor not funded: used=%d minimum_core_plus_decoder=%d", budget.Used(), minimum)
	}
	core.Close()
	if budget.Used() != 0 {
		t.Fatal("closed core metadata owner retained quota", budget.Used())
	}
}

type descriptorCloseNotice struct {
	net.Conn
	done chan struct{}
	once sync.Once
}

func (c *descriptorCloseNotice) Close() error {
	e := c.Conn.Close()
	c.once.Do(func() { close(c.done) })
	return e
}

func TestV2CoreDescriptorKeepsQuotaUntilOriginalWriteAndWaiterRetire(t *testing.T) {
	writeReturn, unblock := drainLatch(t)
	defer unblock()
	replied := make(chan struct{})
	socketClosed := make(chan struct{})
	core, first := openSyntheticV2(t, func(c net.Conn) net.Conn {
		return &descriptorCloseNotice{Conn: &delayedProbeReturn{Conn: c, release: writeReturn}, done: socketClosed}
	}, func(p net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		q, e := readSyntheticV2(d, r)
		if e != nil || q.Type != "ping" {
			return fmt.Errorf("original probe missing")
		}
		if e = writeSyntheticV2(p, wirev2.Control, 3, []byte(fmt.Sprintf(`{"schema":1,"type":"pong","request_id":%d,"binding":"%x","nonce":%d}`, q.Request, syntheticV2Scope.Binding, q.Nonce))); e != nil {
			return e
		}
		close(replied)
		return untilSyntheticClose(d, r)
	})
	budget := first.ProjectionBudget()
	first.Release()
	probe := make(chan error, 1)
	go func() { probe <- core.Probe(context.Background(), 11) }()
	waitInputSignal(t, replied)
	closed := make(chan error, 1)
	go func() { closed <- core.Close() }()
	waitInputSignal(t, socketClosed)
	ctx, stop := context.WithTimeout(context.Background(), 25*time.Millisecond)
	e := core.WaitStopped(ctx)
	stop()
	if !errors.Is(e, context.DeadlineExceeded) {
		t.Fatal("original blocked Write was not observed", e)
	}
	minimum := uint64(unsafe.Sizeof(*core)) + 4096
	if budget.Used() < minimum {
		t.Fatal("original write lost persistent descriptor quota", budget.Used(), minimum)
	}
	unblock()
	select {
	case e = <-probe:
		if e == nil {
			t.Fatal("closed in-flight probe reported success")
		}
	case <-time.After(time.Second):
		t.Fatal("original probe failed to retire")
	}
	select {
	case e = <-closed:
		if e != nil {
			t.Fatal(e)
		}
	case <-time.After(time.Second):
		t.Fatal("original close failed to retire")
	}
	if budget.Used() != 0 {
		t.Fatal("retired core retained descriptor", budget.Used())
	}
}
