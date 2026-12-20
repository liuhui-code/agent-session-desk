# Resource UI helpers; caller supplies the isolated process and mux scope.
function Start-Manager {
    param([object]$Case)
    $Case.ui_sequence++
    $Case.ui_name = 'ui' + $Case.ui_sequence
    $Case.ui_focus = $null
    $token = [Guid]::NewGuid().ToString('N')
    $inner = @($binaries.driver, '-L', $Case.driver_namespace, '-f', $Case.driver_config, 'new-session', '-s', $Case.ui_name, '-x', '120', '-y', '32', '--', $binaries.product, '--backend', $binaries.backend, '--runtime-dir', $Case.runtime, '--namespace', $Case.namespace, '--inside-terminal', '--window-token', $token)
    $launch = @('--window', 'new', 'new-tab', '--profile', '{a81a7af0-f002-4a1e-982a-202611280002}', '--title', "ASD Workbench $token", '--useApplicationTitle', '--') + $inner
    $hostProcess = Start-RecordedProcess $terminalHost $launch (Get-AsdResourceDriverEnvironment $Case.driver_data $Case.driver_config $driverHost)
    # The attached client keeps the real Terminal -> client -> server ancestry
    # alive. A detached server cannot stand in for an owner window.
    $ready = [Diagnostics.Stopwatch]::StartNew()
    $relayed = $false
    do {
        try { $title = (Invoke-Mux $Case @('display-message', '-t', $Case.ui_name, '-p', '#{pane_title}') -Driver).Trim() } catch { $title = '' }
        if ($title -eq 'Agent Session Desk') {
            $Case.ui_window = Find-AsdResourceWindow $token $terminalHost
            Write-Event 'ui-window-bound-before-title-relay' $Case.ui_window.identity
            $null = Invoke-Mux $Case @('set-option', '-g', 'set-titles', 'on') -Driver
            $relayed = $true
            break
        }
        Start-Sleep -Milliseconds 50
    } while ($ready.Elapsed.TotalSeconds -lt 10)
    $hostProcess.process.Dispose()
    if (-not $relayed) { throw 'Product did not emit its title from the token-bound native host.' }
    $pane = (Invoke-Mux $Case @('list-panes', '-t', $Case.ui_name, '-F', '#{pane_id}') -Driver).Trim()
    if ($pane -notmatch '^%\d+$') { throw 'Driver must contain one known original pane.' }
    $Case.ui_target = $Case.ui_name + ':.' + $pane
    $warm = (Invoke-Mux $Case @('show-options', '-t', $Case.ui_name, '-g', '-v', 'warm') -Driver).Trim()
    $pool = (Invoke-Mux $Case @('show-options', '-t', $Case.ui_name, '-g', '-v', 'warm-pool-size') -Driver).Trim()
    if ($warm -ne 'off' -or $pool -ne '0') { throw "Driver warm configuration differs: warm=$warm pool=$pool" }
    $ready = [Diagnostics.Stopwatch]::StartNew()
    do {
        $screen = Invoke-Mux $Case @('capture-pane', '-t', $Case.ui_target, '-p') -Driver
        if (Test-AsdResourceUIReady $screen $Case.count) {
            Assert-AsdResourceWindow $Case.ui_window
            if ($Case.count -gt 0) { Confirm-AsdResourceTabInput $Case; $Case.ui_focus = 'terminal' }
            else { $Case.ui_focus = 'management' }
            $screen | Set-Content -Encoding utf8 (Join-Path $evidence "$($Case.id)-ui-$($Case.ui_sequence).txt")
            $snapshot = Read-Snapshot $Case.id 'ui-ready' $Case.count
            $manager = @($snapshot.processes | Where-Object { $_.executable_path -eq $binaries.product })
            if ($manager.Count -ne 1) { throw 'TUI screen appeared without one live manager identity.' }
            $Case.ui_identity = $manager[0]
            Assert-AsdResourceDriverHost $Case $driverHost
            Write-Event 'ui-started' @{ scenario = $Case.id; identity = $Case.ui_identity; width = 120; height = 32 }
            return
        }
        Start-Sleep -Milliseconds 250
    } while ($ready.Elapsed.TotalSeconds -lt 20)
    $screen | Set-Content -Encoding utf8 (Join-Path $evidence "$($Case.id)-ui-failed.txt")
    throw 'Normal Tab workspace did not become ready in its driver ConPTY.'
}

function Get-AsdResourceUIFocus {
    param([string]$Screen, [string]$ConfirmedFocus)
    # An empty workbench has no target for terminal input. An active fixture
    # requires its recorded input ACK and this driver's exclusive control.
    if ($ConfirmedFocus -eq 'management' -and (Test-AsdResourceUIReady $Screen 0)) { return 'management' }
    if ($ConfirmedFocus -eq 'terminal' -and (Test-AsdResourceUIReady $Screen 1)) { return 'terminal' }
    throw 'Resource UI focus is unknown; no exit text was sent.'
}

function Test-AsdResourceNavigationHelp {
    param([string]$Screen)
    return ($Screen -match '(?m)^\s*│\s*Quick start\s*│' -and
        $Screen -match 'F6\s+Return to navigation/terminal focus' -and
        $Screen -match 'Tab All shortcuts\s+│\s+Esc Close')
}

function Stop-Manager {
    param([object]$Case)
    $screen = Invoke-Mux $Case @('capture-pane', '-t', $Case.ui_target, '-p') -Driver
    Assert-AsdResourceWindow $Case.ui_window
    $before = Get-AsdResourceUIFocus $screen $Case.ui_focus
    $key = "$($Case.ui_identity.process_id):$($Case.ui_identity.creation_filetime)"
    if (-not $script:held.ContainsKey($key)) { throw 'Missing retained TUI identity handle.' }
    $helpScreen = ''
    if ($before -eq 'terminal') {
        $null = Invoke-Mux $Case @('send-keys', '-t', $Case.ui_target, 'F6') -Driver
        # Navigation owns Help. Send one probe only to this controlled fixture
        # workbench. If F6 did not arrive, never send Escape or quit text.
        $null = Invoke-Mux $Case @('send-keys', '-t', $Case.ui_target, '-l', '?') -Driver
        $wait = [Diagnostics.Stopwatch]::StartNew()
        do {
            $screen = Invoke-Mux $Case @('capture-pane', '-t', $Case.ui_target, '-p') -Driver
            if (Test-AsdResourceNavigationHelp $screen) { $helpScreen = $screen; break }
            Start-Sleep -Milliseconds 100
        } while ($wait.Elapsed.TotalSeconds -lt 5)
        if ($helpScreen -eq '') { throw 'Resource UI did not confirm management focus after F6; q was not sent.' }
        $null = Invoke-Mux $Case @('send-keys', '-t', $Case.ui_target, 'Escape') -Driver
        $wait.Restart()
        do {
            $screen = Invoke-Mux $Case @('capture-pane', '-t', $Case.ui_target, '-p') -Driver
            $ready = (-not (Test-AsdResourceNavigationHelp $screen) -and (Test-AsdResourceUIReady $screen 1))
            if ($ready) { break }
            Start-Sleep -Milliseconds 100
        } while ($wait.Elapsed.TotalSeconds -lt 5)
        if (-not $ready) { throw 'Resource navigation did not return from Help; q was not sent.' }
    }
    Assert-AsdResourceWindow $Case.ui_window
    Write-Event 'ui-management-focus-confirmed' @{ scenario = $Case.id; previous_focus = $before; screen = $screen; help = $helpScreen }
    $null = Invoke-Mux $Case @('send-keys', '-t', $Case.ui_target, '-l', 'q') -Driver
    if (-not $script:held[$key].process.WaitForExit(15000)) { throw 'TUI did not exit normally after management q.' }
    Write-Event 'ui-exited-after-q' @{ scenario = $Case.id; identity = $Case.ui_identity; exit_code = $script:held[$key].process.ExitCode }
    if ($script:held[$key].process.ExitCode -ne 0) {
        try {
            $failed = Invoke-Mux $Case @('capture-pane', '-t', $Case.ui_target, '-p', '-S', '-200') -Driver
            $failed | Set-Content -Encoding utf8 (Join-Path $evidence "$($Case.id)-$($Case.ui_name)-exit-failed.txt")
            Write-Event 'ui-exit-failure-screen' @{ scenario = $Case.id; screen = $failed }
        } catch { Write-Event 'ui-exit-failure-capture' @{ scenario = $Case.id; message = $_.Exception.Message } }
        throw 'TUI exited with a failure status.'
    }
    Assert-AsdResourceWindow $Case.ui_window 0
    $null = Invoke-Mux $Case @('kill-session', '-t', $Case.ui_name) -Driver
    Wait-AsdResourceWindowClosed $Case.ui_window
    Write-Event 'ui-window-closed-normally' $Case.ui_window.identity
    $Case.ui_focus = $null
    $Case.ui_target = $null
}

function Test-AsdResourceUIReady {
    param([string]$Screen, [int]$Count)
    if ($Screen -match '(?i)Connecting to (?:the )?original terminal|Terminal not interactive|Terminal disconnected|Read-only last observed screen|Reconnecting.*read-only|Connection failed' -or
        $Screen -match '(?m)(?:^|[ \t]{2})[ \t]*Read-only[ \t]*\r?$') { return $false }
    if ($Count -eq 0) {
        return ($Screen -match '(?m)^[ \t]*[▾▸] WORKSPACE[ \t]+┃[ \t]+No open views · Create a terminal or reopen one from the sidebar[ \t]*\r?$' -and
            $Screen -match '(?m)^[ \t]*Navigation\s*\z')
    }
    # Text is only a preliminary screen check; Start-Manager additionally
    # requires the real HWND binding and exactly one downstream fixture ACK.
    return $Screen -match 'session-00'

}

function Confirm-AsdResourceTabInput {
    param([object]$Case)
    # A controlled fixture, not an agent-readiness inference. Submit exactly
    # once through the normal TUI path; never retry a missing acknowledgement.
    $marker = "resource-ui-ready-$($Case.ui_sequence)"
    $null = Invoke-Mux $Case @('send-keys', '-t', $Case.ui_target, '-l', $marker) -Driver
    $null = Invoke-Mux $Case @('send-keys', '-t', $Case.ui_target, 'Enter') -Driver
    $wait = [Diagnostics.Stopwatch]::StartNew()
    do {
        $observations = @(Get-AsdFixtureJournal $Case.fixtures[0].report | Where-Object { $_.event -eq 'input' -and $_.text -eq $marker })
        if ($observations.Count -gt 1) { throw 'TUI readiness marker was delivered more than once.' }
        if ($observations.Count -eq 1) {
            Write-Event 'ui-tab-input-confirmed' @{ scenario = $Case.id; marker = $marker; session_id = $Case.sessions[0].session_id; run_id = $Case.sessions[0].run_id; fixture_pid = $Case.fixtures[0].pid }
            return
        }
        Start-Sleep -Milliseconds 100
    } while ($wait.Elapsed.TotalSeconds -lt 10)
    throw 'Controlled fixture did not acknowledge the TUI marker; input was not retried.'
}
