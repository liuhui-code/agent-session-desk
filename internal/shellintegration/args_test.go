package shellintegration

import (
	"encoding/base64"
	"strings"
	"testing"
	"unicode/utf16"
)

func encodeBody(s string) string {
	u := utf16.Encode([]rune(s))
	b := make([]byte, 2*len(u))
	for i, v := range u {
		b[2*i] = byte(v)
		b[2*i+1] = byte(v >> 8)
	}
	return base64.StdEncoding.EncodeToString(b)
}
func TestPrepareArgsPreservesStartupAndCaller(t *testing.T) {
	original := "$global:Marker = '中文😀'; Write-Output \"literal '$x'\""
	args := []string{"-NoLogo", "-NoProfile", "-NoExit", "-EncodedCommand", encodeBody(original)}
	got, ok, err := PrepareArgs(`C:\Program Files\PowerShell\7\pwsh.exe`, args, "# bootstrap")
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	if got[4] != encodeBody("# bootstrap\n"+original) {
		t.Fatal("startup body changed")
	}
	got[0] = "changed"
	if args[0] != "-NoLogo" {
		t.Fatal("mutated caller")
	}
}
func TestPrepareArgsOnlyOrdinaryInteractivePowerShell(t *testing.T) {
	for _, tt := range []struct {
		exe  string
		args []string
		want bool
	}{
		{"powershell.exe", nil, true}, {"pwsh", []string{"-noprofile"}, true},
		{"POWERSHELL.EXE", []string{"-NOEXIT"}, true},
		{"codex", nil, false}, {"cmd.exe", nil, false}, {"sh", nil, false},
		{"powershell.exe", []string{"-File", "script.ps1"}, false},
		{"pwsh", []string{"-NoExit", "-Command", "codex"}, false},
		{"pwsh", []string{"-NonInteractive"}, false}, {"pwsh", []string{"-ExecutionPolicy", "Bypass"}, false},
		{"pwsh", []string{"-EncodedCommand", encodeBody("codex")}, false},
	} {
		t.Run(tt.exe+strings.Join(tt.args, "_"), func(t *testing.T) {
			got, ok, err := PrepareArgs(tt.exe, tt.args, "# init")
			if err != nil || ok != tt.want {
				t.Fatal(ok, err)
			}
			if ok && got[len(got)-2] != "-EncodedCommand" {
				t.Fatal(got)
			}
		})
	}
}
func TestPrepareArgsRejectsMalformedAndOversizedBodies(t *testing.T) {
	for _, b := range []string{"***", base64.StdEncoding.EncodeToString([]byte{1}), base64.StdEncoding.EncodeToString([]byte{0, 0xd8}), base64.StdEncoding.EncodeToString([]byte{0, 0xdc})} {
		if _, _, err := PrepareArgs("powershell.exe", []string{"-NoExit", "-EncodedCommand", b}, "# init"); err == nil {
			t.Fatal("invalid encoding accepted")
		}
	}
	if _, _, err := PrepareArgs("powershell.exe", nil, strings.Repeat("x", 20000)); err == nil {
		t.Fatal("oversized bootstrap accepted")
	}
}
