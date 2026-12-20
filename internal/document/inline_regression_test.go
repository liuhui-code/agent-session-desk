package document

import (
	"strings"
	"testing"
)

func TestInlineProseReferencesHaveLocalBoundaries(t *testing.T) {
	for _, tc := range []struct{ text, hit, want string }{
		{`已完成实现/测试；文档：C:\work\plan.md，请查看。`, "plan", `C:\work\plan.md`},
		{`说明：docs/plan.md，后续再讨论。`, "plan", "docs/plan.md"},
		{`See [one](docs/one.md), then docs/two.md now`, "two", "docs/two.md"},
		{`Example [broken](docs/(old)plan.md), then docs/two.md now`, "two", "docs/two.md"},
		{`Example [broken](docs/(old)plan.md)`, "plan", ""},
		{`Open C:\work space\plan.md`, "plan", ""},
		{`Open C:\work\draft，plan.md`, "plan", ""},
		{`Open C:\work folder：plan.md`, "plan", ""},
		{`Before [notes](docs/plan.md) after`, "notes", "docs/plan.md"},
		{`Checked src/main.go then open docs/plan.md for details`, "plan", "docs/plan.md"},
		{`Finished C:\work\build.log; output (C:\work\plan.md), please review`, "plan", `C:\work\plan.md`},
		{`Wrote docs/plan.md, docs/other.md; both ready`, "other", "docs/other.md"},
		{`In /tmp/project (docs/plan.md) is the plan`, "plan", "docs/plan.md"},
		{`Open 'C:\work space\plan (draft).md', then continue`, "draft", `C:\work space\plan (draft).md`},
		{`See [plan](<C:/work space/plan (draft).md>), next`, "draft", `C:/work space/plan (draft).md`},
		{`见“docs/plan.md”，请看`, "plan", `docs/plan.md`},
		{`产物（C:\work\plan.md），请看`, "plan", `C:\work\plan.md`},
		{`打开 C:\work\project then open docs/plan.md`, "plan", ""},
		{`C:\work\(folder)\plan.md`, "plan", ""},
		{`Checked C:\work\new folder\draft notes.md`, "notes", ""},
	} {
		t.Run(tc.text, func(t *testing.T) {
			ref, ok := AtByte(tc.text, strings.Index(tc.text, tc.hit))
			if ok != (tc.want != "") || (ok && ref.Text != tc.want) {
				t.Fatalf("got %q/%v want %q", ref.Text, ok, tc.want)
			}
		})
	}
}
