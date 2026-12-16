package shellintegration

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestReaderBridgeUsesExactPackagedMethodSignature(t *testing.T) {
	binary := os.Getenv("ASD_TEST_PWSH")
	if binary == "" {
		t.Skip("ASD_TEST_PWSH required for real packaged assembly")
	}
	manifest, err := Ensure(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	// Enforce exact parameter identity rather than the host runtime's optional
	// bool -> Nullable<bool> binder conversion. The underlying type is the real
	// packaged PSReadLine type. This is a portable contract, not Windows execution.
	script := `
$ErrorActionPreference = 'Stop'
Add-Type @'
using System;
using System.Reflection;
public class ASDStrictReaderType : TypeDelegator {
 public ASDStrictReaderType(Type type) : base(type) {}
 protected override MethodInfo GetMethodImpl(string name, BindingFlags flags,
  Binder binder, CallingConventions calls, Type[] types, ParameterModifier[] mods) {
  foreach (var method in typeImpl.GetMethods(flags)) {
   if (method.Name != name) continue;
   var pars = method.GetParameters();
   if (pars.Length != types.Length) continue;
   bool match = true;
   for (int i = 0; i < pars.Length; i++) match &= pars[i].ParameterType == types[i];
   if (match) return method;
  }
  return null;
 }
}
'@
`
	script += "Import-Module -Name '" + strings.ReplaceAll(manifest, "'", "''") + "' -Global -Force -ErrorAction Stop\n"
	script += "$actual = (Get-Command PSReadLine\\Get-PSReadLineOption).ImplementingType.Assembly.GetType('Microsoft.PowerShell.PSConsoleReadLine', $true)\n"
	bridge := readerBridge
	for _, line := range strings.Split(readerBridge, "\n") {
		if strings.HasPrefix(line, "$readerType = ") {
			bridge = strings.Replace(bridge, line, "$readerType = [ASDStrictReaderType]::new($actual)", 1)
			break
		}
	}
	if bridge == readerBridge {
		t.Fatal("reader type seam not found")
	}
	script += bridge + "\n"
	script += `if ($reader.GetParameters()[2].ParameterType -ne [Nullable[bool]]) { throw 'Wrong ABI' }
if (-not (Test-Path Function:PSConsoleHostReadLine)) { throw 'Reader not installed' }
'EXACT_READER_OK'
`
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, "-NoLogo", "-NoProfile", "-NonInteractive", "-EncodedCommand", encodeCommand(script))
	output, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(output), "EXACT_READER_OK") {
		t.Fatalf("exact reader signature: %v\n%s", err, output)
	}
}
