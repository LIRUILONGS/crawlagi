$ErrorActionPreference = 'Stop'
$repo = 'C:\Users\Administrator\Documents\GitHub\crawlagi'
Set-Location $repo
$base = 'https://127.0.0.1:8543'
$key = $env:LLM_SERVER_KEY
if (-not $key) { throw 'LLM_SERVER_KEY is required (see .env.example)' }
if (-not $env:LLM_SERVER_URL) { throw 'LLM_SERVER_URL is required (see .env.example)' }
$models = "$($env:LLM_SERVER_URL.TrimEnd('/'))/models"
$log = Join-Path $repo 'crawl-topics.log'
$deadline = (Get-Date).AddHours(6)
$utf8 = New-Object System.Text.UTF8Encoding($false)

function Log($m) { "[$(Get-Date -Format 'HH:mm:ss')] $m" | Out-File $log -Append -Encoding utf8 }

"run start" | Out-File $log -Encoding utf8
$healthy = $false
while ((Get-Date) -lt $deadline) {
    $code = curl.exe -s -o NUL -w '%{http_code}' --max-time 12 -H "Authorization: Bearer $key" $models 2>$null
    Log "probe=$code"
    if ($code -eq '200') { $healthy = $true; break }
    Start-Sleep -Seconds 30
}

if (-not $healthy) { Log 'endpoint stayed unavailable'; exit 1 }

$login = Join-Path $repo 'scripts\dev\.login.json'
[IO.File]::WriteAllText($login, '{"mail":"admin@crawlagi.com","password":"admin"}', $utf8)
$jar = Join-Path $repo 'scripts\dev\.cookies.txt'
$lc = curl.exe -sk -o NUL -w '%{http_code}' --max-time 30 -X POST "$base/api/v1/auth/login" -H 'Content-Type: application/json' --data-binary "@$login" -b $jar -c $jar 2>$null
Log "login=$lc"

$topics = Get-Content (Join-Path $repo 'scripts\dev\topics.json') -Raw -Encoding utf8 | ConvertFrom-Json
$created = @()
foreach ($t in $topics) {
    $input = "$($t.goal) 种子站点（每个站点单独采集）：$($t.seeds -join ' 、 ')"
    $payload = @{ input = $input; provider = 'custom' } | ConvertTo-Json -Compress
    $file = Join-Path $repo ("scripts\dev\.flow-" + $t.name + ".json")
    [IO.File]::WriteAllText($file, $payload, $utf8)
    $resp = curl.exe -sk --max-time 60 -X POST "$base/api/v1/flows/" -H 'Content-Type: application/json' -b $jar -c $jar --data-binary "@$file" 2>$null
    try { $id = ($resp | ConvertFrom-Json).data.id } catch { $id = $null }
    Log "create $($t.name) => flow=$id"
    $created += [pscustomobject]@{ name = $t.name; id = $id }
    Start-Sleep -Seconds 3
}

# monitor until every flow is terminal or the deadline passes
while ((Get-Date) -lt $deadline) {
    $pending = 0
    $line = @()
    foreach ($c in $created) {
        if (-not $c.id) { continue }
        $st = curl.exe -sk --max-time 20 -b $jar -c $jar "$base/api/v1/flows/$($c.id)" 2>$null | ConvertFrom-Json
        $s = $st.data.status
        $line += "$($c.name)=$($c.id):$s"
        if ($s -notin @('finished', 'failed', 'waiting')) { $pending++ }
    }
    Log ("status " + ($line -join ' '))
    if ($pending -eq 0) { break }
    Start-Sleep -Seconds 60
}
Log 'monitor done'
