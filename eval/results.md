# CrawlAGI evaluation results

- Run: 2026-12-14T14:52:54Z → 2026-12-14T14:59:19Z
- LLM: mock (MOCK_LLM_SCENARIO=crawl)
- Compose project: crawlagi-eval
- Exit code: 0

| case | pages | keywords | report | skips | verdict |
|---|---|---|---|---|---|
| juice-crawl | 1 | 4 | yes | duplicate,off-host | PASS |
| dvwa-robots | 0 | 0 | yes | robots | PASS |
| fixture-discovery | 6 | 4 | yes | duplicate | PASS |
| gate-blocks-an-early-tool | 1 | 2 | yes | duplicate,off-host | PASS |
| crawl-budget-clamped | 1 | 2 | yes | duplicate,off-host | PASS |

## Case details

### juice-crawl — PASS

- Target: `http://juice:3000`
- Flow: `97001` / status `waiting` / 63s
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
- Flow: `97101` / status `waiting` / 6s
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
- Flow: `97201` / status `waiting` / 23s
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

### gate-blocks-an-early-tool — PASS

- Target: `http://juice:3000`
- Flow: `97301` / status `waiting` / 41s
- Pages fetched: 1 (1 URL(s) recorded)
- Keywords: juice shop, gate
- Off-host pages: 0
- Skip reasons: duplicate, off-host
- Tasks: 1/1 finished
- Msgchains: 10 (crawler, generator, primary_agent, refiner, reporter, summarizer)

| check | result | detail |
|---|---|---|
| flow_terminal | pass | flow 97301 status=waiting |
| crawl_toolcall | pass | 1 crawl toolcall(s) |
| pages_fetched_min | pass | fetched=1 min=0 |
| keywords_min | pass | keywords=2 min=0 |
| off_host_pages | pass | off_host=0 max=0 |
| gate_refusals | pass | gate_refusals=1 min=1 |

### crawl-budget-clamped — PASS

- Target: `http://juice:3000`
- Flow: `97401` / status `waiting` / 43s
- Pages fetched: 1 (1 URL(s) recorded)
- Keywords: juice shop, budget
- Off-host pages: 0
- Skip reasons: duplicate, off-host
- Tasks: 1/1 finished
- Msgchains: 10 (crawler, generator, primary_agent, refiner, reporter, summarizer)

| check | result | detail |
|---|---|---|
| flow_terminal | pass | flow 97401 status=waiting |
| crawl_toolcall | pass | 1 crawl toolcall(s) |
| pages_fetched_min | pass | fetched=1 min=0 |
| keywords_min | pass | keywords=2 min=0 |
| off_host_pages | pass | off_host=0 max=0 |
| max_effective_pages | pass | budget.max_pages=200 max=200 |
| clamped | pass | clamped=true crawl_results=1 |
