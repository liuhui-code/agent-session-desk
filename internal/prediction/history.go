package prediction

import (
	"context"
	"errors"
)

type HistoryReader interface {
	Read(context.Context, string) (HistorySnapshot, error)
}

// BoundHistory is an operator-supplied association, scoped to exactly one ASD
// Run. A snapshot is context for copying suggestions, never draft authority.
type BoundHistory struct {
	SessionID, RunID, ThreadID string
	Reader                     HistoryReader
}

func (h BoundHistory) Matches(target Target) bool {
	return h.Reader != nil && h.ThreadID != "" && h.SessionID != "" && h.RunID != "" &&
		h.SessionID == target.SessionID && h.RunID == target.RunID
}

func (h BoundHistory) Predict(ctx context.Context, target Target, provider Provider) (string, HistoryStamp, error) {
	if !h.Matches(target) {
		return "", HistoryStamp{}, errors.New("no history binding for this Run")
	}
	before, err := h.read(ctx)
	if err != nil {
		return "", HistoryStamp{}, err
	}
	text, err := provider.Predict(ctx, Conversation{Transcript: before.Transcript})
	if err != nil {
		return "", HistoryStamp{}, err
	}
	if err := ValidateText(text); err != nil {
		return "", HistoryStamp{}, err
	}
	after, err := h.read(ctx)
	if err != nil {
		return "", HistoryStamp{}, err
	}
	if before != after {
		return "", HistoryStamp{}, errors.New("prediction history changed during generation")
	}
	return text, before.Stamp, nil
}

func (h BoundHistory) read(ctx context.Context) (HistorySnapshot, error) {
	if err := ctx.Err(); err != nil {
		return HistorySnapshot{}, err
	}
	snapshot, err := h.Reader.Read(ctx, h.ThreadID)
	if err != nil {
		return HistorySnapshot{}, err
	}
	if err := ctx.Err(); err != nil {
		return HistorySnapshot{}, err
	}
	if snapshot.Stamp.ThreadID != h.ThreadID || snapshot.Stamp.TurnID == "" || snapshot.Transcript == "" {
		return HistorySnapshot{}, errors.New("no completed history for the bound thread")
	}
	return snapshot, nil
}
