package prediction

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"
)

type HistoryStamp struct {
	ThreadID, TurnID string
	CompletedAt      int64
	Digest           [32]byte
}

type HistorySnapshot struct {
	Stamp      HistoryStamp
	Transcript string
}

type projectedMessage struct {
	ID, Role, Text string
}

func projectCodexTurn(raw json.RawMessage, threadID string) (HistorySnapshot, error) {
	if threadID == "" || len(raw) > codexHistoryFrame || !utf8.Valid(raw) {
		return HistorySnapshot{}, errors.New("invalid Codex turn page")
	}
	var page struct {
		Data []struct {
			ID, Status, ItemsView string
			CompletedAt           int64
			Error                 json.RawMessage
			Items                 []struct {
				ID, Type, Text, Phase string
				Content               []struct{ Type, Text string }
			}
		}
	}
	if err := json.Unmarshal(raw, &page); err != nil || len(page.Data) != 1 {
		return HistorySnapshot{}, errors.New("expected one Codex turn")
	}
	turn := page.Data[0]
	if turn.ID == "" || turn.Status != "completed" || turn.ItemsView != "full" || turn.CompletedAt <= 0 ||
		(len(turn.Error) != 0 && string(turn.Error) != "null") {
		return HistorySnapshot{}, errors.New("latest Codex turn is not available as completed")
	}
	var transcript strings.Builder
	var messages []projectedMessage
	user, answered := false, false
	for _, item := range turn.Items {
		var role, text string
		switch item.Type {
		case "userMessage":
			var blocks []string
			for _, block := range item.Content {
				if block.Type == "text" {
					blocks = append(blocks, block.Text)
				}
			}
			role, text = "用户", strings.Join(blocks, "\n")
		case "agentMessage":
			if item.Phase == "" || item.Phase == "final_answer" {
				role, text = "助手", item.Text
			}
		}
		if role == "" || strings.TrimSpace(text) == "" {
			continue
		}
		if item.ID == "" || len(item.ID) > 128 || transcript.Len()+len(role)+len(text)+len("：\n") > 8<<10 {
			return HistorySnapshot{}, errors.New("Codex dialogue exceeds its boundary")
		}
		if role == "用户" {
			user, answered = true, false
		} else if user {
			answered = true
		}
		if transcript.Len() != 0 {
			transcript.WriteByte('\n')
		}
		transcript.WriteString(role)
		transcript.WriteString("：")
		transcript.WriteString(text)
		messages = append(messages, projectedMessage{item.ID, role, text})
	}
	if !answered {
		return HistorySnapshot{}, errors.New("completed turn has no usable dialogue")
	}
	canonical, err := json.Marshal(messages)
	if err != nil {
		return HistorySnapshot{}, err
	}
	return HistorySnapshot{Stamp: HistoryStamp{ThreadID: threadID, TurnID: turn.ID, CompletedAt: turn.CompletedAt, Digest: sha256.Sum256(canonical)}, Transcript: transcript.String()}, nil
}
