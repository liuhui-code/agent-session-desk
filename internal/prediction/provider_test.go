package prediction

import (
	"context"
	"strings"
	"testing"
)

func TestSampleProviderAndSingleLine(t *testing.T) {
	text, err := (Mock{}).Predict(context.Background(), FixedSample())
	if err != nil || text != "请补充空结果与取消场景的测试，并运行相关测试。" {
		t.Fatalf("mock: %q %v", text, err)
	}
	for _, text := range []string{"", " ", "\n", "x\ny", "x\ry", "x\ty", "x\x1b", "x\u0085", "x\u2029", "\xff", strings.Repeat("界", 400)} {
		if ValidateText(text) == nil {
			t.Errorf("accepted %q", text)
		}
	}
	if err := ValidateText("检查中文和 👩‍💻"); err != nil {
		t.Fatal(err)
	}
}
