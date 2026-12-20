package formwatch

import (
	"os"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestCodeAgentQuestionRequiresCompleteCurrentForm(t *testing.T) {
	data, err := os.ReadFile("testdata/codeagent-question-synthetic.txt")
	if err != nil {
		t.Fatal(err)
	}
	codeAgentQuestionExample := strings.TrimSuffix(string(data), "\n")
	view := strings.Split(codeAgentQuestionExample, "\n")
	s := screen(view...)
	s.Cursor.Visible = false
	if _, found, _ := detect(s); !found {
		t.Fatal("active CodeAgent question was missed")
	}
	base := ScanVisible(codeAgentQuestionExample)
	if !base.Found || base.Kind != "question" {
		t.Fatal("passive CodeAgent question was missed")
	}
	for name, content := range map[string]string{
		"changed focus":  strings.NewReplacer(" ❯ 1.", "   1.", "   2.", " ❯ 2.").Replace(codeAgentQuestionExample),
		"wrapped footer": strings.Replace(codeAgentQuestionExample, " · Esc", " ·\n Esc", 1),
		"framed footer":  strings.Replace(codeAgentQuestionExample, " Enter to select", "┃ Enter to select", 1) + "\n╰──────╯",
	} {
		t.Run(name, func(t *testing.T) {
			o := ScanVisible(content)
			if !o.Found || o.Digest != base.Digest {
				t.Fatal("same CodeAgent question did not retain its identity")
			}
		})
	}
	for name, content := range map[string]string{
		"old menu":      codeAgentQuestionExample + "\n│ > Anything I can assist you with? │\n",
		"plain output":  strings.Replace(codeAgentQuestionExample, "❯", " ", 1),
		"truncated":     strings.TrimSuffix(codeAgentQuestionExample, " · Esc to cancel"),
		"quoted sample": "Example:\n" + codeAgentQuestionExample,
		"model menu":    "● AskUserQuestion\nAnswered\nSelect model\n❯ 1. Model A\n  2. Model B\nNavigate ↑ ↓ | Select enter | Back esc",
		"approval":      "● AskUserQuestion\nAnswered\nAllow this command?\n❯ 1. Allow once\n  2. Reject\nNavigate ↑ ↓ | Select enter | Back esc",
	} {
		t.Run(name, func(t *testing.T) {
			if ScanVisible(content).Found {
				t.Fatal("non-question produced a reminder")
			}
		})
	}
}

func TestPaddedNativeGridKeepsQuestionWithinVisibleScanBudget(t *testing.T) {
	lines := strings.Split(strings.TrimSuffix(devecoText(t, "question"), "\n"), "\n")
	const width, height = 240, 100
	rows := make([]string, height)
	copy(rows[height-len(lines):], lines)
	for i, row := range rows {
		rows[i] += strings.Repeat(" ", width-ansi.StringWidth(row))
	}
	s := screen(rows...)
	s.Width, s.Height, s.Cursor.Y, s.Cursor.Visible = width, height, height-1, false
	if _, found, known := detect(s); !found || !known {
		t.Fatal("native right padding consumed the budget for a visible question")
	}
}
