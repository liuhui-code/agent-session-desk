// Package tea provides a framework for building rich terminal user interfaces
// based on the paradigms of The Elm Architecture. It's well-suited for simple
// and complex terminal applications, either inline, full-window, or a mix of
// both. It's been battle-tested in several large projects and is
// production-ready.
//
// A tutorial is available at https://github.com/charmbracelet/bubbletea/tree/main/tutorials
//
// Example programs can be found at https://github.com/charmbracelet/bubbletea/tree/main/examples
package tea

import (
	"fmt"
	"os"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// recoverFromGoPanic recovers from a goroutine panic, prints a stack trace,
// restores the terminal to a usable state, and signals the program to be killed.
func (p *Program) recoverFromGoPanic(r interface{}) {
	select {
	case p.errs <- ErrProgramPanic:
	default:
	}
	p.shutdown(true)
	// We use "\r\n" to ensure the output is formatted even when restoring the
	// terminal does not work or when raw mode is still active.
	rec := strings.ReplaceAll(fmt.Sprintf("%s", r), "\n", "\r\n")
	fmt.Fprintf(os.Stderr, "Caught panic:\r\n\r\n%s\r\n\r\nRestoring terminal...\r\n\r\n", rec)
	stack := strings.ReplaceAll(fmt.Sprintf("%s\n", debug.Stack()), "\n", "\r\n")
	fmt.Fprint(os.Stderr, stack)
	if v, err := strconv.ParseBool(os.Getenv("TEA_DEBUG")); err == nil && v {
		f, err := os.Create(fmt.Sprintf("bubbletea-panic-%d.log", time.Now().Unix()))
		if err == nil {
			defer f.Close()        //nolint:errcheck
			fmt.Fprintln(f, rec)   //nolint:errcheck
			fmt.Fprintln(f)        //nolint:errcheck
			fmt.Fprintln(f, stack) //nolint:errcheck
		}
	}
}

// ReleaseTerminal restores the original terminal state and cancels the input
// reader. You can return control to the Program with RestoreTerminal.
func (p *Program) ReleaseTerminal() error {
	return p.releaseTerminal(false)
}

func (p *Program) releaseTerminal(reset bool) error {
	atomic.StoreUint32(&p.ignoreSignals, 1)
	if p.cancelReader != nil {
		p.cancelReader.Cancel()
		p.waitForReadLoop()
	}

	if p.renderer != nil {
		p.stopRenderer(false)
		if reset {
			p.renderer.reset()
		}
	}

	return p.restoreTerminalState()
}

// RestoreTerminal reinitializes the Program's input reader, restores the
// terminal to the former state when the program was running, and repaints.
// Use it to reinitialize a Program after running ReleaseTerminal.
func (p *Program) RestoreTerminal() error {
	atomic.StoreUint32(&p.ignoreSignals, 0)

	if err := p.initTerminal(); err != nil {
		return err
	}
	if p.input != nil {
		if err := p.initInputReader(false); err != nil {
			return err
		}
	}

	p.startRenderer()

	// If the output is a terminal, it may have been resized while another
	// process was at the foreground, in which case we may not have received
	// SIGWINCH. Detect any size change now and propagate the new size as
	// needed.
	go p.checkResize()

	// Flush queued commands.
	return p.flush()
}

// Println prints above the Program. This output is unmanaged by the program
// and will persist across renders by the Program.
//
// If the altscreen is active no output will be printed.
// If the program has already exited this is a no-op.
func (p *Program) Println(args ...any) {
	p.Send(printLineMessage{
		messageBody: fmt.Sprint(args...),
	})
}

// Printf prints above the Program. It takes a format template followed by
// values similar to fmt.Printf. This output is unmanaged by the program and
// will persist across renders by the Program.
//
// Unlike fmt.Printf (but similar to log.Printf) the message will be print on
// its own line.
//
// If the altscreen is active no output will be printed.
// If the program has already exited this is a no-op.
func (p *Program) Printf(template string, args ...any) {
	p.Send(printLineMessage{
		messageBody: fmt.Sprintf(template, args...),
	})
}

// startRenderer starts the renderer.
func (p *Program) startRenderer() {
	framerate := time.Second / time.Duration(p.fps)
	// Stop ticking after about half a second of frames with nothing to draw.
	idleFrames := max(p.fps/2, 1)

	// Each run of the renderer gets its own ticker, so a goroutine that is
	// still exiting can't stop the ticker of the next one.
	ticker := time.NewTicker(framerate)

	// Since the renderer can be restarted after a stop, we need to reset
	// the done channel and its corresponding sync.Once.
	p.once = sync.Once{}

	// Start the renderer.
	p.renderer.start()
	go func() {
		defer ticker.Stop()

		var (
			idle    int       // consecutive frames with nothing to draw
			parked  bool      // whether the ticker is stopped
			realign bool      // whether the ticker runs a shortened interval
			last    time.Time // when the ticker last fired
		)
		for {
			select {
			case <-p.rendererDone:
				return

			case <-p.rendererWake:
				if p.outputFailed.Load() {
					continue
				}
				if !parked {
					continue
				}
				// Resume on the same frame boundaries as if the ticker had
				// never stopped, so frames are drawn exactly when they
				// would have been.
				parked, realign = false, true
				ticker.Reset(framerate - time.Since(last)%framerate)

			case last = <-ticker.C:
				if realign {
					realign = false
					ticker.Reset(framerate)
				}
				if p.outputFailed.Load() {
					ticker.Stop()
					parked = true
					continue
				}
				if err := p.flush(); err != nil {
					p.failOutput(err)
					ticker.Stop()
					parked = true
					continue
				}
				if p.outputFailed.Load() {
					ticker.Stop()
					parked = true
					continue
				}
				drew, err := p.renderer.flush(false)
				if err != nil {
					p.failOutput(err)
					ticker.Stop()
					parked = true
					continue
				}
				if drew {
					idle = 0
				} else if idle++; idle >= idleFrames {
					// Nothing is changing. Stop waking up every frame until
					// there is something to draw, see [Program.wakeRenderer].
					ticker.Stop()
					parked = true
				}
			}
		}
	}()
}

// stopRenderer stops the renderer.
// If kill is true, the renderer will be stopped immediately without flushing
// the last frame.
func (p *Program) stopRenderer(kill bool) {
	// Stop the renderer before acquiring the mutex to avoid a deadlock.
	p.once.Do(func() {
		p.rendererDone <- struct{}{}
	})

	if !kill && !p.outputFailed.Load() {
		// flush locks the mutex
		_, _ = p.renderer.flush(true)
	}

	_ = p.renderer.close()
}
