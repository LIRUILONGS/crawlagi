# Deployment

This is the operator's document: taking a checkout or a published image to a running CrawlAGI instance, and keeping it running. Design rationale is in [`architecture.md`](architecture.md); a development environment is in [`CLAUDE.md`](../CLAUDE.md) and [`README.md`](../README.md).

CrawlAGI is one `crawlagi` application container, one `pgvector` database, one `scraper` (the headless browser every page fetch goes through), and a sandbox container per campaign created on demand from the collection toolbox image. The optional overlays add monitoring, LLM analytics and a knowledge graph; none of them is required for a campaign to run.

## 1. Prerequisites

| Requirement | Why |
|---|---|
| Docker Engine with Compose v2 | The stock stack is [`docker-compose.yml`](../docker-compose.yml); every command below is `docker compose` |
| 2 vCPU, 4 GB RAM, 20 GB free disk | The published system requirements for the stack |
| Outbound HTTPS to your LLM provider | Every agent call is an LLM call; without one provider key nothing runs |
| Outbound HTTPS/HTTP to the sites you crawl | The `scraper` container fetches them, not your browser |
| Registry access for `liruilong/crawlagi`, `vxcontrol/pgvector`, `vxcontrol/scraper`, `quay.io/...postgres-exporter` | Pulled by the stock stack. A Docker Hub mirror covers `vxcontrol/*`, not the `quay.io` exporter |
| Read/write access to `/var/run/docker.sock` | The application creates and removes sandbox containers through it |

Disk is the requirement people underestimate. Beyond the images, `DATA_DIR` holds one directory per campaign (`flow-<id>-data/`) and one PNG per screenshot under `screenshots/flow-<id>/`; the toolbox image adds roughly 1 GB of its own, and the installer budgets 10 GB for the worker images alone. Size the volume for the number of pages you expect to keep, not for a fresh install.

Outbound network matters twice and in different directions. The `crawlagi` container needs HTTPS to the LLM provider, the embedding endpoint, and whichever search engines you enabled. The `scraper` container needs to reach the target sites; it is a separate container on the `crawlagi-network` bridge and does not inherit `PROXY_URL`. Restrict egress at the network layer if that distinction matters to you.

## 2. Zero to running

### Create `.env`

```bash
cd /path/to/crawlagi
cp .env.example .env
```

`.env.example` is the complete list of supported variables, one per line with a comment. Compose reads `.env` from the directory you run `docker compose` in.

### Set the minimum

Three things must be right before the first start: the database credentials, one LLM provider key, and the scraper URL.

```bash
# Database — must match the pgvector service credentials
CRAWLAGI_POSTGRES_USER=postgres
CRAWLAGI_POSTGRES_PASSWORD=change-me
CRAWLAGI_POSTGRES_DB=crawlagidb

# One LLM provider (any one of OPEN_AI_KEY, ANTHROPIC_API_KEY, GEMINI_API_KEY,
# BEDROCK_*, DEEPSEEK_API_KEY, …); see .env.example
OPEN_AI_KEY=sk-...

# Scraper — the credentials must match LOCAL_SCRAPER_USERNAME / LOCAL_SCRAPER_PASSWORD
SCRAPER_PRIVATE_URL=https://someuser:somepass@scraper/
LOCAL_SCRAPER_USERNAME=someuser
LOCAL_SCRAPER_PASSWORD=somepass

# Security
COOKIE_SIGNING_SALT=some-long-random-value
```

`DATABASE_URL` is composed for you in the compose file from `CRAWLAGI_POSTGRES_*` ([`docker-compose.yml:167`](../docker-compose.yml)), so do not set it separately unless you point at an external PostgreSQL.

`SCRAPER_PRIVATE_URL` is what the application calls for a target that resolves to a private or single-label host; `SCRAPER_PUBLIC_URL` is used for public targets and may be left empty ([`crawl.go:78`](../backend/pkg/tools/crawl.go)). Inside the compose network the scraper answers HTTPS on port 443 with Basic Auth, which is why the URL has no port and carries the credentials.

`LLM_SERVER_URL` plus `LLM_SERVER_KEY` point every agent at any OpenAI-compatible gateway, with `LLM_SERVER_MODEL` as its default model. `LLM_SERVER_URLS`, `LLM_SERVER_KEYS` and `LLM_SERVER_MODELS` list several gateways in priority order — position *i* of each list belongs to position *i* of the others — and the client fails over to the next gateway on a 429 or a timeout instead of failing the task. Vendor keys (Anthropic, Gemini, Bedrock, DeepSeek, GLM, Kimi, Qwen, MiniMax, Mistral, xAI, Ollama) are documented in [`.env.example`](../.env.example) and [`docs/providers.md`](providers.md); the clients for those keys follow the `<NAME>_API_KEY` / `<NAME>_SERVER_URL` / `<NAME>_PROVIDER` pattern.

### Provider configuration mounts

The stock compose file bind-mounts three provider configuration files from `examples/configs/` in the repository ([`docker-compose.yml:232`](../docker-compose.yml)):

```yaml
${CRAWLAGI_LLM_SERVER_CONFIG_PATH:-./examples/configs/custom-openai.provider.yml}
${CRAWLAGI_OLLAMA_SERVER_CONFIG_PATH:-./examples/configs/ollama-llama318b.provider.yml}
${CRAWLAGI_BEDROCK_CONFIG_PATH:-./examples/configs/bedrock.provider.yml}
```

The files ship with the checkout, so a fresh clone needs no copy step. Set a variable only to mount a different file; Docker creates a missing mount source as a **directory**, and the container then reads a directory where it expects a YAML file.

### Start

```bash
docker compose up -d
docker compose ps
docker compose logs -f crawlagi
```

`crawlagi` waits for `pgvector` to report healthy before it starts ([`docker-compose.yml:36`](../docker-compose.yml)), then runs the embedded goose migrations. A migration failure aborts the boot instead of serving a half-migrated schema ([`main.go:193`](../backend/cmd/crawlagi/main.go)).

### First login

Browse to <https://localhost:8443>. The interface is served over HTTPS by default (`SERVER_USE_SSL=true`), and the port is bound to `127.0.0.1` unless you change `CRAWLAGI_LISTEN_IP`.

The default local administrator is created by the initial migration:

| Field | Value |
|---|---|
| Email | `admin@crawlagi.com` (the login form also accepts the short name `admin`) |
| Password | `admin` |
| Forced change | `password_change_required = true`, so the UI demands a new password on first sign-in |

Change it immediately. There is no self-service sign-up from the login page; further users are created by an administrator through the Users REST API. If the password is lost, the installer's maintenance menu can reset the default account — the reset helper lives in [`pg.go:148`](../backend/cmd/installer/processor/pg.go).

### The HTTPS certificate

There is no ACME/Let's Encrypt integration and no certificate script. Certificates are generated by the container entrypoint on first boot ([`entrypoint.sh`](../scripts/entrypoint.sh)) and reused afterwards:

- If `/opt/crawlagi/ssl/server.key` and `/opt/crawlagi/ssl/server.crt` both exist, nothing happens.
- Otherwise, when `SERVER_USE_SSL=true`, the entrypoint generates a 4096-bit RSA key and a self-signed server certificate valid for 730 days, with `CN=localhost` and `subjectAltName=DNS:crawlagi.local`, signs it with a freshly generated 3650-day CA, appends the CA certificate to the server certificate so the file is a complete chain, then deletes the CA private key.
- The files land in the `crawlagi-ssl` volume, mounted at `/opt/crawlagi/ssl` ([`docker-compose.yml:232`](../docker-compose.yml)).

Two consequences follow. The certificate is self-signed, so a browser warns until you trust the `crawlagi-ssl` CA — and because the only SAN is `crawlagi.local`, a browser pointed at `https://localhost:8443` still reports a name mismatch, since modern browsers ignore `CN`. Add `127.0.0.1 crawlagi.local` to your hosts file and use `https://crawlagi.local:8443`, or supply a real pair: mount it into `/opt/crawlagi/ssl` and set `SERVER_SSL_CRT` / `SERVER_SSL_KEY` to those paths (the entrypoint leaves existing files alone).

For a deployment behind a real hostname, terminate TLS at a reverse proxy in front of `8443` and set `PUBLIC_URL` and `CORS_ORIGINS` to the external URL, plus `TRUSTED_PROXIES` to the proxy's CIDR so `X-Forwarded-For` is believed.

## 3. Ports and exposure

Every published port binds to `127.0.0.1` by default. Widen a specific one by setting its `*_LISTEN_IP` when you actually need external access.

| Service | Variable(s) | Default host binding | Container port |
|---|---|---|---|
| `crawlagi` (UI + API) | `CRAWLAGI_LISTEN_IP`, `CRAWLAGI_LISTEN_PORT` | `127.0.0.1:8443` | 8443 |
| `pgvector` | `PGVECTOR_LISTEN_IP`, `PGVECTOR_LISTEN_PORT` | `127.0.0.1:5432` | 5432 |
| `pgexporter` | `POSTGRES_EXPORTER_LISTEN_IP`, `POSTGRES_EXPORTER_LISTEN_PORT` | `127.0.0.1:9187` | 9187 |
| `scraper` | `SCRAPER_LISTEN_IP`, `SCRAPER_LISTEN_PORT` | `127.0.0.1:9443` | 443 |
| Campaign sandboxes | `DOCKER_PORTS_BASE`, `DOCKER_PUBLIC_IP` | `0.0.0.0:<base>…<base>+1999` | 2 ports per campaign |
| `grafana` (overlay) | `GRAFANA_LISTEN_IP`, `GRAFANA_LISTEN_PORT` | `127.0.0.1:3000` | 3000 |
| `otel` (overlay) | `OTEL_GRPC_LISTEN_*`, `OTEL_HTTP_LISTEN_*` | `127.0.0.1:8148`, `127.0.0.1:4318` | 8148, 4318 |
| `jaeger` (overlay) | — | not published | 16686, 14250, … |
| `langfuse` (overlay) | `LANGFUSE_LISTEN_IP`, `LANGFUSE_LISTEN_PORT` | `127.0.0.1:4000` | 3000 |
| `neo4j` (graph overlay) | — | `127.0.0.1:7474`, `127.0.0.1:7687` | 7474, 7687 |
| `graphiti` (graph overlay) | — | `127.0.0.1:8000` | 8000 |

The sandbox row is the one that surprises people. Each campaign container publishes **two** host ports, computed deterministically from its flow id inside a 2000-port window that starts at `DOCKER_PORTS_BASE` ([`docker.md:68`](../backend/docs/docker.md)):

```
delta = (flowID * 2 + i) % 2000      i in {0, 1}
port  = DOCKER_PORTS_BASE + delta
```

Deterministic means the same campaign gets the same ports across a restart, which keeps an out-of-band listener stable. The window exists because flow ids restart at `1` in every instance: two instances sharing one Docker host would otherwise claim identical host ports for their respective flow `1`. Give each instance a disjoint window — `28000`, `30000`, … — with `[base, base+2000)` reserved per instance.

Two warnings that belong in a deployment review:

- Sandboxes are **not** bound to localhost. They bind on `DOCKER_PUBLIC_IP`, `0.0.0.0` by default, and Docker routes around `ufw` rules and through the `firewalld` `docker` zone. Restrict the range in the firewall, or in the `DOCKER-USER` chain on Docker's default iptables backend.
- With `DOCKER_NETWORK=host` the sandbox shares the host's network stack, so anything it listens on is exposed with no port mapping at all.

## 4. The sandbox image

Every campaign gets one container; all agent shell work happens inside it ([`architecture.md:50`](architecture.md)). The image is not in the stock compose stack — it is pulled or built separately on the worker, and the default reference is `crawlagi/toolbox:latest`.

### Build it

```bash
bash scripts/build-sandbox.sh
```

The script builds [`docker/sandbox/Dockerfile`](../docker/sandbox/Dockerfile) into `crawlagi/toolbox:latest`, warns when the result exceeds the ~900 MiB budget, runs a smoke test in a throwaway container (identity `uid 1000` as `crawler`, writable `/workspace` and `$HOME`, Python 3.12 with the pinned package set, `curl`/`wget`/`jq`/`git`/`rg`/`sqlite3`/`tidy`/`xmllint`, Node, the CA bundle, an end-to-end `trafilatura` extraction), and finally checks that the default `CMD` keeps a detached container alive. It exits non-zero on any failure, so it is safe to use in CI.

Build elsewhere by naming the tag:

```bash
SANDBOX_IMAGE=registry.example.com/crawlagi/toolbox:2026.1 bash scripts/build-sandbox.sh
docker push registry.example.com/crawlagi/toolbox:2026.1
```

### Point the application at it

The relevant settings are read from the environment ([`config.go:46`](../backend/pkg/config/config.go)):

| Variable | Default | Role |
|---|---|---|
| `DOCKER_DEFAULT_IMAGE_FOR_PENTEST` | `crawlagi/toolbox:latest` | The collection toolbox. This is the image a campaign normally runs in |
| `DOCKER_DEFAULT_IMAGE_FOR_TEST` | `crawlagi/toolbox:latest` | The image the startup sandbox check pulls to prove an agent could |
| `DOCKER_DEFAULT_IMAGE` | `debian:latest` | Fallback when the requested image cannot be pulled |
| `DOCKER_IMAGE_SELECTION_MODE` | `llm` | `llm` lets the model choose; `fixed` always uses `DOCKER_DEFAULT_IMAGE_FOR_PENTEST` and skips the model call |
| `DOCKER_ALLOWED_IMAGES` | empty | Comma-separated allow-list; an answer outside it is discarded and the pentest image is used |

Building the image locally under the default tag is what makes the default configuration work. If you publish it under a registry path, set `DOCKER_DEFAULT_IMAGE_FOR_PENTEST` (and `DOCKER_DEFAULT_IMAGE_FOR_TEST` if the startup check is on) to the same reference in `.env`, and add it to `DOCKER_ALLOWED_IMAGES` if you have an allow-list — otherwise the model's answer is discarded and the unmodified default is used instead.

### What happens when the image is missing

The pull is attempted every time a sandbox is created ([`client.go:334`](../backend/pkg/docker/client.go)):

1. `docker pull <requested image>` runs; a success means the campaign starts in the toolbox.
2. A failure is logged as `failed to pull image '<image>' and using default image`, and the application substitutes `DOCKER_DEFAULT_IMAGE` (`debian:latest`) and pulls that instead. The campaign starts — but in a bare Debian with no Python, no `jq`, no `trafilatura`, so the coder and installer agents will spend the campaign installing what the toolbox already had.
3. If the fallback pull also fails, the sandbox is recorded as failed and the error surfaces as `failed to pull default image '<image>': …`; no work can start.

A missing toolbox image therefore degrades silently to a much weaker sandbox rather than failing loudly. If the log shows the fallback line, the toolbox is not on the worker node.

## 5. Multiple instances, the Docker socket, and `DOCKER_INSIDE`

### `TENANT_ID`

`TENANT_ID` namespaces every externally visible artifact an instance creates, so several installations can share one PostgreSQL server, one worker node, one Neo4j/Graphiti and one Langfuse ([`config.go:39`](../backend/pkg/config/config.go), [`tenant.go`](../backend/pkg/config/tenant.go)).

| Area | Effect of setting `TENANT_ID` |
|---|---|
| PostgreSQL | A schema named after the tenant is created on boot; `search_path` becomes `<tenant>,<DATABASE_EXTENSIONS_SCHEMA>`; the DSN is rewritten once so sqlc, GORM, goose and the pgvector pool all follow |
| Sandboxes | Container names become `<tenant>-crawlagi-terminal-<flow>`, and both the container and its per-flow volume carry the `crawlagi.tenant` label |
| Knowledge graph | Graphiti/Neo4j group ids become `<tenant>-flow-<id>` |
| Auth | Cookie and JWT keys are derived from `COOKIE_SIGNING_SALT` **plus** the tenant, and the session cookie is renamed, so a session minted by one instance is rejected by another |
| Telemetry | OTel resources carry `tenant_id`; Langfuse traces carry a `tenant:<id>` tag |

Validation is strict: `^[a-z][a-z0-9_]{0,31}$`, and an invalid value aborts startup rather than being normalised, because collapsing two tenants onto one namespace is the collision tenancy exists to prevent ([`tenant.go:28`](../backend/pkg/config/tenant.go)).

`TENANT_ID` does **not** namespace host-level resources. Give each instance its own `DATA_DIR` (sharing one overwrites flow data), its own `DOCKER_PORTS_BASE`, its own `CRAWLAGI_LISTEN_PORT` / `PGVECTOR_LISTEN_PORT` / `SCRAPER_LISTEN_PORT`, and its own `INSTALLATION_ID`. The values in effect are printed in the startup log under `Instance identity`, which is the fastest way to confirm two instances are not sharing something they should not.

Retrofitting a tenant onto an existing single-instance deployment points it at a **new, empty schema**; the data in `public` is not migrated. Leave `TENANT_ID` empty when upgrading an existing install.

### Docker socket permissions

The application creates sandbox containers through the host socket, so it needs it mounted and writable. The stock compose file does both and runs the container as root ([`docker-compose.yml:231`](../docker-compose.yml), [`docker-compose.yml:236`](../docker-compose.yml)).

The image also prepares for the non-root case: it creates a `docker` group with GID 998 and adds the `crawlagi` user to it ([`Dockerfile:143`](../Dockerfile)), and compose passes `DOCKER_GID=998`. That value is hardcoded in the compose file, not templated from `.env`, so it only matches a host whose `docker` group really is 998. If it is not, the container can see the socket but not connect, and the symptom is `permission denied while trying to connect to the Docker daemon socket`. Either keep `user: root:root`, or edit the compose file's `DOCKER_GID` to your host's `stat -c '%g' /var/run/docker.sock`.

If you reach Docker over TCP with TLS instead of a socket, the `user: root:root` line and the socket mount can both go, and the container can run as the unprivileged `crawlagi` user.

### `DOCKER_INSIDE` — read this before enabling it

`DOCKER_INSIDE` is a separate question from the socket above. It controls whether **the sandbox** gets Docker access, not whether CrawlAGI does.

> **Security note.** `DOCKER_INSIDE=true` mounted the host socket into every sandbox, which grants any process inside it unrestricted access to the Docker API. A prompt injection that reaches an agent's terminal can then escape the sandbox and reach the host. `.env.example` states this at the variable and links a least-privilege socket proxy as the mitigation ([`.env.example:355`](../.env.example)). Only enable it when campaigns genuinely need Docker, and never against the raw host socket if you can avoid it.

The safer arrangement is a dedicated daemon endpoint: set `DOCKER_INSIDE=true` with `DOCKER_INSIDE_HOST` (plus `DOCKER_INSIDE_TLS_VERIFY` / `DOCKER_INSIDE_CERT_PATH`) and leave `DOCKER_SOCKET` empty. The application then injects `DOCKER_HOST` / `DOCKER_TLS_VERIFY` / `DOCKER_CERT_PATH` into the sandbox and mounts nothing, so an agent reaches only the daemon you designated ([`config.go:458`](../backend/pkg/config/config.go)). `DOCKER_INSIDE_POLICY_TESTS=true` additionally makes the startup check verify that the sandbox's daemon is distinct from CrawlAGI's and refuses host-escape requests; a sandbox that fails is turned off and the log names the check, while CrawlAGI keeps running. It is off by default, and then startup warns that isolation was never measured.

## 6. Backups, upgrades, logs

### What to back up

| Item | Where | Why |
|---|---|---|
| PostgreSQL data | volume `crawlagi-postgres-data` mounted at `/var/lib/postgresql/data` ([`docker-compose.yml:266`](../docker-compose.yml)) | Flows, tasks, subtasks, message chains, tool calls, screenshots index, providers, prompts, users, knowledge vectors |
| `.env` | repository or install directory | Provider keys, database password, `COOKIE_SIGNING_SALT`, `TENANT_ID`, port and image settings — the stack is not reproducible without it |
| `crawlagi-ssl` volume | `/opt/crawlagi/ssl` | The generated certificate chain, if clients pin it |
| `DATA_DIR` | volume `crawlagi-data` at `/opt/crawlagi/data`, or `CRAWLAGI_DATA_DIR` | Per-campaign file trees (`flow-<id>-data/`), uploaded resources, screenshots |

The database is the only irreplaceable part that is also small; prefer `pg_dump` over copying a live data directory:

```bash
docker compose exec -T pgvector pg_dump -U postgres -d crawlagidb -Fc > crawlagi-$(date +%F).dump
```

Restore into a fresh stack with `pg_restore` against the same database once the migrations have run:

```bash
docker compose exec -T pgvector pg_restore -U postgres -d crawlagidb --clean --if-exists < crawlagi-2026-12-12.dump
```

Volume names are prefixed with the Compose project name, so a stack started from a directory called `crawlagi` keeps its data in `crawlagi_crawlagi-postgres-data`. Confirm with `docker volume ls` before scripting a file-level backup.

`COOKIE_SIGNING_SALT` is part of the backup for a reason: changing it invalidates every session and every API token ([`tenant.go:162`](../backend/pkg/config/tenant.go)). Losing it is not data loss but it is an outage for every client.

### Upgrades

```bash
docker compose pull
docker compose up -d
```

Migrations are embedded in the binary and run at startup, so a new migration needs a rebuilt or re-pulled image, not a restart. Two rules:

- **Back up the database first.** A migration that fails aborts the boot ([`main.go:193`](../backend/cmd/crawlagi/main.go)); the container then restarts into the same failure until the schema or the image is fixed.
- **The stock stack pins image tags through `.env`** (`CRAWLAGI_IMAGE`, `PGVECTOR_IMAGE`, `SCRAPER_IMAGE`, …). Pin them to explicit versions if you want an upgrade to be a deliberate edit rather than a `latest` pull.

To build instead of pulling, use `./scripts/build-image.sh`, which builds and verifies the version label matches what the binary reports ([`build-image.sh`](../scripts/build-image.sh)).

### Logs

| Source | Where |
|---|---|
| All services | `docker compose logs -f <service>`; each service uses the `json-file` driver capped at 50 MB, 7 files ([`docker-compose.yml:223`](../docker-compose.yml)) |
| Application, structured | the `crawlagi` container's stdout; `DEBUG=true` adds detail |
| Per-campaign artifacts | `DATA_DIR`, container path `/opt/crawlagi/logs` exists in the image for this purpose ([`Dockerfile:161`](../Dockerfile)) |
| Traces and metrics | only with the observability overlay, see below |

The most useful single log line on a broken start is the `Instance identity` block (tenant, data dir, schema, installation id) followed by the migration error, if any.

## 7. Observability and Graphiti overlays

Both overlays layer onto the base file and require it to be running first: they declare `observability-network`, `langfuse-network` and `crawlagi-network` as `external`, so starting an overlay before the base stack fails with a missing-network error ([`docker-compose-observability.yml:9`](../docker-compose-observability.yml)).

### Monitoring

```bash
docker compose -f docker-compose.yml -f docker-compose-observability.yml up -d
```

Adds Grafana, an OpenTelemetry collector, VictoriaMetrics (metrics), Loki (logs), Jaeger (traces backed by ClickHouse), `node-exporter` and `cadvisor` ([`docker-compose-observability.yml`](../docker-compose-observability.yml)).

| What | Port | Notes |
|---|---|---|
| Grafana | `127.0.0.1:3000` | `GRAFANA_LISTEN_IP` / `GRAFANA_LISTEN_PORT`; anonymous sign-up disabled, Explore enabled |
| OTel collector | `127.0.0.1:8148` (gRPC), `127.0.0.1:4318` (HTTP) | The application exports here; set `OTEL_HOST` to point it elsewhere |
| Jaeger UI | 16686, inside `observability-network` only | The overlay `expose`s the port without publishing it to the host; add a `ports:` entry to the `jaeger` service if you need the UI directly |
| VictoriaMetrics, Loki, ClickHouse | internal | No host binding |

### LLM analytics (Langfuse)

```bash
docker compose -f docker-compose.yml -f docker-compose-langfuse.yml up -d
```

Adds the Langfuse web app, its worker, ClickHouse, MinIO, Redis and a second PostgreSQL. The UI is published at `127.0.0.1:4000` (`LANGFUSE_LISTEN_IP` / `LANGFUSE_LISTEN_PORT`) and serves on container port 3000. Set `LANGFUSE_BASE_URL`, `LANGFUSE_PROJECT_ID`, `LANGFUSE_PUBLIC_KEY` and `LANGFUSE_SECRET_KEY` in `.env` for the application to export; the stack's initial project keys are in `.env.example`.

### Knowledge graph (Graphiti + Neo4j)

```bash
docker compose -f docker-compose.yml -f docker-compose-graphiti.yml up -d
```

Adds `neo4j` and `graphiti`. Endpoints: Neo4j HTTP `127.0.0.1:7474` and Bolt `127.0.0.1:7687`, Graphiti HTTP `127.0.0.1:8000`.

Enable it for the application with `GRAPHITI_ENABLED=true` and `GRAPHITI_URL=http://graphiti:8000`; when the pair is not both set, the client stays off. At startup the application performs three health checks with a two-second backoff and continues with Graphiti disabled if all fail, so a broken graph does not block campaigns. `NEO4J_*` credentials and the `GRAPHITI_*` ingestion policy variables are listed in `.env.example`; Graphiti writes through APOC, so a Neo4j started without the plugins directory silently produces an empty graph.

## 8. Troubleshooting

| Symptom | Cause | Fix |
|---|---|---|
| A campaign ends with no pages and `crawl` reports the target unreachable (`browser` returns `network or TLS error` for a non-crawler role) | The **scraper** container could not fetch the target, not the application. The app trusts the scraper's certificate unconditionally, so this is a target-side or routing problem | Prove the target is reachable from a container on the same network: `docker run --rm --network crawlagi-network curlimages/curl -sS -o /dev/null -w '%{http_code}' http://target/`. Put a local target on `crawlagi-network` and use its service name, never `127.0.0.1`, which inside the scraper means the scraper itself |
| Every fetch fails with `no scraper URL configured` | `SCRAPER_PRIVATE_URL` and `SCRAPER_PUBLIC_URL` are both empty — the stock compose file supplies a private URL, so this means it was explicitly emptied or the application runs outside Compose | Set `SCRAPER_PRIVATE_URL=https://someuser:somepass@scraper/` and make the credentials match `LOCAL_SCRAPER_USERNAME` / `LOCAL_SCRAPER_PASSWORD` |
| Fetches fail with `unexpected resp code for scraper 'https://scraper/markdown': 401` | Credentials in `SCRAPER_PRIVATE_URL` no longer match the scraper service's `USERNAME` / `PASSWORD` | Set both pairs from the same values and `docker compose up -d scraper` |
| `failed to pull image 'crawlagi/toolbox:latest' and using default image` in the log, then campaigns run in a bare environment | The toolbox image is not on the worker node; the application fell back to `DOCKER_DEFAULT_IMAGE` | `bash scripts/build-sandbox.sh` on the worker (or `docker pull` your published tag), then set `DOCKER_DEFAULT_IMAGE_FOR_PENTEST` to that tag |
| A campaign cannot start at all, with `failed to pull default image 'debian:latest'` | Neither the toolbox nor the fallback image can be pulled — registry auth, a registry mirror, or no egress | Check `docker pull debian:latest` on the host; configure a registry mirror or daemon proxy |
| The container restarts in a loop; logs end with `Schema migration execution failed` | A goose migration failed. Continuing would serve traffic on a half-migrated schema, so the boot is fatal | Read the error above that line, fix the schema state or roll back to the previous image; restore from the dump if the migration mangled data |
| Startup ends with `invalid TENANT_ID "…"` | `TENANT_ID` does not match `^[a-z][a-z0-9_]{0,31}$` | Fix or clear it. Setting it on an existing single-instance install also points the instance at an empty schema |
| Startup ends with `extension "vector" is installed in schema "extensions"…` | Multi-tenant mode against a database that keeps extensions outside `public` (Supabase) | Set `DATABASE_EXTENSIONS_SCHEMA=extensions` |
| Agent and provider calls fail with `429` / `rate limit` | The provider is throttling concurrent agent calls; each subtask is many calls | Lower concurrency (fewer parallel campaigns), pick a larger quota model, or set `LLM_FALLBACK_PROVIDER` so a failed call is repeated on another provider |
| Flow creation fails immediately with `failed to select primary docker image via llm call` | The LLM call that picks the image failed — an LLM-backend problem, not Docker | Check the model behind the `simple` agent type, its base URL and key, and that it supports tool calling; or set `DOCKER_IMAGE_SELECTION_MODE=fixed` to remove the call |
| Sandboxes fail to start with `port is already allocated` | Two instances share a `DOCKER_PORTS_BASE`, or an unrelated process holds a port in the window | Give each instance a disjoint 2000-port window (`28000`, `30000`, …); with 2000 distinct offsets, ids that differ by a multiple of 2000 reuse the same pair, so very old campaigns can collide with new ones |
| The Docker host's disk fills up | Screenshots: one full-page PNG per `browser` `Screenshot` call, written to `DATA_DIR/screenshots/flow-<id>/screenshot-<unix>.png` ([`browser.go:466`](../backend/pkg/tools/browser.go)), plus `flow-<id>-data/` per campaign, plus the 50 MB x 7 log files per service | Prune `screenshots/` and finished campaigns' `flow-<id>-data/`; deleting a flow does not remove its data directory |
| `permission denied while trying to connect to the Docker daemon socket` | The mounted socket's group does not match the container's `docker` GID (998) | Keep `user: root:root`, or set the compose `DOCKER_GID` to the host's `stat -c '%g' /var/run/docker.sock` |
| `crawlagi` starts, then cannot reach the database | `CRAWLAGI_POSTGRES_*` in `.env` and the credentials baked into the pgvector volume disagree — a volume keeps the password from its first initialisation | Recreate the volume (`docker compose down -v`, after a backup) or set `.env` back to the original credentials |
| `docker compose -f …-observability.yml up` fails with a missing `observability-network` | The overlay declares its networks `external` | Start the base stack first |
| `error while creating mount source path …: not a directory` | One of the provider config mount sources — `examples/configs/*.provider.yml` by default, or the path in a `CRAWLAGI_*_CONFIG_PATH` variable — was created as a directory by an earlier start | Remove the directory, or set the variable to a real YAML file |
| The UI loads but the browser reports an invalid certificate for `localhost` | The generated certificate's only SAN is `crawlagi.local` | Use `https://crawlagi.local:8443` with a hosts entry, or mount your own certificate and set `SERVER_SSL_CRT` / `SERVER_SSL_KEY` |
