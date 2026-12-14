# Security and threat model

CrawlAGI fetches untrusted web pages and puts their text in front of a language model that can call tools. That combination is the whole threat model: the pages are attacker-controlled input, and the model is an agent with a keyboard. This document states the assets, the trust boundaries, what the product actually enforces and what it does not claim. Every claim is tied to a file; where this document and the code disagree, the code wins.

The scope is one self-hosted instance as shipped in [`docker-compose.yml`](docker-compose.yml). The optional observability, Langfuse and Graphiti overlays add their own services and secrets and are out of scope here.

## Assets

| Asset | Where it lives | Why it matters |
|---|---|---|
| Operator accounts, sessions, API tokens | PostgreSQL `users` table; cookie store key and JWT key derived from `COOKIE_SIGNING_SALT` (`backend/pkg/config/tenant.go`, `backend/pkg/server/router.go`) | A stolen session reaches the whole API, which can create campaigns and read every result |
| The database (pgvector) | Volume `crawlagi-postgres-data` (`docker-compose.yml`) | Flows, tasks, subtasks, message chains, tool calls, knowledge embeddings, users, prompts |
| LLM provider and search credentials | Environment only; declared in `backend/pkg/config/config.go` and `.env.example` | A leaked key spends the operator's money and can be used against the provider |
| The sandbox container and its per-flow volume | Created per campaign from `crawlagi/toolbox` (`backend/pkg/docker/`, `docker/sandbox/Dockerfile`) | Runs every agent shell command; a breakout reaches the Docker host |
| The Docker host and socket | mounted at `/var/run/docker.sock` (`docker-compose.yml`) | The application creates and removes sandbox containers through it |
| The collected data and the report | PostgreSQL plus `DATA_DIR` | The report is the product's output; its integrity is the point |

## Trust boundaries

The boundaries that matter, in order from the network inward:

- **Page content is untrusted input to a model.** `crawl` returns page markdown into the agent's chain, capped at 6000 bytes per page (`backend/pkg/tools/crawl.go`). Nothing sanitises or classifies that text before the model reads it; there is no prompt-injection detector anywhere in the tree.
- **The model is semi-trusted.** It chooses the next tool call. L1 exists to constrain that choice: the layer model in [`docs/architecture.md`](docs/architecture.md) puts judgement in L0/L3 and enforcement in L1. The model can be wrong or manipulated within its tool set (see below).
- **The scraper is a separate container.** The application talks to it over HTTP with Basic Auth and with TLS verification disabled (`backend/pkg/crawl/fetcher.go`, `backend/pkg/tools/browser.go`). Traffic is authenticated by the shared credential, not by the scraper's certificate.
- **The sandbox is separated from the host** by a container and by the capability set in `backend/pkg/docker/worker_spec.go`, unless `DOCKER_INSIDE=true` (`backend/pkg/config/config.go`).
- **The web client is untrusted relative to the server.** Authentication and authorisation are enforced in `backend/pkg/server/router.go` and `backend/pkg/server/auth/`.

## Prompt injection

An injected page can try to make the model do something other than collect. The product's answer is structural: it constrains what any tool call can achieve, rather than trying to detect the injection.

What is enforced in code:

- **The budget cannot be raised by a page.** Depth, page count and delay are clamped in `backend/pkg/crawl/budget.go` and `backend/pkg/crawl/crawl.go` (`normalizeRequest`); a request above a ceiling comes back with `clamped: true`. The model cannot ask for more than the ceiling and cannot make the engine ignore the per-host delay floor.
- **`robots.txt` is refused, not requested.** A disallowed path is skipped with `skipped_reason: "robots"` (`backend/pkg/crawl/crawl.go`, `backend/pkg/crawl/robots.go`).
- **Redirect scope is checked.** After a fetch, the engine probes the redirect chain and compares the landing registrable domain with the seed's; an off-site landing is reported `off-host` with its body discarded and its links not queued (`backend/pkg/crawl/crawl.go`, `applyRedirect`).
- **The phase gate.** Until the crawler's first successful `crawl`, `Tools()` offers only `crawl`, and `Execute` answers every other call, `collect_result` included, with `GateClosedMessage` and a nil error (`backend/pkg/tools/executor.go`, `backend/pkg/tools/tools.go`). A run cannot end before it has read a page.
- **The exit is a validated schema.** A specialist ends by calling its barrier tool; `CollectResult.Validate()` rejects a blank `result`, `message` or `summary`, and once `pages_collected > 0` a blank `url`, empty `keywords`, a blank `hot_signals[].term` or a weight outside 0..1 (`backend/pkg/tools/args.go`).
- **The crawler's terminal is not a fetch channel.** The wrapper in `backend/pkg/tools/crawl_guard.go` refuses `curl`, `wget`, `httpie`, `aria2c`, `lynx`, `w3m`, `links`, fetch-style `nc`/`socat`, `openssl s_client`, `/dev/tcp` redirects, an SCM clone from a non-code host, and HTTP one-liners in `python`/`perl`/`php`/`ruby`/`node`.
- **`browser` is not offered to the crawler.** The crawler's tool list in `GetCrawlerExecutor` does not contain `browser`; a single URL is a `crawl` call (`backend/pkg/tools/tools.go`, [`docs/tools.md`](docs/tools.md)).
- **Results are bounded before they reach the model.** Tool results above 16 KB are summarised or truncated (`backend/pkg/tools/executor.go`, `DefaultResultSizeLimit`, `truncateResult`), so one hostile page cannot fill the context.

What the product does **not** claim:

- **No injection detection.** A page can still manipulate the model within its tool set: pick different in-scope paths, spend the page budget on one section, write a misleading report, call `web_search`, or misuse any tool the role holds. The mitigation is that the reachable effects are bounded, not that the model is trusted.
- **The terminal guard is a classifier, not a jail.** `backend/pkg/tools/crawl_guard.go` documents its own blind spots: an alias produced by `eval` or command substitution, a shell function that only forwards its arguments, an interpreter script read from a file instead of `-c`/`-e`/`-r`, and encoded or split payloads are out of reach.
- **The guard covers the crawler's own `terminal` only.** The crawler's toolset also includes agent delegation (`coder`, `search`, `maintenance`, `memorist`, `advice`) and `web_search` (`backend/pkg/tools/tools.go`, `GetCrawlerExecutor`). The `coder` role keeps its full terminal, and the `searcher` is offered `browser` (`backend/pkg/tools/tools.go`, `GetSearcherExecutor`). So "one page-reading channel" is a rule for the crawler's direct calls, not a network egress control.
- **No separate JSON-Schema validation pass.** Barrier enforcement is the schema the model is handed, `json.Unmarshal` into the struct (which rejects a wrong type but leaves an absent field at its zero value), and the explicit `Validate()` on some barriers ([`docs/testing.md`](docs/testing.md), "What to prove, per layer").
- **No content provenance.** The model cannot tell a page's instructions from the operator's; the campaign log and the report are the operator's only review point.

## SSRF and scope

- **Targets are operator-chosen.** A campaign is created with a goal and a target list (`createFlow` / `POST /api/v1/flows`, [`docs/architecture.md`](docs/architecture.md)); the model proposes seeds, but the operator defines what a campaign is about. The platform does not try to stop an operator from naming an internal host.
- **`same_host` bounds accidental escape.** Discovery stays on the seed's registrable domain (`SameSite` in `backend/pkg/crawl/url.go`, `sameHost` in `backend/pkg/crawl/crawl.go`), so `www.` and `blog.` count as one target and a sibling domain does not.
- **The redirect probe bounds a second kind of escape.** A `?to=` redirect that lands off-site is recorded `off-host`, its body is discarded and its links are not queued (`backend/pkg/crawl/crawl.go`, `applyRedirect`).
- **Private targets are deliberately fetchable.** `resolveUrl` selects `SCRAPER_PRIVATE_URL` for a private or loopback host and the public scraper otherwise (`backend/pkg/tools/browser.go`), so the product will fetch internal addresses when the operator asks it to.
- **There is no host allow-list and no private-range block.** An operator who deliberately targets internal hosts must confine egress at the network layer and must treat the model as able to choose any in-scope path. The `scraper` container is the one that needs that reachability ([`docs/deployment.md`](docs/deployment.md)).

## The sandbox

Every campaign owns one container built from `crawlagi/toolbox` ([`docs/architecture.md`](docs/architecture.md), `docker/sandbox/Dockerfile`). Its security posture:

- **Non-root.** The image ends with `USER crawler`; uid 1000, home `/home/crawler`, workdir `/workspace` (`docker/sandbox/Dockerfile`). `scripts/build-sandbox.sh` smoke-tests `id -u` = 1000.
- **No Docker socket by default.** `applyWorkerDockerAccess` returns immediately unless `DOCKER_INSIDE` is on (`backend/pkg/docker/client.go`), and `DOCKER_INSIDE` defaults to `false` (`backend/pkg/config/config.go`, `.env.example`). When it is enabled the host socket is mounted into every sandbox, and a prompt injection that reaches a shell can reach the host Docker API (the warning is at `.env.example` and [`docs/deployment.md`](docs/deployment.md), section 5).
- **No Chromium.** The image is a fetch-and-parse floor with no browser (`docker/sandbox/Dockerfile`); rendering is the scraper service's job, and `browser` is a client of that service ([`docs/tools.md`](docs/tools.md)).
- **Capabilities are dropped then allow-listed.** `CapDrop: ALL` followed by a fixed list that includes `SYS_PTRACE` but never `SYS_ADMIN`, `SYS_MODULE`, `SYS_RAWIO` or `SYS_BOOT`; `NET_ADMIN` is added only when `DOCKER_NET_ADMIN=true` (`backend/pkg/docker/worker_spec.go`), whose default is `false` (`backend/pkg/config/config.go`). No `--privileged`, no `no-new-privileges` (evaluated and deliberately omitted, see the comment in `backend/pkg/docker/client.go`).
- **Bounded process count, unbounded CPU and memory.** `PidsLimit` is 2048 (`backend/pkg/docker/client.go`); the code sets no CPU or memory limit on a sandbox.
- **Network reachability, stated accurately.** The sandbox joins `DOCKER_NETWORK` (default `crawlagi-network`, `backend/pkg/config/config.go`, `docker-compose.yml`), so it can reach sibling compose services and, subject to the host's egress policy, the internet. The `crawl` engine does not fetch from the sandbox: it calls the scraper over HTTP (`backend/pkg/tools/crawl.go`, `backend/pkg/crawl/fetcher.go`). The sandbox's own network is for parsing and for the `coder` role. With `DOCKER_NETWORK=host` it shares the host network stack (`backend/pkg/docker/client.go`).
- **Two host ports per campaign.** Ports are published from the `DOCKER_PORTS_BASE` window on `DOCKER_PUBLIC_IP`, which defaults to `0.0.0.0` (`backend/pkg/docker/client.go`, [`docs/deployment.md`](docs/deployment.md)). They are not loopback-only; the sandbox row in the port table is the one to firewall.

## Secrets

**Masked by `GetSecretPatterns`.** `backend/pkg/config/config.go` builds an anonymizer pattern for each non-empty value of: `DATABASE_URL` (as "Database URL"), `LICENSE_KEY`, `COOKIE_SIGNING_SALT`, `OPEN_AI_KEY`, `ANTHROPIC_API_KEY`, `ANTHROPIC_IDENTITY_TOKEN`, `EMBEDDING_KEY`, `LLM_SERVER_KEY`, `OLLAMA_SERVER_API_KEY`, `GEMINI_API_KEY`, `BEDROCK_BEARER_TOKEN`, `BEDROCK_ACCESS_KEY_ID`, `BEDROCK_SECRET_ACCESS_KEY`, `BEDROCK_SESSION_TOKEN`, `DEEPSEEK_API_KEY`, `GLM_API_KEY`, `KIMI_API_KEY`, `QWEN_API_KEY`, `MINIMAX_API_KEY`, `MISTRAL_API_KEY`, `XAI_API_KEY`, `GOOGLE_API_KEY`, `GOOGLE_CX_KEY`, `OAUTH_GOOGLE_CLIENT_ID`, `OAUTH_GOOGLE_CLIENT_SECRET`, `OAUTH_GITHUB_CLIENT_ID`, `OAUTH_GITHUB_CLIENT_SECRET`, `TRAVERSAAL_API_KEY`, `TAVILY_API_KEY`, `FIRECRAWL_API_KEY`, `PERPLEXITY_API_KEY`, `PROXY_URL`, `LANGFUSE_PUBLIC_KEY`, `LANGFUSE_SECRET_KEY`.

Those patterns feed the anonymizer replacer used to redact text before it is written to pgvector memory and embedded, and in the `anonymizeText` mutation and several tool argument fields (`backend/pkg/tools/executor.go`, `backend/pkg/tools/code.go`, `backend/pkg/tools/search.go`, `backend/pkg/tools/guide.go`, `backend/pkg/tools/memory.go`, `backend/pkg/server/router.go`). It is not a blanket redaction of every log line.

**Not covered by `GetSecretPatterns`.** Notably `SCRAPER_PRIVATE_URL` (which embeds the scraper's Basic Auth username and password), `LOCAL_SCRAPER_PASSWORD`, the standalone `CRAWLAGI_POSTGRES_PASSWORD` environment value (only the assembled `DATABASE_URL` is masked), `NEO4J_PASSWORD` and `GRAPHITI_LITELLM_API_KEY`. Treat those as plaintext in any place the replacer is not applied.

**Sessions and API tokens.** The effective auth salt is `COOKIE_SIGNING_SALT` when `TENANT_ID` is empty, and `COOKIE_SIGNING_SALT + "|tenant|" + TENANT_ID` otherwise (`backend/pkg/config/tenant.go`, `AuthSalt`). It seeds the cookie store key (`backend/pkg/server/router.go`, `cookie.NewStore`) and the token JWT key (`tokenService` in the same file). The session cookie is renamed per tenant so two instances on one host do not overwrite each other (`ScopedName` in `backend/pkg/config/tenant.go`).

**Consequence of rotating the salt.** Changing `COOKIE_SIGNING_SALT` (or changing `TENANT_ID`) invalidates every existing session and every API token; every client must sign in again. It is not data loss, but it is an outage for every integration, which is why `COOKIE_SIGNING_SALT` belongs in the backup ([`docs/deployment.md`](docs/deployment.md)).

## Reporting a vulnerability

> **Contact: REPLACE WITH THE OPERATOR'S REAL SECURITY ADDRESS.** This fork ships without a security contact. The address must be set by the operator who deploys it before this document is published; do not rely on an upstream issue tracker as a private channel.

When reporting, include the version (the startup log prints the binary version), the affected endpoint or tool, and a reproduction that does not require a live third-party site. Do not include real provider keys; the operator will rotate them if a key is suspected.
