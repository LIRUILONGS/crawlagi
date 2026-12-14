# Operations runbook

This is the day-two document: checking a running instance, finding its logs, watching the signals that move first, and recovering the five failures most likely to page someone. First start is in [`deployment.md`](deployment.md); the design rationale is in [`architecture.md`](architecture.md). Commands are run from the directory that contains `docker-compose.yml`.

## 1. Health and readiness

There is **no dedicated `/health`, `/ready` or `/ping` route** in the HTTP router; the public surface is `GET /api/v1/info`, the auth routes, the GraphQL endpoint and the SPA (`backend/pkg/server/router.go`). Readiness is therefore inferred from three things: the database's compose healthcheck, the application's startup log, and whether `/api/v1/info` answers.

| Signal | Where | Healthy answer |
|---|---|---|
| Database container | `docker-compose.yml`, `pgvector.healthcheck` | `pg_isready -U <user>` exits 0 and prints "accepting connections"; `docker compose ps` shows `Up (healthy)` |
| Application boot | `backend/cmd/crawlagi/main.go` | the `Instance identity` line, then `Database schema updated successfully`; a migration failure is fatal and the container restarts |
| Application HTTP | `GET /api/v1/info` (`backend/pkg/server/router.go`, `backend/pkg/server/services/auth.go`) | `200` with `{"status":"success","data":{...}}`; an unauthenticated call returns `data.type: "guest"`. A `503` (`{"status":"error","code":...}`) means the auth backend could not be checked |

The compose stack gates the application's start on the database, not the reverse: `crawlagi` has `depends_on: pgvector: condition: service_healthy` (`docker-compose.yml`). Neither `crawlagi` nor `scraper` defines its own compose healthcheck, so `docker compose ps` showing `Up` for them means the process is alive, not that a campaign can run.

A cheap liveness probe (the stack serves HTTPS with a self-signed certificate by default, hence `-k`):

```bash
curl -sk https://localhost:8443/api/v1/info
```

A campaign is only truly ready when two further things hold, neither covered by a healthcheck: the `scraper` can reach the target, and one LLM provider answers. See sections 3 and 7.

## 2. Logs

| Source | Command or location | Notes |
|---|---|---|
| Compose services | `docker compose logs -f crawlagi`, `docker compose logs -f scraper`, `docker compose logs -f pgvector` | `json-file` driver capped at 50 MB, 7 files per service (`docker-compose.yml`, `logging`) |
| Sandbox containers | `docker logs <tenant>-crawlagi-terminal-<flow>` | one container per campaign, named via `ScopedName` (`backend/pkg/config/tenant.go`); `json-file` capped at 10 MB, 5 files (`backend/pkg/docker/client.go`) |
| Application verbosity | set `DEBUG=true` in `.env` and restart | `main.go` sets logrus to `DebugLevel` when `Debug` is on, otherwise `InfoLevel`; there is no separate `LOG_LEVEL` variable (`backend/pkg/config/config.go`) |
| Per-campaign artefacts | `DATA_DIR` on the `crawlagi-data` volume | `flow-<id>-data/` and `screenshots/flow-<id>/`; the image also has `/opt/crawlagi/logs` (`Dockerfile`) |
| Traces and metrics | only with the observability overlay | `docker compose -f docker-compose.yml -f docker-compose-observability.yml up -d` (`deployment.md`) |

The most useful single item on a broken start is the `Instance identity` block (tenant, data dir, schema, installation id) followed by the migration error, if any (`main.go`).

## 3. What to watch

| Signal | Where to look | Why it moves first |
|---|---|---|
| Campaign state | `FLOW_STATUS` is `created`, `running`, `waiting`, `finished` or `failed` (`backend/pkg/database/models.go`); the UI and `GET /api/v1/flows` show it | `failed` carries a reason on the message log; a campaign stuck in `running`/`waiting` after a restart is being re-registered by `LoadFlows` ([`architecture.md`](architecture.md)) |
| Sandbox container count | `docker ps --filter name=crawlagi-terminal` | one per active campaign; a container left behind when the process died mid-start is cleaned by name on the next create (`backend/pkg/docker/client.go`) |
| Database size | `docker compose exec -T pgvector psql -U postgres -d crawlagidb -c "SELECT pg_size_pretty(pg_database_size('crawlagidb'));"` | the database grows with message chains, tool-call result text and pgvector knowledge embeddings stored by `storeToolResult` (`backend/pkg/tools/executor.go`) |
| `DATA_DIR` size | `du -sh` on the `crawlagi-data` volume | one full-page PNG per `Screenshot` call at `DATA_DIR/screenshots/flow-<id>/screenshot-<unix>.png` (`backend/pkg/tools/browser.go`), plus `flow-<id>-data/` per campaign |
| Port window use | `docker ps --format '{{.Names}} {{.Ports}}'` against `DOCKER_PORTS_BASE` | two host ports per campaign, `delta = (flowID*2 + i) % 2000`; the window is `[base, base+2000)` ([`deployment.md`](deployment.md), [`backend/docs/docker.md`](../backend/docs/docker.md)) |
| Scraper concurrency | `docker compose logs scraper` | `MAX_CONCURRENT_SESSIONS` defaults to 10 (`docker-compose.yml`); saturation shows as slow or failed fetches, not as an application error |

## 4. Backup and restore

Back up four things: the database, `.env`, and optionally the `crawlagi-ssl` and `crawlagi-data` volumes ([`deployment.md`](deployment.md)).

**Database (preferred, and the only irreplaceable small part):**

```bash
docker compose exec -T pgvector pg_dump -U postgres -d crawlagidb -Fc > crawlagi-$(date +%F).dump
```

Restore into a fresh stack after the migrations have run:

```bash
docker compose exec -T pgvector pg_restore -U postgres -d crawlagidb --clean --if-exists < crawlagi-2026-12-12.dump
```

**The `pgvector` volume, file-level:** volume names carry the Compose project prefix, so a stack in a directory called `crawlagi` stores data in `crawlagi_crawlagi-postgres-data` — confirm with `docker volume ls` before scripting this. `pg_dump` is preferred because copying a live data directory is not crash-consistent; when a file-level copy is unavoidable, stop the stack first:

```bash
docker compose stop pgvector
docker run --rm -v crawlagi_crawlagi-postgres-data:/data -v "$PWD":/backup alpine tar czf /backup/pgdata-$(date +%F).tgz -C /data .
docker compose start pgvector
```

**`.env`:** copy it verbatim. It holds the provider keys, the database password, `COOKIE_SIGNING_SALT`, `TENANT_ID`, the port settings and the image tags, and the stack is not reproducible without it ([`deployment.md`](deployment.md)). Losing `COOKIE_SIGNING_SALT` is not data loss but it signs every user out and invalidates every API token (see section 7 of [`deployment.md`](deployment.md)).

## 5. Upgrade and rollback

**Upgrade:**

```bash
docker compose pull
docker compose up -d
```

Migrations are embedded in the binary and run at boot, so a new migration needs a rebuilt or re-pulled image, not a restart ([`deployment.md`](deployment.md)). The stock stack pins image tags through `.env` (`CRAWLAGI_IMAGE`, `PGVECTOR_IMAGE`, `SCRAPER_IMAGE`, …); pin explicit versions if an upgrade should be a deliberate edit.

**A failed migration aborts the boot.** `main.go` calls `logrus.Fatal("Schema migration execution failed")`; the container restarts into the same failure until the schema state or the image is fixed. The sequence is: read the error above that line; roll back to the previous image tag; if the migration already changed data, restore the pre-upgrade dump.

**Rollback:**

```bash
# set CRAWLAGI_IMAGE in .env to the previous tag, then
docker compose up -d
```

Rolling the image back does **not** reverse a migration that already ran: goose migrations are applied forward and the schema keeps their effect. If the previous image cannot start against the migrated schema, restore the pre-upgrade dump into a fresh database. Always take the dump before an upgrade.

## 6. Capacity

The published requirement for the whole stack is **2 vCPU, 4 GB RAM and roughly 20 GB free disk** ([`README.md`](../README.md), [`deployment.md`](deployment.md)). That figure is for the stack, not per campaign.

- **No per-sandbox CPU or memory cap exists in the code.** A sandbox is limited only by `PidsLimit = 2048` (`backend/pkg/docker/client.go`); CPU, memory and disk consumed by a campaign come from the container runtime, the pages it fetches and the model provider, none of which the repository sets a number for. Size by measurement per campaign, not by a fixed rule.
- **Sandbox image size:** roughly 900 MB. `scripts/build-sandbox.sh` warns above 900,000,000 bytes, and the retarget commit measured 891 MB. Add the application image and the `pgvector` image on top of that.
- **Disk per campaign:** the per-campaign `flow-<id>-data/` tree plus one PNG per `Screenshot` call (`backend/pkg/tools/browser.go`). Deleting a flow does not remove its data directory ([`docs/deployment.md`](deployment.md) troubleshooting).
- **Concurrency:** one campaign at a time is the design ([`docs/architecture.md`](architecture.md)); the sandbox container count equals the number of active campaigns, and each new one occupies two host ports from the window.

## 7. The five most likely incidents

### Scraper unreachable

Symptom: a campaign ends with no pages, and a `crawl` or `browser` call reports a network or TLS error; or every fetch fails with `no scraper URL configured`.

1. `docker compose ps scraper` and `docker compose logs --tail=100 scraper` — is the container up, and does it log fetch errors?
2. Prove the target is reachable from the same network: `docker run --rm --network crawlagi-network curlimages/curl -sS -o /dev/null -w '%{http_code}' http://target/`. Inside the scraper, `127.0.0.1` means the scraper itself, so use a service name or a real host.
3. If the error is `401` from `/markdown`, the credentials in `SCRAPER_PRIVATE_URL` no longer match `LOCAL_SCRAPER_USERNAME` / `LOCAL_SCRAPER_PASSWORD`; set both and `docker compose up -d scraper` ([`deployment.md`](deployment.md)).

### LLM timeouts

Symptom: agent and provider calls fail with a deadline or `request timeout: API call exceeded deadline`.

1. Confirm the provider is reachable from the `crawlagi` container and the key is valid; a wrong key fails every call at once.
2. Check `HTTP_CLIENT_TIMEOUT` (default 600 seconds) — a slow self-hosted model on a long conversation needs a larger value ([`.env.example`](../.env.example)).
3. A `429` or repeated rate limit means the provider is throttling concurrent agent calls; lower concurrency, choose a larger-quota model, or set `LLM_FALLBACK_PROVIDER` so a failed call is repeated elsewhere ([`deployment.md`](deployment.md)).

### Sandbox image missing

Symptom: the log shows `failed to pull image 'crawlagi/toolbox:latest' and using default image`, then campaigns run in a bare environment.

1. `docker images | grep toolbox` on the worker node — is the image present at the configured tag?
2. Build or pull it: `bash scripts/build-sandbox.sh` (or `docker pull` your published tag), then set `DOCKER_DEFAULT_IMAGE_FOR_PENTEST` to that tag in `.env` ([`deployment.md`](deployment.md)).
3. If even the fallback fails (`failed to pull default image 'debian:latest'`), check registry auth, a registry mirror, or egress from the worker ([`deployment.md`](deployment.md)).

### Port window exhausted

Symptom: a sandbox fails to start with `port is already allocated`.

1. `docker compose ps` and `docker ps --format '{{.Names}} {{.Ports}}'` — is another stack or unrelated process holding a port in the window?
2. Confirm each instance has a disjoint 2000-port window (`DOCKER_PORTS_BASE` `28000`, `30000`, …); two instances sharing a base claim identical host ports for their respective flow ids ([`deployment.md`](deployment.md)).
3. Remember the window reuses pairs when ids differ by a multiple of 2000, so a very old campaign can collide with a new one; remove the stale sandbox for that flow.

### Migration failure

Symptom: the container restarts in a loop and the log ends with `Schema migration execution failed`.

1. Read the error immediately above that line; it names the statement or object that failed.
2. Roll back to the previous image tag (`CRAWLAGI_IMAGE` in `.env`, then `docker compose up -d`) so the schema is served by the binary that knows it.
3. If the migration already changed data, restore the pre-upgrade dump into a fresh database ([`deployment.md`](deployment.md)).
