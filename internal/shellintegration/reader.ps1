# Adapted from PSConsoleHostReadLine in PSReadLine 2.4.5 (BSD-2-Clause).
# Copyright (c) 2013, Jason Shirk. All rights reserved.
# Source: 98d5610f7210924b79f553d982e10a9bd64dd52f/PSReadLine/PSReadLine.psm1
# Full license: third_party/psreadline/LICENSE.txt and embedded License.txt.
# Bind the exact imported assembly; a previous module's type name can remain
# cached in PowerShell even after Remove-Module. Editing remains PSReadLine's.
$readerType = (Get-Command PSReadLine\Get-PSReadLineOption -ErrorAction Stop).ImplementingType.Assembly.GetType('Microsoft.PowerShell.PSConsoleReadLine', $true)
$reader = $readerType.GetMethod('ReadLine', [type[]]@(
    [System.Management.Automation.Runspaces.Runspace],
    [System.Management.Automation.EngineIntrinsics], [Nullable[bool]]))
if ($null -eq $reader) { throw 'Native shell reader unavailable' }
$nativeReader = {
    [System.Diagnostics.DebuggerHidden()]
    param()
    $lastRunStatus = $?
    Microsoft.PowerShell.Core\Set-StrictMode -Off
    $reader.Invoke($null, [object[]]@($Host.Runspace, $ExecutionContext, $lastRunStatus))
}.GetNewClosure()
Set-Item -Path Function:global:PSConsoleHostReadLine -Value $nativeReader -ErrorAction Stop
