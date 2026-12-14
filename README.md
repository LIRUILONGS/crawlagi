# CrawlAGI

CrawlAGI is a self-hosted, multi-agent platform for autonomous web collection and hot-keyword analysis. A human describes a target set and a goal; a team of specialised AI agents plans the campaign, crawls the targets inside an isolated Docker sandbox, extracts keywords and hot signals from what it reads, and writes a report. One campaign — a `flow` in the code and in the API — is a deliberate act by an operator, the way a security assessment is: start it, watch it, read the report. CrawlAGI is a fork of [PentAGI](https://github.com/vxcontrol/pentagi), the MIT-licensed multi-agent penetration-testing platform, retargeted from exploitation to collection.

## What it is / how it differs

| A classic scraper | CrawlAGI |
|---|---|
| Follows links until the site or the machine gives up | Walks inside a page-and-depth budget, then reports what it skipped and why |
| The pipeline is the program | Agents plan the campaign, and a refiner re-plans the remaining subtasks after every completion |
| Hands you HTML | Hands you pages with a canonical URL, a content hash, an excerpt, keywords and weighted hot signals |
| Parallel by default | One request at a time per host, one subtask at a time, one campaign at a time |

The difference is not the fetching — it is where the judgement sits. Scoping, source preference, how many pages make a sample large enough to conclude, and which term is actually hot are decisions an agent makes and writes down, not options in a config file. What must not be left to judgement — how deep a walk goes, how many pages it may keep, how fast it hits a host — is clamped in code, because a model asked to be careful eventually is not a stop condition. Every claim in the closing report traces back to a collected page: a URL, a status, a hash, an excerpt, and a screenshot path where one was taken.

What it deliberately does not do is just as much a design decision: there is no scheduler, no periodic re-crawl, no cross-campaign deduplication and no persistent ranking table. A campaign is a single deliberate act by an operator, and anything that needs cadence belongs outside the platform, driving the REST API.

## Architecture

CrawlAGI is organised in four layers. Every change belongs to exactly one of them, and the layer decides where it goes. The reasoning behind the split is in [docs/architecture.md](docs/architecture.md).

| Layer | Responsibility | Code |
|---|---|---|
| **L0 — Model** | Judgement only: no control flow, no retries, no state. | `backend/pkg/providers/` — one door per vendor, most of them OpenAI-shaped through `openaicompat` |
| **L1 — Harness** | Turns one goal into rounds of tool calls and owns context, budgeting, retries, timeouts and result summarisation. | `backend/pkg/providers/performer.go`, `backend/pkg/tools/`, `backend/pkg/crawl/`, `backend/pkg/cast/`, `backend/pkg/csum/` |
| **L2 — Control plane** | The state machine lives in PostgreSQL; workers are rebuilt from the database after a crash. | `backend/pkg/controller/`, `backend/pkg/database/`, `backend/migrations/sql/` |
| **L3 — Domain** | The SOP of collection: who does what, what a result looks like, when a campaign is done. | `backend/pkg/templates/prompts/*.tmpl`, the tool and barrier schemas in `backend/pkg/tools/args.go` |

The boundary is load-bearing: an L3 change never needs an L1 edit, and an L1 change never encodes collection policy. When a behaviour can be expressed in a prompt it belongs to L3; when it must be *enforced* it belongs to L1 — the crawl budget below is the clearest case. The roles and their exit contracts are in [docs/agents.md](docs/agents.md), the tool surface in [docs/tools.md](docs/tools.md).

Each campaign owns one sandbox container, built from the collection toolbox image in [`docker/sandbox/Dockerfile`](docker/sandbox/Dockerfile): Python with `trafilatura`, `readability-lxml`, `jieba` and `pandas`, plus `curl`, `jq`, `ripgrep`, `sqlite3` and a Node runtime. Agent shell work — and the parsing scripts the `coder` role writes — happen there, never on the host.

A campaign then runs the same path every time:

1. `createFlow` (GraphQL) or `POST /api/v1/flows` (REST) stores the goal and the target set.
2. `primary_agent` decomposes the goal into tasks; `generator` produces each task's subtasks, and `refiner` re-plans what is left after every completed one.
3. Subtasks run one at a time, and each delegates to a specialist — usually `crawler`, sometimes `searcher`, `coder` or `memorist`.
4. The specialist calls `crawl` to walk a site or read one page (one seed, `max_pages: 1`), `web_search` to discover sources, and `terminal` or `file` to parse what it fetched, all inside the sandbox. `browser` is not part of this path: it is no longer offered to the crawler.
5. Every result and tool output is persisted; `reporter` assembles the campaign report from what the team recorded.
6. Progress reaches the browser over GraphQL subscriptions from `backend/pkg/graph/subscriptions`.

Fifteen roles carry this: the `primary_agent`, the `generator`/`refiner` planning pair, the specialists (`crawler`, `searcher`, `coder`, `installer`, `memorist`, `enricher`, `adviser`, `reflector`, `reporter`), and the internal `summarizer`, `tool_call_fixer` and `assistant`. Each specialist ends by calling its barrier tool, and the validated payload of that call *is* its contract with the caller.

## Quick start

You need Docker with Compose v2, at least 2 vCPU, 4 GB of RAM and roughly 20 GB of disk. The stack publishes the web UI on `https://localhost:8443` and mounts the host Docker socket so each campaign can start its own sandbox container.

1. Copy the environment template: `cp .env.example .env`.
2. In `.env`, set the database credentials and at least one LLM provider key, and change `COOKIE_SIGNING_SALT` away from the sample value. `CRAWLAGI_POSTGRES_USER`, `CRAWLAGI_POSTGRES_PASSWORD` and `CRAWLAGI_POSTGRES_DB` default to `postgres`, `postgres` and `crawlagidb`; Compose assembles `DATABASE_URL` from them. For the model, `OPEN_AI_KEY`, `ANTHROPIC_API_KEY`, `GEMINI_API_KEY` or `DEEPSEEK_API_KEY` is enough, and `LLM_SERVER_URL` plus `LLM_SERVER_KEY` points the platform at any OpenAI-compatible endpoint. When the provider needs an embedding model, set `EMBEDDING_PROVIDER` and `EMBEDDING_KEY` as well.
3. Build the per-campaign sandbox image once: `bash scripts/build-sandbox.sh`. It tags `crawlagi/toolbox:latest`, the default value of `DOCKER_DEFAULT_IMAGE_FOR_PENTEST`, and the Compose stack does not pull it for you.
4. Start the stack: `docker compose up -d`. The services are `crawlagi`, `pgvector`, `pgexporter` and `scraper`; the first start runs the embedded migrations.
5. Open [https://localhost:8443](https://localhost:8443) and accept the self-signed certificate.

The seeded administrator is `admin@crawlagi.com` with the initial password `admin`, and the account is flagged to change it on first login. The row is inserted by [`backend/migrations/sql/20241026_115120_initial_state.sql`](backend/migrations/sql/20241026_115120_initial_state.sql) and the bcrypt hash it stores is a hash of `admin`.

If you build the application image yourself instead of pulling one — `./scripts/build-image.sh` tags `local/crawlagi:<revision-or-version>` — point Compose at it with `CRAWLAGI_IMAGE` in `.env`, because the default `crawlagi/crawlagi:latest` is a registry reference.

## Configuration

Every setting is an environment variable read into one `Config` struct in [`backend/pkg/config/config.go`](backend/pkg/config/config.go). The full annotated list lives in [`.env.example`](.env.example) and [`backend/docs/config.md`](backend/docs/config.md); these are the ones that change behaviour.

**Database**

| Variable | Default | What it does |
|---|---|---|
| `CRAWLAGI_POSTGRES_USER` / `_PASSWORD` / `_DB` | `postgres` / `postgres` / `crawlagidb` | Compose-only inputs for `DATABASE_URL`; the application never reads them |
| `DATABASE_URL` | `postgres://crawlagiuser:crawlagipass@pgvector:5432/crawlagidb?sslmode=disable` | The single connection string, needed by the API and by `sqlc` and `etester` |
| `DATABASE_MAX_OPEN_CONNS` | `25` | Pool ceiling for the primary database |
| `DATABASE_VECTOR_MAX_CONNS` | `10` | Pool ceiling for the pgvector stores |

**LLM providers**

| Variable | Default | What it does |
|---|---|---|
| `OPEN_AI_KEY` | *(empty)* | OpenAI key; `OPEN_AI_SERVER_URL` defaults to `https://api.openai.com/v1` |
| `ANTHROPIC_API_KEY` | *(empty)* | Anthropic key; a Workload Identity Federation set of `ANTHROPIC_FEDERATION_*` variables can replace it |
| `GEMINI_API_KEY` | *(empty)* | Google Gemini key |
| `DEEPSEEK_API_KEY` | *(empty)* | DeepSeek key; `DEEPSEEK_PROVIDER` carries the gateway's model prefix |
| `OLLAMA_SERVER_URL` | *(empty)* | A local or remote Ollama daemon; `OLLAMA_SERVER_MODEL` pins the model |
| `LLM_SERVER_URL` / `_KEY` / `_MODEL` | *(empty)* | Any OpenAI-compatible endpoint, including a self-hosted gateway |
| `EMBEDDING_PROVIDER` | `openai` | Embedder for campaign memory; `EMBEDDING_URL` and `EMBEDDING_MODEL` override the endpoint and the model |

The other vendor doors — GLM, Kimi, Qwen, MiniMax, Mistral, xAI and AWS Bedrock — follow the same `<NAME>_API_KEY`, `<NAME>_SERVER_URL`, `<NAME>_PROVIDER` shape. The authoritative list is `providerRegistry` in [`backend/pkg/providers/registry.go`](backend/pkg/providers/registry.go).

**Scraper**

| Variable | Default | What it does |
|---|---|---|
| `SCRAPER_PRIVATE_URL` | *(empty in the application; Compose defaults it to `https://someuser:somepass@scraper/`, as does `.env.example`)* | The scraper used for private and loopback targets, and the fallback for public ones |
| `SCRAPER_PUBLIC_URL` | *(empty)* | The scraper used for public targets; when it is empty the private URL serves both |

DuckDuckGo needs no key and is enabled by default. Google, Tavily, Firecrawl, Traversaal, Perplexity and SearXNG each need their own key or URL before `web_search` can use them.

**Crawl budget knobs**

| Knob | Default | Hard ceiling |
|---|---|---|
| `max_depth` | `2` | `5` |
| `max_pages` | `25` | `200` |
| `delay_ms` | `1000` | minimum `500` |

These are arguments of the `crawl` tool call, not environment variables: there is no `.env` knob that moves the ceilings, and the clamping lives in [`backend/pkg/crawl/budget.go`](backend/pkg/crawl/budget.go). The reasoning is in [The crawl budget](#the-crawl-budget).

**Sandbox image and agent limits**

| Variable | Default | What it does |
|---|---|---|
| `DOCKER_DEFAULT_IMAGE_FOR_PENTEST` | `crawlagi/toolbox:latest` | The collection toolbox every campaign sandbox is built from; the name is a leftover from upstream |
| `DOCKER_DEFAULT_IMAGE` | `debian:latest` | Fallback worker image when the selection mode is fixed to it |
| `DOCKER_IMAGE_SELECTION_MODE` | `llm` | `llm` lets the model choose a worker image, `fixed` always uses the toolbox |
| `DOCKER_INSIDE` | `false` | Mounts the host Docker socket into every sandbox so agents can start sub-containers; a real privilege increase, documented in [`examples/guides/worker_node.md`](examples/guides/worker_node.md) |
| `MAX_GENERAL_AGENT_TOOL_CALLS` | `100` | Tool-call ceiling for an unrestricted agent |
| `MAX_LIMITED_AGENT_TOOL_CALLS` | `20` | Tool-call ceiling for a restricted agent |
| `TERMINAL_TOOL_TIMEOUT` | `1200` | Seconds a shell command may run before the terminal tool ends it (hard cap 10800) |
| `ASK_USER` | `false` | Exposes the `ask` tool, so an agent can stop and ask the operator a question |

## Guardrails the model cannot talk its way out of

Collection policy is enforced in code, not requested in a prompt. Five guarantees hold even when a model would rather take a shortcut:

| Guarantee | Enforced in | What it does |
|---|---|---|
| Page and depth budget | `backend/pkg/crawl` | clamps `max_pages`/`max_depth`, reports `clamped: true`, never asks permission to go deeper |
| `robots.txt` | `backend/pkg/crawl` | fetched and cached per host; a disallowed path is reported as `skipped_reason: "robots"` and never retried |
| Redirect scope | `backend/pkg/crawl` | follows the redirect chain with a plain HTTP probe; a landing on another registrable domain is reported `off-host`, its body discarded and its links not queued |
| Phase gate | `backend/pkg/tools/executor.go` | until the first successful `crawl`, the crawler is offered only `crawl`; `collect_result` is gated too, so a run cannot end before it has read a page |
| One fetch channel | `backend/pkg/tools/crawl_guard.go` | the crawler's `terminal` refuses `curl`, `wget`, `httpie`, `aria2c`, `lynx`, `w3m`, `links`, fetch-style `nc`/`socat` and HTTP one-liners in `python`/`node`, pointing at `crawl` only — a single URL is a crawl call with one seed and `max_pages: 1` |

The reason each one is code rather than prose is in [`docs/architecture.md`](docs/architecture.md); the contracts are in [`docs/tools.md`](docs/tools.md).

## Evaluation

`eval/run.sh` runs a named case suite with thresholds — a walk that must yield pages, keywords and a report; a `Disallow: /` site that must yield **zero** pages and a `robots` skip; and a static fixture that must exercise link discovery. It is deterministic by default (mock LLM) and scores a real model when `LLM_SERVER_URL`/`LLM_SERVER_KEY`/`LLM_SERVER_MODEL` are set. See [`docs/testing.md`](docs/testing.md#5-the-evaluation-suite).
## The crawl budget

An open-ended crawler has no natural stop condition: every page exposes more links. Left to the model, a campaign expands until it burns the budget, and the pages it collected first are the ones a report is built on. CrawlAGI therefore fixes the budget in the `crawl` tool rather than requesting restraint in a prompt: the ceilings are constants in [`backend/pkg/crawl/budget.go`](backend/pkg/crawl/budget.go), and the contract they enforce is written down in [docs/tools.md](docs/tools.md).

| Knob | Default | Hard ceiling |
|---|---|---|
| `max_depth` | 2 | 5 |
| `max_pages` | 25 | 200 |
| `same_host` | true | — |
| `respect_robots` | true | — |
| `delay_ms` | 1000 | minimum 500 |

A request above a ceiling is clamped, and the response reports `clamped: true` so the agent can see that the walk it asked for is not the walk it got. The two booleans are expressed inverted in the tool's JSON schema as `allow_off_host` and `ignore_robots`, both false by default. The frontier is breadth-first, deduplicated by canonical URL, refuses non-HTML resources and off-host redirects, and returns every skipped URL with a reason (`robots`, `off-host`, `binary`, `duplicate`, `deny-path`, `budget`, `error`).

`browser` still exists for the roles that read a page without advancing a frontier — the searcher, enricher and assistant among them — but it is not offered to the `crawler`, so a page the campaign collects always goes through `crawl`: one URL is one seed with `max_pages: 1`. Everything downstream — the reporter included — reads what the crawler brought back. This is where the platform's load discipline lives: one request at a time per host, a delay floor no agent can talk its way under, and a page count that does not grow because a site looks interesting.

## Adding a provider

Providers are deliberately uniform: a vendor door is a catalogue plus a constructor, and the harness never learns the vendor's name. Follow [CLAUDE.md](CLAUDE.md) — the "Adding a New LLM Provider" section — and copy the most recently added provider rather than an old one.

- Declare the types first, because the door's constructor names them: the `Provider<Name>` and `DefaultProviderName<Name>` constants, the `AllProviderTypes` entry and the `ReasoningProvider()` classification in `backend/pkg/providers/provider/provider.go`.
- Add `<NAME>_API_KEY`, `<NAME>_SERVER_URL` and `<NAME>_PROVIDER` to `backend/pkg/config/config.go`, mirror them in `.env.example`, `docker-compose.yml` and the `clearConfigEnv` list in `config_test.go`, and add every credential to `GetSecretPatterns()` so it is masked in logs and transcripts.
- Write a goose migration that rebuilds the `PROVIDER_TYPE` enum and re-points `providers.type`, `flows.model_provider_type` and `assistants.model_provider_type`; PostgreSQL will not extend that enum in place. Regenerate `backend/pkg/database/` with `sqlc` afterwards.
- Create `backend/pkg/providers/<name>/` with `config.yml`, `models.yml` and `<name>.go` exporting `DefaultProviderConfig`, `BuildProviderConfig`, `DefaultModels` and `New`. An OpenAI-shaped vendor does not implement the interface by hand — `New` returns `openaicompat.New(openaicompat.Spec{…})`.
- Register it in the three tables that must agree: `providerRegistry` in `registry.go`, `bundledCatalogs` in `catalog.go` and `doorEndpoints` in `routing.go`. A guard test in `backend/pkg/providers` fails when one is missed.
- Add the installer screen under `backend/cmd/installer/wizard/` (nothing breaks if you skip it; the wizard simply never offers the vendor), the `ProviderType` enum value and resolver switches in GraphQL, then the frontend label in `settings-providers.tsx`, an icon, and `pnpm run graphql:generate`.
- Document it in `backend/docs/config.md` and `backend/docs/database.md`. A guard test, `TestCatalog_ReadmeProviderSectionsMatchTheShippedConfig` in [`backend/pkg/providers/catalog_test.go`](backend/pkg/providers/catalog_test.go), also parses provider sections out of this README, so a vendor's section here is a test dependency and not just prose.

## Adding a tool

Tools are declared in `backend/pkg/tools/registry.go`, dispatched in `executor.go`, and their argument schemas live in `args.go`, reviewed like an API. A tool is one of three kinds: **agent** (delegates to a specialist and waits for its barrier result), **barrier** (the exit of a specialist chain, validated before the caller sees it) or **action** (does work in-process or in the sandbox). The procedure below is the short form of "Adding a tool" in [docs/tools.md](docs/tools.md); the rules the change must satisfy are in [CLAUDE.md](CLAUDE.md).

- Name the tool and its kind in `registry.go`, and add its argument struct to `args.go` with `jsonschema` tags — the tags are what the model sees, so they carry the same review as a public API.
- Write the handler in the matching `*_tools.go` file and wire it into the executor that should expose it: `GetCrawlerExecutor` for a collection action, another `Get*Executor` for anything a different role owns. Exposing it to the wrong role is a policy change, not a wiring detail. Anything wired into the crawler executor is phase-gated until that role's first successful `crawl`, so it cannot be the only way to satisfy the gate.
- Test the refusal path, not just the happy one: a clamped budget, a robots refusal, an off-host skip, a denied path. The refusal is the feature in a collection platform.
- If the tool changes what a role can hand back, update that role's prompt and its barrier schema together — the barrier payload *is* the contract, and the caller's prompt describes what to expect.
- Add a row to [docs/tools.md](docs/tools.md), which is the human-readable counterpart of the registry.

## Testing

**Backend**, from `backend/`: `go test ./...` is the default tier, and CI also runs it with `-race`.

```bash
go test ./...
```

One tier is behind a build tag and invisible without it:

```bash
CRAWLAGI_TEST_DSN=postgres://… go test -p 1 -tags postgres ./pkg/database/... ./pkg/timezone/... ./migrations/
```

It fails when the variable is unset. `-p 1` is required because each package migrates into its own schema of one database while `pg_trgm` is installed once per database. Under a plain `go test ./...` the suites that need a live dependency skip themselves instead (`TEST_DATABASE_URL` for the statement-timeout suite, a reachable Docker daemon for `pkg/docker`), and a run without `-v` prints no skips — so a green default run does not mean they ran.

**Frontend**, from `frontend/`:

```bash
pnpm test            # Vitest, units and the structural gates under e2e/**/*.unit.test.ts
pnpm run typescript  # tsc -b; the root tsconfig is `files: []`, so tsc --noEmit would check nothing
```

**End to end**, three tiers chosen by `E2E_TIER`:

```bash
pnpm e2e                                                    # mock (default): production bundle, cassette-answered
./e2e/tools/run-local-tier.sh                               # local: isolated stack + a mock LLM
E2E_TIER=stand E2E_BASE_URL=https://… pnpm e2e              # a deployed stand, @stand smoke only
pnpm e2e:visual                                             # visual snapshots, pinned container only
```

The mock tier needs no backend, no keys and no network, and it is the PR gate. The local tier runs the real agent loop against a mock LLM. The stand tier needs a URL and credentials for a deployed instance. Visual snapshots are generated only inside the pinned Playwright container, because host pixels produce baselines CI can never match. Read the verdict from `e2e/test-results/.last-run.json` rather than from the exit status of a piped command, and see [frontend/docs/e2e.md](frontend/docs/e2e.md) for the harness, the cassettes and the traps.

## Development

**Backend**, from `backend/`:

```bash
go mod download
go generate ./cmd/installer/files/            # once per fresh clone, and after changing linked files there
go build -trimpath -o crawlagi ./cmd/crawlagi # the binary reports version "ce"
golangci-lint run --timeout=5m
```

A binary whose reported version matters needs the ldflags CI passes: `-ldflags "-X crawlagi/pkg/version.PackageVer=<ver> -X crawlagi/pkg/version.PackageRev=<short-sha>"`.

**Frontend**, from `frontend/`:

```bash
nvm use            # Node from .nvmrc; corepack does not manage Node
corepack enable    # once per Node install, activates the pnpm pinned in package.json
pnpm install
pnpm run dev       # http://localhost:8000; VITE_PORT, VITE_HOST and VITE_USE_HTTPS override it
pnpm run build
```

**Images**, from the repository root:

```bash
./scripts/build-image.sh     # the application image, version-stamped the way the pipeline stamps it
bash scripts/build-sandbox.sh # the per-campaign sandbox image, with its tooling smoke-tested
docker compose up -d          # the stack
```

Migrations are `backend/migrations/sql/*.sql`, embedded into the binary and run by goose at startup — a new migration needs a rebuild, not just a restart, and a failure aborts the boot. Generated code is committed: after changing `schema.graphqls` run gqlgen and then `pnpm run graphql:generate`; after changing `backend/sqlc/models/*.sql` run `sqlc generate` against a live PostgreSQL. [CLAUDE.md](CLAUDE.md) holds the full command table and the rules for tests, comments and the schema.

## License and attribution

CrawlAGI is distributed under the MIT License — see [LICENSE](LICENSE). It is a fork of [PentAGI](https://github.com/vxcontrol/pentagi), the fully autonomous multi-agent penetration-testing platform built by VXControl and the PentAGI Development Team; the upstream copyright notice is preserved in `LICENSE` and the upstream terms travel with the code in [EULA.md](EULA.md). Almost all of the agent runtime, the provider layer, the sandbox plumbing and the web console are upstream work, retargeted here rather than rewritten.

[NOTICE](NOTICE) records the one dependency that is not MIT: the VXControl Cloud SDK, which upstream licenses under AGPL-3.0 with an exception for the official PentAGI project. If you build on this tree, read it before shipping.
