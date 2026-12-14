//go:build windows

package backend

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

// A test consumer applies live v2 custody before input and keeps only one
// independent observation. It does not model a host paint or desktop action.
type bundleTestObserver struct {
	terminal.Connection
	cancel   context.CancelFunc
	screens  chan terminal.Screen
	done     chan struct{}
	ready    chan struct{}
	err      error
	once     sync.Once
	closeErr error
}

func observeBundleTest(t *testing.T, ctx context.Context, live terminal.Connection, s session.Session) terminal.Connection {
	t.Helper()
	authority, ok := live.(terminal.ViewTargetConnection)
	if !ok {
		return live
	}
	target := terminal.ViewTarget{SessionID: string(s.ID), RunID: string(s.RunID), Generation: 1}
	if err := authority.BindViewTarget(target); err != nil {
		live.Close()
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(ctx)
	o := &bundleTestObserver{Connection: live, cancel: cancel, screens: make(chan terminal.Screen, 1), done: make(chan struct{}), ready: make(chan struct{})}
	t.Cleanup(func() { o.Close() })
	go func() {
		defer close(o.done)
		ready := false
		for {
			screen, err := live.Next(ctx)
			if err != nil {
				o.err = err
				return
			}
			err = authority.ApplyViewTarget(screen, target)
			var snapshot terminal.Screen
			var copied bool
			if err == nil {
				snapshot, copied = screen.Snapshot()
				if !copied {
					err = fmt.Errorf("bounded native test snapshot refused")
				}
			}
			screen.Release()
			if err != nil {
				o.err = err
				return
			}
			select {
			case o.screens <- snapshot:
			default:
				select {
				case old := <-o.screens:
					old.Release()
				default:
				}
				select {
				case o.screens <- snapshot:
				case <-ctx.Done():
					snapshot.Release()
					o.err = ctx.Err()
					return
				}
			}
			if !ready {
				close(o.ready)
				ready = true
			}
		}
	}()
	select {
	case <-o.ready:
	case <-o.done:
		t.Fatal(o.err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	return o
}

func (o *bundleTestObserver) Next(ctx context.Context) (terminal.Screen, error) {
	select {
	case screen := <-o.screens:
		return screen, nil
	case <-o.done:
		return terminal.Screen{}, o.err
	case <-ctx.Done():
		return terminal.Screen{}, ctx.Err()
	}
}

func (o *bundleTestObserver) Close() error {
	o.once.Do(func() {
		o.cancel()
		o.closeErr = o.Connection.Close()
		<-o.done
		select {
		case old := <-o.screens:
			old.Release()
		default:
		}
	})
	return o.closeErr
}
