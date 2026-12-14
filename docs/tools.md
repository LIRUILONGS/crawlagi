# Tool surface

Tools are declared in `backend/pkg/tools/registry.go`, dispatched by `executor.go`, and their argument schemas live in `args.go`. Each tool has a kind:

- **agent** — delegates to a specialist and waits for its barrier result (`crawler`, `search`, `coder`, `maintenance`, `memorist`, `advice`, `enricher`);
- **barrier** — ends a specialist chain (`collect_result`, `search_result`, `code_result`, …);
- **action** — does work in-process or in the sandbox (`crawl`, `browser`, `terminal`, `file`).

A tool is offered to an agent only if its executor lists it; `GetCrawlerExecutor` is the only executor that offers `crawl`.

## Collection tools

### `crawl` — frontier traversal

The only tool that advances a frontier. It fetches each seed, extracts links, and walks breadth-first inside a hard budget. The model cannot raise the budget, and the tool never asks for permission to go deeper.

Arguments (`CrawlAction` in `args.go`):

| Field | Type | Default | Notes |
|---|---|---|---|
| `seed_urls` | string[] | required | absolute URLs; one per site or section |
| `max_depth` | int | 2 | hops from a seed; ceiling 5 |
| `max_pages` | int | 25 | hard page budget for this call; ceiling 200 |
| `allow_off_host` | bool | false | leave false to stay on the seed's registrable domain |
| `ignore_robots` | bool | false | leave false; robots-disallowed paths are refused |
| `allow_paths` | string[] | — | only follow paths matching one of these regexes |
| `deny_paths` | string[] | — | never follow paths matching these regexes |
| `delay_ms` | int | 1000 | wait between requests to the same host; floor 500 |
| `links_only` | bool | false | true discovers URLs without fetching bodies |

The two safety flags are phrased as the *unsafe* option so that leaving them out keeps the safe behaviour. `same_host` and `respect_robots` are inverted into the engine's `Request`, which takes `*bool` so an explicit false survives.

Response (what the handler in `backend/pkg/tools/crawl.go` emits):

```jsonc
{
  "fetched": 18,
  "skipped": 7,
  "clamped": false,
  "truncated": true,
  "links_seen": 240,
  "budget": { "max_depth": 2, "max_pages": 25, "delay_ms": 1000, "same_host": true, "respect_robots": true },
  "pages": [
    {
      "url": "https://target.example/blog/ai-chips",
      "title": "AI chip shipments double",
      "content": "…markdown, capped at 6000 bytes per page…",
      "content_hash": "sha256:…",
      "depth": 1,
      "status": 200,
      "bytes": 18422
    },
    { "url": "https://target.example/logout", "skipped_reason": "deny-path", "depth": 1 }
  ]
}
```

Guarantees, enforced in `backend/pkg/crawl/` rather than requested in a prompt:

- `max_pages` and `max_depth` are clamped to their ceilings and `clamped` reports it;
- `same_host` compares the *registrable* domain, so `www.` and `blog.` on one site count as one target;
- a redirect that leaves the registrable domain is reported as `off-host` and its body is discarded;
- `respect_robots` fetches and caches `robots.txt` per host (15-minute TTL, allow-all on 404/5xx) and refuses disallowed paths, reporting `skipped_reason: "robots"`;
- requests to one host are spaced by at least `delay_ms`, whatever the agent asks for;
- non-HTML suffixes are skipped without a request (`binary`);
- canonicalisation strips fragments and tracking parameters (`utm_*`, `fbclid`, `gclid`, `yclid`, `mc_cid`, `mc_eid`, `ref`, `ref_src`, `spm`) before deduplication;
- a page whose `/links` succeeds but whose `/markdown` fails is reported as `error` yet its links are still queued — losing the frontier over a body failure would be worse for collection.

The frontier is an in-memory queue for the duration of one call. When the budget cuts the walk short, `truncated` is `true` and the agent decides whether a narrower second call is worth it.

### `browser` — one page

The scraper client: `ContentMD`, `ContentHTML`, `Links`, `Screenshot` against the `scraper` service. It answers "what does *this* URL say", never "what else is on this site". It is offered to the searcher, enricher and assistant, not to the crawler: the crawler reads one URL with `crawl` (single seed, `max_pages: 1`) so that every page goes through the budget.

### `web_search` — discovery

One tool over the configured engines (DuckDuckGo, Google, Tavily, Firecrawl, Traversaal, Perplexity, Searxng, plus the browser-backed internal engine), with a per-intent `fallbackStrategy` chain in `web_search.go`. It is used to find sources before a campaign and candidate keywords during one; the agent names an intent, never an engine.

The `exploit` intent and the Sploitus backend still exist in the code from the upstream project but are not part of any collection workflow: no prompt in this repository uses them, and a campaign that reaches for the vulnerability index is out of scope by design.

## Sandbox tools

`terminal`, `file`, `code` and the `coder` agent all execute inside the flow's sandbox container, built from `docker/sandbox/Dockerfile` as `crawlagi/toolbox:latest`. The image carries Python 3.12 with `requests`, `httpx`, `beautifulsoup4`, `lxml`, `trafilatura`, `readability-lxml`, `jieba`, `pandas`, `openpyxl`, `PyYAML` and `tldextract`, plus `curl`, `wget`, `jq`, `git`, `ripgrep`, `pup`, `tidy`, `xmllint`, `sqlite3` and Node 18. It runs as uid 1000 (`crawler`) in `/workspace` and deliberately has no Chromium, no offensive tooling and no Docker socket.

`installer` exists because the image is a floor, not a ceiling: it can add a package for one campaign with `pip install --user`, and it must verify the install before reporting success.

The `crawler` role is the one exception in this section: its `terminal` is wrapped by a guard that refuses `curl`, `wget`, `httpie` and the equivalent `python`/`node` HTTP one-liners, returning `the terminal is not a fetch channel: use the crawl tool to walk a site or the browser tool to read one URL (curl/wget/http clients are refused for collection)`. It keeps `file`, and every parsing tool. The reason is in `docs/architecture.md`: a shell fetch bypasses robots, the budget and the delay.

## Control tools

| Tool | Purpose |
|---|---|
| `done` | Ends a primary/generator/refiner/reflector chain with the campaign-level result |
| `subtask_list`, `subtask_patch` | Inspect and revise the subtask plan |
| `get_flow_status`, `stop_flow`, `submit_flow_input` | Campaign introspection and control |
| `ask` | Ask the operator a question, when `ASK_USER` is enabled |
| `search_in_memory`, `store_guide`, `store_answer`, `store_code` | pgvector-backed campaign memory |
| `graphiti_search` | Optional knowledge-graph lookup, disabled unless Graphiti is configured |

## Adding a tool

1. Name and kind in `registry.go`; argument struct in `args.go` with `jsonschema` tags.
2. Handler in the matching `*_tools.go`; wire it into the executor that should expose it (`GetCrawlerExecutor` for a collection action).
3. A test in the same package that proves the refusal path — budget clamp, robots refusal, off-host skip — not just the happy path.
4. A row in this document.
