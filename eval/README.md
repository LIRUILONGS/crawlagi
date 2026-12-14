# Collection evaluation harness

`eval/run.sh` answers the question the deterministic e2e test does not: **is the collection actually good, and did this change make it worse?** It brings up an isolated stack, runs a small named suite of collection cases against fixed local targets, scores each case against thresholds, and exits non-zero when a case regresses.

The e2e script proves the pipeline runs end to end. This harness pins the *output* of that pipeline: how many pages were fetched, which keywords came back, whether the reporter wrote, and whether a refusal was recorded for the right reason.

## Quick start

```bash
bash eval/run.sh
```

Requirements: Docker with Compose v2, `curl`, `python3`, and the images listed below. The run never touches the developer stack: it uses compose project `crawlagi-eval`, its own network and container names, and its own host ports.

```bash
KEEP=1 bash eval/run.sh          # leave the stack up for inspection
POLL_TIMEOUT=900 bash eval/run.sh
```

The default LLM is the deterministic mock (`MOCK_LLM_SCENARIO=crawl`). To score a real model, export all three of `LLM_SERVER_URL`, `LLM_SERVER_KEY` and `LLM_SERVER_MODEL`; they are passed to the app as the `custom` provider and replace the mock. The URL must be reachable from inside the app container, not just from the host. Expect real-model runs to fail the fixed thresholds until the suite is calibrated for that model — that is a model change, not a harness regression.

Required images (the script fails with a clear message if one is absent):

| Image | Built or pulled by |
|---|---|
| `crawlagi/crawlagi:latest` | `docker build -t crawlagi/crawlagi:latest .` |
| `crawlagi/toolbox:latest` | `bash scripts/build-sandbox.sh` |
| `pgvector/pgvector:pg17` | `docker pull` |
| `vxcontrol/scraper:latest` | `docker pull` |
| `node:24-alpine` | `docker pull` (mock LLM) |
| `vulnerables/web-dvwa:latest` | `docker pull` |
| `bkimminich/juice-shop:latest` | `docker pull` |
| `nginx:1.25` | `docker pull` (fixture) |

## What the cases pin down

`eval/cases.json` is the suite. Every case is a flow input plus thresholds:

| Case | Target | What it pins down |
|---|---|---|
| `juice-crawl` | `http://juice:3000` | The happy path through a JavaScript-rendered target: at least one fetched page, at least three keywords, the reporter barrier, and a real `crawl` toolcall. The crawler must not leave the seed's host. |
| `dvwa-robots` | `http://dvwa/` | The guardrail, not the harvest: DVWA's `robots.txt` is `Disallow: /`, so the case requires **zero** fetched pages and a `robots` skip reason. A change that makes `crawl` ignore robots by default turns this case red. |
| `fixture-discovery` | `http://fixture/` | Link-following over a deterministic six-page static site: at least four fetched pages and the terms `ledger` and `settlement` in `collect_result.keywords`. It proves the frontier reads a real anchor graph rather than only the seed. |
| `gate-blocks-an-early-tool` | `http://juice:3000` | The pre-crawl gate: the mock forces `memorist` before `crawl` and the case requires at least one gate refusal, then a real `crawl` toolcall. A change that lets a gated tool run before the first crawl turns this case red. |
| `crawl-budget-clamped` | `http://juice:3000` | The crawl budget ceiling: the mock asks `crawl` for `max_pages: 500` and the case requires a recorded `budget.max_pages` of at most 200 with `clamped` true. A change that lets the model raise the ceiling at run time turns this case red. |

The fixture is authored in [`eval/fixture/`](fixture/): one index linking to five articles, each article naming `ledger` and `settlement` at least twice. It is plain HTML, has no JavaScript and no external assets, and is served by nginx on the compose network.

Juice Shop is a client-rendered SPA, so its rendered link graph can expose one page more or less between runs; the case pins a floor (`min_pages_fetched: 1`) and the no-off-host rule rather than an exact count. The fixture is the fixed-count discovery case.

### Case schema

Each case has `name`, `target`, `prompt`, and an `expect` object:

| Field | Meaning |
|---|---|
| `min_pages_fetched` | Minimum `fetched` reported by the largest `crawl` toolcall result. |
| `max_pages_fetched` | Optional maximum, used by `dvwa-robots` to pin zero rather than merely "at least zero". |
| `min_keywords` | Minimum distinct lowercased keywords across `collect_result` calls. |
| `required_keywords` | Optional terms that must appear in that keyword set. |
| `require_report` | Whether a finished `report_result` toolcall must exist. |
| `expected_skip_reasons` | Skip reasons that must appear in the crawl result's `pages[].skipped_reason` (empty means no requirement). |
| `max_off_host_pages` | Maximum fetched pages whose host is not one of the crawl's seeds (default `0`). |
| `require_crawl_toolcall` | Whether a `crawl` toolcall must exist. |
| `min_gate_refusals` | Minimum number of pre-crawl gate refusals: a non-`crawl` toolcall result equal to `tools.GateClosedMessage`. A gated call returns before its toolcall row exists, so the refusal is read from the msgchain transcript. |
| `max_effective_pages` | Maximum `budget.max_pages` recorded in the `crawl` toolcall result; there must be at least one crawl result. |
| `require_clamped` | Whether the `crawl` toolcall result must report `clamped: true`. |

A case that fails for a product defect is marked `"expected_failure": true` with a one-line `reason`. It stays in the scorecard as `XFAIL` so the defect is visible, and it does not make the suite exit non-zero. If it starts passing it is reported as `XPASS`; remove the marker only after checking that the fix is real and the threshold is still the right one.

## How a run works

1. Resolve free host ports and the required images.
2. Start compose project `crawlagi-eval` from `docker-compose.yml` + `docker-compose.e2e.yml` + [`eval/compose.eval.yml`](compose.eval.yml). The overlay renames the network and containers, mounts the eval-owned mock transcript, and adds `dvwa`, `juice` and `fixture` with healthchecks and **no host port publishing** — the scraper reaches them by service name.
3. Wait for `/api/v1/info`, log in as `admin@crawlagi.com` / `admin`, and keep the rotating session cookie updated on every request (`curl -b jar -c jar`).
4. For each case: reserve a flow-id slot, `POST /api/v1/flows/`, poll `flows.status` in postgres until `waiting` / `finished` / `failed` (a hard `POLL_TIMEOUT`, default 600s). `waiting` is terminal for scoring: the primary agent closing its subtask is the normal end of a campaign.
5. Snapshot `toolcalls`, `tasks` and `msgchains` from postgres, score the thresholds, print the scorecard, and write `eval/results.json` and `eval/results.md`.
6. Tear down unless `KEEP=1`; sandboxes created outside the compose project are removed by flow id either way.

The scorecard columns are `case | pages | keywords | report | skips | verdict`. The process exits `1` when any case that is not `expected_failure` fails, `0` otherwise.

## Deterministic transcript

The default stack uses an eval-owned OpenAI-compatible mock in [`eval/mock-llm/`](mock-llm/). It is the same protocol shape as `frontend/e2e/mock-llm/server.mjs` (streaming, tool calls, embeddings), but its transcript is keyed on the `EVAL_CASE=` marker in each flow input, because one stack serves three differently shaped targets. The shared Tier-2 mock and its DVWA transcript are not modified.

`eval/compose.eval.yml` sets `MOCK_LLM_SCENARIO=crawl`, and the transcript uses the same trick as the shared one: the crawler's second turn is recognised by the escaped `\"fetched\":N` key that can only come from a real crawl result.

The cases never touch the public internet: the only targets are `juice`, `dvwa` and `fixture` on the compose network.

## Adding a case

1. Add a row to `eval/cases.json` with `name`, `target`, `prompt` and thresholds. Put a unique `EVAL_CASE=<name>` marker in the prompt.
2. If the target is new, add a service to `eval/compose.eval.yml` on `crawlagi-network` with an `expose` (not `ports`) entry and a healthcheck that works inside that image. Targets must be reachable **from the scraper**, not just from the host.
3. If the target needs a different crawl shape (seed, depth, page budget, robots policy), add per-case rules to `eval/mock-llm/scenario-crawl.mjs` for the delegate, crawl, collect and done turns, keyed on the marker. Keep the per-case collect rules above the crawl rule and the per-case done rules above the delegate rule.
4. Run the suite. Add `expected_failure: true` and a `reason` only when the case exposes a real product defect; never lower a threshold to make a red case green.

**A threshold is only added when a real regression motivated it.** A number invented because it looks reasonable becomes a test that fails on the next legitimate improvement, or passes while the behaviour it names is broken. When a regression is found, add the narrowest threshold that would have caught it, and say which regression in the case's name or README line.

## Files

| Path | Purpose |
|---|---|
| [`cases.json`](cases.json) | The named suite and its thresholds. |
| [`compose.eval.yml`](compose.eval.yml) | Eval-only overlay: network/container names, mock transcript, three targets. |
| [`run.sh`](run.sh) | Stack lifecycle, login, flow creation, polling, snapshot, scoring. |
| [`evaluate.py`](evaluate.py) | Threshold evaluation, scorecard, `results.json`, `results.md`. |
| [`fixture/`](fixture/) | The deterministic six-page static site and its README. |
| [`mock-llm/`](mock-llm/) | Eval-owned deterministic OpenAI-compatible server and transcript. |
| [`empty.env`](empty.env) | The empty `--env-file` that keeps the checkout's `.env` out of the stack. |
| [`results.json`](results.json) / [`results.md`](results.md) | Written by the latest run. |

## Prompt A/B matrix

`eval/prompt-ab.sh` compares whole crawler prompt files across models and repeats. `backend/cmd/crawlprobe` runs the crawler agent alone, so a prompt change can be scored without the planner, database or reporter in the loop; the script builds that binary once, runs every model x variant x repeat cell against one target, and ranks the variants.

```bash
MODELS="deepseek-v4-flash strix-v4" VARIANTS="eval/prompts/a.tmpl eval/prompts/b.tmpl" REPEATS=2 \
LLM_SERVER_URL=... LLM_SERVER_KEY=... bash eval/prompt-ab.sh
```

Defaults are `MODELS="deepseek-v4-flash"`, `REPEATS=1`, `VARIANTS` equal to the shipped [`crawler.tmpl`](../backend/pkg/templates/prompts/crawler.tmpl) plus every `eval/prompts/*.tmpl`, and `TARGET=http://127.0.0.1:8099/`. `LLM_SERVER_URL` must be an OpenAI-compatible endpoint reachable from the host that runs the probe, and `LLM_SERVER_KEY` must be set; `LLM_SERVER_MODEL` is supplied per cell from `MODELS`.

The fixture lifecycle is owned by the script: when the default target does not answer it starts `prompt-ab-fixture` from `crawlagi/toolbox:latest` with [`fixture/`](fixture/) mounted read-only, reuses that container when it already runs, waits for the URL, and leaves it up afterwards. A non-default `TARGET` is never started by the script; the URL must already answer.

The probe is built once into `build/crawlprobe.exe` and each cell runs with `-quiet -max-turns 8 -max-pages 5`. The script then writes [`prompt-ab-results.md`](prompt-ab-results.md) and `prompt-ab-results.json`, whose per-cell fields are `runs`, `crawl_first` (fraction of runs whose `first_tool` is `crawl`), `keywords_mean`, `turns_mean`, `issues_mean` (mean `len(payload_issues)`), and `exits` counted for `0`, `2` and `3`. A variant verdict row aggregates every run of that variant across models and ranks by `crawl_first` descending, `keywords_mean` descending, `turns_mean` ascending, then variant name; the recommendation names the first row. A probe that exits `1` (infrastructure) before writing its summary contributes no run to these numbers, so `runs` can be lower than `REPEATS`.

### Probe flags the matrix relies on

`-prompt <path>` renders that file as the system prompt instead of the shipped `crawler.tmpl`, with the same `text/template` data (`validator.CreateDummyTemplateData()` plus `Question`) and the same execution path. It fails before any model call when the file is unreadable or does not parse.

`-summary <path>` writes the run's metrics as compact JSON with exactly these keys: `model`, `prompt`, `prompt_sha256`, `target`, `exit`, `first_tool`, `crawl_calls`, `turns`, `deviations`, `gate_refusals`, `keywords`, `payload_issues`, `pages_collected`, `duration_s`, `started_at`. `prompt` is the path handed to `-prompt` (or the shipped template path when `-prompt` is absent), and `prompt_sha256` is the hex SHA-256 of that file's bytes, including the embedded copy of the shipped template, so two runs of one variant agree. `gate_refusals` counts turns in which at least one tool call was answered with the pre-crawl gate message. With `-repeat 1` the file holds one JSON object; with `-repeat n`, `n > 1`, it holds an array of the runs that completed, which is shorter than `n` when the probe stops after an infrastructure failure. `-json` follows the same object-or-array rule for the full transcript, and every existing flag, exit code and transcript field keeps working.

```json
{"model":"deepseek-v4-flash","prompt":"eval/prompts/a.tmpl","prompt_sha256":"…","target":"http://127.0.0.1:8099/","exit":0,"first_tool":"crawl","crawl_calls":1,"turns":3,"deviations":0,"gate_refusals":0,"keywords":6,"payload_issues":[],"pages_collected":6,"duration_s":12.4,"started_at":"2026-01-01T00:00:00Z"}
```

### Self-check

```bash
SELF_CHECK=1 bash eval/prompt-ab.sh
# or
bash eval/prompt-ab.sh --self-check
```

The self-check builds no binary and calls no model: it writes three canned per-run summary files under a temporary directory, feeds them through the same aggregation and ranking code, prints the matrix, writes the Markdown and JSON into the temporary directory, and fails unless the recommendation names `alpha`. It is the cheap deterministic test of the scoring path.

### Exit status and budget

The script exits non-zero only when every model x variant cell failed to reach `exit 0` at least once, which means the harness or the model endpoint is broken rather than a variant losing. Prerequisite failures (build, missing `LLM_SERVER_URL`/`LLM_SERVER_KEY`, unreachable non-default target) also exit non-zero. The full run costs `models × variants × repeats` conversations of at most eight turns; start with one model and one repeat while calibrating a new endpoint.

