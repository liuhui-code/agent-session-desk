package profiles

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestDocumentedCompleteExampleUsesRealDecoderAndExpectedWindowsStrings(t *testing.T) {
	lib, err := Load(filepath.Join("..", "..", "docs", "examples", FileName))
	if err != nil || lib.Version != SchemaVersion || len(lib.Profiles) != 4 {
		t.Fatal("example invalid", lib, err)
	}
	if lib.Profiles[0].ID != "plain-shell" || lib.Profiles[0].Dir != "" || lib.Profiles[0].Command != "" {
		t.Fatal("default example changed")
	}
	if lib.Profiles[1].Dir != `C:\Projects\中文 app` || lib.Profiles[2].Dir != `\\fileserver\team\agent-project` {
		t.Fatal("Windows path escaping changed", lib)
	}
	want := `Write-Output 'hello "world"'; & "C:\Program Files\Tool\tool.exe" --flag`
	if lib.Profiles[3].Command != want || strings.ContainsAny(lib.Profiles[3].Command, "\r\n") {
		t.Fatal("documented command escaping changed", lib.Profiles[3].Command)
	}
}
