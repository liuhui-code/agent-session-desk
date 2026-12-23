package prediction

import (
	"context"
	"testing"
	"time"
)

type editorHistoryReader struct{ turn string }

func (r editorHistoryReader) Read(context.Context, string) (HistorySnapshot, error) {
	return HistorySnapshot{Stamp: HistoryStamp{ThreadID: "thread", TurnID: r.turn}, Transcript: "public context"}, nil
}

type editorCountingProvider struct{ n *int }

func (p editorCountingProvider) Predict(context.Context, Conversation) (string, error) {
	*p.n++
	return "下一条指令", nil
}

func TestEditorEventMustMatchHistoryBeforeACP(t *testing.T) {
	h := BoundHistory{SessionID: "session", RunID: "run", ThreadID: "thread", Reader: editorHistoryReader{"new"}}
	target := Target{SessionID: h.SessionID, RunID: h.RunID}
	calls := 0
	p := editorCountingProvider{&calls}
	if _, _, err := h.ForTurn("old").Predict(context.Background(), target, p); err == nil || calls != 0 {
		t.Fatal("stale event sent history to the model", calls, err)
	}
	if _, _, err := h.ForTurn("new").Predict(context.Background(), target, p); err != nil || calls != 1 {
		t.Fatal("active completed turn could not predict", calls, err)
	}
}

func TestEditorObservationRequiresAnEmptyEditableRegion(t *testing.T) {
	now := time.Now()
	e := EditorState{EditorReport: EditorReport{ThreadID: "thread", TurnID: "turn", Revision: 1, Ready: true,
		X: 4, Y: 2, Width: 16, Height: 8, Cells: 12}, ObservedAt: now}
	if !e.EditorReport.Valid() || !e.Fresh(now) {
		t.Fatal("valid editor observation rejected")
	}
	e.Cells++
	if e.EditorReport.Valid() || e.Fresh(now.Add(EditorTTL)) {
		t.Fatal("out-of-viewport region or expired state accepted")
	}
}
