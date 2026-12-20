<p align="center">
  <img src="assets/logo.svg" alt="CrawlAGI" width="112">
</p>

<h1 align="center">CrawlAGI</h1>

<p align="center"><b>Self-hosted multi-agent web collection and hot-keyword analysis: agents plan the campaign, crawl inside an isolated Docker sandbox, read the pages, and hand back structured records, weighted hot signals and a report.</b></p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/github/license/LIRUILONGS/crawlagi" alt="License"></a>
  <a href="backend/go.mod"><img src="https://img.shields.io/github/go-mod/go-version/LIRUILONGS/crawlagi?filename=backend/go.mod" alt="Go"></a>
  <a href="https://liruilongs.github.io/crawlagi/"><img src="https://img.shields.io/badge/website-liruilongs.github.io%2Fcrawlagi-b2aeff" alt="Website"></a>
  <img src="https://img.shields.io/badge/interface-5%20languages-5d4fb9" alt="Interface in five languages">
  <a href="https://github.com/LIRUILONGS/crawlagi/commits/main"><img src="https://img.shields.io/github/last-commit/LIRUILONGS/crawlagi" alt="Last commit"></a>
</p>

<p align="center"><b>Languages:</b> <a href="README.md">简体中文</a> · <a href="README.en.md">English</a> · <a href="README.ja.md">日本語</a> · <a href="README.ko.md">한국어</a> · <a href="README.es.md">Español</a></p>

<p align="center"><b>Links:</b> <a href="https://liruilongs.github.io/crawlagi/">Website</a> · <a href="#what-it-is--how-it-differs">What it is</a> · <a href="#architecture">Architecture</a> · <a href="#interface-languages">Interface languages</a> · <a href="#quick-start">Quick start</a> · <a href="docs/">Documentation</a></p>

---

CrawlAGI is a self-hosted, multi-agent platform for autonomous web collection and hot-keyword analysis. A human describes a target set and a goal; a team of specialised AI agents plans the campaign, crawls the targets inside an isolated Docker sandbox, extracts keywords and hot signals from what it reads, and writes a report. One campaign — a `flow` in the code and in the API — is a deliberate act by an operator, the way a security assessment is: start it, watch it, read the report. CrawlAGI is a fork of [PentAGI](https://github.com/vxcontrol/pentagi), the MIT-licensed multi-agent penetration-testing platform, retargeted from exploitation to collection.

## What it is / how it differs

| A classic scraper | CrawlAGI |
|---|---|
| Follows links until the site or the machine gives up | Walks the site broadly, then reports what it collected and what it skipped and why |
| The pipeline is the program | Agents plan the campaign, and a refiner re-plans the remaining subtasks after every completion |
| Hands you HTML | Hands you pages with a canonical URL, a content hash, an excerpt, keywords and weighted hot signals |
| Parallel by default | One request at a time per host, one subtask at a time, one campaign at a time |

The difference is not the fetching — it is where the judgement sits. Scoping, source preference, how many pages make a sample large enough to conclude, and which term is actually hot are decisions an agent makes and writes down, not options in a config file. The engine keeps only a runaway ceiling, high enough never to ration real collection, so a broken loop cannot run forever. Every claim in the closing report traces back to a collected page: a URL, a status, a hash, an excerpt, and a screenshot path where one was taken.

What it deliberately does not do is just as much a design decision: there is no scheduler, no periodic re-crawl, no cross-campaign deduplication and no persistent ranking table. A campaign is a single deliberate act by an operator, and anything that needs cadence belongs outside the platform, driving the REST API.

## Architecture

CrawlAGI is organised in four layers. Every change belongs to exactly one of them, and the layer decides where it goes. The reasoning behind the split is in [docs/architecture.md](docs/architecture.md).

| Layer | Responsibility | Code |
|---|---|---|
| **L0 — Model** | Judgement only: no control flow, no retries, no state. | `backend/pkg/providers/` — one door per vendor, most of them OpenAI-shaped through `openaicompat` |
| **L1 — Harness** | Turns one goal into rounds of tool calls and owns context, summarisation, retries and timeouts. | `backend/pkg/providers/performer.go`, `backend/pkg/tools/`, `backend/pkg/crawl/`, `backend/pkg/cast/`, `backend/pkg/csum/` |
| **L2 — Control plane** | The state machine lives in PostgreSQL; workers are rebuilt from the database after a crash. | `backend/pkg/controller/`, `backend/pkg/database/`, `backend/migrations/sql/` |
| **L3 — Domain** | The SOP of collection: who does what, what a result looks like, when a campaign is done. | `backend/pkg/templates/prompts/*.tmpl`, the tool and barrier schemas in `backend/pkg/tools/args.go` |

The boundary is load-bearing: an L3 change never needs an L1 edit, and an L1 change never encodes collection policy. When a behaviour can be expressed in a prompt it belongs to L3; when it must be *enforced* it belongs to L1. The roles and their exit contracts are in [docs/agents.md](docs/agents.md), the tool surface in [docs/tools.md](docs/tools.md).

Each campaign owns one sandbox container, built from the collection toolbox image in [`docker/sandbox/Dockerfile`](docker/sandbox/Dockerfile): Python with `trafilatura`, `readability-lxml`, `jieba` and `pandas`, plus `curl`, `jq`, `ripgrep`, `sqlite3` and a Node runtime. Agent shell work — and the parsing scripts the `coder` role writes — happen there, never on the host.

A campaign then runs the same path every time:

1. `createFlow` (GraphQL) or `POST /api/v1/flows` (REST) stores the goal and the target set.
2. `primary_agent` decomposes the goal into tasks; `generator` produces each task's subtasks, and `refiner` re-plans what is left after every completed one.
3. Subtasks run one at a time, and each delegates to a specialist — usually `crawler`, sometimes `searcher`, `coder` or `memorist`.
4. The specialist calls `crawl` to walk a site, `browser` for one known URL or a screenshot, `web_search` to discover sources, and `terminal` or `file` to parse what it fetched, all inside the sandbox.
5. Every result and tool output is persisted; `reporter` assembles the campaign report from what the team recorded.
6. Progress reaches the browser over GraphQL subscriptions from `backend/pkg/graph/subscriptions`.

Sixteen roles carry this: the `primary_agent`, the `generator`/`refiner` planning pair, the specialists (`crawler`, `searcher`, `coder`, `installer`, `memorist`, `enricher`, `adviser`, `reflector`, `reporter`), the post-task `dataset_curator`, and the internal `summarizer`, `tool_call_fixer` and `assistant`. Each specialist ends by calling its barrier tool, and the validated payload of that call *is* its contract with the caller.

## Quick start

You need Docker with Compose v2, at least 2 vCPU, 4 GB of RAM and roughly 20 GB of disk. The stack publishes the web UI on `https://localhost:8443` and mounts the host Docker socket so each campaign can start its own sandbox container.

1. Copy the environment template: `cp .env.example .env`.
2. In `.env`, set the database credentials and at least one LLM provider key, and change `COOKIE_SIGNING_SALT` away from the sample value. `CRAWLAGI_POSTGRES_USER`, `CRAWLAGI_POSTGRES_PASSWORD` and `CRAWLAGI_POSTGRES_DB` default to `postgres`, `postgres` and `crawlagidb`; Compose assembles `DATABASE_URL` from them. For the model, `OPEN_AI_KEY`, `ANTHROPIC_API_KEY`, `GEMINI_API_KEY` or `DEEPSEEK_API_KEY` is enough, and `LLM_SERVER_URL` plus `LLM_SERVER_KEY` points the platform at any OpenAI-compatible endpoint. When the provider needs an embedding model, set `EMBEDDING_PROVIDER` and `EMBEDDING_KEY` as well.
3. Build the per-campaign sandbox image once: `bash scripts/build-sandbox.sh`. It tags `crawlagi/toolbox:latest`, the default value of `DOCKER_DEFAULT_IMAGE_FOR_PENTEST`, and the Compose stack does not pull it for you.
4. Start the stack: `docker compose up -d`. The services are `crawlagi`, `pgvector`, `pgexporter` and `scraper`; the first start runs the embedded migrations.
5. Open [https://localhost:8443](https://localhost:8443) and accept the self-signed certificate.

The seeded administrator is `admin@crawlagi.com` with the initial password `admin`, and the account is flagged to change it on first login. The login form also accepts the short name `admin` for that same account. The row is inserted by [`backend/migrations/sql/20241026_115120_initial_state.sql`](backend/migrations/sql/20241026_115120_initial_state.sql) and the bcrypt hash it stores is a hash of `admin`.

If you build the application image yourself instead of pulling one — `./scripts/build-image.sh` tags `local/crawlagi:<revision-or-version>` — point Compose at it with `CRAWLAGI_IMAGE` in `.env`, because the default `liruilong/crawlagi:latest` is a registry reference.

## Interface languages

The web interface ships in **English, 简体中文, 日本語, 한국어 and Español**. English is the source: every interface string lives under `frontend/src/locales/en/` (one JSON fragment per area), and the other four bundles mirror its key set — `pnpm run i18n:check` in `frontend/` fails when a key is missing or extra. The **default interface language is Chinese (简体中文)**: the first visit picks the language from the browser locale, falling back to Chinese when nothing matches; a choice is kept in `localStorage` and can be changed at any time from the account menu in the sidebar or from **Settings → Account**. `en` and `zh-CN` travel in the entry bundle; `ja`, `ko` and `es` are fetched the first time they are selected.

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

**Crawl limits**

| Knob | Default | Runaway ceiling |
|---|---|---|
| `max_depth` | `3` | `10` |
| `max_pages` | `100` | `1000` |
| `delay_ms` | `1000` | minimum `500` |

These are arguments of the `crawl` tool call, not environment variables: there is no `.env` knob that moves the ceilings, and the clamp lives in [`backend/pkg/crawl/budget.go`](backend/pkg/crawl/budget.go). The ceiling exists only to stop a runaway loop, not to ration collection; see [How collection works](#how-collection-works).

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

## How collection works

The crawler collects with two tools and a sandbox. `crawl` walks a site — seeds, depth, a page count you choose, deduplication by content hash, the robots option, a per-host delay — and can capture screenshots. `browser` reads one known URL, including JavaScript-heavy pages, and returns text, links or a screenshot. Both run inside the per-campaign sandbox; `terminal` and `file` are there too, and the crawler may use `curl` or `wget` when it wants, though `crawl`/`browser` are the recommended path because they deduplicate, render JavaScript and record screenshots.

Collection is not rationed: `max_pages` defaults to 100 and `max_depth` to 3, and the only ceiling (1000 pages, depth 10) exists to stop a runaway loop, not to decide how much of a site may be read. A `clamped` response means that runaway breaker tripped. Every page the crawler keeps carries a canonical URL and a `content_hash`, and a screenshot path when screenshots are on; the closing `collect_result` payload is what the report is built from.

## Evaluation

`eval/run.sh` runs a named case suite with thresholds — a walk that must yield pages, keywords and a report; a `Disallow: /` site that must yield **zero** pages and a `robots` skip; and a static fixture that must exercise link discovery. It is deterministic by default (mock LLM) and scores a real model when `LLM_SERVER_URL`/`LLM_SERVER_KEY`/`LLM_SERVER_MODEL` are set. See [`docs/testing.md`](docs/testing.md#5-the-evaluation-suite).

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
- Write the handler in the matching `*_tools.go` file and wire it into the executor that should expose it: `GetCrawlerExecutor` for a collection action, another `Get*Executor` for anything a different role owns. Exposing it to the wrong role is a policy change, not a wiring detail. Every tool wired into the crawler executor is available from the crawler's first turn.
- Test the refusal path as well as the happy one: a runaway clamp, a robots refusal, an off-host skip, a denied path.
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
