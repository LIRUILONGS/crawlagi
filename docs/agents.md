# Agent roles

Every agent is a `MsgchainType` in `backend/pkg/database/models.go`, mirrored as `AgentType` in the GraphQL schema and as a `pconfig.ProviderOptionsType`. A role exists when it has a message-chain type, a prompt pair, and a model configuration; adding one touches all four, plus a migration when the enum changes.

Each specialist terminates by calling a **barrier tool**. The barrier payload *is* the contract: the executor validates the arguments against the tool schema before the caller ever sees them. The caller's prompt describes what to expect back, and the schema is the only thing that can actually be said.

## The team

| Role | Job | Barrier that ends its run |
|---|---|---|
| `primary_agent` | Commands one campaign. Splits the goal, delegates, keeps the operator's log. | `done` |
| `generator` | Turns the campaign goal into tasks and subtasks. | `subtask_list` |
| `refiner` | Re-plans the remaining subtasks after each completion. | `subtask_patch` |
| `reflector` | Reviews a failed or drifting subtask and proposes the correction. | `done` |
| `enricher` | Adds missing context — site structure, publication cadence, language. | `enricher_result` |
| `crawler` | Executes collection: walks sites with `crawl`, reads a page with `browser`, extracts keywords with hot weights. | `collect_result` |
| `searcher` | Finds sources and candidate keywords across the search backends. | `search_result` |
| `coder` | Writes and runs parsing, cleaning, merging and frequency scripts. | `code_result` |
| `installer` | Installs missing tooling into the sandbox and verifies it. | `maintenance_result` |
| `memorist` | Recalls what earlier subtasks already learned. | `memorist_result` |
| `adviser` | Senior reviewer for a stuck subtask. Advice only, no tools; returns text through the `advice` agent tool. | — |
| `reporter` | Writes the campaign report. | `report_result` |
| `dataset_curator` | Normalizes the task's collected structured records into one dataset. | `dataset_result` |
| `summarizer` | Compresses a long chain on demand. | — (internal) |
| `tool_call_fixer` | Repairs malformed tool calls. | — (internal) |
| `assistant` | Interactive chat attached to a campaign. | — (chat) |

## Delegation graph

```
primary_agent
├── generator ──► subtask_list
├── refiner   ──► subtask_patch
├── crawler   ──► collect_result
├── searcher  ──► search_result
├── coder     ──► code_result
├── installer ──► maintenance_result
├── memorist  ──► memorist_result
├── enricher  ──► enricher_result
├── adviser   (text)
├── reflector
└── reporter  ──► report_result
```

`crawler` is the only role with the `crawl` tool, and `crawl` is the tool that advances a frontier; `browser` reads a single known URL. Every other role reads what the crawler already brought back. `browser` refuses a URL that the host's robots.txt disallows and reports that refusal; a robots-disallowed path is not reached by switching tools.

`dataset_curator` is not delegated by `primary_agent`: the runtime runs it once at the end of a task, after the reporter has written the report, over the task's finished `collect_result.records`. It is best-effort enrichment — a failure never changes the task result — and it creates no chain when the task collected no records. An unusable dataset is refused; the runtime retries the chain once with a correction. If the retry also fails, the runtime synthesises a deterministic fallback dataset from the accepted records and records it as a finished `dataset_result` tool call on the task, so the flow query and Data tab still show a dataset; its `message` and `notes` say it was auto-built and which curator step failed. A valid curator dataset is always preferred.

## Exit schemas

The structs live in `backend/pkg/tools/args.go` and the JSON tags there are the schema a model must satisfy. What follows is the shape, not a second source of truth.

### The common envelope

Most barriers carry two fields, and they are the two-channel policy made concrete:

- `result` — English. The technical payload returned to the calling agent.
- `message` — the campaign language (`{{.Lang}}`). A one- or two-sentence running commentary for the operator's log.

Every barrier except `collect_result` and `dataset_result` therefore carries *only* these two, and a role that needs structure inside `result` writes it there (a table, labelled sections, one finding per line). This is deliberate: the schema stays small, and the prompt decides the layout the report reader will see.

`collect_result` adds typed `records` beside `result`; `dataset_result` replaces `result` with a typed dataset and keeps only `message` as the campaign-language envelope. Both typed payloads are declared in `backend/pkg/tools/args.go` and validated there.

### `collect_result` — the crawler

```json
{
  "result": "…English report of what this batch establishes, with artefact paths…",
  "message": "……（战役语言，一两句话）",
  "url": "https://target.example/news/2026/12/ai-chips",
  "title": "AI chip shipments double",
  "status_code": 200,
  "published_at": "2026-12-11T08:00:00Z",
  "language": "en",
  "keywords": ["ai chip", "semiconductor", "shipment"],
  "hot_signals": [
    { "term": "ai chip", "weight": 0.82, "source": "title+lead" }
  ],
  "records": [
    { "record_type": "product", "name": "AI accelerator X1", "price": "…", "source_url": "https://target.example/news/2026/12/ai-chips" }
  ],
  "excerpt": "……两句决定性的内容……",
  "content_hash": "sha256:…",
  "pages_collected": 14,
  "pages_skipped": 6,
  "evidence": ["screenshots/flow-1/subtask-3/page-14.png"],
  "summary": "…English paragraph: what this batch establishes and what remains unknown…"
}
```

`keywords` is free-form and lowercase. `hot_signals[].weight` is 0..1 and must be justified by placement (title, lead, heading, body count) and freshness — the schema says so in `args.go` and the prompt repeats it. `content_hash` is how a later subtask detects the same article served under another URL, and it must be computed from a crawl result's page content of the same task; a record's value is accepted only when it matches `^sha256:[0-9a-f]{64}$` (lowercase hex), and the runtime verifies it against the hashes its crawl results produced (the crawl-reported `content_hash`, computed over the full page markdown, or `sha256` of the decoded `content` string's exact UTF-8 bytes after the crawl tool's 16000-byte truncation) and reports verified/unverified counts. Any other value is refused at `collect_result`; an entity or record identity value (for example a fingerprint over `url|name|updated_at`) belongs in the record's optional free-string `record_fingerprint` field, which is never treated as a content hash and never stripped. A hash no crawl page produced is not evidence. The crawl tool truncates the `content` it returns at 16000 bytes per page, so a record may quote either the reported full-page hash or the hash of that truncated content. `pages_collected` and `pages_skipped` are honest counts, including zero. `evidence` prefers the `screenshot` path of the page that carries the claim, then a quoted excerpt or a saved artefact path — list the paths that back this batch's claims, not a generic file.

`CollectResult.Validate()` requires the three prose fields: `result`, `message` and `summary` must be non-empty. When `pages_collected` is above zero it also requires `url`, and unless the payload carries records it requires `keywords`, `hot_signals` and `evidence`; a batch that collected nothing may omit all four. It returns every defect in one response, in payload order, so one turn names all fields to fix.

`records` carries the structured rows a campaign asked for — one flat JSON object per item, every row with a non-empty ascii snake_case `record_type` entity class (`gpu_model`, `job`, `image`, `price`, `term`, `article`, `company`), a non-empty `source_url` string, and at least one other non-empty data field — while the report stays a narrative. `source_url` is canonical; `url`, `page_url` and `from_url` are accepted as aliases when `source_url` is empty and the canonical field is recorded. Supporting facts such as keywords, dates or missing-field notes must not be submitted as records of the deliverable type. `Validate()` caps a payload at 200 rows and 256 KiB of serialized records, refuses a record without `record_type` or with a type outside ascii snake_case, rejects a row without `source_url`, an exact duplicate of another row in the same payload, a string field value over 4000 characters, and a row whose only fields are `source_url` and `record_type` metadata; it accepts an empty or absent array. A record's `content_hash` is accepted only as `sha256:<64 lowercase hex>`; any other value is refused with a pointer to `record_fingerprint`, which is accepted as an optional free string and is never verified or stripped as a page hash.

When the campaign goal names a record id field or supplies a manifest of expected ids, every record uses that exact field and those exact ids; a row that cannot be matched to a listed id stays out of the requested set with `out_of_scope: true`, never with an invented id.

`Validate()` also rejects an empty `records` with an `evidence` entry whose path ends in `.json`, `.jsonl` or `.csv`: the rows belong in `records[]` and a saved file is only a backup, never the delivery. In every record, any key whose lower-case name ends in `url` (`source_url`, `image_url`, `page_url`, `from_url`, `thumbnail_url`, bare `url`) must hold an absolute `http`/`https` URL unless its value is empty or one of `unknown`, `n/a`, `null`, `none`; when an `image_url` path carries a file extension it must be an image extension (`jpg`, `jpeg`, `png`, `webp`, `gif`, `avif`, `bmp`, `svg`), while an extensionless URL is accepted. A payload that carries records does not need `keywords`, `hot_signals` or `evidence`; `url` is still required when `pages_collected` is above zero. A payload with no records keeps the four-field requirement.

### `done` and `report_result`

Both are `TaskResult`: `success` (bool, nullable so an omitted value is distinguishable from `false`), `result`, `message`. `success` decides whether the task is recorded as `finished` or `failed`; a model that omits it is asked again rather than having a failure assumed. In the report, `## Records` leads with the operator-requested deliverable's own count — the requested entity type's count, or the delivered keyword-row count when the operator asked for keywords — before the per-type table and totals, and never with a supporting type's row count.

### `dataset_result` — the dataset curator

```json
{
  "message": "……（campaign language, one or two sentences recapping the dataset）",
  "summary": "…what the normalized dataset covers and what it does not…",
  "fields": [
    { "name": "item_id", "type": "string", "description": "Stable id from the source record." },
    { "name": "name", "type": "string", "description": "Entity name." },
    { "name": "source_url", "type": "string", "description": "Page the row was read on." },
    { "name": "license", "type": "string", "description": "License as stated on the page; 未知 when absent." }
  ],
  "items": [
    { "record_type": "product", "item_id": "sku-1", "name": "Widget", "source_url": "https://target.example/products", "license": "未知" }
  ],
  "groups": [
    { "field": "source_url", "value": "https://target.example/products", "count": 1 }
  ],
  "stats": { "total": 1, "per_type": { "product": 1 }, "per_source": { "https://target.example/products": 1 }, "out_of_scope": 0 },
  "notes": ["Two duplicate rows were merged."]
}
```

`fields` declares the normalized schema, `items` holds one object per entity (deduplicated by the record identity), `groups` and `stats` count what the delivered `items` contain, and `notes` records merges, conflicts, removed junk rows and anything withheld. Keys are ascii snake_case; every item keeps `source_url` and its `record_type`; `license` falls back to `未知`; a missing value stays `null`/`未知` rather than being invented; `out_of_scope` is preserved and counted; `stats.total` equals the number of delivered items and `stats.per_type` is keyed by `record_type`; when `stats.per_type` or `stats.per_source` is present its entry values sum to `stats.total`. `record_fingerprint` values are preserved and are never treated as page hashes. Unverified `content_hash` values are stripped before curation and the removal is stated in `notes`.

`DatasetResult.Validate()` requires `message`, rejects a non-object item and any URL-shaped item field that is not an absolute http(s) URL, requires `items` to be non-empty and `stats.total` to equal `len(items)`, rejects `stats.per_type` or `stats.per_source` whose entry values do not sum to `stats.total`, rejects an item that carries only metadata keys (`record_type`, `source_url`, `out_of_scope`) with no data field, and caps the dataset at 200 items and 256 KiB of serialized items. The identity merge, key normalization, metadata/cross-brand row removal and per-type arithmetic are prompt rules. The runtime retries the curator chain once when a dataset is refused or empty; if the retry also fails, it auto-builds a deterministic dataset from the accepted records (fields from the union of record keys, items deduplicated by canonical JSON, groups by `record_type` and source host, and `stats` with `total`, `per_type` and `per_source`) and stores it as a finished `dataset_result` tool call.

### The rest

| Barrier | Payload |
|---|---|
| `search_result` | `result` (Queries / Sources with url, title, snippet, kind / Candidate keywords with the independent sources that back each one / Coverage and gaps), `message` |
| `code_result` | `result` (interpreter and version, the script, its output, artefact paths), `message` |
| `maintenance_result` | `result` (action, exact command, output, verification verdict), `message` |
| `memorist_result` | `result` (Answer, then Evidence with subtask id, url, content hash), `message` |
| `enricher_result` | `result` (findings, then a `Summary:` paragraph), `message` |
| `subtask_list` | the structured subtask list (`title`, `description`, ids); the `subtasks` array is required (an explicit empty array is allowed, a missing or null array is refused) |
| `subtask_patch` | the structured patch (`add`/`remove`/`modify`/`reorder` operations) |

## Prompt files

Each role owns a prompt pair in `backend/pkg/templates/prompts/`:

| Role | System | Human |
|---|---|---|
| primary_agent | `primary_agent.tmpl` | — |
| generator | `generator.tmpl` | `subtasks_generator.tmpl` |
| refiner | `refiner.tmpl` | `subtasks_refiner.tmpl` |
| crawler | `crawler.tmpl` | `question_crawler.tmpl` |
| searcher | `searcher.tmpl` | `question_searcher.tmpl` |
| coder | `coder.tmpl` | `question_coder.tmpl` |
| installer | `installer.tmpl` | `question_installer.tmpl` |
| memorist | `memorist.tmpl` | `question_memorist.tmpl` |
| adviser | `adviser.tmpl` | `question_adviser.tmpl` |
| reflector | `reflector.tmpl` | `question_reflector.tmpl` |
| enricher | `enricher.tmpl` | `question_enricher.tmpl` |
| reporter | `reporter.tmpl` | `task_reporter.tmpl` |
| dataset_curator | `dataset_curator.tmpl` | — |
| assistant | `assistant.tmpl` | — |
| summarizer | `summarizer.tmpl` | — |

Shared fragments: `execution_logs.tmpl`, `full_execution_context.tmpl`, `short_execution_context.tmpl`, `flow_descriptor.tmpl`, `task_descriptor.tmpl`, `task_assignment_wrapper.tmpl`, `language_chooser.tmpl`, `image_chooser.tmpl`, `tool_call_id_collector.tmpl`, `tool_call_id_detector.tmpl`, `input_toolcall_fixer.tmpl`, `toolcall_fixer.tmpl`, `question_execution_monitor.tmpl`, `question_task_planner.tmpl`.

A template may only use the placeholders declared for its `PromptType` in `backend/pkg/templates/templates.go`; a guard test fails the build when a template and its declaration disagree, and another renders every prompt with dummy data.

## Language policy

Two channels. The *campaign log* — every `message` field, and the `result`/`message` of the closing call — is written in the campaign language the operator chose. The *technical channel* — every `question` field between agents, every tool result — is English. Translation happens once, in the closing entry, and technical identifiers are never translated.
