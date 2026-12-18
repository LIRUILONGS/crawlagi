# Scenario test → optimization plan (2026-12-19)

The 20-scenario suite (`scripts/dev/scenarios-suite.json`, `docs/scenario-suite.md`) ran against the live stack from 2026-12-18 22:57. At the 06:30 cutoff **12 of 20** scenarios had a report, **6** were still running (94, 95, 119, 120, 121, 122) and **2** never got past flow creation (105 forum-thread, 108 pdf-paper — port collision, retry queued). The per-scenario table, verdicts and evidence are in `scenario-analysis.md` / `scenario-quality.md`; raw artifacts (reports, collect and dataset args, crawl stats) in `scenario-artifacts/`.

What passed: the Cloudflare scenario identified the managed challenge and did not claim a bypass; the SPA scenario measured server HTML against browser output and reported the differences; the robots scenario's crawl refused disallowed URLs with an explicit `robots` reason; the wiki-table scenario refused to invent a missing `employees` column; the docs scenario named three parameters absent from both pages; the GitHub-API scenario handled JSON and the rate limit and qualified its "top 10" claim; the price scenario explained the blocked store.

## P0 — data correctness

**P0-1. Only finished `collect_result` calls may feed any aggregate.**
Evidence: 101 collect_result calls were made across 18 submitting flows and **47 were rejected**; the rejected calls carry **620 of the 1,514 record rows and 404 of the 949 keywords**. The report's `## Records` block, the dataset curator, the runner summary and `analyze-scenarios.py` all select by tool name only: flow 113 reports 165 rows / dataset 165 for **9 GPU models**; flow 93 reports 379 rows for two articles; flow 109 reports 40 rows for **8** products; flow 114 reports 48 for 3 prices; flow 107 reports 205 against 105 accepted. The same class as the "318 rows vs 33" that commit 2a415fa was meant to fix.
Change: filter on `status = 'finished'` in `AggregateRecords`/`AggregateCoverage` (`backend/pkg/tools/report.go`), the curator's loop (`backend/pkg/providers/performers.go`), the runner SQL and the analysis script; pin with a test where a failed tool call's records are excluded.
Acceptance: for flows 113/93/109/114/107 the report and dataset totals equal the accepted count; the scenario table shows accepted = total.

**P0-2. The dataset curator must be strict or absent, never empty or inconsistent.**
Evidence: flow 109 (24 accepted image records) and flow 112 (11 accepted) produced an **empty** dataset; flow 111 7 items against 4 accepted; flow 116 items 17 / stats 16 / report 11; flow 107 items 69 / stats 73 and 40 keyword rows against the dataset's 33; flow 114 12 items / stats 13 and a Diatone Mamba cross-brand row; flow 118 10 companies + 1 metadata row; flow 110 items 10 / stats 9.
Change: feed only accepted records; make `Validate()` require `items` non-empty whenever the task had accepted records and require `stats.total == len(items)`; drop meta/summary rows; include the accepted-record count in the message so the UI can compare. When the curator cannot curate, record a typed failure on the flow (not an empty recap).
Acceptance: no empty dataset for a task with accepted records; items == stats.total == declared entity count in every scenario rerun.

**P0-3. `content_hash` must come from fetched bytes, not the model.**
Evidence: flow 109's collect #10993 carries eight **patterned** hashes (e.g. `sha256:2f1b6ad4ee4a2f0f2b0d9e6c5d8f3e0c1a9b7d6c5e4f3a2b1c0d9e8f7a6b5c4d`, `sha256:8c3e5a1d7f2b9c4e6a0d8b3f5e1c7a9d2b4f6e8c0a1d3b5f7e9c2a4d6b8f0e1c`); none appears in any tool result, and the other 16 records have `content_hash: null`. The report repeats them as "derived".
Change: compute the page hash server-side (the crawl result already has the page content) and either verify a record's `content_hash` against the task's pages or drop the field with a note; the reporter's ground truth should show the check result.
Acceptance: a record carrying a hash no page produced is rejected or stripped; a record with the real page hash passes.

**P0-4. Separate deliverable rows from supporting rows.**
Evidence: report `total=165` vs 9 GPU models; `40` vs 8 product images; `48` vs 3 prices; `205` vs 10 companies; dataset 20 vs report 15 in flow 117; flow 118's 11th item is a metadata row. The agents pack keyword/date/missing-field rows into the same `records` array, so the headline count is not the deliverable.
Change: give records an optional `record_type` (or a `deliverable` flag), count types in the ground truth, and have the report state the operator's requested count against the deliverable type (9 models, 3 prices, 8 images). The curator's stats should use the same type split.
Acceptance: a rerun of 113 reports "9 models" (not 165) as the headline; the per-type table reconciles to the records.

## P1 — reliability, time and egress

**P1-5. Wall-clock budget, loop detection and partial finalisation.**
Evidence: flow 95's Baidu subtask ran 3h55; flow 94's IT之家 subtask 3h07; flow 107's subtask 2h17; flow 93 took **7h10** for two articles and looped on `__pycache__` for 147 tool calls in one hour (128 terminal); flow 120 accepted 167 records for a step list. At cutoff 6/20 flows were still running and the runner writes its summary only when every scenario settles.
Change: a per-subtask and per-flow wall-clock/step budget; loop detection (same command/target repeated); on expiry, summarise what exists, mark the gap, and let the flow finish; let the queue write a partial summary on request.
Acceptance: no subtask exceeds its budget; a flow whose subtask expired still produces a report and a dataset.

**P1-6. Make `/work` writable (or move the workdir) and accept sandbox evidence paths.**
Evidence: the sandbox image runs as uid 1000 `crawler` while `/work` is `root:root 0755` (created by `os.MkdirAll(..., 0755)` in `pkg/docker/client.go`); agents cannot `chown`/`chmod` (flow 94: Operation not permitted) and move to `/tmp`/`$HOME`, which the evidence validator then rejects as absolute. Messages: flow 107 15, 112 13, 113 11, 94 9, 115 8, 93 6, 109 5.
Change: own the workdir with the container user at creation (chown 1000:1000 or make the image's user match), and either sync sandbox evidence paths into the flow files dir or accept them as evidence.
Acceptance: an agent can create and read files under `/work`; evidence under `/work` passes validation without a workaround.

**P1-7. Screenshots must be reachable from the sandbox, and the flag must reflect that.**
Evidence: crawl screenshots exist in the DB and under `/opt/crawlagi/data/screenshots/flow-*`, but the agent cannot see them: flow 109 said `screenshots/flow-109/screenshot-1797606681.png` was not on disk and took its own; flow 93 reported "无截图文件" despite 6 rows; 95, 113 and old 88 similar.
Change: mount/copy the screenshot directory into the sandbox (or return a sandbox-readable path in the crawl result); set `screenshots_failed` only when the file was not stored **and** not reachable.
Acceptance: an agent can open a returned screenshot path; evidence referencing `screenshots/...` validates.

**P1-8. Robots and page budget must bind browser and terminal egress, or the crawler role must not have unconstrained egress.**
Evidence: flow 110's crawl refused Reddit with `skipped_reason:"robots"`, then the flow fetched the same URLs through browser and curl (403) and loaded robots.txt with them; flow 109 made 24 terminal fetch commands and 24 browser calls against 4–6 crawl calls; flow 114 made 22 crawl calls with 5,745 skipped rows plus browser/terminal. The 6,000-byte crawl truncation pushes agents to curl.
Change: route browser/terminal fetches through the same host/robots/budget gate for the crawler role (or remove raw network from its tools), and raise/stream the crawl content limit enough that curl is not the workaround.
Acceptance: robots-respect reruns show zero requests to disallowed paths from any tool; the report states the rule and the egress channel.

**P1-9. One-shot `collect_result` validation and a friendlier schema.**
Evidence: 47/101 calls rejected, one error at a time: `url` accepted in the operator goal but `source_url` required in the record; `/work` unwritable pushed `/tmp` evidence; page-only payloads still need `keywords`/`hot_signals`/`evidence`; a 4,000-char field rejected flow 117's 5,350-char `json_excerpt`; `javascript:void(0);` and `https.doi/rtx-4090`; crawl allow_paths with lookahead (`(?!...)`) failed in flow 113; a malformed `subtask_list` produced a 6.5-minute "Investigate and resolve error" subtask in flow 112.
Change: return all validation errors in one response; accept `url` as an alias for `source_url`; put the 4,000-char/URL/regex rules in the schema text; validate crawl path regexes and `subtask_list` shape before the call (or retry in place with the error).
Acceptance: a payload with several defects reports all of them at once; a rerun with an operator-style `url` field is accepted.

**P1-10. Generator scope discipline.**
Evidence: "two latest articles" became 4 subtasks / 379 records / 7h10 (flow 93); "≥4 GPU models" 77 accepted rows (113); "≥8 images" 24 accepted rows (109); "≥3 store prices" 22 crawl calls / 38 pages / six extra stores (114); "step list" 167 accepted rows (120).
Change: cap subtasks and pages from the operator's goal text; cap extra-store/extra-query substitution when a seed is blocked; require a report before the budget is exhausted.
Acceptance: the generator's plan does not exceed the operator's stated counts by more than one page per item; the flow finalises on time.

**P1-11. Host-port collisions and stale containers.**
Evidence: 12 first attempts (flows 96–108) failed within ~20 s with `Bind for 0.0.0.0:28192..28218 failed: port is already allocated`; stale `opsagi-terminal-96..108` containers occupy the same 28000+ window. The app retries three lanes and five launches, then fails the flow.
Change: allocate the terminal port from the free range at container start (the port retry added in a36420e only moves lanes), and/or reclaim orphan containers from the same port range; the test harness should pre-flight the port window.
Acceptance: a new flow starts while another project holds 28000+ ports; no `Bind` failure in the next run.

**P1-12. Harden the test harness.**
Evidence: the queue's cookie jar emptied at ~02:17 and its polls returned `AuthRequired cookie claim invalid` until the lead re-logged at 04:10 (~1h53 silent freeze); `.ps1` is read as ANSI by Windows PowerShell 5.1, so a Chinese label silently swallowed the seed interpolation and 5 flows ran without their seeds; the summary is written only when every scenario settles.
Change: re-login automatically on 401/403, keep the runner ASCII-only (or save as UTF-8 BOM), write a partial summary on demand, and log a heartbeat line so a stall is detectable.
Acceptance: a 3-hour queued run survives a cookie expiry; the log never goes silent for more than 2 polls.

## P2 — keyword signal and reporting polish

**P2-13. Keyword weights in the reporter's ground truth.** Evidence: flow 93 62 keyword rows, 33/62 `weight unknown`; flow 110 all 18 weights unknown although its collect payloads carry `hot_signals` weights 0.95/0.9/0.3/0.2; flow 107 has real TF weights and 7–8 unknown; the report row count (40) differs from the dataset's (33). Change: include `hot_signals` (term, weight, source_url, placement) in the GROUND TRUTH block, and quote the weights from it; align the keyword count with the dataset.
Acceptance: no keyword table row with `unknown` weight when the payload had one.

**P2-14. Keyword count aligned with the request.** Flow 93 delivered 62 keywords when asked for 15–30. Change: state the requested range in the report and trim by weight.
Acceptance: report's keyword list is within the requested range or explains the overflow.

## Suggested order

1. P0-1 → P0-2 → P0-3 → P0-4 (data correctness; a rerun of 6 scenarios should show clean counts, consistent datasets, no fabricated hashes).
2. P1-6 → P1-7 → P1-8 → P1-9 (sandbox/evidence/egress/validation; removes most retry loops).
3. P1-5 → P1-10 → P1-11 → P1-12 (time, scope, ports, harness).
4. P2-13 → P2-14 (keyword polish).
