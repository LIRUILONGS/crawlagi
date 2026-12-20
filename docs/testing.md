# Testing

Three things are being tested in this repository and they fail in different ways: the Go backend, the React frontend, and the collection behaviour itself — the crawl engine, the barrier contracts and the campaign state machine. This document covers how to run each, and what a good crawl test actually asserts.

Commands are run from the directory named in each section. Where a command is quoted from [`CLAUDE.md`](../CLAUDE.md), that file remains the authority on intent.

## One command

`bash scripts/ci/verify.sh` is the single gate that answers "is this shippable?". It runs the checks cheapest first — `gofmt` over the tracked Go files, `go vet ./...`, `go build ./...`, `go test ./... -count=1`, the frontend typecheck/lint/build, Vitest, then the Docker campaign (`scripts/dev/e2e-crawl.sh`) and evaluation (`eval/run.sh`) suites — prints one `PASS`/`FAIL`/`SKIP` line per gate, and exits non-zero on any `FAIL`. A `SKIP` is a host limit, never a hidden success: no Docker daemon or missing project images, or `CGO_ENABLED=0` for the packages whose tests link `go-sqlite3`. `--quick` (same as `--no-docker`) runs the code gates only, and `--json <path>` writes a `[{gate,status,detail}]` summary. CI runs the same script with `--no-docker`, so a local run and the pipeline judge by the same rules.

## 1. Backend

### The default tier

```bash
cd backend
go mod download
go generate ./cmd/installer/files/
go test ./...
```

`go generate ./cmd/installer/files/` is required once per fresh clone and again after any change under `cmd/installer/files/links` or to a file linked there: `fs.go`, `fs_test.go` and the `fs/` directory are generated and gitignored, and the installer tests fail without them.

`go test ./...` is not the whole suite. Two kinds of test hide inside it:

- Tests that need a live dependency **skip themselves**: `TEST_DATABASE_URL` for the statement-timeout suite ([`statement_timeout_test.go:64`](../backend/pkg/database/statement_timeout_test.go)), a reachable Docker daemon for `pkg/docker`. `go test` without `-v` does not print skips, so a green run can mean they never ran.
- The PostgreSQL tier is behind a build tag and is invisible without it.

### The `postgres` tier

```bash
cd backend
CRAWLAGI_TEST_DSN='postgres://postgres:postgres@127.0.0.1:5432/crawlagidb?sslmode=disable' \
  go test -p 1 -tags postgres ./pkg/database/... ./pkg/timezone/... ./migrations/
```

The variable is **`CRAWLAGI_TEST_DSN`** — `PENTAGI_TEST_DSN` no longer exists anywhere in the tree. The suites read it directly and fail, rather than skip, when it is unset: a skip would read as coverage the shipped SQL does not have ([`migrations_live_test.go:33`](../backend/migrations/migrations_live_test.go)). Point it at any PostgreSQL the configured user may create schemas in — the stack's `pgvector` service published on `127.0.0.1:5432` is the convenient one.

The files in the tier are the `*_live_test.go` files:

| File | What it proves |
|---|---|
| [`backend/migrations/migrations_live_test.go`](../backend/migrations/migrations_live_test.go) | Every migration applies to a real server, and the pgvector/`pg_trgm` indexes it creates are the ones the SQL says |
| [`backend/pkg/database/renumbered_migrations_live_test.go`](../backend/pkg/database/renumbered_migrations_live_test.go) | Migration numbering stays consistent after the fork's renames |
| [`backend/pkg/database/knowledge/vectorstore/vectorstore_live_test.go`](../backend/pkg/database/knowledge/vectorstore/vectorstore_live_test.go) | Vector search against the real extension |
| [`backend/pkg/timezone/catalog_live_test.go`](../backend/pkg/timezone/catalog_live_test.go) | The IANA catalogue comes from the server, not from the test binary |
| `backend/pkg/database/{flows,assistants,msgchains,toolcalls}_live_test.go` | The generated queries against real columns and constraints |

**`-p 1` is not optional.** Each package migrates into its own schema of one database, while `pg_trgm` is installed once per database. A second package running beside the first fails with `operator class gin_trgm_ops does not exist`.

### `-race`, and `-count=1` for anything that touches a zone

```bash
cd backend
go test ./... -race
```

CI runs the default tier under `-race`, so a race that only appears there is a race that ships. Also run without `-trimpath`: a few packages open their own source files at test time.

`-count=1` matters for tests that read the clock or a time zone. The Go test cache does not key on `TZ`, so a zone-bound test that ran once comes back `(cached) ok` under a different zone and proves nothing:

```bash
cd backend
TZ=America/Los_Angeles go test -count=1 ./pkg/timezone/...
TZ=Asia/Shanghai      go test -count=1 ./pkg/timezone/...
TZ=Pacific/Kiritimati go test -count=1 ./pkg/timezone/...
```

## 2. Frontend

```bash
cd frontend
nvm use            # Node from .nvmrc; corepack does not manage Node
corepack enable    # once per Node install, activates the pinned pnpm
pnpm install
```

| Command | What it is | When to use it |
|---|---|---|
| `pnpm test` | `vitest run` | Units and component tests; the fast gate |
| `pnpm run typescript` | `tsc -b` | The typecheck. **Use this, not `tsc --noEmit`** |
| `pnpm run lint` | `eslint --max-warnings 0` over `src`, `e2e`, `scripts` | Before every commit |
| `pnpm run prettier` | Format check (`prettier:fix` writes) | Same |
| `pnpm run e2e` | Playwright, tier chosen by `E2E_TIER` | See below |
| `pnpm e2e:setup` | Downloads the Chromium build | Once |

### Why `tsc --noEmit` proves nothing

The root [`frontend/tsconfig.json`](../frontend/tsconfig.json) is a solution file: `"files": []` plus project references to `tsconfig.app.json`, `tsconfig.node.json` and `e2e/tsconfig.json`. `tsc --noEmit -p tsconfig.json` therefore compiles an empty program and exits `0` whatever the source says. `pnpm run typescript` runs `tsc -b`, which builds the referenced projects and is the only command that actually checks the code.

### The e2e tiers

`E2E_TIER` selects one of three ([`playwright.config.ts:6`](../frontend/e2e/playwright.config.ts)):

| Tier | Backend | Needs | Covers |
|---|---|---|---|
| `mock` (default) | Playwright route/WebSocket mocks replaying cassettes against the production bundle, served on port 8100 | nothing | the PR gate; every cassette spec |
| `local` | the branch-built image in an isolated compose project (`crawlagi-e2e`, ports 8444/5433, `DOCKER_PORTS_BASE=30000`) plus an OpenAI-compatible mock LLM | Docker | `specs/real/**` — real GraphQL, WebSocket and pub/sub end to end |
| `stand` | a deployed stand | `E2E_BASE_URL` + credentials | `@stand` deploy smoke and version-skew checks |

```bash
cd frontend
pnpm run e2e                                  # mock
./e2e/tools/run-local-tier.sh                 # local; E2E_SKIP_BUILD=1 reuses the image, E2E_KEEP_STACK=1 leaves the stack up
E2E_TIER=stand E2E_BASE_URL=https://… pnpm e2e   # stand
```

The local runner passes `--env-file /dev/null` deliberately: otherwise Compose loads the developer's `.env` and the stack inherits live provider keys and `DOCKER_HOST`. It also seeds flow ids from `90001` so sandbox containers never collide with a developer stack on the same daemon.

**The authoritative verdict is `frontend/e2e/test-results/.last-run.json`, not the exit code of a piped command.** `pnpm e2e | tail` reports `tail`'s status, so a failed run can exit `0`. Both tiers write that file, and it is the one artifact a pipe cannot rewrite. A finished local run also leaves the backend and mock-LLM logs in `e2e/test-results/compose.log`.

Retries differ by design: the mock tier runs `retries: 0`, so a retry cannot hide a race; the `local` and `stand` tiers run `retries: 1`, so a spec that fails once and passes on the retry is reported **flaky** and the run still exits `0`. A wall of `Test timed out` on a busy host is the host, not the diff — re-run one failing file alone before reading a trace.

The written playbooks are [`frontend/docs/e2e.md`](../frontend/docs/e2e.md) (harness, cassettes, tiers, traps), [`live-testing.md`](../frontend/docs/live-testing.md) (driving the real UI) and [`list-detail-pages.md`](../frontend/docs/list-detail-pages.md).

## 3. Local target ranges for crawl testing

A crawl needs a target that is stable, offline and deliberately different in shape. Two containers cover both ends of the spectrum: an SPA that only exists after JavaScript runs, and a server-rendered site with a real link graph.

Both must join `crawlagi-network`, the bridge the stack already uses. The *scraper* is the component that fetches pages — the crawl engine talks to it over HTTP ([`fetcher.go:27`](../backend/pkg/crawl/fetcher.go)) — so the target has to be resolvable and reachable **from the scraper**, not just from your browser.

### OWASP Juice Shop — the SPA

```bash
docker run -d --name juice-shop --network crawlagi-network bkimminich/juice-shop
curl -s -o /dev/null -w '%{http_code}\n' http://juice-shop:3000/
```

Reachable in the stack as `http://juice-shop:3000/`. Its routing is client-side and hash-based, so the server returns the same document for nearly every path and the real content only appears after the page's JavaScript has run.

That is exactly what this target is for: it exercises the scraper's JavaScript rendering. What a correct crawl reports:

| Assertion | Value | Why it matters |
|---|---|---|
| `Result.Fetched` | `> 0` | The pipeline works at all |
| fetched page with `Status == 200` | markdown body non-trivial (> a few hundred bytes) | A raw HTTP GET of an SPA returns an almost empty shell; a non-trivial body proves the page was rendered |
| `Result.LinksSeen` | `> 0` | The rendered DOM exposes navigation that the source HTML does not |
| distinct page URLs after canonicalisation | small (often 1) | `/#/…` links collapse to `/` because canonicalisation drops the fragment ([`url.go:36`](../backend/pkg/crawl/url.go)); a crawl that reports hundreds of "pages" here is counting fragments, which is a bug |

### DVWA — the server-rendered site

```bash
docker run -d --name dvwa --network crawlagi-network vulnerables/web-dvwa
curl -s -o /dev/null -w '%{http_code}\n' http://dvwa/
```

Reachable in the stack as `http://dvwa/` (port 80). The container serves Apache; the site is plain server-rendered PHP with an ordinary link graph, and its database is created through its own setup page, so open `http://dvwa/setup.php` once from a browser on the Docker host and press *Create / Reset Database* before crawling. Its default login is `admin` / `password` if you want an authenticated crawl; an unauthenticated crawl is the more useful link-discovery test because every page redirects to the login form.

This target exercises link discovery rather than rendering: HTML in, HTML out.

| Assertion | Value | Why it matters |
|---|---|---|
| `Result.Fetched` | `> 1` at `MaxDepth: 2` | Following links, not just fetching the seed |
| discovered links | include the login/setup pages | The frontier read the real anchor graph |
| `Result.Skipped` | `> 0` on a second run against the same seeds | Deduplication through `content_hash` / canonical URLs is working |
| every page's registrable host | equal to the seed's | No off-host escape |

If the campaign needs to reach these targets from inside the **sandbox** as well — a fetch the `coder` role runs itself, since the crawler's terminal refuses one — the Compose file already defaults `DOCKER_NETWORK` to `crawlagi-network`, so sandbox containers join the same bridge ([`client.go:428`](../backend/pkg/docker/client.go)). Set it explicitly when the application runs outside the stock compose file; setting it empty falls back to Docker's default bridge, where the sandbox resolves neither name.

## 4. Writing a crawl acceptance test

The engine lives in [`backend/pkg/crawl`](../backend/pkg/crawl) and is testable without a network: its `Fetcher` is an interface, and the tests in that package drive it with a fake that counts calls and returns scripted links and markdown. An acceptance test belongs in the test file of the file it pins — `crawl_test.go` for a walk, `budget_test.go` for a clamp — as a new row in the existing table, not as a new file named after the campaign.

A crawl test is only worth merging if it fails when one of these breaks. Assert every item that applies:

| # | Check | How to assert it |
|---|---|---|
| 1 | **Pages fetched > 0** | `Result.Fetched > 0` and at least one `Page` with `Status == 200` and a non-empty `Content`. A test that only checks `err == nil` passes on an engine that fetched nothing |
| 2 | **`skipped_reason` populated** | Assert a *specific* reason, one of the constants in [`crawl.go:20`](../backend/pkg/crawl/crawl.go): `robots`, `off-host`, `binary`, `deny-path`, `budget`, `duplicate`, `error`. "Some reason is set" is not a test |
| 3 | **Robots respected** | With `RespectRobots` on (the default), a disallowed path yields `skipped_reason == "robots"` **and** the fake fetcher never received a request for it. Assert the call count, not just the result |
| 4 | **No off-host requests** | Every fetched page passes `SameSite(page.URL, seed)`; a link to another registrable domain yields `"off-host"` and is never fetched. Note that `same_host` compares registrable domains, so `www.` and `blog.` of one site count as one target and a sibling subdomain does not count as "off-host". A seed that redirects outside the domain is reported `off-host` too — its body is discarded and its links are not queued even though the requested URL was on-host |
| 5 | **Keyword payload validates** | The crawler's barrier output must decode into `CollectResult` in [`backend/pkg/tools/args.go:361`](../backend/pkg/tools/args.go), so `pages_collected` / `pages_skipped` must agree with the `Result` the crawl returned, `keywords` must be lowercase and deduplicated, and every `hot_signals[].weight` must sit in 0..1. Be precise about what is enforced where: a wrong *type* returns an error the model has to fix, and `encoding/json` leaves an absent field at its zero value; `CollectResult.Validate()` — called by the `collect_result` handler before it acknowledges — rejects a blank `result`, `message` or `summary`, and, once `pages_collected` is above zero, a blank `url`, an empty `keywords` list, an empty `hot_signals[].term` or a `weight` outside 0..1. A batch that collected nothing may carry empty keywords, so the extra checks are conditional on `pages_collected > 0`. The prose version of the contract is [`docs/agents.md`](agents.md); the Go struct is what the handler decodes into, and that is the one to validate against |

Two more properties worth pinning because they are cheap and the code guarantees them: the delay floor (`DelayMS` below 500 is raised to 500, and the fake's clock records the gap), and the clamp signal (`Clamped == true` when the request asked above a ceiling, so the model is told the walk was reduced rather than silently shrunk).

Run it under the race detector, since the robots cache is shared:

```bash
cd backend
go test ./pkg/crawl/ -race -count=1 -v
```

### The one-command campaign test

`scripts/dev/e2e-crawl.sh` runs a whole campaign against a real target and asserts the database afterwards. It brings up an isolated compose project (`crawlagi-crawl-e2e`): `pgvector`, `scraper`, the app image `liruilong/crawlagi:latest`, the deterministic mock LLM from `frontend/e2e/mock-llm/` with `MOCK_LLM_SCENARIO=crawl`, and two local targets — DVWA and OWASP Juice Shop. It logs in, creates a flow, polls it to terminal, then reads `toolcalls` back from postgres and requires: a `crawl` toolcall exists whose result has `fetched >= 1` and a page on the target host; a `collect_result` toolcall carries a non-empty `keywords` array; the reporter wrote a `report_result`; and the flow is `finished`.

```bash
bash scripts/dev/e2e-crawl.sh          # add KEEP=1 to leave the stack up for inspection
```

It is the only test that exercises L0 through L3 at once, and it needs no API key: the mock LLM is an OpenAI-compatible server the backend reaches through the `custom` provider. DVWA ships `Disallow: /` in `robots.txt`, so the transcript passes `ignore_robots: true` explicitly — which is also the proof that the override is recorded in the stored result (`budget.respect_robots: false`) rather than silently applied.

## 5. The evaluation suite

`scripts/dev/e2e-crawl.sh` answers "does a campaign still run"; `eval/run.sh` answers "is the collection any good, and did this change make it worse". The suite is a named case list with thresholds, not a script per bug:

```bash
bash eval/run.sh              # deterministic (mock LLM); exit non-zero on any regression
KEEP=1 bash eval/run.sh       # leave the stack up
LLM_SERVER_URL=... LLM_SERVER_KEY=... LLM_SERVER_MODEL=... bash eval/run.sh   # score a real model
```

| Case | Target | What it pins down |
|---|---|---|
| `juice-crawl` | `http://juice:3000` | a walk that yields pages, keywords and a report, with a `crawl` toolcall |
| `dvwa-robots` | `http://dvwa/` | `robots.txt` is `Disallow: /`, so the correct outcome is **zero** pages and a `robots` skip — the guardrail, not the harvest |
| `fixture-discovery` | `http://fixture/` | link discovery on a static six-page site, and a known term reaching `keywords` |

The thresholds live in `eval/cases.json`; results land in `eval/results.json` and `eval/results.md`. A threshold is only added when a real regression motivated it, and a case that cannot pass because of a product defect is marked `expected_failure` with a reason rather than relaxed — a lowered threshold hides exactly the thing the suite exists to catch.

`backend/cmd/crawlprobe` isolates the prompt: it renders the shipped `crawler.tmpl` (or a `-prompt` variant such as the files under `eval/prompts/`), offers the crawler's tools behind the same first-turn gate, runs `crawl` against `-target` for real, and scores the run. It exits `0` when a successful crawl is followed by `collect_result`, `2` when `crawl` ran but the run did not finish, `3` when the model never called `crawl`, and `1` on an infrastructure error. Use it to A/B a prompt change without a planner, a database or another agent in the loop.

## 6. What to prove, per layer

The four layers are defined in [`architecture.md`](architecture.md). Each fails differently, so each needs a different test shape.

| Layer | What to prove | Where the behaviour lives | Command |
|---|---|---|---|
| **L1 — budget clamps** | A request above a ceiling is clamped, not honoured: `max_pages` 10 000 → 200, `max_depth` 99 → 5, `delay_ms` 10 → 500; the response reports `clamped: true`; the walk stops at the ceiling instead of the ceiling being advisory | [`budget.go:28`](../backend/pkg/crawl/budget.go) (`Normalize`), [`crawl.go:107`](../backend/pkg/crawl/crawl.go) (`Run`) | `go test ./pkg/crawl/ -run 'TestCrawl_(Budget|Run)' -race -count=1` |
| **L2 — restart recovery replays a subtask** | A subtask left `running` when the process died is reset to `created` on load and executed **again from the beginning** — not resumed mid-tool-call; its message chain is still readable, so the replay has the context the previous attempt accumulated | [`subtask.go:95`](../backend/pkg/controller/subtask.go) (`LoadSubtaskWorker`), [`flows.go:253`](../backend/pkg/controller/flows.go) (`LoadFlows`) | `go test ./pkg/controller/ -race` with a fake that records the status transition; the SQL side in the postgres tier |
| **L3 — barrier schema validation** | The specialist can only end by calling its barrier tool, and the tool's parameter schema is generated from the Go structs, so the fields the model must fill — and their bounds — are declared in one place. A payload of the wrong shape comes back to the model as an error to fix instead of reaching the caller | [`registry.go:395`](../backend/pkg/tools/registry.go) (`reflector.Reflect(&CollectResult{})`), [`performers.go:654`](../backend/pkg/providers/performers.go) (decode), [`tools.go:1369`](../backend/pkg/tools/tools.go) (`barriers` map — `collect_result` is the crawler's only exit) | `go test ./pkg/tools/ ./pkg/providers/ -race` |

Two notes on L3, because it is easy to over-claim. There is no separate JSON-Schema validation pass on the barrier path: enforcement is (a) the schema the model is handed, (b) `json.Unmarshal` into the struct, which rejects a type mismatch but silently leaves an absent field at its zero value, and (c) for some barriers — `Done`, `TaskResult`, `SubtaskPatch` and `CollectResult` — an explicit `Validate()` that the handler calls ([`args.go:429`](../backend/pkg/tools/args.go)). `CollectResult.Validate()` rejects a blank `result`, `message` or `summary`, and, once `pages_collected` is above zero, a blank `url`, an empty `keywords` list, an empty `hot_signals[].term` or a `weight` outside 0..1; a zero-page batch may carry empty keywords. A test that wants to prove rejection can assert that method directly, or send a payload that cannot decode (a string where the schema says array, or malformed JSON).

And L2 is per **subtask**, not per tool call. A recovered campaign re-fetches the page the interrupted subtask was reading; it does not resume at the seventeenth tool call. A test that asserts "resumed mid-call" is testing something the design does not promise.
