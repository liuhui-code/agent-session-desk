# Native measurement observer. Never creates a substitute product window.
function Initialize-AsdResourceWindowObserver {
    if ('AsdResourceWindow' -as [type]) { return }
    Add-Type -TypeDefinition @'
using System;
using System.Collections.Generic;
using System.Runtime.InteropServices;
using System.Text;
public static class AsdResourceWindow {
    delegate bool EnumProc(IntPtr w, IntPtr p);
    delegate int PropProc(IntPtr w, IntPtr name, IntPtr value, IntPtr p);
    [DllImport("user32.dll")] static extern bool EnumWindows(EnumProc fn, IntPtr p);
    [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr w);
    [DllImport("user32.dll", CharSet=CharSet.Unicode)] static extern int GetWindowText(IntPtr w, StringBuilder b, int n);
    [DllImport("user32.dll")] static extern uint GetWindowThreadProcessId(IntPtr w, out uint pid);
    [DllImport("user32.dll", CharSet=CharSet.Unicode)] static extern int EnumPropsEx(IntPtr w, PropProc fn, IntPtr p);
    public static string Caption(IntPtr w) { var b=new StringBuilder(256); GetWindowText(w,b,b.Capacity); return b.ToString(); }
    public static uint PID(IntPtr w) { uint p; GetWindowThreadProcessId(w,out p); return p; }
    public static IntPtr[] Find(string title) {
        var found=new List<IntPtr>(); EnumWindows((w,p)=> { if(IsWindowVisible(w) && Caption(w)==title) found.Add(w); return true; },IntPtr.Zero); return found.ToArray();
    }
    public static int Bindings(IntPtr w) {
        int count=0; EnumPropsEx(w,(h,n,v,p)=> {
            if(n.ToInt64()>65535 && Marshal.PtrToStringUni(n).StartsWith("ASD.Attention.Owner.") && v==new IntPtr(1)) count++;
            return 1;
        },IntPtr.Zero); return count;
    }
}
'@
}

function Find-AsdResourceWindow {
    param([string]$Token, [string]$ExpectedImage)
    Initialize-AsdResourceWindowObserver
    $windows = @([AsdResourceWindow]::Find("ASD Workbench $Token"))
    if ($windows.Count -ne 1) { throw 'Expected exactly one token-bound measurement Terminal HWND.' }
    $hwnd = $windows[0]
    $process = Get-Process -Id ([AsdResourceWindow]::PID($hwnd))
    try {
        if ($process.HasExited -or $process.Path -cne $ExpectedImage -or [AsdResourceWindow]::Bindings($hwnd) -ne 1) {
            throw "Measurement window identity mismatch: alive=$(-not $process.HasExited) image=$($process.Path) expected=$ExpectedImage bindings=$([AsdResourceWindow]::Bindings($hwnd)) caption=$([AsdResourceWindow]::Caption($hwnd))"
        }
        $identity = [ordered]@{ hwnd = $hwnd.ToInt64().ToString(); process_id = $process.Id; creation_filetime = $process.StartTime.ToUniversalTime().ToFileTimeUtc().ToString(); executable_path = $process.Path }
        return [pscustomobject]@{ hwnd = $hwnd; process = $process; identity = $identity }
    } catch { $process.Dispose(); throw }
}

function Assert-AsdResourceWindow {
    param([object]$Window, [int]$Bindings = 1)
    if ($null -eq $Window -or $Window.process.HasExited -or
        [AsdResourceWindow]::PID($Window.hwnd) -ne $Window.identity.process_id -or
        $Window.process.StartTime.ToUniversalTime().ToFileTimeUtc().ToString() -cne $Window.identity.creation_filetime -or
        [AsdResourceWindow]::Caption($Window.hwnd) -cne 'Agent Session Desk' -or
        [AsdResourceWindow]::Bindings($Window.hwnd) -ne $Bindings) {
        throw 'Original measurement window identity/title/nonce binding changed.'
    }
}

function Wait-AsdResourceWindowClosed {
    param([object]$Window)
    $wait = [Diagnostics.Stopwatch]::StartNew()
    while ([AsdResourceWindow]::PID($Window.hwnd) -eq $Window.identity.process_id -and [AsdResourceWindow]::IsWindowVisible($Window.hwnd)) {
        if ($wait.Elapsed.TotalSeconds -gt 10) { throw 'Original measurement Terminal window did not close normally.' }
        Start-Sleep -Milliseconds 100
    }
    $Window.process.Dispose()
}
