package formwatch

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

const MaxForms = 32
const StableFor = 750 * time.Millisecond

type entry struct {
	suppressed     bool
	source         session.Session
	digest         [32]byte
	since, missing time.Time
	item           session.AttentionItem
}

// Tracker is workbench-local and stores only identity/digest, fixed labels and
// lifecycle timestamps. It never persists output, reports events or grants an
// automatic delivery/approval capability. Call at most once per existing poll.
type Tracker struct {
	entries          []entry
	serial           uint64
	forwarded        []session.AttentionItem
	retiredForwarded []retiredForwardedEvent
}

func same(a, b session.Session) bool {
	return a.ID == b.ID && a.RunID == b.RunID && a.BackendID == b.BackendID
}

func (t *Tracker) Observe(source session.Session, screen terminal.Screen, now time.Time) {
	d, f, k, kind := detectKind(screen)
	t.ObserveResult(source, Observation{Digest: d, Found: f, Known: k, Kind: kind}, now)
}

func (t *Tracker) ObserveResult(source session.Session, observation Observation, now time.Time) {
	if source.TerminalState != session.TerminalAvailable {
		return
	}
	digest, found, known := observation.Digest, observation.Found, observation.Known
	index := -1
	for i := range t.entries {
		if same(t.entries[i].source, source) {
			index = i
			break
		}
	}
	if index < 0 {
		if !found || !known || len(t.entries) >= MaxForms {
			return
		}
		if t.entries == nil {
			t.entries = make([]entry, 0, MaxForms)
		}
		t.entries = append(t.entries, entry{source: source, digest: digest, since: now})
		return
	}
	e := &t.entries[index]
	e.source = source
	if !known {
		e.since, e.missing = time.Time{}, time.Time{}
		return
	}
	if !found {
		e.since = time.Time{}
		if e.missing.IsZero() {
			e.missing = now
			return
		}
		if now.Sub(e.missing) >= StableFor {
			t.remove(index)
		}
		return
	}
	e.missing = time.Time{}
	if e.digest != digest || e.since.IsZero() {
		// A changed recognizable form replaces the old inference, never resolves it.
		if e.digest != digest {
			e.suppressed = false
			e.item = session.AttentionItem{}
		}
		e.digest, e.since = digest, now
		return
	}
	if now.Sub(e.since) < StableFor {
		return
	}
	if e.item.ID == "" {
		kind := "question"
		if observation.Kind == "approval" {
			kind = "approval"
		}
		t.serial++
		id := sha256.Sum256([]byte(fmt.Sprintf("terminal-form:%s:%s:%s:%x:%d", source.ID, source.RunID, source.BackendID, digest, t.serial)))
		e.item = session.AttentionItem{
			AttentionEvent: session.AttentionEvent{ID: fmt.Sprintf("%x", id[:16]), Version: 1, Kind: kind, State: "pending", Title: "Possible terminal form (inferred; verify)", Detail: "Inferred from the last observed live screen. Open the original terminal to verify; no answer or approval is inferred."},
			Source:         source, Inferred: true, CreatedAt: now,
		}
	}
	e.item.UpdatedAt = now
}

func (t *Tracker) remove(i int) {
	copy(t.entries[i:], t.entries[i+1:])
	t.entries[len(t.entries)-1] = entry{}
	t.entries = t.entries[:len(t.entries)-1]
}

// Missing discovery is uncertainty. Only an observed ended/replaced Run removes
// an inference; hidden/inactive panes aren't declared completed.
func (t *Tracker) Reconcile(sessions []session.Session) {
	t.forwarded = slices.DeleteFunc(t.forwarded, func(item session.AttentionItem) bool {
		for _, s := range sessions {
			if s.ID == item.Source.ID {
				return !same(s, item.Source) || s.TerminalState == session.TerminalExited || s.PaneExit != nil
			}
		}
		return false
	})
	for i := len(t.entries) - 1; i >= 0; i-- {
		e := &t.entries[i]
		for _, s := range sessions {
			if s.ID != e.source.ID {
				continue
			}
			if !same(s, e.source) || s.TerminalState == session.TerminalExited || s.PaneExit != nil {
				t.remove(i)
			} else {
				e.source = s
			}
			break
		}
	}
}

func (t *Tracker) Items(sessions []session.Session) []session.AttentionItem {
	items := make([]session.AttentionItem, 0, len(t.entries)+len(t.forwarded))
	for _, item := range t.forwarded {
		items = append(items, availableItem(item, sessions))
	}
	for _, e := range t.entries {
		if e.item.ID == "" || e.suppressed {
			continue
		}
		item := e.item
		item.Source = e.source
		if !slices.ContainsFunc(t.forwarded, func(received session.AttentionItem) bool {
			return same(received.Source, item.Source) && received.Kind == item.Kind
		}) {
			items = append(items, availableItem(item, sessions))
		}
	}
	return items
}

func availableItem(item session.AttentionItem, sessions []session.Session) session.AttentionItem {
	item.TerminalAvailable = slices.ContainsFunc(sessions, func(s session.Session) bool {
		return same(item.Source, s) && s.TerminalState == session.TerminalAvailable && s.PaneExit == nil
	})
	return item
}

func (t *Tracker) View(id string, now time.Time) {
	if item := t.findItem(id); item != nil {
		item.ViewedAt = &now
	}
}
func (t *Tracker) Snooze(id string, duration time.Duration, now time.Time) {
	item := t.findItem(id)
	if item == nil {
		return
	}
	item.SnoozedUntil = nil
	if duration > 0 {
		until := now.Add(duration)
		item.SnoozedUntil = &until
	}
	item.ReminderRevision++
}

func (t *Tracker) findItem(id string) *session.AttentionItem {
	for i := range t.forwarded {
		if t.forwarded[i].ID == id {
			return &t.forwarded[i]
		}
	}
	for i := range t.entries {
		if t.entries[i].item.ID == id {
			return &t.entries[i].item
		}
	}
	return nil
}

// Suppress binds trusted precedence to this observed form occurrence, so a
// closed explicit item cannot reappear as an inference from an unchanged frame.
func (t *Tracker) Suppress(source session.Session) {
	for i := range t.entries {
		if same(t.entries[i].source, source) {
			t.entries[i].suppressed = true
		}
	}
}

// ForgetSession is used only after an application-confirmed deletion receipt;
// ordinary enumeration absence must keep its separate uncertainty semantics.
func (t *Tracker) ForgetSession(id string) {
	t.forwarded = slices.DeleteFunc(t.forwarded, func(item session.AttentionItem) bool { return item.Source.ID == id })
	t.retiredForwarded = slices.DeleteFunc(t.retiredForwarded, func(event retiredForwardedEvent) bool { return event.sessionID == id })
	for i := len(t.entries) - 1; i >= 0; i-- {
		if t.entries[i].source.ID == id {
			t.remove(i)
		}
	}
}
