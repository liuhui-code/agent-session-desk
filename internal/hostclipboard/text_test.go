package hostclipboard

import (
	"strings"
	"testing"
	"unicode/utf16"
)

func TestBoundedUnicodeClipboardDecode(t *testing.T) {
	for _, s := range []string{"", "中文 👩‍💻\r\nsecond\tline", strings.Repeat("a", MaxBytes)} {
		units := append(utf16.Encode([]rune(s)), 0)
		got, err := decodeText(units)
		if err != nil || got != s {
			t.Fatal("clipboard text changed", err)
		}
	}
	for _, units := range [][]uint16{{'x'}, {0xd800, 0}, {0xdc00, 0}, append(utf16.Encode([]rune(strings.Repeat("中", MaxBytes/3+1))), 0)} {
		if _, err := decodeText(units); err == nil {
			t.Fatal("invalid/oversize clipboard accepted")
		}
	}
}

func TestNativeClipboardUsesHostControlFiltering(t *testing.T) {
	units := append(utf16.Encode([]rune("a\x03\x1bb\x7f\u0085\t\r\nc")), 0)
	got, err := decodeText(units)
	if err != nil || got != "ab\t\r\nc" {
		t.Fatalf("unsafe clipboard control or newline changed: %q %v", got, err)
	}
}
