# CrawlAGI Architecture

CrawlAGI is a self-hosted multi-agent platform for autonomous web collection and hot-keyword analysis. One *engagement* (called a `flow` throughout the code and the API) is a single, human-initiated collection campaign against a set of targets. The campaign runs to completion, or is stopped by the operator.

The platform is organised in four layers. Every change in this repository belongs to exactly one of them, and the layer decides where the change goes.

## Layer model

| Layer | Responsibility | Code |
|---|---|---|
| **L0 — Model** | Judgement only. No control flow, no retries, no state. | `backend/pkg/providers/` — thirteen vendor doors behind `openaicompat` |
| **L1 — Harness** | Turns one goal into rounds of tool calls. Owns context, summarisation, retries and timeouts. | `backend/pkg/providers/performer.go`, `backend/pkg/tools/` (`executor.go`, `registry.go`, `crawl.go`), `backend/pkg/cast/`, `backend/pkg/csum/` |
| **L2 — Control plane** | The state machine lives in PostgreSQL. Workers are rebuilt from the database after a crash. | `backend/pkg/controller/`, `backend/pkg/database/`, `backend/migrations/sql/` |
| **L3 — Domain** | The SOP of collection: who does what, what a result looks like, when the campaign is done. | `backend/pkg/templates/prompts/*.tmpl`, tool input/output schemas in `backend/pkg/tools/args.go` |

The boundary is load-bearing: an L3 change never needs an L1 edit, and an L1 change never encodes collection policy. When a behaviour can be expressed in a prompt it belongs to L3; when it must be *enforced* it belongs to L1. See `docs/tools.md` for the crawl tool's arguments and its runaway limits.

## L1 — the harness

`performer.go` runs one agent chain: it renders the system prompt, opens a tool-calling loop against the provider, executes tool calls through `executor.go`, appends results to the chain, and stops on a barrier tool. Three mechanisms matter for collection:

1. **Barrier tools are the exit schema.** A specialist agent terminates by calling its `*_result` tool. `executor.go` intercepts it, validates the payload against the schema, and returns it to the caller. `collect_result` is therefore not a suggestion in a prompt — it is the only way a collector hands work back.
2. **Context is bounded, not appended.** `cast/` parses the chain into an AST; `csum/` summarises the oldest sections once the window fills. A long campaign survives because old pages are compressed, not because the model has a large window.
3. **Tool results are truncated and summarised.** A 400 KB HTML body never reaches the model verbatim; `executor.go` stores it and returns a bounded excerpt plus a handle.

### Collection tools and runaway limits

The crawler has `crawl`, `browser` and the sandbox. `crawl` walks a site — seeds, depth, a page count the agent chooses, deduplication by content hash, the robots option, a per-host delay — and can capture screenshots. `browser` reads one known URL, renders JavaScript-heavy pages and can return a screenshot. The shell is available too, and the crawler may fetch with `curl` or `wget`; `crawl` and `browser` are recommended because they deduplicate, render and record screenshots, not because anything refuses a shell fetch.

The engine still carries ceilings, but only as runaway protection:

| Knob | Default | Runaway ceiling |
|---|---|---|
| `max_depth` | 3 | 10 |
| `max_pages` | 100 | 1000 |
| `delay_ms` | 1000 | minimum 500 |

A request above a ceiling is clamped and the response reports `clamped: true`; `clamped` means the runaway breaker tripped, not that a collection ration was spent. Scope and robots are options of the tool call — `allow_off_host`, `ignore_robots`, `allow_paths`/`deny_paths` — not a policy layer, and an off-host landing or a robots-disallowed path is reported with its `skipped_reason` so the report can state it. The frontier is breadth-first and deduplicated by canonical URL.

## L2 — the control plane

`controller/` owns flow lifecycle. `CreateFlow` reserves the row, starts the worker asynchronously, and submits the flow input; there is no queue, and a failed build marks the flow `failed` with a reason on its message log.

State is three enums in PostgreSQL — `FLOW_STATUS`, `TASK_STATUS`, `SUBTASK_STATUS` — and the database is the source of truth:

- On boot, `LoadFlows` re-registers every flow in `running` or `waiting`.
- A subtask that was `running` at crash time is reset to `created` and executed again. **Recovery is per subtask, not per tool call.** For collection this means one page is fetched twice; it does not mean the chain resumes at the seventeenth tool call.
- The conversation is rebuilt from `msgchains`, `msglogs` and `toolcalls` by `restoreChain`, so context survives even though execution restarts.

Each flow owns one sandbox container (`pkg/docker`), created from the collection toolbox image. All agent shell work happens inside it.

## L3 — the domain

The domain is two artefacts:

1. **Prompts.** One system prompt and one human-input template per role, embedded from `backend/pkg/templates/prompts/*.tmpl`. These carry the SOP: how to scope a campaign, which sources to prefer, how many pages to sample before concluding, how to name a hot keyword.
2. **Contracts.** The JSON schema of every tool argument and every `*_result` payload in `backend/pkg/tools/args.go`. This is what a role can actually say, and it is reviewed like an API.

Roles and their contracts are listed in [`docs/agents.md`](agents.md); the tool surface is in [`docs/tools.md`](tools.md).

## Request path

1. `createFlow` (GraphQL) or `POST /api/v1/flows` (REST) stores the campaign goal and the target list.
2. `primary_agent` decomposes the goal into tasks; `generator` produces each task's subtasks and `refiner` re-plans after each completed subtask.
3. Subtasks run one at a time. Each delegates to a specialist — usually the `crawler`, sometimes `searcher`, `coder` or `memorist`.
4. The specialist calls `crawl` to walk a site, `browser` for one known URL or a screenshot, `web_search` to discover sources, and `terminal`/`file` to parse what it fetched, all inside the sandbox.
5. Every result is persisted. `reporter` assembles the campaign report.
6. Progress reaches the UI over GraphQL subscriptions from `pkg/graph/subscriptions`.

## What is deliberately absent

There is no scheduler, no periodic re-crawl, no cross-campaign deduplication and no persistent ranking table. A campaign is a single deliberate act by an operator, the same way a security assessment is. Sequential collection is intentional: it is gentler on the target, keeps the run auditable, and matches the "one engagement at a time" mental model. Anything that needs cadence belongs outside the platform, driving the REST API.

## Where a change goes

Every change belongs to exactly one layer, and the layer decides where it goes. Read this table before opening a file.

| Proposed change | Owning layer | Where it lives |
|---|---|---|
| Prompt wording, tone, the order of a procedure, what a role should prefer | **L3 — Domain** | `backend/pkg/templates/prompts/*.tmpl` |
| A field a role can return, its type and its bounds | **L3 — Domain** | `backend/pkg/tools/args.go` |
| A runaway ceiling that must hold regardless of the model | **L1 — Harness** | `backend/pkg/tools/` (tools and executors), `backend/pkg/crawl/` (depth/page ceilings, delay) |
| Tooling installed in the sandbox, or the sandbox image itself | **L1 — Harness** | `docker/sandbox/Dockerfile` (the tools execute in the sandbox owned by `backend/pkg/docker/`) |
| Context summarisation or retry behaviour | **L1 — Harness** | `backend/pkg/providers/performer.go`, `backend/pkg/cast/`, `backend/pkg/csum/` |
| Campaign lifecycle, state transitions, crash recovery | **L2 — Control plane** | `backend/pkg/controller/`, `backend/pkg/database/`, `backend/migrations/sql/` |
| A new model vendor, or a vendor's parameters | **L0 — Model** | `backend/pkg/providers/` |

The rule is the one the layer model already states: when a behaviour can be expressed in a prompt it belongs to L3; when it must be *enforced* it belongs to L1. A change that moves a **guarantee** between layers is an architecture change and needs review. The cases that matter most:

- A limit currently enforced in L1 must not be replaced by wording in L3. That is not a simplification; it is the guarantee being withdrawn.
- A behaviour currently only asked for in L3 may be turned into an enforced L1 guarantee, but only with a review, because it changes what the platform promises and where the next reader will look for it.
- A lifecycle decision moved out of L2 turns recovery into a per-tool-call story instead of the per-subtask replay this document describes, which is a different product.

Respecting the boundary is also what keeps the layers independent: an L3 change never needs an L1 edit, and an L1 change never encodes collection policy.
