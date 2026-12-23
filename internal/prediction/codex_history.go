package prediction

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// CodexHistory uses a fresh local app-server for each read. The only RPCs
// after initialization inspect the exact thread ID and its newest turn.
type CodexHistory struct {
	Executable string
	Home       string
}

const (
	codexHistoryTimeout = 5 * time.Second
	codexHistoryFrame   = 256 << 10
)

func (source CodexHistory) Read(ctx context.Context, threadID string) (HistorySnapshot, error) {
	if !filepath.IsAbs(source.Executable) || !filepath.IsAbs(source.Home) || threadID == "" {
		return HistorySnapshot{}, errors.New("invalid Codex history source")
	}
	ctx, cancel := context.WithTimeout(ctx, codexHistoryTimeout)
	defer cancel()
	dir, err := os.MkdirTemp("", "asd-codex-history-")
	if err != nil {
		return HistorySnapshot{}, err
	}
	defer os.RemoveAll(dir)
	cmd := exec.CommandContext(ctx, source.Executable, "app-server")
	cmd.Env = append(predictionChildEnvironment(), "CODEX_HOME="+source.Home)
	cmd.Dir = dir
	var snapshot HistorySnapshot
	err = runJSONChild(ctx, cmd, codexHistoryFrame, func(stream *acpStream) error {
		stream.allowBareJSONRPC = true
		var err error
		snapshot, err = stream.readCodexTurn(threadID)
		return err
	})
	if err != nil {
		return HistorySnapshot{}, err
	}
	return snapshot, nil
}

func (s *acpStream) readCodexTurn(threadID string) (HistorySnapshot, error) {
	clientInfo := map[string]string{"name": "asd-prediction-history", "version": "1"}
	if err := s.call(1, "initialize", map[string]any{"clientInfo": clientInfo}, &struct{}{}); err != nil {
		return HistorySnapshot{}, err
	}
	if err := s.write.Encode(map[string]any{"jsonrpc": "2.0", "method": "initialized"}); err != nil {
		return HistorySnapshot{}, err
	}
	var metadata struct {
		Thread struct {
			ID     string
			Status struct{ Type string }
		}
	}
	if err := s.call(2, "thread/read", map[string]any{"threadId": threadID, "includeTurns": false}, &metadata); err != nil {
		return HistorySnapshot{}, err
	}
	if metadata.Thread.ID != threadID || (metadata.Thread.Status.Type != "idle" && metadata.Thread.Status.Type != "notLoaded") {
		return HistorySnapshot{}, errors.New("Codex history identity or status unavailable")
	}
	var page json.RawMessage
	args := map[string]any{"threadId": threadID, "limit": 1, "sortDirection": "desc", "itemsView": "full"}
	if err := s.call(3, "thread/turns/list", args, &page); err != nil {
		return HistorySnapshot{}, err
	}
	return projectCodexTurn(page, threadID)
}
