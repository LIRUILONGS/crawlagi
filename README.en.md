<p align="center">
  <img src="assets/logo.svg" alt="CrawlAGI" width="112">
</p>

<h1 align="center">CrawlAGI</h1>

<p align="center"><b>Self-hosted multi-agent platform for autonomous web collection and hot-keyword analysis: agents plan the campaign, crawl and read pages inside an isolated Docker sandbox, and deliver structured records, weighted hot signals, a report and a curated dataset.</b></p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/github/license/LIRUILONGS/crawlagi" alt="License"></a>
  <a href="backend/go.mod"><img src="https://img.shields.io/github/go-mod/go-version/LIRUILONGS/crawlagi?filename=backend/go.mod" alt="Go"></a>
  <a href="https://liruilongs.github.io/crawlagi/"><img src="https://img.shields.io/badge/website-liruilongs.github.io%2Fcrawlagi-b2aeff" alt="Website"></a>
  <img src="https://img.shields.io/badge/%E7%95%8C%E9%9D%A2-5%20%E7%A7%8D%E8%AF%AD%E8%A8%80-5d4fb9" alt="Interface in five languages">
  <a href="https://github.com/LIRUILONGS/crawlagi/commits/main"><img src="https://img.shields.io/github/last-commit/LIRUILONGS/crawlagi" alt="Last commit"></a>
</p>

<p align="center"><b>Languages:</b> <a href="README.md">简体中文</a> · <a href="README.en.md">English</a> · <a href="README.ja.md">日本語</a> · <a href="README.ko.md">한국어</a> · <a href="README.es.md">Español</a></p>

<p align="center"><a href="#features">Features</a> · <a href="#architecture">Architecture</a> · <a href="#quick-start">Quick start</a> · <a href="#interface-languages">Interface languages</a> · <a href="#documentation-and-development">Documentation and development</a> · <a href="https://liruilongs.github.io/crawlagi/">Website</a></p>

---

CrawlAGI is a self-hosted multi-agent platform for autonomous web collection and hot-keyword analysis. A human names the target sites and the collection goal; a team of specialised agents plans the campaign, crawls the targets inside an isolated Docker sandbox, extracts structured records, keywords and hot signals from the pages it reads, writes a report, and reconciles the records into a dataset. One campaign — a `flow` in the code and the API — is a deliberate act by an operator, like a security assessment: start it, watch it, read the results. CrawlAGI is a fork of [PentAGI](https://github.com/vxcontrol/pentagi) (MIT License), retargeted from exploitation to collection.

## Features

- **Multi-role collaboration.** `primary_agent` breaks down tasks, `generator` writes subtasks, and `refiner` re-plans what remains after each completion; 16 roles in total (`crawler`, `searcher`, `coder`, `installer`, `memorist`, `enricher`, `adviser`, `reflector`, `reporter`, `dataset_curator`, among others), each with its own prompt, model configuration and tool allowlist, and each handing back a validated result through a barrier tool.
- **Collection tools.** `crawl` walks a site breadth-first (same host by default, robots respected, per-host delay, deduplication by content hash, allow/deny paths, screenshots supported, with page/depth runaway ceilings only); `browser` reads a single URL (including JS-rendered pages) and returns text, links or a screenshot; `web_search` connects to DuckDuckGo, Google, Tavily, Firecrawl, Traversaal, Perplexity and SearXNG; `terminal` and `file` parse captured pages inside the sandbox.
- **Structured records.** `collect_result.records` holds one entity per row: `record_type` and `source_url` are required, `content_hash` must be the page's sha256, and a single call carries at most 200 rows / 256 KiB; validation reports every defect at once, and duplicate rows, empty rows, invalid URLs and over-long fields are rejected.
- **Keywords and hot signals.** Every page returns `keywords` and `hot_signals` with a 0–1 weight, a source and an occurrence location; the keywords view aggregates them across subtasks into a table that can be filtered and copied as CSV; the data view uses ECharts to chart keyword weights and item groups.
- **Report.** `reporter` writes the collection report from what the team recorded, with coverage (fetched / skipped / reasons for skipping), keywords and evidence; every conclusion traces back to a URL, a status, a hash or a screenshot; copy, Markdown and PDF downloads are supported.
- **Dataset curation.** When the campaign ends and the report is written, `dataset_curator` normalises the records into a dataset with a schema: `fields`, `items` merged and deduplicated by identity, `groups`, `stats` and `notes`; the data view shows the fields and the item table, with filtering and JSON / CSV downloads.
- **Interface.** The campaign page has collection, keywords, data, tasks, roles, search, vector store, files and screenshots views; the platform includes templates, a resource library, a knowledge base, a vector store, assistants and API tokens; the web interface ships in 5 languages (Simplified Chinese by default).
- **Models.** Supports OpenAI, Anthropic, Gemini, Bedrock, Ollama, DeepSeek, GLM, Kimi, Qwen, MiniMax, Mistral, xAI and any OpenAI-compatible endpoint; multiple gateways can be configured (`LLM_SERVER_URLS` / `LLM_SERVER_KEYS` / `LLM_SERVER_MODELS`), with priority-based failover that handles 429s and timeouts.
- **Self-hosting and security.** Docker Compose starts `crawlagi`, `pgvector`, `pgexporter` and `scraper`; each campaign has its own Docker sandbox; PostgreSQL + pgvector stores state and memory, with goose migrations embedded in the binary; local accounts, OAuth (Google / GitHub) and API tokens; GraphQL + REST API; optional Langfuse, Graphiti and OpenTelemetry observability.
- **Evaluation.** `eval/` is a case suite for deterministic and real-model runs; `scripts/dev/scenarios-suite.json` is a 20-scenario test set (hot keywords, structured data, forums, PDF, images, robots, anti-bot, SPAs, and more).

## Architecture

CrawlAGI has four layers: **L0 model** makes judgements only (`backend/pkg/providers/`); **L1 harness** turns a goal into rounds of tool calls and owns context, summarisation, retries and timeouts (`pkg/providers/performer.go`, `pkg/tools/`, `pkg/crawl/`, `pkg/cast/`, `pkg/csum/`); **L2 control plane** keeps the state machine in PostgreSQL so a crashed worker can be rebuilt from the database (`pkg/controller/`, `pkg/database/`, `migrations/`); **L3 domain** is the collection SOP — roles, tools and barrier schemas (`pkg/templates/prompts/*.tmpl`, `pkg/tools/args.go`). An L3 change never touches L1, and an L1 change never encodes collection policy; see [docs/architecture.md](docs/architecture.md).

## Quick start

You need Docker (Compose v2), at least 2 vCPU, 4 GB of RAM and about 20 GB of disk. The stack publishes the web UI at `https://localhost:8443` and mounts the host Docker socket so each campaign can start its own sandbox.

1. `cp .env.example .env`, set the database credentials and at least one model key in `.env`, and change `COOKIE_SIGNING_SALT`. `LLM_SERVER_URL` + `LLM_SERVER_KEY` can point at any OpenAI-compatible endpoint; `LLM_SERVER_URLS` / `_KEYS` / `_MODELS` configure multiple gateways.
2. Build the sandbox image once: `bash scripts/build-sandbox.sh` (it tags `crawlagi/toolbox:latest`; Compose will not pull it for you).
3. `docker compose up -d`; the first start runs the embedded migrations.
4. Open [https://localhost:8443](https://localhost:8443) and accept the self-signed certificate.
5. Log in with `admin@crawlagi.com` / `admin` (the login form also accepts the short name `admin`); the first login asks you to change the password.

## Interface languages

The CrawlAGI web interface ships in **简体中文, English, 日本語, 한국어, Español** — five languages, with **Simplified Chinese as the default**: English is the source language, every string lives under `frontend/src/locales/en/` (split into JSON files by area), and the other four bundles mirror its key set; `pnpm run i18n:check` blocks missing or extra keys. The first visit picks a language from the browser locale, falling back to Chinese when nothing matches; the choice is stored in `localStorage` and can be switched in the sidebar account menu or under **Settings → Account**. `en` and `zh-CN` ship with the entry bundle, while `ja`, `ko` and `es` load the first time they are selected.

## Documentation and development

Full configuration is documented in [`.env.example`](.env.example) and [`backend/docs/config.md`](backend/docs/config.md); deployment in [docs/deployment.md](docs/deployment.md); roles and exit contracts in [docs/agents.md](docs/agents.md); the tool surface in [docs/tools.md](docs/tools.md); testing and evaluation in [docs/testing.md](docs/testing.md). The command table (build, test, add a provider or tool, generate code) and the rules for code, comments and schemas are in [CLAUDE.md](CLAUDE.md).

```bash
cd backend && go test ./...                     # backend tests
cd frontend && pnpm install && pnpm test       # frontend unit tests
cd frontend && pnpm run typescript && pnpm run lint
```

## License and attribution

CrawlAGI is released under the MIT License (see [LICENSE](LICENSE)) and is a fork of [PentAGI](https://github.com/vxcontrol/pentagi); the upstream copyright notice is in `LICENSE`, and the upstream terms travel with the code in [EULA.md](EULA.md). The only non-MIT dependency is the VXControl Cloud SDK (AGPL-3.0 with an exception for the official PentAGI project); see [NOTICE](NOTICE).
