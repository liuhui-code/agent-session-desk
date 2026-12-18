"""Execute the session script with PowerShell mocks; never read user history."""
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[1]
PWSH = os.environ.get("ASD_TEST_PWSH") or shutil.which("pwsh")


@unittest.skipUnless(PWSH, "PowerShell runtime required for executable script tests")
class ShellCompletionConfigTests(unittest.TestCase):
    def run_script(self, source=True, view=True, fail=False):
        configuration = (ROOT / "internal/shellintegration/configure.ps1").read_text()
        parameters = ["$ErrorAction"]
        if source:
            parameters.append("$PredictionSource")
        if view:
            parameters.append("$PredictionViewStyle")
        script = """
$global:options = @(); $global:keys = @(); $global:warnings = @()
function PSConsoleHostReadLine { }
function Set-PSReadLineOption {
    param(PARAMETERS)
    FAIL
    if ($PredictionSource) { $global:options += @{PredictionSource=$PredictionSource} }
    if ($PredictionViewStyle) { $global:options += @{PredictionViewStyle=$PredictionViewStyle} }
}
function Set-PSReadLineKeyHandler { param($Key,$Function,$ErrorAction)
    $global:keys += @{Key=$Key; Function=$Function}
}
function Get-Module { param($Name)
    [pscustomobject]@{ ExportedCommands = @{
        'Set-PSReadLineOption' = (Get-Command Set-PSReadLineOption)
        'Set-PSReadLineKeyHandler' = (Get-Command Set-PSReadLineKeyHandler)
    } }
}
function Write-Warning { param($Message) $global:warnings += $Message }
& { CONFIGURATION }
@{Options=@($global:options);Keys=@($global:keys);Warnings=@($global:warnings)} |
    ConvertTo-Json -Depth 5 -Compress
""".replace("PARAMETERS", ",".join(parameters)).replace("FAIL", "throw 'fixture'" if fail else "")
        script = script.replace("CONFIGURATION", configuration)
        with tempfile.TemporaryDirectory() as directory:
            env = dict(os.environ)
            for name in ("HOME", "USERPROFILE", "APPDATA", "LOCALAPPDATA",
                         "XDG_DATA_HOME", "XDG_CONFIG_HOME", "DOTNET_CLI_HOME"):
                env[name] = directory
            result = subprocess.run(
                [PWSH, "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", script],
                capture_output=True, text=True, timeout=45, env=env,
            )
        self.assertEqual(result.returncode, 0, result.stderr)
        return json.loads(result.stdout)

    def test_history_only_inline_and_native_keys(self):
        result = self.run_script()
        self.assertEqual(result["Options"], [
            {"PredictionSource": "History"}, {"PredictionViewStyle": "InlineView"}])
        self.assertEqual({entry["Key"]: entry["Function"] for entry in result["Keys"]}, {
            "Tab": "MenuComplete", "RightArrow": "ForwardChar",
            "Ctrl+r": "ReverseSearchHistory", "UpArrow": "HistorySearchBackward",
            "DownArrow": "HistorySearchForward"})
        self.assertFalse(result["Warnings"])

    def test_unsupported_source_keeps_native_shell(self):
        result = self.run_script(source=False)
        self.assertEqual(result["Keys"], [{"Key": "Tab", "Function": "MenuComplete"}])
        self.assertFalse(result["Options"])
        self.assertFalse(result["Warnings"])

    def test_missing_view_keeps_history_suggestions(self):
        result = self.run_script(view=False)
        self.assertEqual(result["Options"], [{"PredictionSource": "History"}])
        self.assertEqual(len(result["Keys"]), 5)

    def test_configuration_error_does_not_abort_shell(self):
        result = self.run_script(fail=True)
        self.assertEqual(len(result["Warnings"]), 1)
        self.assertEqual(result["Keys"], [{"Key": "Tab", "Function": "MenuComplete"}])


if __name__ == "__main__":
    unittest.main()
