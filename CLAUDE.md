# CLAUDE.md

Guidance for agents and engineers working in this repository.

## Core rules

1. **English** for code, comments, documentation, commit messages and identifiers.
2. **The layer boundary is load-bearing.** A behaviour that can be expressed in a prompt belongs to L3 (`backend/pkg/templates/prompts/`); a behaviour that must be *enforced* belongs to L1 (`backend/pkg/tools/`). Never solve a safety problem with prompt wording — see `docs/architecture.md`.
3. **Markdown is prose, not wrapped to a width.** In a `.md` file every paragraph, list item and table row is one line; the viewer wraps. Hard wrapping belongs only in code comments.
4. **The crawl budget is not negotiable.** `backend/pkg/crawl/` clamps depth, pages and delay, and refuses robots-disallowed paths. Do not add a tool or a prompt that lets a model raise those limits at run time.

## Code comments

Target: 0–2% comment lines in a file of logic, ~18% in a file of type declarations. A function body of hundreds of lines carries none, because the code says what it does.

**A comment earns its place only by carrying what the code cannot show**: why this decision and not the obvious one, what external constraint it works around, why the code exists at all, and — where it matters — the boundary conditions.

1. **Never restate the code.** If the sentence follows from the line under it, delete it.
2. **Short and dense beats long and dense.**
3. **English only.**
4. **No `§`, no requirement ids, no reference to a document that is not in this repository.** A planning document that is not tracked leaves every pointer dead.
5. **No archaeology.** Git holds the history. Keep the invariant the story was there to protect.
6. **Rationale lives in the production code.** A `_test.go` gets at most one line saying what a case pins down, and only when the test name does not already say it.
7. **Verify a rewritten comment against the code**, including that the case it describes is still reachable.
8. Never touch `TODO`/`FIXME`, `//nolint`, `// eslint-disable`, `//go:generate`, `//go:embed`, build tags, or the swaggo `// @...` annotations in `pkg/server/services/` — they are machine-read.

Two comments here are machine-read even though they look like prose: the triple-quoted descriptions in `schema.graphqls`, which reach `models_gen.go`, the frontend types and every API consumer; and the comment above a `-- name:` line in `backend/sqlc/models/*.sql`, which is copied verbatim into `pkg/database/*.sql.go`. Both need regeneration after an edit.

### The GraphQL schema

`backend/pkg/graph/schema.graphqls` is a **public** artifact: introspection is on by design, so every triple-quoted description ships to clients. A `#` comment does not ship.

**No triple-quoted descriptions anywhere.** A comment on a type, when genuinely needed, is a single `#` line with no trailing period. Fields inside types and inputs are never commented; queries, mutations and subscriptions are never commented. Enum values are commented only where the name does not give it.

After editing the schema, regenerate: `gqlgen`, then `swag init`, then `pnpm run graphql:generate` in `frontend/`.

## Project overview

**CrawlAGI** is a self-hosted multi-agent platform for autonomous web collection and hot-keyword analysis. One *campaign* (a `flow` in code and API) is a single deliberate run: an operator names the target sites and the question, a team of agents plans the coverage, the `crawler` walks the sites inside a hard budget, keywords and hot signals are extracted with evidence, and the `reporter` writes the report.

Layers, in order:

- **L0 model** — `backend/pkg/providers/` (thirteen vendor doors behind `openaicompat`)
- **L1 harness** — `backend/pkg/providers/performer.go`, `backend/pkg/tools/`, `backend/pkg/cast/`, `backend/pkg/csum/`, `backend/pkg/crawl/`
- **L2 control plane** — `backend/pkg/controller/`, `backend/pkg/database/`, PostgreSQL
- **L3 domain** — `backend/pkg/templates/prompts/*.tmpl`, tool schemas in `backend/pkg/tools/args.go`

`docs/architecture.md`, `docs/agents.md` and `docs/tools.md` are the reference; keep them true.

The application is a monorepo:

- **`backend/`** — Go REST + GraphQL API server
- **`frontend/`** — React + TypeScript web UI
- **`docker/sandbox/`** — the agent sandbox image (`crawlagi/toolbox`)
- **`observability/`** — optional monitoring stack configs
- **`scripts/`** — version stamping, image entrypoint, sandbox build, helper scripts

## Build and development

### Backend (from `backend/`)

```bash
go mod download
go generate ./cmd/installer/files/      # once per fresh clone and after a change under cmd/installer/files/links
go build -trimpath -o crawlagi ./cmd/crawlagi
go test ./...                           # default tier
golangci-lint run --timeout=5m
```

The module pins `toolchain go1.26.5`. Do not bump it casually: `pkg/tools` asserts on `encoding/json` refusal text, which differs between toolchains.

A binary whose reported version matters needs the ldflags CI passes: `-ldflags "-X crawlagi/pkg/version.PackageVer=<ver> -X crawlagi/pkg/version.PackageRev=<short-sha>"`.

### Frontend (from `frontend/`)

```bash
pnpm install
pnpm run dev            # http://localhost:8000
pnpm run build          # tsc -b && vite build
pnpm run typescript     # typecheck only — the root tsconfig is `files: []`
pnpm run lint           # eslint --max-warnings 0
pnpm run prettier
pnpm run test           # vitest
pnpm run e2e            # playwright, mock tier
pnpm run graphql:generate
```

### Docker (from the repo root)

```bash
docker build -t liruilong/crawlagi:latest .
bash scripts/build-sandbox.sh                 # builds and smoke-tests crawlagi/toolbox:latest
docker compose up -d
```

The stack runs at `https://localhost:8443`. Copy `.env.example` to `.env` and fill in at least the database and one LLM provider key.

## Testing

**Backend.** `go test ./...` is not the whole suite — one tier hides behind a build tag:

```bash
CRAWLAGI_TEST_DSN=postgres://… go test -p 1 -tags postgres ./pkg/database/... ./pkg/timezone/... ./migrations/
```

`-p 1` because each package migrates into its own schema of one database while `pg_trgm` is installed once per database. Some suites need cgo (`go-sqlite3`) or a Docker daemon; under a plain `go test ./...` those skip themselves, and `go test` without `-v` prints nothing about skips.

**Frontend.** Vitest for units; Playwright in three tiers chosen by `E2E_TIER`: `mock` (default, answers every call from a cassette), `local` (real backend from `docker-compose.e2e.yml` with a mock LLM), `stand` (a deployed instance). The authoritative verdict is `e2e/test-results/.last-run.json`, not the exit code of a piped command. The written playbooks are `frontend/docs/e2e.md`, `live-testing.md` and `list-detail-pages.md`; deployment and crawl-acceptance testing are in `docs/deployment.md` and `docs/testing.md`.

## Writing tests

**Layout — one test file per source file.** Tests of `x.go` live in `x_test.go`. A test for a bug, a feature or a regression goes into the test file of the source it pins — never into a file named after the fix or the ticket. The only other names: `fixtures_test.go` (doubles shared by more than one test file, and a package's catalogue of realistic inputs), `x_ext_test.go` (must be `package <name>_test` because of an import cycle, with one line saying which), `x_live_test.go` (the `//go:build postgres` tier), GOOS/GOARCH-suffixed files, `main_test.go`.

**Names.** `Test<Component>_<Unit>_<Behaviour>` — the source file in CamelCase, the unit under test, and what must hold. Then `go test -run 'TestCrawl_'` selects a component. Subtests are lower-case sentences.

**Before adding a test**, find the existing test of the same unit: the same setup with another input is a new table row, not a new function.

**Every assertion must be able to fail.** A test double standing in for a database, log or network write returns `ctx.Err()` once its context is done. No expected value computed by the code under test — a literal. Test through the public entry (`Handle`, `Execute`, the Gin handler via `httptest`), not the helper behind it. Every blocking wait sits in a `select` with a timeout that fails with a reason. `err != nil` does not say which error: use `errors.Is` or the distinguishing text.

**Proof.** A new or rewritten test is shown failing with its behaviour broken: mutate the production line its path takes, see `--- FAIL`, restore — in a throwaway copy of the tree. Run the package with `-race`, and without `-trimpath` (some tests open source files). Renaming a test file updates every document that names it.

**Crawl-specific rule.** A test of `backend/pkg/crawl/` proves a *refusal* at least as often as a success: budget clamp, robots disallow, off-host skip, duplicate suppression, delay floor. The delay tests inject `Sleep` and assert the requested durations — they never sleep for real.

## Code generation

Generated output is committed; regenerate and commit in the same change. CI regenerates `frontend/src/graphql/types.ts` and fails when the committed file differs; it does **not** check gqlgen, sqlc or swag output.

| Change | Command (from) | Writes |
|---|---|---|
| `backend/pkg/graph/schema.graphqls` | `go run github.com/99designs/gqlgen --config ./gqlgen/gqlgen.yml` (`backend/`) | `pkg/graph/generated.go`, `pkg/graph/model/`, resolver stubs |
| `backend/sqlc/models/*.sql`, a migration | `sqlc generate` (`backend/sqlc/`) — needs a live PostgreSQL in `DATABASE_URL` | `backend/pkg/database/` |
| REST handler annotations | `swag init -g ../../pkg/server/router.go -o pkg/server/docs/ --parseDependency --parseInternal --parseDepth 2 -d cmd/crawlagi` (`backend/`) | `pkg/server/docs/` |
| `frontend/graphql-schema.graphql` or the backend schema | `pnpm run graphql:generate` (`frontend/`) | `frontend/src/graphql/types.ts` |

## Adding a tool

1. Name and kind in `registry.go`; argument struct in `args.go` with `jsonschema` tags.
2. Handler in the matching file; wire it into exactly one executor in `tools.go`. Anything wired into `GetCrawlerExecutor` is phase-gated until that role's first successful `crawl`.
3. Expose the tool name to the prompts that may call it: a `*ToolName` key in the handler's context map **and** the corresponding entry in `PromptVariables` in `templates.go`.
4. Refusal-path tests, and a row in `docs/tools.md`.

## Adding an LLM provider

Order matters — types before the door, because the door's constructor names them.

1. **Types** in `pkg/providers/provider/provider.go`: the `Provider<Name>` and `DefaultProviderName<Name>` constants, the `AllProviderTypes` entry, and the `ReasoningProvider()` classification.
2. **Config** in `pkg/config/config.go`, mirrored in `.env.example`, `docker-compose.yml` and `clearConfigEnv` in `config_test.go`. Add every credential to `GetSecretPatterns()`.
3. **Migration** rebuilding the `PROVIDER_TYPE` enum and re-pointing `providers.type`, `flows.model_provider_type` and `assistants.model_provider_type`; then `sqlc generate`.
4. **Catalogue and door**: `pkg/providers/<name>/` with `config.yml`, `models.yml` and `<name>.go`. An OpenAI-shaped vendor returns `openaicompat.New(openaicompat.Spec{…})`.
5. **Three tables, three edits**: `providerRegistry` (`registry.go`), `bundledCatalogs` (`catalog.go`), `doorEndpoints` (`routing.go`). Miss one and a guard test fails.
6. **Installer**: the screen id, menu row, construction and strings under `cmd/installer/wizard/`.
7. **GraphQL**: the `ProviderType` value plus fields in `ProvidersModelsList`, `ProvidersReadinessStatus` and `DefaultProvidersConfig`; re-run gqlgen and extend the per-type switches.
8. **Frontend**: `providerLabels` in `pages/settings/settings-providers.tsx` (a `Record<ProviderType, …>`, so it will not compile without the new key), the icon and its registration, the operations file, then `pnpm run graphql:generate`.
9. **Docs**: a section in `docs/providers.md` — `TestCatalog_ReadmeProviderSectionsMatchTheShippedConfig` reads that file and fails when a provider or model is missing.

Embeddings are a separate axis (`EMBEDDING_PROVIDER`, `pkg/providers/embeddings/`).

## Utility binaries

- `cmd/ctester/` — provider conformance tester.
- `cmd/ftester/` — LLM function/tool calling, including one search engine at a time.
- `cmd/etester/` — embedding tester and pgvector maintenance. `flush` and `reindex` are destructive.
- `cmd/crawlprobe/` — runs the crawler agent alone against a real model: renders the shipped or a `-prompt` variant, executes `crawl` for real, and exits 0/2/3. `-summary` writes a JSON metrics object.
- `cmd/installer/` — interactive TUI wizard writing `.env` and compose files. Its embedded files are generated; see `go generate` above.
