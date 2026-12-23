package prediction

import (
	"encoding/json"
	"strings"
	"testing"
)

const codexCompletedPage = `{"data":[{"id":"turn-A","status":"completed","itemsView":"full","completedAt":1797952903,"error":null,"items":[{"id":"user","type":"userMessage","content":[{"type":"text","text":"检查取消功能"},{"type":"image","url":"private-image"}]},{"id":"command","type":"commandExecution","aggregatedOutput":"private-tool-output"},{"id":"reasoning","type":"reasoning","text":"private-thought"},{"id":"comment","type":"agentMessage","phase":"commentary","text":"private-commentary"},{"id":"assistant","type":"agentMessage","phase":"final_answer","text":"取消场景还没有测试。"}]}]}`

func TestCodexProjectOnlyLatestCompletedDialogue(t *testing.T) {
	project := func(s string) HistorySnapshot {
		t.Helper()
		snapshot, err := projectCodexTurn(json.RawMessage(s), "thread")
		if err != nil {
			t.Fatal(err)
		}
		return snapshot
	}
	old := project(codexCompletedPage)
	if old.Transcript != "用户：检查取消功能\n助手：取消场景还没有测试。" || old.Stamp.ThreadID != "thread" || old.Stamp.TurnID != "turn-A" || old.Stamp.CompletedAt != 1797952903 {
		t.Fatalf("unexpected projection: %+v", old)
	}
	if project(strings.ReplaceAll(codexCompletedPage, "private-tool-output", "different")).Stamp != old.Stamp {
		t.Fatal("excluded tool output affected the checkpoint")
	}
	if project(strings.ReplaceAll(codexCompletedPage, "取消场景", "路径场景")).Stamp == old.Stamp {
		t.Fatal("edited assistant text reused the old checkpoint")
	}
	if project(strings.ReplaceAll(codexCompletedPage, `"id":"assistant"`, `"id":"replaced"`)).Stamp == old.Stamp {
		t.Fatal("edited item identity reused the old checkpoint")
	}
}

func TestCodexProjectionRefusesIncompleteOrOversize(t *testing.T) {
	for _, candidate := range []string{
		`{"data":[]}`, `{"data":[{},{}]}`, `{"data":[{"status":"completed"}]}`, "\xff",
		strings.ReplaceAll(codexCompletedPage, `"status":"completed"`, `"status":"inProgress"`),
		strings.ReplaceAll(codexCompletedPage, `"completedAt":1797952903`, `"completedAt":null`),
		strings.ReplaceAll(codexCompletedPage, `"status":"completed"`, `"status":"interrupted"`),
		strings.ReplaceAll(codexCompletedPage, `"error":null`, `"error":{}`),
		strings.ReplaceAll(codexCompletedPage, "final_answer", "commentary"),
		strings.ReplaceAll(codexCompletedPage, "检查取消功能", strings.Repeat("界", 4096)),
		strings.Repeat(" ", codexHistoryFrame+1),
	} {
		if _, err := projectCodexTurn(json.RawMessage(candidate), "thread"); err == nil {
			t.Fatalf("accepted invalid candidate of length %d", len(candidate))
		}
	}
}
