param(
    [int]$MaxConcurrency = 3,
    [int]$PollSeconds = 30
)

$ErrorActionPreference = 'Stop'
$repo = 'C:\Users\Administrator\Documents\GitHub\crawlagi'
$base = 'https://127.0.0.1:8543'
$utf8 = New-Object System.Text.UTF8Encoding($false)
$log = Join-Path $repo 'crawl-queue.log'
$summaryPath = Join-Path $repo 'crawl-queue-summary.json'

function Log($m) { "[$(Get-Date -Format 'HH:mm:ss')] $m" | Out-File $log -Append -Encoding utf8 }

"queue start (max=$MaxConcurrency)" | Out-File $log -Encoding utf8

$topics = @()
foreach ($f in 'topics.json', 'topics2.json') {
    $topics += Get-Content (Join-Path $repo "scripts\dev\$f") -Raw -Encoding utf8 | ConvertFrom-Json
}

$jar = Join-Path $repo 'scripts\dev\.cookiesQ.txt'
$loginFile = Join-Path $repo 'scripts\dev\.login.json'
[IO.File]::WriteAllText($loginFile, '{"mail":"admin@crawlagi.com","password":"admin"}', $utf8)
$lc = curl.exe -sk -o NUL -w '%{http_code}' --max-time 30 -X POST "$base/api/v1/auth/login" -H 'Content-Type: application/json' --data-binary "@$loginFile" -b $jar -c $jar 2>$null
Log "login=$lc"
if ($lc -ne '200') { exit 1 }

$queue = [System.Collections.Queue]::new()
foreach ($t in $topics) { $queue.Enqueue($t) }
$active = @{}
$created = @()

while ($queue.Count -gt 0 -or $active.Count -gt 0) {
    while ($active.Count -lt $MaxConcurrency -and $queue.Count -gt 0) {
        $t = $queue.Dequeue()
        $input = "$($t.goal) 种子站点（每个站点单独采集）：$($t.seeds -join ' 、 ')"
        $payload = @{ input = $input; provider = 'custom' } | ConvertTo-Json -Compress
        $file = Join-Path $repo ("scripts\dev\.q-" + $t.name + ".json")
        [IO.File]::WriteAllText($file, $payload, $utf8)
        $resp = curl.exe -sk --max-time 60 -X POST "$base/api/v1/flows/" -H 'Content-Type: application/json' -b $jar -c $jar --data-binary "@$file" 2>$null
        try { $id = ($resp | ConvertFrom-Json).data.id } catch { $id = $null }
        Log "start $($t.name) => flow=$id"
        if ($id) {
            $active[$t.name] = [pscustomobject]@{ id = $id; topic = $t }
            $created += [pscustomobject]@{ name = $t.name; id = $id }
        }
        Start-Sleep -Seconds 3
    }

    Start-Sleep -Seconds $PollSeconds

    foreach ($name in @($active.Keys)) {
        $id = $active[$name].id
        $st = curl.exe -sk --max-time 20 -b $jar -c $jar "$base/api/v1/flows/$id" 2>$null | ConvertFrom-Json
        $status = $st.data.status
        Log "poll $name=$id -> $status"
        if ($status -in @('waiting', 'finished', 'failed')) { $active.Remove($name) }
    }
}

# summary: per flow, status, crawl/collect counts, top keywords
$summary = @()
foreach ($c in $created) {
    $meta = docker exec crawlui-pg psql -U postgres -d crawlagidb -tAc "select status||'|'||(select count(*) from toolcalls where flow_id=$($c.id) and name='crawl')||'|'||(select count(*) from toolcalls where flow_id=$($c.id) and name='collect_result') from flows where id=$($c.id)" 2>&1
    $parts = ($meta -join '').Trim() -split '\|'
    $argsRows = docker exec crawlui-pg psql -U postgres -d crawlagidb -tAc "select args::text from toolcalls where flow_id=$($c.id) and name='collect_result' order by id" 2>&1
    $terms = @{}
    foreach ($line in $argsRows) {
        if (-not $line) { continue }
        try {
            $p = $line | ConvertFrom-Json
            foreach ($sig in @($p.hot_signals)) {
                if (-not $sig) { continue }
                $term = [string]$sig.term
                if (-not $term) { continue }
                $w = [double]$sig.weight
                if (-not $terms.ContainsKey($term) -or $terms[$term] -lt $w) { $terms[$term] = $w }
            }
            foreach ($k in @($p.keywords)) {
                if ($k -and -not $terms.ContainsKey([string]$k)) { $terms[[string]$k] = 0.0 }
            }
        } catch { }
    }
    $top = $terms.GetEnumerator() | Sort-Object Value -Descending | Select-Object -First 12 |
        ForEach-Object { [pscustomobject]@{ term = $_.Key; weight = $_.Value } }
    $summary += [pscustomobject]@{
        name = $c.name; flow = $c.id; status = $parts[0]
        crawls = [int]$parts[1]; collect_results = [int]$parts[2]
        keywords = $terms.Count; top = @($top)
    }
    Log ("done {0} flow={1} status={2} crawls={3} collects={4} keywords={5}" -f $c.name, $c.id, $parts[0], $parts[1], $parts[2], $terms.Count)
}

$summary | ConvertTo-Json -Depth 5 | Out-File $summaryPath -Encoding utf8
Log "summary written to $summaryPath"
