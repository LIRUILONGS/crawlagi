param(
    [int]$IntervalSeconds = 120,
    [int]$CutoffHour = 17
)
$ErrorActionPreference = 'Continue'
$repo = 'C:\Users\Administrator\Documents\GitHub\crawlagi'
$log = Join-Path $repo 'scripts\dev\scenario-round3-watch.log'
$runnerLog = Join-Path $repo 'scenario-queue.log'
$summary = Join-Path $repo 'scenario-queue-summary.json'
$cutoff = (Get-Date).Date.AddHours($CutoffHour).AddMinutes(5)
$lastImage = ''
"[$(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')] watch start interval=${IntervalSeconds}s cutoff=$($cutoff.ToString('HH:mm'))" | Out-File $log -Append -Encoding utf8
while ($true) {
    $now = Get-Date
    $img = (docker inspect crawlui-app --format '{{.Image}}' 2>$null | Out-String).Trim()
    $imgShort = if ($img.Length -gt 19) { $img.Substring(7, 12) } else { $img }
    $note = ''
    if ($img -and $img -ne $lastImage) {
        $note = " IMAGE_CHANGED=$imgShort"
        $lastImage = $img
    }
    $count = 0; $flows = ''
    if (Test-Path $summary) {
        try {
            $s = Get-Content $summary -Raw -Encoding utf8 | ConvertFrom-Json
            $count = @($s).Count
            $flows = (@($s) | ForEach-Object { if ($_.flow) { "$($_.name)=$($_.flow):$($_.status)" } else { "$($_.name)=missing" } }) -join ' '
        } catch { $flows = 'unreadable' }
    }
    $last = ''
    if (Test-Path $runnerLog) { $last = (Get-Content $runnerLog -Tail 1 -Encoding utf8) }
    "[$($now.ToString('HH:mm:ss'))] summary=$count$note | $($flows.Substring(0, [Math]::Min(1200, $flows.Length))) | $last" | Out-File $log -Append -Encoding utf8
    if (Test-Path $runnerLog) {
        $text = Get-Content $runnerLog -Raw -Encoding utf8
        if ($text -match 'summary written') {
            "[$($now.ToString('HH:mm:ss'))] RUNNER_DONE" | Out-File $log -Append -Encoding utf8
            break
        }
    }
    if ($now -ge $cutoff) {
        "[$($now.ToString('HH:mm:ss'))] CUTOFF" | Out-File $log -Append -Encoding utf8
        break
    }
    Start-Sleep -Seconds $IntervalSeconds
}
