#!/usr/bin/env bash
# Proves that CrawlAGI can run a collection campaign end to end against a live
# local target, and leaves the transcript + runner behind as the repeatable proof.
#
#   bash scripts/dev/e2e-crawl.sh
#
# What it does:
#   1. brings up an isolated stack (own project, own container/network names):
#      pgvector, the scraper, the mock LLM, the app, and the two live targets;
#   2. logs in as the seeded admin and creates a flow whose input names http://dvwa/;
#   3. lets the mock transcript drive image -> language -> title -> plan -> crawler
#      -> crawl -> collect_result -> done -> reporter;
#   4. closes the campaign (the operator's finish action) and asserts in postgres
#      that the crawl tool actually fetched DVWA pages and the collector reported
#      keywords;
#   5. prints a PASS/FAIL table and tears everything down, unless KEEP=1.
#
# Requires only: docker (+ compose plugin), curl, python3, and the images listed
# in `require_image` below. It never touches the developer stack.
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"

PROJECT="${PROJECT:-crawlagi-crawl-e2e}"
APP_IMAGE="${APP_IMAGE:-liruilong/crawlagi:latest}"
PGVECTOR_IMAGE="${PGVECTOR_IMAGE:-pgvector/pgvector:pg17}"
SCRAPER_IMAGE="${SCRAPER_IMAGE:-vxcontrol/scraper:latest}"
SANDBOX_IMAGE="${SANDBOX_IMAGE:-crawlagi/toolbox:latest}"
KEEP="${KEEP:-0}"
POLL_TIMEOUT="${POLL_TIMEOUT:-420}"
ARTIFACT_DIR="${ARTIFACT_DIR:-${TMPDIR:-/tmp}/crawlagi-e2e-crawl}"

PG_CONTAINER="crawlagi-crawl-e2e-pgvector"
APP_CONTAINER="crawlagi-crawl-e2e"
MOCK_CONTAINER="crawlagi-crawl-e2e-mock-llm"
PG_USER="postgres"
PG_DB="crawlagidb"

ADMIN_MAIL="admin@crawlagi.com"
ADMIN_PASSWORD="admin"
FLOW_INPUT="Collect the pages of http://dvwa/ and extract the keywords and hot signals the landing page supports."
FLOW_ID=""

mkdir -p "$ARTIFACT_DIR"
COOKIE_JAR="$ARTIFACT_DIR/cookies.txt"
: > "$COOKIE_JAR"

die() {
    echo "e2e-crawl: $*" >&2
    exit 1
}

port_is_taken() {
    (exec 3<>"/dev/tcp/127.0.0.1/$1") >/dev/null 2>&1
}

port_for() {
    local variable="$1" port="$2"
    local chosen="${!variable:-}"

    if [[ -n "$chosen" ]]; then
        port_is_taken "$chosen" && die "port $chosen is already in use; set $variable to a free port"
        printf '%s' "$chosen"
        return
    fi

    while port_is_taken "$port"; do
        port=$((port + 1))
    done
    printf '%s' "$port"
}

CRAWLAGI_LISTEN_PORT="$(port_for CRAWLAGI_LISTEN_PORT 8544)"
PGVECTOR_LISTEN_PORT="$(port_for PGVECTOR_LISTEN_PORT 5544)"
SCRAPER_LISTEN_PORT="$(port_for SCRAPER_LISTEN_PORT 9644)"
export CRAWLAGI_LISTEN_PORT PGVECTOR_LISTEN_PORT SCRAPER_LISTEN_PORT
export CRAWLAGI_IMAGE="$APP_IMAGE" PGVECTOR_IMAGE SCRAPER_IMAGE

BASE_URL="https://127.0.0.1:${CRAWLAGI_LISTEN_PORT}/api/v1"

# --env-file /dev/null: without it compose auto-loads the checkout's .env and the
# stack inherits live provider keys and DOCKER_HOST.
compose() {
    docker compose -p "$PROJECT" --env-file /dev/null \
        -f "$REPO_ROOT/docker-compose.yml" \
        -f "$REPO_ROOT/docker-compose.e2e.yml" \
        -f "$REPO_ROOT/docker-compose.e2e-crawl.yml" "$@"
}

psql_q() {
    docker exec "$PG_CONTAINER" psql -U "$PG_USER" -d "$PG_DB" -tAq -v ON_ERROR_STOP=1 -c "$1"
}

cleanup() {
    local code="${1:-0}"
    trap - EXIT

    compose logs --no-color crawlagi mock-llm scraper dvwa juice-shop \
        > "$ARTIFACT_DIR/compose.log" 2>&1 || true

    if [[ "$KEEP" == "1" ]]; then
        echo "e2e-crawl: stack kept (project $PROJECT) — ${BASE_URL%/api/v1}"
        echo "e2e-crawl: logs captured in $ARTIFACT_DIR/compose.log"
        exit "$code"
    fi

    # Sandboxes are spawned on the docker socket outside the compose project, so
    # `down -v` never sees them; remove this run's own by the flow id it created.
    if [[ -n "$FLOW_ID" ]]; then
        docker rm -f "crawlagi-terminal-${FLOW_ID}" >/dev/null 2>&1 || true
        docker volume rm "crawlagi-terminal-${FLOW_ID}-data" >/dev/null 2>&1 || true
    fi

    compose down -v --remove-orphans >/dev/null 2>&1 || true

    exit "$code"
}
trap 'cleanup $?' EXIT

require_image() {
    docker image inspect "$1" >/dev/null 2>&1 \
        || die "image $1 is absent — build/pull it first"
}

# The flow id base keeps sandbox container names clear of the local tier (90001)
# and of each other. Pick the first free slot so a kept previous run does not make
# the sandbox name collide at container creation.
pick_flow_id_base() {
    local candidate
    for candidate in $(seq 96001 96020); do
        if ! docker ps -a --format '{{.Names}}' | grep -qx "crawlagi-terminal-${candidate}" \
            && ! docker volume ls -q | grep -qx "crawlagi-terminal-${candidate}-data"; then
            printf '%s' "$candidate"
            return
        fi
    done
    die "no free flow-id slot in 96001..96020; remove a stale crawled sandbox first"
}

echo "==> preconditions"
command -v docker >/dev/null || die "docker is required"
command -v curl >/dev/null || die "curl is required"
command -v python3 >/dev/null || die "python3 is required"
docker compose version >/dev/null 2>&1 || die "docker compose v2 is required"

for image in "$APP_IMAGE" "$PGVECTOR_IMAGE" "$SCRAPER_IMAGE" "$SANDBOX_IMAGE" \
    bkimminich/juice-shop:latest vulnerables/web-dvwa:latest; do
    require_image "$image"
done
echo "    images present"

if [[ -z "${FLOW_ID_BASE:-}" ]]; then
    FLOW_ID_BASE="$(pick_flow_id_base)"
fi
echo "    ports: app=$CRAWLAGI_LISTEN_PORT pg=$PGVECTOR_LISTEN_PORT scraper=$SCRAPER_LISTEN_PORT"
echo "    flow id base: $FLOW_ID_BASE"

echo "==> starting isolated stack in project $PROJECT"
compose down -v --remove-orphans >/dev/null 2>&1 || true
compose up -d --wait --wait-timeout 300 pgvector scraper mock-llm
compose up -d --wait --wait-timeout 300 crawlagi dvwa juice-shop

echo "==> waiting for DVWA to answer on the campaign network"
# DVWA's index answers 302 -> login.php with a relative Location, which busybox
# wget refuses to resolve; probe the redirect target directly, where a 200 is the
# signal that Apache and MariaDB are both up.
dvwa_ready=0
for _ in $(seq 1 60); do
    if docker exec "$APP_CONTAINER" wget -q -O /dev/null http://dvwa/login.php 2>/dev/null; then
        dvwa_ready=1
        break
    fi
    sleep 2
done
[[ "$dvwa_ready" == "1" ]] || die "http://dvwa/login.php never answered from $APP_CONTAINER"

# Reserved id range: sandbox names are crawlagi-terminal-<id>, which is the same
# namespace a developer stack uses. The offset keeps this run out of it.
docker exec "$PG_CONTAINER" psql -U "$PG_USER" -d "$PG_DB" -tAq \
    -c "ALTER SEQUENCE flows_id_seq RESTART WITH ${FLOW_ID_BASE}" >/dev/null
echo "    sequence flows_id_seq restarts at $FLOW_ID_BASE"

API_BODY=""
API_STATUS=""
api() {
    local method="$1" path="$2" data="${3:-}"
    local resp

    if [[ -n "$data" ]]; then
        resp="$(curl -sS -k --max-time 60 -b "$COOKIE_JAR" -c "$COOKIE_JAR" \
            -X "$method" -H 'Content-Type: application/json' --data-binary "$data" \
            -w $'\n%{http_code}' "$BASE_URL$path")"
    else
        resp="$(curl -sS -k --max-time 60 -b "$COOKIE_JAR" -c "$COOKIE_JAR" \
            -X "$method" -w $'\n%{http_code}' "$BASE_URL$path")"
    fi

    API_STATUS="${resp##*$'\n'}"
    API_BODY="${resp%$'\n'*}"
}

json_field() {
    printf '%s' "$1" | python3 -c "import json,sys; d=json.load(sys.stdin); print(eval(sys.argv[1], {'d': d}))" "$2"
}

echo "==> login as $ADMIN_MAIL"
api POST /auth/login "$(python3 -c 'import json,sys; print(json.dumps({"mail": sys.argv[1], "password": sys.argv[2]}))' "$ADMIN_MAIL" "$ADMIN_PASSWORD")"
[[ "$API_STATUS" == "200" ]] || die "login failed: HTTP $API_STATUS $API_BODY"
[[ "$(json_field "$API_BODY" "d['status']")" == "success" ]] || die "login envelope: $API_BODY"
echo "    logged in"

echo "==> create flow"
api POST /flows/ "$(python3 -c 'import json,sys; print(json.dumps({"input": sys.argv[1], "provider": "custom"}))' "$FLOW_INPUT")"
[[ "$API_STATUS" == "201" ]] || die "create flow failed: HTTP $API_STATUS $API_BODY"
FLOW_ID="$(json_field "$API_BODY" "d['data']['id']")"
[[ -n "$FLOW_ID" ]] || die "create flow returned no id: $API_BODY"
if [[ "$FLOW_ID" != "$FLOW_ID_BASE" ]]; then
    echo "    warning: flow id $FLOW_ID differs from the reserved base $FLOW_ID_BASE" >&2
fi
echo "    flow $FLOW_ID created"

echo "==> waiting for the campaign to settle (timeout ${POLL_TIMEOUT}s)"
flow_status=""
deadline=$(( $(date +%s) + POLL_TIMEOUT ))
while :; do
    api GET "/flows/${FLOW_ID}"
    [[ "$API_STATUS" == "200" ]] || die "get flow failed: HTTP $API_STATUS $API_BODY"
    flow_status="$(json_field "$API_BODY" "d['data']['status']")"

    case "$flow_status" in
        waiting | finished) break ;;
        failed) die "flow $FLOW_ID failed — see $ARTIFACT_DIR/compose.log" ;;
    esac

    (( $(date +%s) < deadline )) || die "flow $FLOW_ID still '$flow_status' after ${POLL_TIMEOUT}s"
    sleep 2
done
echo "    flow settled at '$flow_status'"

# A completed task parks the flow in Waiting; Finished is the operator's explicit
# closing action and is what the assertion below checks for.
if [[ "$flow_status" != "finished" ]]; then
    echo "==> closing the campaign"
    api PUT "/flows/${FLOW_ID}" '{"action":"finish"}'
    [[ "$API_STATUS" == "200" ]] || die "finish flow failed: HTTP $API_STATUS $API_BODY"

    deadline=$(( $(date +%s) + 120 ))
    while :; do
        api GET "/flows/${FLOW_ID}"
        flow_status="$(json_field "$API_BODY" "d['data']['status']")"
        [[ "$flow_status" == "finished" ]] && break
        [[ "$flow_status" == "failed" ]] && die "flow $FLOW_ID failed while closing"
        (( $(date +%s) < deadline )) || die "flow did not reach 'finished' after closing (last: $flow_status)"
        sleep 1
    done
fi

echo "==> asserting against postgres"
FAILED=0
row() {
    local verdict="$1" name="$2" detail="${3:-}"
    printf '%-6s %-54s %s\n' "$verdict" "$name" "$detail"
    [[ "$verdict" == "PASS" ]] || FAILED=$((FAILED + 1))
}

# 1. flow finished
db_status="$(psql_q "SELECT status::text FROM flows WHERE id = ${FLOW_ID};")"
if [[ "$db_status" == "finished" ]]; then
    row PASS "flow status is finished" "status=$db_status"
else
    row FAIL "flow status is finished" "status=${db_status:-<missing>}"
fi

# 2. a crawl toolcall exists
crawl_count="$(psql_q "SELECT count(*) FROM toolcalls WHERE flow_id = ${FLOW_ID} AND name = 'crawl';")"
crawl_count="${crawl_count:-0}"
if (( crawl_count >= 1 )); then
    row PASS "crawl toolcall recorded" "rows=$crawl_count"
else
    row FAIL "crawl toolcall recorded" "rows=0"
fi

# 3. crawl result fetched >= 1 and carries a dvwa page
fetched=""
dvwa_url=""
dvwa_title=""
if (( crawl_count >= 1 )); then
    crawl_facts="$(psql_q "
        SELECT COALESCE(r->>'fetched', '') || '|' ||
               COALESCE((SELECT p->>'url' FROM jsonb_array_elements(COALESCE(r->'pages', '[]'::jsonb)) p
                         WHERE p->>'url' ~ '^https?://dvwa([:/]|\$)' LIMIT 1), '') || '|' ||
               COALESCE((SELECT p->>'title' FROM jsonb_array_elements(COALESCE(r->'pages', '[]'::jsonb)) p
                         WHERE p->>'url' ~ '^https?://dvwa([:/]|\$)' AND COALESCE(p->>'title', '') <> '' LIMIT 1), '')
        FROM (SELECT CASE WHEN left(result, 1) = '{' THEN result::jsonb ELSE '{}'::jsonb END AS r
              FROM toolcalls WHERE flow_id = ${FLOW_ID} AND name = 'crawl'
              ORDER BY id DESC LIMIT 1) s;")"
    IFS='|' read -r fetched dvwa_url dvwa_title <<< "$crawl_facts"
fi
fetched="${fetched:-0}"
[[ "$fetched" =~ ^[0-9]+$ ]] || fetched=0

if (( fetched >= 1 )); then
    row PASS "crawl result fetched >= 1" "fetched=$fetched"
else
    row FAIL "crawl result fetched >= 1" "fetched=$fetched"
fi

if [[ -n "$dvwa_url" ]]; then
    row PASS "crawl pages[] has a dvwa URL" "${dvwa_url}${dvwa_title:+ ($dvwa_title)}"
else
    row FAIL "crawl pages[] has a dvwa URL" "no page URL on host dvwa"
fi

# 4. collect_result carries a non-empty keywords array
collect_count="$(psql_q "SELECT count(*) FROM toolcalls WHERE flow_id = ${FLOW_ID} AND name = 'collect_result';")"
collect_count="${collect_count:-0}"
keywords=""
keyword_count=0
if (( collect_count >= 1 )); then
    keyword_count="$(psql_q "
        SELECT CASE WHEN left(args::text, 1) = '{' AND jsonb_typeof((args)::jsonb->'keywords') = 'array'
                    THEN jsonb_array_length((args)::jsonb->'keywords') ELSE 0 END
        FROM toolcalls WHERE flow_id = ${FLOW_ID} AND name = 'collect_result'
        ORDER BY id DESC LIMIT 1;")"
    keyword_count="${keyword_count:-0}"
    keywords="$(psql_q "
        SELECT CASE WHEN jsonb_typeof((args)::jsonb->'keywords') = 'array'
                    THEN (SELECT array_to_string(ARRAY(
                              SELECT jsonb_array_elements_text((args)::jsonb->'keywords')), ', '))
                    ELSE '' END
        FROM toolcalls WHERE flow_id = ${FLOW_ID} AND name = 'collect_result'
        ORDER BY id DESC LIMIT 1;")"
fi
[[ "$keyword_count" =~ ^[0-9]+$ ]] || keyword_count=0

if (( keyword_count >= 1 )); then
    row PASS "collect_result keywords[] non-empty" "${keyword_count}: ${keywords}"
else
    row FAIL "collect_result keywords[] non-empty" "collect_result rows=$collect_count keywords=$keyword_count"
fi

# 5. reporter wrote the campaign report
report_count="$(psql_q "SELECT count(*) FROM toolcalls WHERE flow_id = ${FLOW_ID} AND name = 'report_result';")"
report_count="${report_count:-0}"
if (( report_count >= 1 )); then
    row PASS "report_result written by the reporter" "rows=$report_count"
else
    row FAIL "report_result written by the reporter" "rows=0"
fi

echo
echo "--- proof: crawl toolcall result kept in postgres (trimmed) ---"
psql_q "SELECT substr(result, 1, 900) FROM toolcalls WHERE flow_id = ${FLOW_ID} AND name = 'crawl' ORDER BY id DESC LIMIT 1;" || true
echo
echo "--- proof: mock-llm transcript turns ---"
docker logs "$MOCK_CONTAINER" 2>&1 \
    | grep -E 'crawl-(agent-crawl|collect-result|agent-done|task-report)' \
    | tail -n 12 || true

echo
if (( FAILED > 0 )); then
    die "$FAILED assertion(s) failed"
fi

echo "e2e-crawl: PASS (flow $FLOW_ID, project $PROJECT)"
