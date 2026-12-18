param([string]$SuiteFile = 'scripts\dev\scenarios-suite.json')
$repo = 'C:\Users\Administrator\Documents\GitHub\crawlagi'
$suite = Get-Content (Join-Path $repo $SuiteFile) -Raw -Encoding utf8 | ConvertFrom-Json
foreach ($t in $suite) {
    foreach ($u in $t.seeds) {
        $code = curl.exe -sk -o NUL --max-time 12 -A 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131 Safari/537.36' -w '%{http_code}' "$u" 2>$null
        Write-Output "$($code) `t$($t.name) `t$u"
    }
}
