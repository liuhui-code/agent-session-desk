package backend

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/liuhui-code/agent-session-desk/internal/session"
)

// Retain only bounded identity hints, never terminal output or cached liveness.
// Each missing name must be independently revalidated on the current poll.
const maxDiscoveryHints = 128
const maxDiscoveryWorkers = 4

type discoveryHints struct {
	gateOnce sync.Once
	listGate chan struct{}
	mu       sync.Mutex
	revision uint64
	records  map[string]liveRecord
}

var errDiscoveryChanged = errors.New("backend sessions changed while checking the session list")

type discoveryResult struct {
	record     liveRecord
	session    session.Session
	err        error
	absent     bool
	forgetHint bool
}

func (b *Backend) List(ctx context.Context) ([]session.Session, error) {
	d := &b.discovery
	d.gateOnce.Do(func() { d.listGate = make(chan struct{}, 1) })
	select {
	case d.listGate <- struct{}{}:
		defer func() { <-d.listGate }()
	case <-ctx.Done():
		return nil, fmt.Errorf("wait for session list: %w", ctx.Err())
	}
	d.mu.Lock()
	previous, revision := maps.Clone(d.records), d.revision
	d.mu.Unlock()
	out, err := b.run(ctx, maxControlBytes, "list-sessions", "-F", "#{session_name}")
	globallyEmpty := noServer(err)
	if err != nil {
		if !globallyEmpty {
			return nil, fmt.Errorf("enumerate backend sessions: %w", discoveryTimeout(err))
		}
		if b.kind != "psmux" {
			if !d.publish(revision, nil) {
				return nil, errDiscoveryChanged
			}
			return []session.Session{}, nil
		}
		out = commandOutput{}
	}
	if out.truncated {
		return nil, errors.New("backend session list exceeded M0 output limit")
	}
	listed := make(map[string]bool)
	for _, name := range strings.Fields(out.text) {
		if namePattern.MatchString(name) {
			listed[name] = true
		}
	}
	if b.kind == "psmux" {
		registered, err := b.discoveryRegistryNames(ctx)
		if err != nil {
			return nil, fmt.Errorf("read backend session registry: %w", err)
		}
		for _, name := range registered {
			if _, ok := listed[name]; !ok {
				listed[name] = false
			}
		}
		for name := range previous {
			if _, ok := listed[name]; !ok {
				listed[name] = false
			}
		}
	}
	names := make([]string, 0, len(listed))
	for name := range listed {
		names = append(names, name)
	}
	sort.Strings(names)
	results := b.observeDiscovery(ctx, names, listed, previous)
	var firstErr error
	forgot := false
	var sessions []session.Session
	next := make(map[string]liveRecord)
	for i, result := range results {
		name := names[i]
		if result.err != nil {
			if result.forgetHint {
				delete(previous, name)
				forgot = true
			}
			if globallyEmpty && result.absent {
				// Global and exact probes agree, and the registry no
				// longer has this target. This is expected after Stop
				// from a different Backend instance.
				continue
			}
			if firstErr == nil {
				firstErr = result.err
			}
			continue
		}
		if result.session.ID == "" {
			continue
		}
		sessions = append(sessions, result.session)
		if b.kind == "psmux" && len(next) < maxDiscoveryHints {
			next[name] = result.record
		}
	}
	if err := ctx.Err(); err != nil {
		if errors.Is(firstErr, err) {
			return nil, firstErr
		}
		return nil, fmt.Errorf("observe live session panes: %w", err)
	}
	if firstErr != nil {
		if forgot {
			d.publish(revision, previous)
		}
		return nil, firstErr
	}
	sort.Slice(sessions, func(i, j int) bool {
		if sessions[i].Title == sessions[j].Title {
			return sessions[i].ID < sessions[j].ID
		}
		return sessions[i].Title < sessions[j].Title
	})
	if !d.publish(revision, next) {
		return nil, errDiscoveryChanged
	}
	if sessions == nil && (globallyEmpty || len(names) == 0) {
		return []session.Session{}, nil
	}
	return sessions, nil
}

func (d *discoveryHints) publish(revision uint64, records map[string]liveRecord) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.revision != revision {
		return false
	}
	d.records = records
	return true
}

func (d *discoveryHints) forget(name string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.records, name)
	d.revision++
}

// Each exact Session owns its command/reply sequence. Fixed workers remove
// serial fan-out while the caller retains one deadline and a complete result.
func (b *Backend) observeDiscovery(ctx context.Context, names []string, listed map[string]bool, previous map[string]liveRecord) []discoveryResult {
	results := make([]discoveryResult, len(names))
	jobs := make(chan int, len(names))
	for i := range names {
		jobs <- i
	}
	close(jobs)
	var workers sync.WaitGroup
	for range min(maxDiscoveryWorkers, len(names)) {
		workers.Go(func() {
			for i := range jobs {
				if ctx.Err() != nil {
					return
				}
				name := names[i]
				results[i] = b.observeDiscoveryTarget(ctx, name, listed[name], previous[name])
			}
		})
	}
	workers.Wait()
	return results
}

func (b *Backend) observeDiscoveryTarget(ctx context.Context, name string, listed bool, previous liveRecord) discoveryResult {
	r, err := b.readRecord(ctx, name)
	if !listed {
		// An omitted name only remains eligible after an exact read has
		// independently checked its Session, Run and pane record.
		if err != nil {
			absent := false
			if previous.SessionID != "" && noServer(err) {
				// psmux uses the same message for a missing, malformed or
				// unreadable port file. Keep the hint while the entry exists.
				_, statErr := os.Lstat(filepath.Join(b.dataDir, b.namespace+"__"+name+".port"))
				absent = errors.Is(statErr, os.ErrNotExist)
			}
			if !errors.Is(err, errUnpublishedRecord) || previous.SessionID != "" {
				return discoveryResult{err: fmt.Errorf("omitted original session %s could not be verified: %w", name, discoveryTimeout(err)), absent: absent, forgetHint: absent}
			}
		}
		if previous.SessionID != "" && r != previous {
			return discoveryResult{err: fmt.Errorf("omitted original session %s changed identity", name), forgetHint: true}
		}
	}
	if errors.Is(err, errUnpublishedRecord) && previous.SessionID == "" {
		return discoveryResult{}
	}
	if err != nil {
		return discoveryResult{err: fmt.Errorf("read live session %s: %w", name, discoveryTimeout(err))}
	}
	state, exit, program, err := b.observePaneProgram(ctx, name, r.PaneID, true)
	if err != nil {
		return discoveryResult{err: fmt.Errorf("observe live pane for %s: %w", name, err)}
	}
	return discoveryResult{record: r, session: session.Session{ID: r.SessionID, RunID: r.RunID, BackendID: name, Title: r.Title, Command: r.Command, CurrentProgram: program, TerminalState: state, PaneExit: exit}}
}

// The fixed psmux CLI also has its own shorter bounds. Keep the original
// command error and give callers the same timeout category as a Go deadline.
func discoveryTimeout(err error) error {
	var command *commandError
	if errors.As(err, &command) && command.kind == "psmux" {
		message := strings.ToLower(command.stderr)
		if strings.Contains(message, "terminal listing deadline exceeded") || strings.Contains(message, "timed out") || strings.Contains(message, "os error 10060") {
			return fmt.Errorf("%w: %w", context.DeadlineExceeded, err)
		}
	}
	return err
}
