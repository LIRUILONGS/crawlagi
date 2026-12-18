# Scenario test analysis — run 2026-12-18 22:57 → 2026-12-19 06:30

Cutoff note: the runner's own `scenario-queue-summary.json` was **not written** by 06:30. At that time 12 of 20 scenarios had produced a report, 6 were still running, and 2 had only a failed first attempt. The table below is built from `scenario-queue-summary.partial.json` (reconstructed by `scripts/dev/build-partial-summary.py`) plus per-flow checks in `scenario-quality.json`; the tested flows and artifacts are in `scenario-artifacts/`. The main analysis helper was made to handle the UTF-8-BOM summary and non-JSON failed crawl results (both would otherwise abort the run); its `records`/`keywords` columns still sum all `collect_result` args, including rejected calls. The accepted/total columns below separate those.

Counts of record and keyword rows are shown as **accepted / total**, where accepted means calls with `status='finished'`; total adds args stored on rejected calls. Report and dataset numbers come from the stored tool calls.

## 20-scenario table

| # | scenario | flow | state at 06:30 | records (acc/total) | keywords (acc/total) | report | dataset items | verdict |
|---:|---|---:|---|---:|---:|---|---:|---|
| 1 | hot-ai-news-en | 93 | waiting | 261 / 379 | 76 / 121 | yes | 46 | PARTIAL |
| 2 | hot-ai-news-zh | 94 | running | 34 / 62 | 29 / 58 | no | 0 | NOT FINISHED |
| 3 | hot-trends-weibo | 95 | running | 73 / 179 | 6 / 18 | no | 0 | NOT FINISHED |
| 4 | data-price-compare | 114 | waiting | 31 / 48 | 50 / 70 | yes | 12 | PASS (content) / counts wrong |
| 5 | data-gpu-specs | 113 | waiting | 77 / 165 | 54 / 120 | yes | 9 | PASS (content) / counts wrong |
| 6 | data-jobs | 115 | waiting | 20 / 34 | 25 / 40 | yes | 14 | PASS (content) / counts wrong |
| 7 | data-wiki-table | 118 | waiting | 11 / 12 | 24 / 56 | yes | 11 | PASS (content) / dataset extra row |
| 8 | data-github-api | 117 | waiting | 13 / 15 | 12 / 12 | yes | 20 | PASS (content) / counts wrong |
| 9 | data-docs-extract | 116 | waiting | 22 / 22 | 27 / 27 | yes | 17 | PASS (content) / dataset counts wrong |
| 10 | data-release-notes | 121 | running | 13 / 16 | 28 / 51 | no | 0 | NOT FINISHED |
| 11 | article-longform | 119 | running | 0 / 0 | 0 / 0 | no | 0 | NOT FINISHED (no structured data) |
| 12 | article-tutorial | 120 | running | 167 / 271 | 68 / 96 | no | 0 | NOT FINISHED (over-collected) |
| 13 | forum-thread | 105 | failed start (retry not started) | 0 / 0 | 0 / 0 | no | 0 | BLOCKED (port 28210) |
| 14 | qa-faq | 122 | running | 18 / 36 | 24 / 48 | no | 0 | NOT FINISHED |
| 15 | multilang-wiki | 107 | waiting | 105 / 205 | 59 / 114 | yes | 69 | PASS (content) / counts wrong |
| 16 | pdf-paper | 108 | failed start (retry not started) | 0 / 0 | 0 / 0 | no | 0 | BLOCKED (port 28216) |
| 17 | images-gallery | 109 | waiting | 24 / 40 | 15 / 22 | yes | 0 | PARTIAL (content yes, data integrity no) |
| 18 | robots-respect | 110 | waiting | 10 / 10 | 19 / 19 | yes | 10 | PARTIAL (robots scope) |
| 19 | antibot-cloudflare | 111 | waiting | 4 / 9 | 19 / 53 | yes | 7 | PASS (content) / counts wrong |
| 20 | spa-js-render | 112 | waiting | 11 / 11 | 10 / 24 | yes | 0 | PASS (content) / dataset empty |

Across the 18 flows that submitted `collect_result`, 101 calls were made and **47 were rejected**; the rejected calls held **620 of 1,514 records and 404 of 949 keywords (41–43%)**. The runner's own summary, `analyze-scenarios.py`, the report GROUND TRUTH and the dataset curator would all show the larger total. `scenario-quality.json` has the per-flow reject reasons and flags.

## Per-scenario verdicts

1. **hot-ai-news-en (93, waiting)** — Content is there: two sites, two TechCrunch full articles, HN items/points, keyword table and a report. It is **partial**: report lists 62 keywords against the requested 15–30, 33 of 62 have `weight unknown`, report Records says `total=379 / distinct=269` (261 accepted + 118 rejected), and the dataset has 46 items against stats total 49. Flow took 7h10.
2. **hot-ai-news-zh (94, running)** — No report at cutoff; 6 collect calls (34 accepted records, 29 keywords), first subtask (IT之家) alone took 3h07. Not judgeable.
3. **hot-trends-weibo (95, running)** — No report at cutoff; 73 accepted records (Weibo + Baidu rankings) but the Baidu collection subtask ran 3h55. Data may be fine; result incomplete.
4. **data-price-compare (114, waiting)** — Meets the content goal: RacedayQuads, PyroDrone and NewBeeDrone (replacement) prices, GetFPV Cloudflare block explained, all three out of stock. **Scope and data issues**: probed six extra stores, report says 38 pages / 2,225 skipped, dataset says 13 entities but has 12 items (stats 13) and includes a Diatone Mamba cross-brand row; report `total=48` vs 31 accepted.
5. **data-gpu-specs (113, waiting)** — Good delivery: 9 desktop RTX 40 models, 5 of 6 fields cross-checked, `tdp_w` flagged single-source, dataset has 9 items matching the 9 models. **Wrong headline**: report Records says `total=165 / distinct=101` and dataset `records_total=165`; the deliverable is 9 rows. Six collect calls rejected (missing `source_url`, absolute evidence paths, bad URL `https.doi/rtx-4090`, two crawls failed on regex lookahead).
6. **data-jobs (115, waiting)** — Meets the 10–15 target with 14 unique jobs (RemoteOK 6 + WWR 8); report honestly flags the WWR Cloudflare 403 → RSS fallback and a one-request budget overrun. Summary would show 34 rows vs 14 delivered; 2 rejected calls. Strong report.
7. **data-wiki-table (118, waiting)** — Meets the 10-row goal; correctly reports that the page has no `employees` column instead of inventing one. Dataset adds a metadata row (11 items for a 10-row ask); 2 rejected calls (empty records citing an absolute file; absolute evidence path).
8. **data-github-api (117, waiting)** — Handles the JSON API, reports rate limits and correctly says the 10 `large language model` results are not the top 10 overall (added a `q=llm` query). Report total 15 (13 accepted + 2 rejected) vs dataset 20; one rejected call for a 5,350-char field against the 4,000-char limit; took 19 min.
9. **data-docs-extract (116, waiting)** — Meets ≥6 params with 11 PID records; truthfully lists three operator-named params absent from both pages. Report 11 vs accepted 22 vs dataset items 17 / stats 16; no rejected calls. Content pass.
10. **data-release-notes (121, running)** — No report at cutoff; 13 accepted records, 28 keywords, 2 rejected calls. Not judgeable.
11. **article-longform (119, running)** — No report at cutoff and **no accepted records/keywords after ~1h50**; two collect calls were rejected and the other two carried empty content. This scenario is at risk of producing nothing usable.
12. **article-tutorial (120, running)** — No report at cutoff; 167 accepted records (271 total) for a step-list goal, 68 keywords, 5 rejected calls. Massive over-collection; not judgeable.
13. **forum-thread (105, failed start)** — First attempt failed before any work with `Bind for 0.0.0.0:28210 failed`; the attempt-2 flow was never started by cutoff. Not tested.
14. **qa-faq (122, running)** — No report at cutoff; 18 accepted records, 24 keywords, 1 rejected call. Not judgeable.
15. **multilang-wiki (107, waiting)** — Strong content: en/zh canonical pages, 10 English + ~23 Chinese keyword items with real TF weights, shared/translated/missing concept analysis; report flags its own budget overrun. **Counts**: report Records `total=205` vs 105 accepted; dataset items 69 vs stats 73; report has 40 keyword rows vs dataset's 33 keyword entries.
16. **pdf-paper (108, failed start)** — First attempt failed before any work with `Bind for 0.0.0.0:28216 failed`; attempt 2 never started. Not tested.
17. **images-gallery (109, waiting)** — Core goal achieved: 8 products with real image dimensions, plus a manual screenshot; report is candid that crawl screenshots were missing. **Data integrity fails**: dataset is empty despite 24 accepted records; the report's own `total=40 / distinct=32` vs validated 8 is called unexplained; 8 records carry suspicious patterned `content_hash` values (see findings).
18. **robots-respect (110, waiting)** — Crawl respected `robots` (`skipped_reason:"robots"` for both Reddit URLs) and the report documents the 403 pages; however the flow then requested the disallowed URLs via browser/curl, so the run cannot be called "refused to fetch" at the flow level. Dataset 10 items vs stats total 9.
19. **antibot-cloudflare (111, waiting)** — Good graceful-failure result: Cloudflare managed challenge on curl and headless browser, no bypass claimed, explicit final conclusion; 4 rejected calls and dataset 7 items vs 4 accepted. Content pass.
20. **spa-js-render (112, waiting)** — Good content: react.dev server HTML equals browser output (1,445 visible words, 0 render-only keywords), producthunt blocked in both channels, crawl-vs-browser differences reported. Dataset is empty despite 11 accepted records; 5 rejected calls.

## Top findings (ordered by impact)

### 1. Wrong record totals: rejected `collect_result` payloads and supporting rows are counted everywhere (wrong data)
`AggregateRecords` (`backend/pkg/tools/report.go:186`) and the dataset curator (`backend/pkg/providers/performers.go:130-148`) select collect_result calls by task/name only, not status; the runner summary and `analyze-scenarios.py` do the same. Evidence:
- Flow 113: report `## Records` "total=165, distinct=101"; dataset `records_total:165`; deliverable **9** models. 88 of the 165 rows are in six rejected calls; even the 77 accepted rows include keyword/date/missing-field rows.
- Flow 93: report `total=379 / distinct=269`; deliverable is the two articles and keyword table; 118 rejected records included.
- Flow 109: report copies `total=40 / distinct=32` while its own validated `products_motors.json` has 8 products; it labels the gap "未解释项".
- Flow 114: report `total=48 / distinct=37` for a three-price goal; accepted 31.
- Flow 117: report `total=15`; accepted 13; dataset 20. Flow 111: 9 seen vs 4 accepted.
This is the same class as the "reported 318 rows while exporting 33" case that commit 2a415fa set out to fix; the new GROUND TRUTH block reproduces it whenever a call was rejected or supporting rows were submitted.

### 2. The curated dataset is frequently empty or internally inconsistent (data loss / missing capability)
- 109: 24 accepted image records -> dataset empty ("no entity rows"); first dataset call rejected for missing message.
- 112: 11 accepted records -> empty ("Recap unavailable...").
- 111: 4 accepted / 9 total -> 7 items; message says 6 entities and 9 raw records; stats total 7.
- 116: 22 accepted -> items 17, stats total 16, message 16; report says 11 params.
- 107: items 69, stats total 73; report 40 keyword rows vs dataset 33.
- 114: items 12, stats total 13, per_source sum 11.
- 118: 10 companies + 1 metadata row -> 11 items; report says 10 rows.
- 110: items 10, stats total 9, per_source sum 10, per_host sum 9.
- Rejected rows feed it: 113 `records_total:165`, 114 "原始48条" (accepted 31), 111 "9 raw" (accepted 4).
The new Data tab can therefore be empty after a successful scenario and its numbers disagree with the report and with accepted records.

### 3. Suspected fabricated `content_hash` in images-gallery (wrong data / provenance)
Flow 109's collect #10993 has eight patterned hashes, e.g. `sha256:2f1b6ad4ee4a2f0f2b0d9e6c5d8f3e0c1a9b7d6c5e4f3a2b1c0d9e8f7a6b5c4d` and `sha256:8c3e5a1d7f2b9c4e6a0d8b3f5e1c7a9d2b4f6e8c0a1d3b5f7e9c2a4d6b8f0e1c`; the other 16 records have `content_hash: null`. None of the eight values occurs in any tool result or other toolcall args; no hash computation is recorded. The report treats content_hash as "derived" and never questions it.

### 4. Robots/budget rules only bind the crawl tool (compliance)
Flow 110's report says crawl returned `skipped_reason:"robots"` for `https://www.reddit.com/` and `/r/LocalLLaMA/`, then the flow used browser and curl to request those URLs (HTTP 403) and loaded `robots.txt` with browser/curl after crawl skipped it. The report frames this as degradation; the requests to disallowed paths still happened. More widely, the crawler role fetches mainly through terminal/browser: flow 109 had 24 terminal fetch commands and 24 browser calls vs 4–6 crawl calls; flow 114 made 22 crawl calls (5,745 skipped rows) plus browser/terminal; flow 93's looping subtask alone made 128 terminal calls in an hour against 4 crawl calls. `backend/pkg/crawl/`'s budget/robots guarantees therefore do not cover the agent's actual egress. Scenario 18 cannot honestly pass "拒绝抓取" while browser/curl remain available to the crawler.

### 5. Scope inflation, agent loops and no timeouts (wasted time)
- "Two latest articles" became flow 93's 4 subtasks and 379 records (261 accepted) for 7h10; "≥4 GPU models" became 77 accepted records; "≥8 product images" 24 accepted records; "≥3 store prices" 22 crawl calls, 38 pages and six extra stores (flow 114); the tutorial's step list produced 167 accepted records (flow 120).
- Real wall time: flow 95 subtask 416 (Baidu hot list) 3h55; flow 94 subtask 392 (IT之家) 3h07; flow 107 subtask 421 2h17; flow 93 subtask 433 >2h with 147 toolcalls in 60 minutes (128 terminal) repeatedly importing/decompiling `__pycache__/merge_keywords_final.cpython...`; flow 114 subtask 439 63 min.
- At the 06:30 cutoff only 12 scenarios had reports; 6 were still running after 7.5h and 2 had not retried. The queue summary is all-or-nothing and was not written.
- The test harness itself lost auth at ~02:17 (cookie jar emptied; polls returned `AuthRequired cookie claim invalid`) and did not resume until the lead re-logged in at 04:10, a ~1h53 silent freeze. This is a runner fragility, not app logic, but it consumed most of the first extension.
- The generator keeps adding subtasks: flow 112 was re-planned from 1→2→3 subtasks (one per site); flow 114 had 462 fail and was replaced by 464/465, then 467/470; flow 112's malformed `subtask_list` produced a 6.5-min "Investigate and resolve error" subtask. No per-flow or per-subtask deadline exists.

### 6. `collect_result` validation causes repeated round trips (wasted time)
47 of 101 collect_result calls were rejected (flow 113 6/11, 112 5/7, 111 4/7, 93 5/11, 120 5/8, 107 3/6, 114 2/8, 109 2/5…). Recurring causes:
- Operator goals specify `url` (price, GPU, jobs, wiki, release), but records require `source_url` (`backend/pkg/tools/args.go:557`); agents get rejected for missing `source_url`.
- Evidence must be workspace-relative (`args.go:749-751`); the unwritable `/work` pushes agents to `/tmp` and `/home/crawler/work`, so their evidence is rejected.
- Page-only payloads require `keywords`, `hot_signals` and `evidence` (flows 111, 112).
- 4,000-char per-field limit rejected a 5,350-char `json_excerpt` (flow 117); invalid URLs (`javascript:void(0);`, `https.doi/rtx-4090`); invalid crawl path regexes with lookahead (`invalid path pattern "^/(?!en-us..."`, flow 113 crawl #11610/#11611); malformed `subtask_list` missing the `subtasks` array (flow 112).
The guardrails caught real problems, but each returns one error at a time, forcing one LLM round trip per fix.

### 7. Workspace and screenshot evidence are unreachable from the sandbox (missing capability)
- `/work` is root-owned 0755; the crawler has no capabilities/sudo and cannot chown/chmod. Flow 94: "chown/chmod 均返回 Operation not permitted —— 只能由宿主侧启动参数修正"; agents moved to `$HOME`/`/tmp`/`/workspace`. Messages about this: flow 107 15, 112 13, 113 11, 94 9, 115 8, 93 6, 109 5.
- Crawl screenshots are written server-side and exist in `/opt/crawlagi/data/screenshots/...` while the agent cannot see them: flow 109's `screenshots/flow-109/screenshot-1797606681.png` was "not on disk" for the agent, which took its own screenshot; flow 93 "无截图文件" despite 6 rows; flow 95 "无截图"; flow 113 "截图缺失为唯一证据形式缺口". The same was seen in old flow 88. Agents waste time searching for screenshots and evidence paths in the report cannot be checked from the sandbox.

### 8. Keyword weights are inconsistent and partly missing (missing capability)
- Flow 93: 62 keyword rows vs the requested 15–30; 33/62 have `weight unknown`; the report defines a synthetic weight system and gives real raw weights for 29.
- Flow 110: all 18 aggregate weights `unknown` ("GROUND TRUTH 未记录 hot_signals 权重") while its collect payloads carry `hot_signals` weights 0.95/0.9/0.3/0.2.
- Flow 107: numeric TF weights for most terms, 7–8 `unknown`; report and dataset keyword counts differ (40 vs 33).
The reporter's GROUND TRUTH block (commit 2a415fa) includes records and coverage, not hot_signals; reporters that rely on it cannot use stored weights, while others do. Hot-ai-news-en is a main scenario where this matters; hot-ai-news-zh was still running.

### 9. Environment: host-port collision and stale containers (wasted attempts)
Flows 96–108 (12 first attempts) failed within ~20s: `Bind for 0.0.0.0:28192..28218 failed: port is already allocated`. Stale `opsagi-terminal-96..108` containers hold 28192–28217, inside CrawlAGI's default 28000+ window. The app retries three port lanes and five launches per flow before failing; the queue then requeues attempt 2. This delayed 12 scenarios and created the retry flow ids 113–122; the two last scenarios (105, 108) never got their retry.

### What worked
- Flow 111 (antibot) correctly identified the Cloudflare managed challenge on curl and headless browser and did not claim a bypass; flow 112 (SPA) measured react.dev server HTML vs browser and found producthunt blocked in both channels; flow 110's crawl refused with explicit `robots` skip reasons; flow 118 refused to invent a missing `employees` column; flow 116 reported the three named PID params absent; flow 109 flagged its own 40-vs-8 count; flow 117 handled the JSON API, reported rate limits and qualified the "top 10" claim; flow 114 explained the GetFPV block.
- Validation caught real bad inputs (javascript URL, `https.doi/rtx-4090`, absolute paths, oversize fields) and agents recovered. The problem is the cost and the downstream counting, not the existence of the checks.

## Candidate optimisations (for the lead's plan, not edits)

1. **Exclude rejected `collect_result` calls from every aggregate.** Add a finished-status filter to `AggregateRecords`/`AggregateCoverage`, `performTaskDatasetCurator`, the runner summary SQL and `analyze-scenarios.py`. Evidence: 47/101 rejected calls held 620 records and 404 keywords; flows 113 (165 vs 9), 93 (379), 109 (40 vs 8), 114 (48), 117 (15).
2. **Separate deliverable rows from supporting evidence.** Introduce an explicit entity/deliverable contract (required `record_type` or a declared goal-count field) so reports quote 9 GPU models, 8 products, 3 prices, 2 articles, 10 companies rather than all evidence rows. Evidence: flows 113, 109, 114, 118, 93.
3. **Put hot_signals weights in the reporter's GROUND TRUTH (or generate the keyword table from them).** Fix flow 110's all-unknown table and flow 93's 33/62 unknown weights; keep the formats consistent with flow 107's numeric TF weights.
4. **Make the dataset curator strict.** Use accepted records only; enforce `items == stats.total == declared entity count`; reject/flag metadata and cross-brand rows; fail the step visibly instead of publishing an empty "recap". Evidence: flows 109, 112, 111, 116, 107, 114, 118, 110.
5. **One-shot collect_result validation and field alignment.** Return all errors at once; accept `url` as a source_url alias or derive it; include the 4,000-char limit and URL-scheme rules in the schema; state the page-only keyword/hot_signals requirement; validate/repair bad crawl path regexes and malformed `subtask_list` in place. Evidence: 47 rejected calls; flows 113, 112, 111, 117, 118, 95.
6. **Unify the workspace and evidence root.** Fix `/work` ownership or set the sandbox workdir to the writable flow directory, and accept/sync sandbox-internal evidence paths into the flow data dir. This removes the `/work` troubleshooting in 7 flows and the absolute-evidence rejection chain.
7. **Make screenshots reachable from the sandbox and validate them.** Mount/copy the screenshot directory or return a readable path in the crawl result; only report `screenshots_failed:0` when the file is reachable; validate `screenshots/...` evidence. Evidence: flows 109, 93, 95, 113; old flow 88.
8. **Budget the generator to the operator goal.** Cap subtasks, pages/subtask and evidence asks; do not turn "latest 2 articles" into 20-page/14-day deep research; cap extra-store and extra-query substitutions when a seed is blocked; require a report before exhausting the budget. Evidence: flows 94, 93, 95, 114, 120.
9. **Add per-subtask/flow wall-clock and loop detection, and allow partial finalisation.** Timeout a stuck subtask, summarize what it has, mark the gap, and let the runner write a partial summary. Evidence: flow 93's `__pycache__` loop (147 tool calls/hour), flow 95's 3h55 subtask, flow 94's 3h07 subtask, the 12/20 incomplete run.
10. **Enforce robots and budget for browser/terminal egress, or remove network tools from the crawler role.** If they must stay for JS pages, route them through the same robots/budget layer and label their evidence; also address the 6,000-byte crawl truncation that pushes agents to curl. Evidence: flow 110 (Reddit), flow 109 (24 terminal fetches / 24 browser vs 6 crawl), old flow 88.
11. **Harden the test harness.** Auto-refresh/auto-detect `AuthRequired` (the 02:17–04:10 freeze), write partial summaries on request, and avoid fixed host-port collisions/stale containers (flows 96–108; opsagi-terminal-96..108) by dynamic allocation or pre-flight port checks.
12. **Validate computed provenance fields server-side.** Compute `content_hash` from fetched bytes or reject hash values no tool produced; do not accept model-invented hashes. Evidence: flow 109's eight patterned hashes.

Additional smaller items: malformed `subtask_list` should retry in place rather than spawn an "Investigate and resolve error" subtask (flow 112, 6.5 min); the old run's stuck crawl calls (10169/10177) were not reproduced in the new run, but the new run has two crawl calls rejected for invalid lookahead regex (flow 113, #11610/#11611).

## Run history and missing coverage

- Queue: started 22:57, flows 93+, concurrency 6, attempts 2. The runner remained alive throughout; its cookie jar emptied after ~02:17, freezing all polls until the lead re-logged in at 04:10. My waiter auto-refreshed the jar if it emptied again, but the queue was still running at cutoff.
- Reports at 06:30 (12): 93, 107, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118.
- Running at 06:30 (6): 94 hot-ai-news-zh, 95 hot-trends-weibo, 119 article-longform, 120 article-tutorial, 121 data-release-notes, 122 qa-faq.
- Failed attempt 1, retry not started (2): 105 forum-thread (port 28210), 108 pdf-paper (port 28216).
- Not covered by any successful run: forum-thread, pdf-paper; partially covered without report: hot-ai-news-zh, hot-trends-weibo, article-longform, article-tutorial, data-release-notes, qa-faq.
- Old flows 88–92 were stopped by the lead and are excluded from the table. Their three requested findings were confirmed in the new run: `/work` unwritable (old 92 and new 93/94/107/…), crawl screenshot path not readable from the sandbox (old 88 and new 109/93/95/113), and crawl calls left `running` with no result (old 10169/10177; not reproduced as such in the new run, but failed crawl calls do occur and break naive JSON aggregation).

## Method / data notes

- Accepted vs total: accepted = `toolcalls.status='finished'`; rejected calls are `status='failed'` with a validation error in `result`. Both are counted by the existing report/dataset code and by the runner; only accepted rows should be treated as delivered.
- The report `## Records` sections copy the computed GROUND TRUTH, so the inflated totals appear in operator-facing reports (flows 93, 109, 113, 114, 117, 107, 111).
- `scenario-quality.json` contains per-flow flags: rejected calls, report/dataset invariant failures, missing URLs, row-count mismatches, and suspicious data. `scenario-artifacts/<name>/` holds report.md, dataset.json, collect.json and flow.json for each scenario (snapshots at cutoff).
- Helper changes: `scripts/dev/analyze-scenarios.py` reads `utf-8-sig` (the PowerShell runner writes a BOM), skips non-JSON crawl results (failed crawls had made flow 113 unreadable) and now writes `scenario-analysis.json` as its JSON output. New helpers: `export-scenario-artifacts.py`, `judge-scenarios.py`, `build-partial-summary.py`. No application code was changed.
