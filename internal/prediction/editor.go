package prediction

import (
	"context"
	"errors"
	"strings"
	"time"
)

const EditorTTL = 30 * time.Second

// EditorReport is emitted by an integrated native editor. Ready asserts a
// completed turn and an empty, editable, non-composing draft with no pending
// interaction. The rectangle is pane-relative and limited to one input row. Placeholder
// optionally identifies decorative native text inside that rectangle.
type EditorReport struct {
	ThreadID    string `json:"thread_id"`
	TurnID      string `json:"turn_id"`
	Revision    uint64 `json:"revision"`
	Ready       bool   `json:"ready"`
	X           int    `json:"x"`
	Y           int    `json:"y"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	Cells       int    `json:"cells"`
	Placeholder string `json:"placeholder,omitempty"`
}

func editorIdentifier(s string) bool {
	return len(s) > 0 && len(s) <= 128 && !strings.ContainsFunc(s, func(r rune) bool {
		return !(r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r == '-' || r == '_' || r == '.')
	})
}

func (r EditorReport) Valid() bool {
	if !editorIdentifier(r.ThreadID) || !editorIdentifier(r.TurnID) || r.Revision == 0 {
		return false
	}
	if !r.Ready {
		return r.X == 0 && r.Y == 0 && r.Width == 0 && r.Height == 0 && r.Cells == 0 && r.Placeholder == ""
	}
	if r.Placeholder != "" && (len(r.Placeholder) > 128 || ValidateText(r.Placeholder) != nil) {
		return false
	}
	return r.Width > 0 && r.Width <= 4096 && r.Height > 0 && r.Height <= 4096 &&
		r.X >= 0 && r.X < r.Width && r.Y >= 0 && r.Y < r.Height && r.Cells > 0 && r.Cells <= r.Width-r.X
}

type EditorState struct {
	EditorReport
	SessionID  string    `json:"session_id"`
	RunID      string    `json:"run_id"`
	ObservedAt time.Time `json:"observed_at"`
}

func (s EditorState) Fresh(now time.Time) bool {
	return !s.ObservedAt.After(now) && now.Before(s.ObservedAt.Add(EditorTTL))
}

// EditorSource supplies readiness and placement only. It returns no conversation
// text and grants no authority to write.
type EditorSource func(context.Context) (EditorState, error)

// EditorPaste is a user-confirmed insertion request. The native editor must
// atomically revalidate the observation and target at the point of insertion.
type EditorPaste struct {
	Target Target
	Editor EditorState
	Text   string
}

// ForTurn fences both read-only history reads to the editor's completed turn.
func (h BoundHistory) ForTurn(turn string) BoundHistory {
	h.Reader = editorTurnReader{reader: h.Reader, turn: turn}
	return h
}

type editorTurnReader struct {
	reader HistoryReader
	turn   string
}

func (r editorTurnReader) Read(ctx context.Context, thread string) (HistorySnapshot, error) {
	if r.reader == nil || !editorIdentifier(r.turn) {
		return HistorySnapshot{}, errors.New("prediction turn unavailable")
	}
	snapshot, err := r.reader.Read(ctx, thread)
	if err == nil && snapshot.Stamp.TurnID != r.turn {
		err = errors.New("prediction turn does not match editor")
	}
	return snapshot, err
}
