package prediction

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

type historyReadFunc func(context.Context, string) (HistorySnapshot, error)

func (f historyReadFunc) Read(ctx context.Context, thread string) (HistorySnapshot, error) {
	return f(ctx, thread)
}

type predictFunc func(context.Context, Conversation) (string, error)

func (f predictFunc) Predict(ctx context.Context, input Conversation) (string, error) {
	return f(ctx, input)
}

func TestBoundHistoryRequiresOriginalRunAndStableContext(t *testing.T) {
	one := HistorySnapshot{Stamp: HistoryStamp{ThreadID: "thread", TurnID: "one", Digest: [32]byte{1}}, Transcript: "用户：问\n助手：答"}
	for _, tc := range []struct {
		name          string
		run           string
		first, second HistorySnapshot
		steps         []string
		success       bool
	}{
		{"exact", "run", one, one, []string{"read", "predict", "read"}, true},
		{"replacement Run", "new", one, one, nil, false},
		{"foreign thread", "run", HistorySnapshot{Stamp: HistoryStamp{ThreadID: "other", TurnID: "one"}, Transcript: "foreign"}, one, []string{"read"}, false},
		{"unknown newest", "run", HistorySnapshot{}, one, []string{"read"}, false},
		{"newer completed turn", "run", one, HistorySnapshot{Stamp: HistoryStamp{ThreadID: "thread", TurnID: "two"}, Transcript: one.Transcript}, []string{"read", "predict", "read"}, false},
		{"changed text with same turn", "run", one, HistorySnapshot{Stamp: HistoryStamp{ThreadID: "thread", TurnID: "one", Digest: [32]byte{2}}, Transcript: "changed"}, []string{"read", "predict", "read"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var steps []string
			h := BoundHistory{SessionID: "session", RunID: "run", ThreadID: "thread", Reader: historyReadFunc(func(_ context.Context, id string) (HistorySnapshot, error) {
				if id != "thread" {
					t.Fatalf("read wrong thread: %s", id)
				}
				steps = append(steps, "read")
				if len(steps) == 1 {
					return tc.first, nil
				}
				return tc.second, nil
			})}
			provider := predictFunc(func(_ context.Context, c Conversation) (string, error) {
				steps = append(steps, "predict")
				if c.Transcript != one.Transcript {
					t.Fatalf("unexpected context: %q", c.Transcript)
				}
				return "继续验证", nil
			})
			text, stamp, err := h.Predict(context.Background(), Target{SessionID: "session", RunID: tc.run}, provider)
			if !reflect.DeepEqual(steps, tc.steps) || (err == nil) != tc.success {
				t.Fatalf("steps %v, result %q, error %v", steps, text, err)
			}
			if tc.success && (text != "继续验证" || stamp != one.Stamp) {
				t.Fatalf("unbound suggestion %q, %+v", text, stamp)
			}
		})
	}
}

func TestBoundHistoryCancellationBeforeModelEgress(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	h := BoundHistory{SessionID: "session", RunID: "run", ThreadID: "thread", Reader: historyReadFunc(func(context.Context, string) (HistorySnapshot, error) {
		cancel()
		return HistorySnapshot{Stamp: HistoryStamp{ThreadID: "thread", TurnID: "one", Digest: [32]byte{1}}, Transcript: "history"}, nil
	})}
	provider := predictFunc(func(context.Context, Conversation) (string, error) {
		t.Fatal("cancelled read sent history to model")
		return "", nil
	})
	if _, _, err := h.Predict(ctx, Target{SessionID: "session", RunID: "run"}, provider); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
