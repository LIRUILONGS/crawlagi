param(
    [int]$MaxConcurrency = 2,
    [int]$PollSeconds = 30,
    [int]$MaxAttempts = 3,
    [string[]]$SkipTopics = @()
)

$ErrorActionPreference = 'Stop'
$repo = 'C:\Users\Administrator\Documents\GitHub\crawlagi'
$base = 'https://127.0.0.1:8543'
$utf8 = New-Object System.Text.UTF8Encoding($false)
$log = Join-Path $repo 'crawl-queue.log'
$summaryPath = Join-Path $repo 'crawl-queue-summary.json'

function Log($m) { "[$(Get-Date -Format 'HH:mm:ss')] $m" | Out-File $log -Append -Encoding utf8 }

"queue start (max=$MaxConcurrency attempts=$MaxAttempts skip=$($SkipTopics -join ','))" | Out-File $log -Encoding utf8

$topics = @()
foreach ($f in 'topics.json', 'topics2.json') {
    $topics += Get-Content (Join-Path $repo "scripts\dev\$f") -Raw -Encoding utf8 | ConvertFrom-Json
}
# A topic whose campaign is already running is not queued again; the caller
# passes -SkipTopics for those.
$topics = @($topics | Where-Object { $SkipTopics -notcontains $_.name })

$jar = Join-Path $repo 'scripts\dev\.cookiesQ.txt'
$loginFile = Join-Path $repo 'scripts\dev\.login.json'
[IO.File]::WriteAllText($loginFile, '{"mail":"admin@crawlagi.com","password":"admin"}', $utf8)
$lc = curl.exe -sk -o NUL -w '%{http_code}' --max-time 30 -X POST "$base/api/v1/auth/login" -H 'Content-Type: application/json' --data-binary "@$loginFile" -b $jar -c $jar 2>$null
Log "login=$lc"
if ($lc -ne '200') { exit 1 }

$queue = [System.Collections.Queue]::new()
foreach ($t in $topics) { $queue.Enqueue([pscustomobject]@{ topic = $t; attempt = 1 }) }
$active = @{}
$attempts = @{}
$best = @{}

function Create-Flow($t) {
    $input = "$($t.goal) 种子站点（每个站点单独采集）：$($t.seeds -join ' 、 ')"
    $payload = @{ input = $input; provider = 'custom' } | ConvertTo-Json -Compress
    $file = Join-Path $repo ("scripts\dev\.q-" + $t.name + ".json")
    [IO.File]::WriteAllText($file, $payload, $utf8)
    $resp = curl.exe -sk --max-time 60 -X POST "$base/api/v1/flows/" -H 'Content-Type: application/json' -b $jar -c $jar --data-binary "@$file" 2>$null
    try { return ($resp | ConvertFrom-Json).data.id } catch { return $null }
}

while ($queue.Count -gt 0 -or $active.Count -gt 0) {
    while ($active.Count -lt $MaxConcurrency -and $queue.Count -gt 0) {
        $item = $queue.Dequeue()
        $id = Create-Flow $item.topic
        Log "start $($item.topic.name) attempt=$($item.attempt) => flow=$id"
        if ($id) {
            $active[$item.topic.name] = [pscustomobject]@{ id = $id; topic = $item.topic; attempt = $item.attempt }
            $attempts[$item.topic.name] = $item.attempt
        }
        Start-Sleep -Seconds 3
    }

    Start-Sleep -Seconds $PollSeconds

    foreach ($name in @($active.Keys)) {
        $id = $active[$name].id
        $st = curl.exe -sk --max-time 20 -b $jar -c $jar "$base/api/v1/flows/$id" 2>$null | ConvertFrom-Json
        $status = $st.data.status
        if ($status -in @('waiting', 'finished', 'failed')) {
            # A task that dies on a transient provider error leaves the flow in
            # "waiting" with no report; only a report makes the run a result.
            $hasReport = (docker exec crawlui-pg psql -U postgres -d crawlagidb -tAc "select count(*) from toolcalls where flow_id=$id and name='report_result'" 2>&1) -join ''
            $produced = ($hasReport.Trim() -ne '0')
            Log "settled $name=$id -> $status (report=$produced)"
            if (-not $produced -and $active[$name].attempt -lt $MaxAttempts) {
                Log "requeue $name after $status (attempt $($active[$name].attempt + 1))"
                $queue.Enqueue([pscustomobject]@{ topic = $active[$name].topic; attempt = ($active[$name].attempt + 1) })
            } else {
                $bid = $best[$name]
                if (-not $bid -or $produced) { $best[$name] = $id }
            }
            $active.Remove($name)
        }
    }
}

# summary: per topic, the best flow, its counts and top keywords
$summary = @()
foreach ($t in $topics) {
    $id = $best[$t.name]
    if (-not $id) { $summary += [pscustomobject]@{ name = $t.name; flow = $null; status = 'failed' }; continue }
    $meta = docker exec crawlui-pg psql -U postgres -d crawlagidb -tAc "select status||'|'||(select count(*) from toolcalls where flow_id=$id and name='crawl')||'|'||(select count(*) from toolcalls where flow_id=$id and name='browser')||'|'||(select count(*) from toolcalls where flow_id=$id and name='collect_result')||'|'||(select count(*) from toolcalls where flow_id=$id and name='report_result') from flows where id=$id" 2>&1
    $parts = ($meta -join '').Trim() -split '\|'
    $argsRows = docker exec crawlui-pg psql -U postgres -d crawlagidb -tAc "select args::text from toolcalls where flow_id=$id and name='collect_result' order by id" 2>&1
    $terms = @{}
    foreach ($line in $argsRows) {
        if (-not $line) { continue }
        try { $p = $line | ConvertFrom-Json } catch { continue }
        foreach ($sig in @($p.hot_signals)) {
            if (-not $sig -or -not $sig.term) { continue }
            $term = [string]$sig.term; $w = [double]$sig.weight
            if (-not $terms.ContainsKey($term) -or $terms[$term] -lt $w) { $terms[$term] = $w }
        }
        foreach ($k in @($p.keywords)) { if ($k -and -not $terms.ContainsKey([string]$k)) { $terms[[string]$k] = 0.0 } }
    }
    $top = $terms.GetEnumerator() | Sort-Object Value -Descending | Select-Object -First 12 | ForEach-Object { [pscustomobject]@{ term = $_.Key; weight = $_.Value } }
    $summary += [pscustomobject]@{
        name = $t.name; flow = $id; status = $parts[0]
        crawls = [int]$parts[1]; browsers = [int]$parts[2]; collect_results = [int]$parts[3]; reports = [int]$parts[4]
        keywords = $terms.Count; top = @($top)
    }
    Log ("done {0} flow={1} {2} crawls={3} browser={4} collects={5} reports={6} keywords={7}" -f $t.name, $id, $parts[0], $parts[1], $parts[2], $parts[3], $parts[4], $terms.Count)
}

$summary | ConvertTo-Json -Depth 5 | Out-File $summaryPath -Encoding utf8
Log "summary written to $summaryPath"
