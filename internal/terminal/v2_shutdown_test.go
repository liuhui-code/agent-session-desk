package terminal_test

import (
	"bufio"
	"context"
	"errors"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
	"net"
	"sync"
	"testing"
	"time"
)

type heldEndRead struct {
	net.Conn
	ended, release chan struct{}
	once           sync.Once
	mu             sync.Mutex
	active         bool
	entered        chan struct{}
}

func (c *heldEndRead) Read(data []byte) (int, error) {
	c.mu.Lock()
	c.active = true
	c.mu.Unlock()
	select {
	case c.entered <- struct{}{}:
	default:
	}
	n, e := c.Conn.Read(data)
	if e != nil {
		c.once.Do(func() { close(c.ended) })
		<-c.release
	}
	c.mu.Lock()
	c.active = false
	c.mu.Unlock()
	return n, e
}
func (c *heldEndRead) waitActive(ctx context.Context) error {
	for {
		c.mu.Lock()
		active := c.active
		c.mu.Unlock()
		if active {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-c.entered:
		}
	}
}
func TestV2ShutdownObserverWaitsForOriginalReaderWithoutReturningQuotaEarly(t *testing.T) {
	release := make(chan struct{})
	var releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(release) }) }
	defer unblock()
	ended := make(chan struct{})
	var wrapped *heldEndRead
	core, first := openSyntheticV2Features(t, func(c net.Conn) net.Conn {
		wrapped = &heldEndRead{Conn: c, ended: ended, release: release, entered: make(chan struct{}, 1)}
		return wrapped
	}, wirev2.BaseFeatures|wirev2.InputReceipt, func(_ net.Conn, d *wirev2.Decoder, r *bufio.Reader) error { return untilSyntheticClose(d, r) })
	budget := first.ProjectionBudget()
	first.Release()
	entered, stopEntered := context.WithTimeout(context.Background(), time.Second)
	if e := wrapped.waitActive(entered); e != nil {
		stopEntered()
		t.Fatal("original reader did not enter real Read", e)
	}
	stopEntered()
	closed := make(chan error, 1)
	go func() { closed <- core.Close() }()
	observer, ok := any(core).(interface{ WaitStopped(context.Context) error })
	if !ok {
		t.Fatal("no bounded observation of original I/O retirement")
	}
	select {
	case <-ended:
	case <-time.After(time.Second):
		t.Fatal("original reader not held")
	}
	ctx, stop := context.WithTimeout(context.Background(), 25*time.Millisecond)
	e := observer.WaitStopped(ctx)
	stop()
	if !errors.Is(e, context.DeadlineExceeded) || budget.Used() == 0 {
		t.Fatal("observer retired original read early", e, budget.Used())
	}
	unblock()
	ctx, stop = context.WithTimeout(context.Background(), time.Second)
	defer stop()
	if e = observer.WaitStopped(ctx); e != nil {
		t.Fatal(e)
	}
	if budget.Used() != 0 {
		t.Fatal("ended reader retained decoder quota", budget.Used())
	}
	select {
	case e := <-closed:
		if e != nil {
			t.Fatal(e)
		}
	case <-ctx.Done():
		t.Fatal("original Close still waiting after workers retired")
	}
}
func waitV2Stopped(t *testing.T, c *terminal.PSMuxV2View) {
	t.Helper()
	observer, ok := any(c).(interface{ WaitStopped(context.Context) error })
	if !ok {
		t.Fatal("missing worker retirement observer")
	}
	ctx, stop := context.WithTimeout(context.Background(), time.Second)
	defer stop()
	if e := observer.WaitStopped(ctx); e != nil {
		t.Fatal("original I/O workers did not retire", e)
	}
}
