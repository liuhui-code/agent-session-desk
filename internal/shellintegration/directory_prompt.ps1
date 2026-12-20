try {
    $global:__ASDOriginalPrompt = $function:prompt
    if ($null -eq $global:__ASDOriginalPrompt) { return }
    function global:prompt {
        & $global:__ASDOriginalPrompt
        $dir = 'ASD:NO-FILESYSTEM'
        try {
            $loc = $ExecutionContext.SessionState.Path.CurrentLocation
            if ($loc.Provider.Name -eq 'FileSystem' -and [IO.Path]::IsPathRooted($loc.ProviderPath) -and
                $loc.ProviderPath -notmatch '[\x00-\x1f\x7f-\x9f]') {
                $dir = $loc.ProviderPath
            }
        } catch {}
        # An empty report would leave the preceding directory in the parser.
        try {
            [Console]::Write(([string][char]27 + ']9;9;' + $dir + [char]7))
        } catch {
            # A host without console output must keep its original prompt.
        }
    }
} catch {
    # A provider or profile can prevent prompt wrapping in this shell.
}
