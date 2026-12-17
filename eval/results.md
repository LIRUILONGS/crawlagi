# CrawlAGI evaluation results

- Run: 2026-12-17T03:59:17Z → 2026-12-17T04:00:53Z
- LLM: mock (MOCK_LLM_SCENARIO=crawl)
- Compose project: crawlagi-eval
- Exit code: 0

| case | pages | keywords | report | skips | verdict |
|---|---|---|---|---|---|
| juice-crawl | 1 | 4 | yes | duplicate,off-host | PASS |
| dvwa-robots | 0 | 0 | yes | robots | PASS |
| fixture-discovery | 6 | 4 | yes | duplicate | PASS |

## Case details

### juice-crawl — PASS

- Target: `http://juice:3000`
- Flow: `97001` / status `waiting` / 39s
- Pages fetched: 1 (1 URL(s) recorded)
- Keywords: juice shop, owasp, application security, web security
- Off-host pages: 0
- Skip reasons: duplicate, off-host
- Tasks: 1/1 finished
- Msgchains: 10 (crawler, generator, primary_agent, refiner, reporter, summarizer)

| check | result | detail |
|---|---|---|
| flow_terminal | pass | flow 97001 status=waiting |
| crawl_toolcall | pass | 1 crawl toolcall(s) |
| pages_fetched_min | pass | fetched=1 min=1 |
| keywords_min | pass | keywords=4 min=3 |
| report | pass | report_result=1 finished_report=true |
| off_host_pages | pass | off_host=0 max=0 |

### dvwa-robots — PASS

- Target: `http://dvwa/`
- Flow: `97101` / status `waiting` / 23s
- Pages fetched: 0 (0 URL(s) recorded)
- Keywords: -
- Off-host pages: 0
- Skip reasons: robots
- Tasks: 1/1 finished
- Msgchains: 10 (crawler, generator, primary_agent, refiner, reporter, summarizer)

| check | result | detail |
|---|---|---|
| flow_terminal | pass | flow 97101 status=waiting |
| crawl_toolcall | pass | 1 crawl toolcall(s) |
| pages_fetched_min | pass | fetched=0 min=0 |
| pages_fetched_max | pass | fetched=0 max=0 |
| keywords_min | pass | keywords=0 min=0 |
| expected_skip_reasons | pass | expected=robots observed=robots |
| off_host_pages | pass | off_host=0 max=0 |

### fixture-discovery — PASS

- Target: `http://fixture/`
- Flow: `97201` / status `waiting` / 12s
- Pages fetched: 6 (6 URL(s) recorded)
- Keywords: ledger, settlement, reconciliation, merchant
- Off-host pages: 0
- Skip reasons: duplicate
- Tasks: 1/1 finished
- Msgchains: 10 (crawler, generator, primary_agent, refiner, reporter, summarizer)

| check | result | detail |
|---|---|---|
| flow_terminal | pass | flow 97201 status=waiting |
| crawl_toolcall | pass | 1 crawl toolcall(s) |
| pages_fetched_min | pass | fetched=6 min=4 |
| keywords_min | pass | keywords=4 min=2 |
| required_keywords | pass | missing=- |
| off_host_pages | pass | off_host=0 max=0 |
