package formwatch

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/liuhui-code/agent-session-desk/internal/session"
)

func devecoText(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("testdata/deveco-contract-" + name + ".txt")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestDevEcoFormContractsForegroundAndPassive(t *testing.T) {
	for _, name := range []string{"permission", "permission-narrow", "question", "question-review", "always", "reject"} {
		t.Run(name, func(t *testing.T) {
			text := devecoText(t, name)
			s := screen(strings.Split(strings.TrimSuffix(text, "\n"), "\n")...)
			s.Cursor.Visible = false
			if _, f, k := detect(s); !f || !k {
				t.Fatal("foreground form missed")
			}
			o := ScanVisible(text)
			if !o.Found || !o.Known {
				t.Fatal("passive form missed")
			}
		})
	}
}

func TestDevEcoStableLifecycleAndApprovalKind(t *testing.T) {
	var tr Tracker
	s, now := source(1), time.Unix(1000, 0)
	text := devecoText(t, "permission")
	observe := func(text string, seconds int) {
		tr.ObserveResult(s, ScanVisible(text), now.Add(time.Duration(seconds)*time.Second))
	}
	observe(text, 0)
	if len(tr.Items([]session.Session{s})) != 0 {
		t.Fatal("transient form notified")
	}
	observe(text, 1)
	items := tr.Items([]session.Session{s})
	if len(items) != 1 || items[0].Kind != "approval" || !items[0].Inferred {
		t.Fatal("missing inferred approval", items)
	}
	id := items[0].ID
	observe(text, 2)
	if tr.Items([]session.Session{s})[0].ID != id {
		t.Fatal("duplicate occurrence")
	}
	observe("┃ △ Permission required\n", 3)
	observe("┃ △ Permission required\n", 4)
	if len(tr.Items([]session.Session{s})) != 1 {
		t.Fatal("incomplete read resolved form")
	}
	observe("PS> \n", 5)
	observe("PS> \n", 6)
	if len(tr.Items([]session.Session{s})) != 0 {
		t.Fatal("answered form retained")
	}
	observe(text, 7)
	observe(text, 8)
	if tr.Items([]session.Session{s})[0].ID == id {
		t.Fatal("new request reused identity")
	}
}

func TestDevEcoSelectionSidebarAndSupportedQuestionVariants(t *testing.T) {
	text := devecoText(t, "question")
	base := ScanVisible(text)
	for name, text := range map[string]string{
		"selected": strings.ReplaceAll(text, "1. 本地开发", "1. 本地开发✓"),
		"sidebar":  strings.ReplaceAll(text, "\n", " │ unrelated sidebar\n"),
	} {
		t.Run(name, func(t *testing.T) {
			o := ScanVisible(text)
			if !o.Found || o.Digest != base.Digest {
				t.Fatal("selection or sidebar changed request identity")
			}
		})
	}
	for name, text := range map[string]string{
		"no custom":          strings.ReplaceAll(text, "3. Type your own answer", "3. 生产环境"),
		"single custom":      "┃ 请给出路径\n┃ 1. Type your own answer\n┃ ↑↓ select enter submit esc dismiss\n",
		"multi":              strings.ReplaceAll(strings.ReplaceAll(text, "1. 本地开发", "1. [✓] 本地开发"), "enter submit", "enter toggle"),
		"multiple questions": strings.ReplaceAll(strings.ReplaceAll(text, "┃ 选择", "┃ 环境 目录 Confirm\n┃ 选择"), "↑↓ select", "⇆ tab ↑↓ select"),
	} {
		t.Run(name, func(t *testing.T) {
			if !ScanVisible(text).Found {
				t.Fatal("supported question variant missed")
			}
		})
	}
}

func TestDevEcoNativeSidebarWithoutSeparatorDoesNotChangeIdentity(t *testing.T) {
	text := devecoText(t, "question")
	var wide strings.Builder
	for _, line := range strings.Split(strings.TrimSuffix(text, "\n"), "\n") {
		wide.WriteString(line + strings.Repeat(" ", 96-ansi.StringWidth(line)) + "侧栏数据\n")
	}
	wide.WriteString(strings.Repeat(" ", 96) + "More sidebar data\n")
	base, withSidebar := ScanVisible(text), ScanVisible(wide.String())
	if !withSidebar.Found || withSidebar.Digest != base.Digest {
		t.Fatal("native sidebar hid or duplicated form")
	}
	frame := screen(strings.Split(strings.TrimSuffix(wide.String(), "\n"), "\n")...)
	frame.Width = 160
	if _, f, k := detect(frame); !f || !k {
		t.Fatal("wide foreground form missed")
	}
}

func TestDevEcoIncompleteQuestionIsUncertaintyNotResolution(t *testing.T) {
	var tr Tracker
	s, now := source(1), time.Unix(1000, 0)
	text := devecoText(t, "question")
	for i, text := range []string{text, text, strings.ReplaceAll(text, "enter submit  esc dismiss", "enter sub"), strings.ReplaceAll(text, "enter submit  esc dismiss", "enter sub")} {
		tr.ObserveResult(s, ScanVisible(text), now.Add(time.Duration(i)*time.Second))
	}
	if len(tr.Items([]session.Session{s})) != 1 {
		t.Fatal("incomplete question cleared reminder")
	}
}

func TestDevEcoRejectsOutputExamplesAndIncompleteForms(t *testing.T) {
	permission := devecoText(t, "permission")
	question := devecoText(t, "question")
	for name, text := range map[string]string{
		"prose":          "Permission required\nAllow once Allow always Reject\nenter confirm\n",
		"question prose": "Choose one?\n1. A\n2. B\nenter submit esc dismiss\n",
		"fenced":         "```text\n" + permission,
		"example":        "Example:\n" + permission,
		"panel example":  strings.ReplaceAll(permission, "┃ △", "┃ Example:\n┃ △"),
		"quoted":         "> " + strings.ReplaceAll(permission, "\n", "\n> "),
		"old output":     permission + "PS> \n",
		"no options":     "┃ △ Permission required\n┃ ⇆ select enter confirm\n",
		"incomplete":     strings.ReplaceAll(permission, "enter confirm", "enter conf"),
		"question gap":   strings.ReplaceAll(question, "2. ", "4. "),
	} {
		t.Run(name, func(t *testing.T) {
			if ScanVisible(text).Found {
				t.Fatal("non-form notified")
			}
		})
	}
}
