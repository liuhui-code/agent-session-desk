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
	} {
		t.Run(tc.text, func(t *testing.T) {
			ref, ok := AtByte(tc.text, strings.Index(tc.text, tc.hit))
			if ok != (tc.want != "") || (ok && ref.Text != tc.want) {
				t.Fatalf("got %q/%v want %q", ref.Text, ok, tc.want)
			}
		})
	}
}
