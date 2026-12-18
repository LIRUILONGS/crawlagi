param(
    [int]$MaxConcurrency = 6,
    [int]$PollSeconds = 30,
    [int]$MaxAttempts = 2,
    [string[]]$SkipNames = @()
)

$ErrorActionPreference = 'Stop'
$repo = 'C:\Users\Administrator\Documents\GitHub\crawlagi'
$base = 'https://127.0.0.1:8543'
$utf8 = New-Object System.Text.UTF8Encoding($false)
$log = Join-Path $repo 'scenario-queue.log'
$summaryPath = Join-Path $repo 'scenario-queue-summary.json'

function Log($m) { "[$(Get-Date -Format 'HH:mm:ss')] $m" | Out-File $log -Append -Encoding utf8 }

"scenario queue start (max=$MaxConcurrency attempts=$MaxAttempts)" | Out-File $log -Encoding utf8

$suite = @()
foreach ($t in (Get-Content (Join-Path $repo 'scripts\dev\scenarios-suite.json') -Raw -Encoding utf8 | ConvertFrom-Json)) {
    if ($SkipNames -notcontains $t.name) { $suite += $t }
}

$jar = Join-Path $repo 'scripts\dev\.cookiesS.txt'
$loginFile = Join-Path $repo 'scripts\dev\.login.json'
[IO.File]::WriteAllText($loginFile, '{"mail":"admin@crawlagi.com","password":"admin"}', $utf8)
$lc = curl.exe -sk -o NUL -w '%{http_code}' --max-time 30 -X POST "$base/api/v1/auth/login" -H 'Content-Type: application/json' --data-binary "@$loginFile" -b $jar -c $jar 2>$null
Log "login=$lc"
if ($lc -ne '200') { exit 1 }

$queue = [System.Collections.Queue]::new()
foreach ($t in $suite) { $queue.Enqueue([pscustomobject]@{ topic = $t; attempt = 1 }) }
$active = @{}
$best = @{}
$all = @{}

function Create-Flow($t) {
    # Windows PowerShell 5.1 reads this file as the ANSI code page unless it has
    # a BOM, so this line stays ASCII; non-ASCII here corrupts the interpolation
    # and silently drops the seed list from the payload.
    $input = "$($t.goal) Seeds (collect each site separately): $($t.seeds -join ' , ')"
    $payload = @{ input = $input; provider = 'custom' } | ConvertTo-Json -Compress
    $file = Join-Path $repo ("scripts\dev\.s-" + $t.name + ".json")
    [IO.File]::WriteAllText($file, $payload, $utf8)
    $resp = curl.exe -sk --max-time 60 -X POST "$base/api/v1/flows/" -H 'Content-Type: application/json' -b $jar -c $jar --data-binary "@$file" 2>$null
    try { return ($resp | ConvertFrom-Json).data.id } catch { return $null }
}

function Get-ReportCount($id) {
    $n = docker exec crawlui-pg psql -U postgres -d crawlagidb -tAc "select count(*) from toolcalls where flow_id=$id and name='report_result'" 2>&1
    return [int](($n -join '').Trim())
}

while ($queue.Count -gt 0 -or $active.Count -gt 0) {
    while ($active.Count -lt $MaxConcurrency -and $queue.Count -gt 0) {
        $item = $queue.Dequeue()
        $id = Create-Flow $item.topic
        Log "start $($item.topic.name) attempt=$($item.attempt) => flow=$id"
        if ($id) {
            $active[$item.topic.name] = [pscustomobject]@{ id = $id; topic = $item.topic; attempt = $item.attempt }
            if (-not $all.ContainsKey($item.topic.name)) { $all[$item.topic.name] = @() }
            $all[$item.topic.name] += $id
        }
        Start-Sleep -Seconds 3
    }

    Start-Sleep -Seconds $PollSeconds

    foreach ($name in @($active.Keys)) {
        $id = $active[$name].id
        $st = curl.exe -sk --max-time 20 -b $jar -c $jar "$base/api/v1/flows/$id" 2>$null | ConvertFrom-Json
        $status = $st.data.status
        if ($status -in @('waiting', 'finished', 'failed')) {
            $reports = Get-ReportCount $id
            Log "settled $name=$id -> $status (reports=$reports)"
            if ($reports -eq 0 -and $active[$name].attempt -lt $MaxAttempts) {
                Log "requeue $name (attempt $($active[$name].attempt + 1))"
                $queue.Enqueue([pscustomobject]@{ topic = $active[$name].topic; attempt = ($active[$name].attempt + 1) })
            } else {
                if (-not $best.ContainsKey($name) -or $reports -gt 0) { $best[$name] = $id }
            }
            $active.Remove($name)
        }
    }
}

$summary = @()
foreach ($t in $suite) {
    $id = $best[$t.name]
    if (-not $id) { $summary += [pscustomobject]@{ name = $t.name; flow = $null; status = 'missing'; expect = $t.expect }; continue }
    $meta = docker exec crawlui-pg psql -U postgres -d crawlagidb -tAc "select status||'|'||(select count(*) from toolcalls where flow_id=$id and name='crawl')||'|'||(select count(*) from toolcalls where flow_id=$id and name='browser')||'|'||(select count(*) from toolcalls where flow_id=$id and name='terminal')||'|'||(select count(*) from toolcalls where flow_id=$id and name='collect_result')||'|'||(select count(*) from toolcalls where flow_id=$id and name='report_result')||'|'||(select count(*) from toolcalls where flow_id=$id and name='dataset_result')||'|'||(select coalesce(sum(jsonb_array_length(coalesce((args::jsonb)->'records','[]'::jsonb))),0) from toolcalls where flow_id=$id and name='collect_result')||'|'||(select coalesce(sum(jsonb_array_length(coalesce((args::jsonb)->'keywords','[]'::jsonb))),0) from toolcalls where flow_id=$id and name='collect_result') from flows where id=$id" 2>&1
    $p = ($meta -join '').Trim() -split '\|'
    $summary += [pscustomobject]@{
        name = $t.name; flow = $id; status = $p[0]; flowIds = @($all[$t.name])
        crawls = [int]$p[1]; browsers = [int]$p[2]; terminals = [int]$p[3]; collects = [int]$p[4]; reports = [int]$p[5]; datasets = [int]$p[6]
        records = [int]$p[7]; keywords = [int]$p[8]; expect = $t.expect
    }
    Log ("done {0} flow={1} {2} crawl={3} browser={4} term={5} collect={6} report={7} dataset={8} records={9} keywords={10}" -f $t.name, $id, $p[0], $p[1], $p[2], $p[3], $p[4], $p[5], $p[6], $p[7], $p[8])
}

$summary | ConvertTo-Json -Depth 5 | Out-File $summaryPath -Encoding utf8
Log "summary written to $summaryPath"
