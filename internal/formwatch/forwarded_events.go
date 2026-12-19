package formwatch

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

const maxRetiredForwardedEvents = 256

type retiredForwardedEvent struct {
	id, sessionID string
}

type forwardedEvent struct {
	Type       string `json:"type"`
	Properties struct {
		SessionID string `json:"sessionID"`
		ID        string `json:"id"`
		RequestID string `json:"requestID"`
	} `json:"properties"`
}

// ObserveForwarded filters the visible contents of an accepted live frame. Its
// output is a local inference, and the source can never grant execution rights.
func (t *Tracker) ObserveForwarded(source session.Session, screen terminal.Screen, now time.Time) bool {
	if source.TerminalState != session.TerminalAvailable || source.PaneExit != nil {
		return false
	}
	changed := false
	for _, e := range forwardedEvents(screen) {
		kind, request, closing := e.request()
		key := sha256.Sum256([]byte(strings.Join([]string{
			source.ID, source.RunID, source.BackendID, kind, e.Properties.SessionID, request,
		}, "\x00")))
		id := hex.EncodeToString(key[:16])
		index := slices.IndexFunc(t.forwarded, func(item session.AttentionItem) bool { return item.ID == id })
		if closing {
			t.retireForwarded(id, source.ID)
			if index >= 0 {
				t.forwarded = slices.Delete(t.forwarded, index, index+1)
				changed = true
			}
			continue
		}
		if index >= 0 || len(t.forwarded) >= MaxForms ||
			slices.Contains(t.retiredForwarded, retiredForwardedEvent{id, source.ID}) {
			continue
		}
		t.forwarded = append(t.forwarded, session.AttentionItem{
			AttentionEvent: session.AttentionEvent{ID: id, Version: 1, Kind: kind, State: "pending",
				Title:  "Possible terminal " + kind + " (inferred; verify)",
				Detail: "This reminder comes from the forwarded screen. Check the original terminal."},
			Source: source, Inferred: true, CreatedAt: now, UpdatedAt: now,
		})
		changed = true
	}
	return changed
}

func (t *Tracker) retireForwarded(id, sessionID string) {
	retired := retiredForwardedEvent{id, sessionID}
	if slices.Contains(t.retiredForwarded, retired) {
		return
	}
	if len(t.retiredForwarded) == maxRetiredForwardedEvents {
		copy(t.retiredForwarded, t.retiredForwarded[1:])
		t.retiredForwarded = t.retiredForwarded[:maxRetiredForwardedEvents-1]
	}
	t.retiredForwarded = append(t.retiredForwarded, retired)
}

func (e forwardedEvent) request() (kind, request string, closing bool) {
	switch e.Type {
	case "question.asked":
		return "question", e.Properties.ID, false
	case "question.replied", "question.rejected":
		return "question", e.Properties.RequestID, true
	case "permission.asked":
		return "approval", e.Properties.ID, false
	case "permission.replied":
		return "approval", e.Properties.RequestID, true
	default:
		return "", "", false
	}
}

func forwardedEvents(screen terminal.Screen) []forwardedEvent {
	if screen.CopyMode || screen.ScrollbackOffset != 0 || screen.CopyPrompt != nil ||
		screen.Width < 1 || screen.Width > terminal.MaxWidth || screen.Height < 1 ||
		screen.Height > terminal.MaxHeight || screen.RowCount() > screen.Height {
		return nil
	}
	var events []forwardedEvent
	var pending, fence string
	bytes, runs := 0, 0
	for y := range screen.RowCount() {
		row := screen.RowAt(y)
		var line strings.Builder
		width := 0
		for j := range row.RunCount() {
			r := row.RunAt(j)
			runs++
			if line.Len()+len(r.Text) > MaxScanBytes || runs > maxScanRuns || !utf8.ValidString(r.Text) ||
				r.Flags&64 != 0 || strings.IndexFunc(r.Text, unicode.IsControl) >= 0 {
				return nil
			}
			width += r.Width
			line.WriteString(r.Text)
		}
		value := strings.TrimRight(line.String(), " ")
		bytes += len(value)
		if bytes > MaxScanBytes {
			return nil
		}
		trimmed := strings.TrimSpace(value)
		if fence != "" {
			if strings.HasPrefix(trimmed, fence) {
				fence = ""
			}
			continue
		}
		if len(trimmed) >= 3 && (strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~")) {
			fence, pending = trimmed[:3], ""
			continue
		}
		if pending == "" && !strings.HasPrefix(trimmed, "{") {
			continue
		}
		pending += value
		var e forwardedEvent
		if strings.HasSuffix(trimmed, "}") && json.Unmarshal([]byte(pending), &e) == nil {
			kind, request, _ := e.request()
			if kind != "" && validForwardedID(request) && validForwardedID(e.Properties.SessionID) {
				events = append(events, e)
			}
			pending = ""
		} else if width != screen.Width || len(value) != line.Len() {
			// The runtime pads hard-ended rows with blank cells. A
			// continuation requires content at the last visible column.
			pending = ""
		}
	}
	return events
}

func validForwardedID(id string) bool {
	return id != "" && len(id) <= 256 && strings.IndexFunc(id, unicode.IsControl) < 0
}
