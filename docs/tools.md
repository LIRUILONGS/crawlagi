# Tool surface

Tools are declared in `backend/pkg/tools/registry.go`, dispatched by `executor.go`, and their argument schemas live in `args.go`. Each tool has a kind:

- **agent** — delegates to a specialist and waits for its barrier result (`crawler`, `search`, `coder`, `maintenance`, `memorist`, `advice`, `enricher`);
- **barrier** — ends a specialist chain (`collect_result`, `search_result`, `code_result`, …);
- **action** — does work in-process or in the sandbox (`crawl`, `browser`, `terminal`, `file`).

A tool is offered to an agent only if its executor lists it; `GetCrawlerExecutor` is the only executor that offers `crawl`.

## Collection tools

### `crawl` — frontier traversal

The tool that advances a frontier. It fetches each seed, extracts links, and walks breadth-first. Collection is rationed: every call's `max_pages` is clamped to the smaller of the remaining subtask and flow page budgets (`SUBTASK_MAX_PAGES`, default 30; `FLOW_MAX_PAGES`, default 120), and the executor refuses further crawls when either budget is exhausted.

Arguments (`CrawlAction` in `args.go`):

| Field | Type | Default | Notes |
|---|---|---|---|
| `seed_urls` | string[] | required | absolute URLs; one per site or section |
| `max_depth` | int | 3 | hops from a seed; runaway ceiling 10 |
| `max_pages` | int | 100 | pages for this call; the executor clamps it to the remaining subtask/flow page budget; runaway ceiling 1000 |
| `allow_off_host` | bool | false | leave false to stay on the seed's registrable domain |
| `ignore_robots` | bool | false | leave false; robots-disallowed paths are refused |
| `allow_paths` | string[] | — | only follow paths matching one of these Go RE2 regexes; lookahead/lookbehind are invalid and are refused before the crawl starts |
| `deny_paths` | string[] | — | never follow paths matching these Go RE2 regexes; refused before the crawl starts when invalid |
| `delay_ms` | int | 1000 | wait between requests to the same host; floor 500 |
| `links_only` | bool | false | true discovers URLs without fetching bodies |
| `capture_screenshots` | bool | false | render and save one screenshot per kept page; one extra render each, ceiling 5 per call |

The two safety flags are phrased as the *unsafe* option so that leaving them out keeps the safe behaviour. `same_host` and `respect_robots` are inverted into the engine's `Request`, which takes `*bool` so an explicit false survives.

Response (what the handler in `backend/pkg/tools/crawl.go` emits):

```jsonc
{
  "fetched": 18,
  "skipped": 7,
  "clamped": false,
  "truncated": true,
  "links_seen": 240,
  "budget": { "max_depth": 3, "max_pages": 100, "delay_ms": 1000, "same_host": true, "respect_robots": true },
  "pages": [
    {
      "url": "https://target.example/blog/ai-chips",
      "title": "AI chip shipments double",
      "content": "…markdown, capped at 16000 bytes per page…",
      "content_hash": "sha256:…",
      "depth": 1,
      "status": 200,
      "bytes": 18422,
      "screenshot": "screenshots/flow-1/page-….png"
    },
    { "url": "https://target.example/logout", "skipped_reason": "deny-path", "depth": 1 }
  ]
}
```

When `capture_screenshots` is on, each screenshot is written under the flow's screenshot directory (`screenshots/<flow>/page-….png`, as `screenshot` reports relative to the workspace), and the number rendered per call is capped at 5.

Behaviour of the engine:

- `max_pages` and `max_depth` are clamped to their runaway ceilings and `clamped` reports it when the breaker trips; before the engine runs, the executor clamps `max_pages` to the remaining subtask and flow page budgets and refuses a crawl once either is exhausted;
- `same_host` compares the *registrable* domain, so `www.` and `blog.` on one site count as one target;
- a redirect that leaves the registrable domain is reported as `off-host`, with its body discarded and its links not queued; a same-site landing renames the page to the final URL when that URL is already canonical;
- `respect_robots` fetches and caches `robots.txt` per host (15-minute TTL, allow-all on 404/5xx) and refuses disallowed paths, reporting `skipped_reason: "robots"`;
- requests to one host are spaced by at least `delay_ms`, whatever the agent asks for;
- non-HTML suffixes are skipped without a request (`binary`);
- canonicalisation strips fragments and tracking parameters (`utm_*`, `fbclid`, `gclid`, `yclid`, `mc_cid`, `mc_eid`, `ref`, `ref_src`, `spm`) before deduplication;
- a page whose `/links` succeeds but whose `/markdown` fails is reported as `error` yet its links are still queued — losing the frontier over a body failure would be worse for collection.

The frontier is an in-memory queue for the duration of one call. When the page ceiling cuts the walk short, `truncated` is `true` and the agent decides whether a narrower second call is worth it.

The engine also bounds hostile input itself: at most 2000 links are followed from any one page (all observed links still count in `links_seen`), one page body is retained up to 1 MiB (so `bytes` never exceeds that), one call reads at most 8 MiB of page bodies before it stops with `truncated: true`, and a `robots.txt` larger than 512 KiB is treated as allow-all rather than parsed from a truncated prefix.

### `browser` — one page

The scraper client: `ContentMD`, `ContentHTML`, `Links`, `Screenshot` against the `scraper` service. It answers "what does *this* URL say", never "what else is on this site". It is offered to the crawler and to the other executors — the searcher, enricher and assistant among them. The crawler uses it for one known URL, a JavaScript-heavy page, or a screenshot; `crawl` is the tool for walking a site. `browser` checks the host's robots.txt and refuses a disallowed URL with an explicit refusal instead of fetching it.

### `collect_result` — the collection exit

The crawler's barrier tool. Besides the prose fields it carries `keywords`, `hot_signals`, `records` and `evidence`. Every record must carry a non-empty ascii snake_case `record_type` (for example `gpu_model`, `job`, `image`, `price`, `term`, `article` or `company`) and a non-empty `source_url`; a record with only `source_url` and `record_type` metadata is refused. Rows a campaign asked for go in `records[]`, not in a saved JSON, JSONL or CSV file: `Validate()` rejects an empty `records` whose `evidence` cites such a data file, and the crawler prompt requires every row a file holds to be submitted through `collect_result.records` rather than stopping at a subset written to disk. A record's `content_hash` is accepted only as `sha256:<64 lowercase hex>` (matches `^sha256:[0-9a-f]{64}$`); any other value is refused with a pointer to the optional free-string `record_fingerprint` field, which holds entity or record identity values and is never treated as a page hash. The runtime verifies valid `content_hash` values against the task's crawl pages and strips unverified ones before curation; `record_fingerprint` is preserved.

### `web_search` — discovery

One tool over the configured engines (DuckDuckGo, Google, Tavily, Firecrawl, Traversaal, Perplexity, Searxng, plus the browser-backed internal engine), with a per-intent `fallbackStrategy` chain in `web_search.go`. It is used to find sources before a campaign and candidate keywords during one; the agent names an intent, never an engine.

The `exploit` intent and the Sploitus backend still exist in the code from the upstream project but are not part of any collection workflow: no prompt in this repository uses them, and a campaign that reaches for the vulnerability index is out of scope by design.

## Sandbox tools

`terminal`, `file`, `code` and the `coder` agent all execute inside the flow's sandbox container, built from `docker/sandbox/Dockerfile` as `crawlagi/toolbox:latest`. The image carries Python 3.12 with `requests`, `httpx`, `beautifulsoup4`, `lxml`, `trafilatura`, `readability-lxml`, `jieba`, `pandas`, `openpyxl`, `PyYAML` and `tldextract`, plus `curl`, `wget`, `jq`, `git`, `ripgrep`, `pup`, `tidy`, `xmllint`, `sqlite3` and Node 18. It runs as uid 1000 (`crawler`) in `/workspace` and deliberately has no Chromium, no offensive tooling and no Docker socket.

`installer` exists because the image is a floor, not a ceiling: it can add a package for one campaign with `pip install --user`, and it must verify the install before reporting success.

The `crawler` has the full `terminal` too, including `curl` and `wget`: `crawl` and `browser` are the recommended path because they deduplicate, render JavaScript and record screenshots, not because a shell fetch is refused. Parsing tools (`jq`, `tidy`, `pup`, `rg`, `python3 parse.py`) work as they do for every other role.

## Control tools

| Tool | Purpose |
|---|---|
| `done` | Ends a primary/generator/refiner/reflector chain with the campaign-level result |
| `subtask_list`, `subtask_patch` | Inspect and revise the subtask plan |
| `get_flow_status`, `stop_flow`, `submit_flow_input` | Campaign introspection and control |
| `ask` | Ask the operator a question, when `ASK_USER` is enabled |
| `search_in_memory`, `store_guide`, `store_answer`, `store_code` | pgvector-backed campaign memory |
| `graphiti_search` | Optional knowledge-graph lookup, disabled unless Graphiti is configured |

## Reporting tools

### `report_result` — the task report

The reporter's exit tool. It carries `TaskResult` (`success`, `result`, `message`); `success` decides whether the task is recorded as finished or failed, and the report itself is `result`. In the report, `## Records` leads with the operator-requested deliverable's count — the requested entity type's count, or the delivered keyword-row count when the operator asked for keywords — before the per-type table and totals, never with a supporting type's row count.

### `dataset_result` — the curated dataset

The dataset curator's exit tool. It is offered only by `GetDatasetCuratorExecutor`, whose barrier it is. It receives the task's finished `collect_result.records` plus the task report and returns one normalized dataset: `message`, `summary`, `fields` (the schema), `items` (one object per entity), `groups` (counts by field value), `stats` and `notes`. `DatasetResult.Validate()` requires `message`, rejects a non-object item and any URL-shaped item field that is not an absolute http(s) URL, requires `items` to be non-empty and `stats.total` to equal `len(items)`, rejects `stats.per_type` or `stats.per_source` whose entry values do not sum to `stats.total`, rejects an item with only metadata keys (`record_type`, `source_url`, `out_of_scope`) and no data field, and caps the dataset at 200 items and 256 KiB of serialized items. The runtime stops the curator from running when the task has no finished records and retries the chain once when a dataset is refused or empty. If the retry also fails, it synthesises a deterministic fallback dataset from the accepted records — fields from the union of record keys with inferred types, items deduplicated by canonical JSON, groups by `record_type` and source host, and `stats` with `total`, `per_type` and `per_source` — and stores it as a finished `dataset_result` tool call on the task, with `message` and `notes` saying it was auto-built and which curator step failed. A valid curator dataset is always preferred. `stats.per_type` follows `record_type`. The payload example and the curation rules are in `docs/agents.md`; the reporter's computed ground truth renders per-type record counts, content-hash verification and hot-signal weights.

## Adding a tool

1. Name and kind in `registry.go`; argument struct in `args.go` with `jsonschema` tags.
2. Handler in the matching `*_tools.go`; wire it into the executor that should expose it (`GetCrawlerExecutor` for a collection action). Every tool wired into the crawler executor is available from the crawler's first turn.
3. A test in the same package that proves the refusal path — a runaway clamp, robots refusal, off-host skip — as well as the happy path.
4. A row in this document.
