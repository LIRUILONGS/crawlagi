param(
    [int]$PollSeconds = 60,
    [string]$Cutoff = '2026-12-19T16:00:00+08:00',
    [string]$LogPath = 'C:\Users\Administrator\Documents\GitHub\crawlagi\scenario-queue-monitor.log'
)
$repo = 'C:\Users\Administrator\Documents\GitHub\crawlagi'
$queueLog = Join-Path $repo 'scenario-queue.log'
$summary = Join-Path $repo 'scenario-queue-summary.json'
$cutoffAt = [datetimeoffset]::Parse($Cutoff)
function Log($m) { "[$(Get-Date -Format 'HH:mm:ss')] $m" | Out-File $LogPath -Append -Encoding utf8 }
"monitor start cutoff=$Cutoff" | Out-File $LogPath -Encoding utf8
while ($true) {
    $done = $false
    $entries = 0
    try {
        $s = Get-Content $summary -Raw -Encoding utf8 | ConvertFrom-Json
        $entries = @($s).Count
    } catch { $entries = -1 }
    $logText = ''
    if (Test-Path $queueLog) { $logText = [IO.File]::ReadAllText($queueLog, [Text.Encoding]::UTF8) }
    if ($logText -match 'summary written') { $done = $true }
    $running = ([regex]::Matches($logText, 'heartbeat active=(\d+)')).Count
    $starts = ([regex]::Matches($logText, '(?m)^\[\d\d:\d\d:\d\d\] start ')).Count
    $settles = ([regex]::Matches($logText, '(?m)^\[\d\d:\d\d:\d\d\] settled ')).Count
    $requeues = ([regex]::Matches($logText, '(?m)^\[\d\d:\d\d:\d\d\] requeue ')).Count
    Log "entries=$entries starts=$starts settles=$settles requeues=$requeues heartbeats=$running done=$done"
    if ($done) { Log 'queue finished (summary written)'; break }
    if ([datetimeoffset]::Now -ge $cutoffAt) { Log 'cutoff reached'; break }
    Start-Sleep -Seconds $PollSeconds
}
