package backend

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/session"
	"golang.org/x/sys/windows"
)

func TestWindowsCommandPhysicalLaunchBoundary(t *testing.T) {
	l := session.Launch{Executable: `C:\test space\agent.cmd`, Args: []string{"", "with spaces", "%PATH%"}, Env: []string{"KEY=value"}, Dir: `C:\test`}
	before := l
	got, err := physicalLaunch("psmux", l)
	system, _ := windows.GetSystemDirectory()
	if err != nil || !strings.EqualFold(got.Executable, filepath.Join(system, "cmd.exe")) ||
		!reflect.DeepEqual(got.Args, []string{"/d", "/v:off", "/c", "%ASD_INTERNAL_BATCH%"}) ||
		got.Env[len(got.Env)-1] != `ASD_INTERNAL_BATCH="C:\test space\agent.cmd" "" "with spaces" %PATH%` {
		t.Fatalf("physical command: %#v %v", got, err)
	}
	got.Env[0] = "changed"
	if !reflect.DeepEqual(l, before) || l.Env[0] != "KEY=value" {
		t.Fatal("logical launch mutated")
	}
	for _, ext := range []string{".exe", ".com"} {
		direct := l
		direct.Executable = `C:\agent` + ext
		got, err := physicalLaunch("psmux", direct)
		if err != nil || !reflect.DeepEqual(got, direct) {
			t.Fatal("direct executable changed", got, err)
		}
	}
	for _, invalid := range []session.Launch{
		{Executable: l.Executable, Args: []string{"private\r\n"}},
		{Executable: l.Executable, Args: []string{strings.Repeat("中", 8200)}},
		{Executable: l.Executable, Env: []string{"asd_internal_batch=private"}},
	} {
		if _, err := physicalLaunch("psmux", invalid); err == nil || strings.Contains(err.Error(), "private") {
			t.Fatal("invalid batch accepted or leaked", err)
		}
	}
}
