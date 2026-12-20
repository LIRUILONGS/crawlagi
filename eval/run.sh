#!/usr/bin/env bash
# Repeatable collection-quality evaluation for CrawlAGI.
#
#   bash eval/run.sh                 # deterministic mock LLM, isolated stack
#   KEEP=1 bash eval/run.sh          # leave the stack up for inspection
#   LLM_SERVER_URL=… LLM_SERVER_KEY=… LLM_SERVER_MODEL=… bash eval/run.sh
#
# The suite starts its own compose project, creates one flow per case in
# eval/cases.json, polls postgres until the flow is terminal, snapshots the
# toolcalls/tasks/msgchains the run produced, scores the thresholds, prints a
# scorecard, writes eval/results.json + eval/results.md, and exits non-zero when
# a case that is not marked expected_failure fails.
set -euo pipefail

EVAL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$EVAL_DIR/.." && pwd)"
CASES_FILE="${CASES_FILE:-$EVAL_DIR/cases.json}"
RESULTS_JSON="${RESULTS_JSON:-$EVAL_DIR/results.json}"
RESULTS_MD="${RESULTS_MD:-$EVAL_DIR/results.md}"
EMPTY_ENV="$EVAL_DIR/empty.env"
ARTIFACT_DIR="$EVAL_DIR/.artifacts"

cd "$REPO_ROOT"

PROJECT="${PROJECT:-crawlagi-eval}"
APP_IMAGE="${APP_IMAGE:-liruilong/crawlagi:latest}"
SANDBOX_IMAGE="${SANDBOX_IMAGE:-crawlagi/toolbox:latest}"
PGVECTOR_IMAGE="${PGVECTOR_IMAGE:-pgvector/pgvector:pg17}"
SCRAPER_IMAGE="${SCRAPER_IMAGE:-vxcontrol/scraper:latest}"
NODE_IMAGE="${NODE_IMAGE:-node:24-alpine}"
DVWA_IMAGE="${DVWA_IMAGE:-vulnerables/web-dvwa:latest}"
JUICE_IMAGE="${JUICE_IMAGE:-bkimminich/juice-shop:latest}"
NGINX_IMAGE="${NGINX_IMAGE:-nginx:1.25}"
KEEP="${KEEP:-0}"
POLL_TIMEOUT="${POLL_TIMEOUT:-600}"
FLOW_ID_BASE="${FLOW_ID_BASE:-}"

PG_CONTAINER="crawlagi-eval-pgvector"
PG_USER="postgres"
PG_DB="crawlagidb"

ADMIN_MAIL="admin@crawlagi.com"
ADMIN_PASSWORD="admin"

API_STATUS=""
API_BODY=""

rm -rf "$ARTIFACT_DIR"
mkdir -p "$ARTIFACT_DIR/meta" "$ARTIFACT_DIR/snapshots"
: > "$ARTIFACT_DIR/flow_ids.txt"
rm -f "$RESULTS_JSON" "$RESULTS_MD"
COOKIE_JAR="$ARTIFACT_DIR/cookies.txt"
: > "$COOKIE_JAR"
STARTED_AT="$(date -u +%Y-%m-%dT%H:%M:%SZ)"

die() {
    echo "eval: $*" >&2
    exit 1
}

port_is_taken() {
    (exec 3<>"/dev/tcp/127.0.0.1/$1") >/dev/null 2>&1
}

port_for() {
    local variable="$1" port="$2"
    local chosen="${!variable:-}"

    if [[ -n "$chosen" ]]; then
        if port_is_taken "$chosen"; then
            die "port $chosen is already in use; set $variable to a free port"
        fi
        printf '%s' "$chosen"
        return
    fi

    while port_is_taken "$port"; do
        port=$((port + 1))
    done
    printf '%s' "$port"
}

CRAWLAGI_LISTEN_PORT="$(port_for CRAWLAGI_LISTEN_PORT 8644)"
PGVECTOR_LISTEN_PORT="$(port_for PGVECTOR_LISTEN_PORT 5644)"
SCRAPER_LISTEN_PORT="$(port_for SCRAPER_LISTEN_PORT 9744)"
export CRAWLAGI_LISTEN_PORT PGVECTOR_LISTEN_PORT SCRAPER_LISTEN_PORT
export CRAWLAGI_IMAGE="$APP_IMAGE" PGVECTOR_IMAGE SCRAPER_IMAGE
export NODE_IMAGE DVWA_IMAGE JUICE_IMAGE NGINX_IMAGE
export LLM_SERVER_URL="${LLM_SERVER_URL:-}"
export LLM_SERVER_KEY="${LLM_SERVER_KEY:-}"
export LLM_SERVER_MODEL="${LLM_SERVER_MODEL:-}"
export SANDBOX_IMAGE
export MOCK_LLM_DELAY_MS="${MOCK_LLM_DELAY_MS:-0}"

BASE_URL="https://127.0.0.1:${CRAWLAGI_LISTEN_PORT}/api/v1"

if [[ -n "$LLM_SERVER_URL" ]]; then
    LLM_MODE="external ${LLM_SERVER_URL}"
else
    LLM_MODE="mock (MOCK_LLM_SCENARIO=crawl)"
fi

# --env-file with a real file, not /dev/null: the Windows docker CLI resolves
# /dev/null to C:\dev\null, while an empty file works on every host. Without it
# compose auto-loads the checkout's .env and the stack inherits live keys.
compose() {
    docker compose -p "$PROJECT" --project-directory "$REPO_ROOT" --env-file "$EMPTY_ENV" \
        -f "$REPO_ROOT/docker-compose.yml" \
        -f "$REPO_ROOT/docker-compose.e2e.yml" \
        -f "$EVAL_DIR/compose.eval.yml" "$@"
}

psql_q() {
    docker exec "$PG_CONTAINER" psql -U "$PG_USER" -d "$PG_DB" -tAq -v ON_ERROR_STOP=1 -c "$1"
}

cleanup() {
    set +e

    compose logs --no-color crawlagi mock-llm scraper dvwa juice fixture \
        > "$ARTIFACT_DIR/compose.log" 2>&1 || true

    # Sandboxes live on the docker socket outside the compose project, so
    # `down -v` never sees them; remove this run's own by the flow id it created.
    if [[ -f "$ARTIFACT_DIR/flow_ids.txt" ]]; then
        while IFS= read -r flow_id; do
            [[ -n "$flow_id" ]] || continue
            docker rm -f "crawlagi-terminal-${flow_id}" >/dev/null 2>&1 || true
            docker volume rm "crawlagi-terminal-${flow_id}-data" >/dev/null 2>&1 || true
        done < "$ARTIFACT_DIR/flow_ids.txt"
    fi

    if [[ "$KEEP" == "1" ]]; then
        echo "eval: stack kept (project $PROJECT) — ${BASE_URL%/api/v1}"
        echo "eval: logs captured in $ARTIFACT_DIR/compose.log"
    else
        compose down -v --remove-orphans >/dev/null 2>&1 || true
    fi
}

require_image() {
    local image="$1" hint="$2"
    docker image inspect "$image" >/dev/null 2>&1 \
        || die "image $image is absent — $hint"
}

pick_flow_id_base() {
    local candidate
    for candidate in $(seq 97001 97020); do
        if ! docker ps -a --format '{{.Names}}' | grep -qx "crawlagi-terminal-${candidate}" \
            && ! docker volume ls -q | grep -qx "crawlagi-terminal-${candidate}-data"; then
            printf '%s' "$candidate"
            return
        fi
    done
    die "no free flow-id slot in 97001..97020; remove a stale eval sandbox first"
}

api() {
    local method="$1" path="$2" data="${3:-}"
    local resp

    if [[ -n "$data" ]]; then
        resp="$(curl -ksS --max-time 60 -b "$COOKIE_JAR" -c "$COOKIE_JAR" \
            -X "$method" -H 'Content-Type: application/json' --data-binary "$data" \
            -w $'\n%{http_code}' "$BASE_URL$path" || true)"
    else
        resp="$(curl -ksS --max-time 60 -b "$COOKIE_JAR" -c "$COOKIE_JAR" \
            -X "$method" -w $'\n%{http_code}' "$BASE_URL$path" || true)"
    fi

    API_STATUS="${resp##*$'\n'}"
    API_BODY="${resp%$'\n'*}"
}

json_field() {
    printf '%s' "$1" | python3 -c 'import json,sys; d=json.load(sys.stdin); print(eval(sys.argv[1], {"d": d}))' "$2"
}

run_suite() {
    echo "==> preconditions"
    command -v docker >/dev/null || die "docker is required"
    command -v curl >/dev/null || die "curl is required"
    command -v python3 >/dev/null || die "python3 is required"
    docker compose version >/dev/null 2>&1 || die "docker compose v2 is required"
    [[ -f "$CASES_FILE" ]] || die "missing $CASES_FILE"
    [[ -f "$EMPTY_ENV" ]] || die "missing $EMPTY_ENV"

    require_image "$APP_IMAGE" "build it with: docker build -t liruilong/crawlagi:latest ."
    require_image "$SANDBOX_IMAGE" "build it with: bash scripts/build-sandbox.sh"
    require_image "$PGVECTOR_IMAGE" "pull it with: docker pull $PGVECTOR_IMAGE"
    require_image "$SCRAPER_IMAGE" "pull it with: docker pull $SCRAPER_IMAGE"
    require_image "$NODE_IMAGE" "pull it with: docker pull $NODE_IMAGE"
    require_image "$DVWA_IMAGE" "pull it with: docker pull $DVWA_IMAGE"
    require_image "$JUICE_IMAGE" "pull it with: docker pull $JUICE_IMAGE"
    require_image "$NGINX_IMAGE" "pull it with: docker pull $NGINX_IMAGE"
    echo "    images present; llm=$LLM_MODE"

    local flow_id_base="$FLOW_ID_BASE"
    if [[ -z "$flow_id_base" ]]; then
        flow_id_base="$(pick_flow_id_base)"
    fi
    echo "    ports: app=$CRAWLAGI_LISTEN_PORT pg=$PGVECTOR_LISTEN_PORT scraper=$SCRAPER_LISTEN_PORT"
    echo "    flow id base: $flow_id_base"

    echo "==> starting isolated stack in project $PROJECT"
    compose down -v --remove-orphans >/dev/null 2>&1 || true
    compose up -d --wait --wait-timeout 300 pgvector scraper mock-llm
    compose up -d --wait --wait-timeout 420 crawlagi dvwa juice fixture

    echo "==> waiting for /api/v1/info"
    local info_ready=0
    for _ in $(seq 1 120); do
        if curl -ksS -o /dev/null --max-time 3 "$BASE_URL/info"; then
            info_ready=1
            break
        fi
        sleep 2
    done
    [[ "$info_ready" == "1" ]] || die "$BASE_URL/info never answered — see $ARTIFACT_DIR/compose.log"

    echo "==> login as $ADMIN_MAIL"
    LOGIN_BODY="$(python3 -c 'import json,sys; print(json.dumps({"mail": sys.argv[1], "password": sys.argv[2]}))' "$ADMIN_MAIL" "$ADMIN_PASSWORD")"
    api POST /auth/login "$LOGIN_BODY"
    [[ "$API_STATUS" == "200" ]] || die "login failed: HTTP $API_STATUS $API_BODY"
    [[ "$(json_field "$API_BODY" "d['status']")" == "success" ]] || die "login envelope: $API_BODY"
    echo "    logged in"

    # name<TAB>target<TAB>prompt; prompts are single-line in cases.json.
    python3 - "$CASES_FILE" > "$ARTIFACT_DIR/cases.tsv" <<'PY'
import json
import sys

cases = json.load(open(sys.argv[1], encoding="utf-8-sig"))
for case in cases:
    print("\t".join([case["name"], case["target"], case["prompt"]]))
PY

    local case_index=0
    local case_name case_target case_prompt flow_base create_body flow_id
    local flow_status started deadline duration
    while IFS=$'\t' read -r case_name case_target case_prompt; do
        [[ -n "$case_name" ]] || continue

        flow_base=$((flow_id_base + case_index * 100))
        psql_q "ALTER SEQUENCE flows_id_seq RESTART WITH ${flow_base};" >/dev/null \
            || die "case $case_name: could not reserve flow id base $flow_base"

        echo "==> case $case_name ($case_target)"
        create_body="$(python3 -c 'import json,sys; print(json.dumps({"input": sys.argv[1], "provider": "custom"}))' "$case_prompt")"
        api POST /flows/ "$create_body"
        [[ "$API_STATUS" == "201" ]] || die "case $case_name: create flow failed: HTTP $API_STATUS $API_BODY"
        flow_id="$(json_field "$API_BODY" "d['data']['id']")"
        [[ -n "$flow_id" ]] || die "case $case_name: create flow returned no id: $API_BODY"
        printf '%s\n' "$flow_id" >> "$ARTIFACT_DIR/flow_ids.txt"
        if [[ "$flow_id" != "$flow_base" ]]; then
            echo "    warning: flow id $flow_id differs from the reserved base $flow_base" >&2
        fi

        started=$(date +%s)
        deadline=$((started + POLL_TIMEOUT))
        flow_status=""
        while :; do
            flow_status="$(psql_q "SELECT status::text FROM flows WHERE id = ${flow_id};" 2>/dev/null || true)"
            case "$flow_status" in
                waiting | finished | failed) break ;;
            esac
            if (( $(date +%s) >= deadline )); then
                flow_status="timeout"
                break
            fi
            sleep 2
        done
        duration=$(( $(date +%s) - started ))

        python3 - "$ARTIFACT_DIR/meta/${case_name}.json" "$case_name" "$flow_id" "$flow_status" "$duration" <<'PY'
import json
import sys

path, name, flow_id, status, duration = sys.argv[1:6]
payload = {
    "name": name,
    "flow_id": int(flow_id) if flow_id.isdigit() else None,
    "flow_status": status,
    "duration_seconds": int(duration),
    "error": None,
}
if status not in ("waiting", "finished"):
    payload["error"] = f"flow did not reach a terminal state (last={status})"
with open(path, "w", encoding="utf-8") as handle:
    json.dump(payload, handle)
PY

        if [[ "$flow_status" == "waiting" || "$flow_status" == "finished" ]]; then
            psql_q "
                SELECT json_build_object(
                    'flow', (
                        SELECT row_to_json(f)
                        FROM (SELECT id, status::text AS status, title FROM flows WHERE id = ${flow_id}) f
                    ),
                    'toolcalls', (
                        SELECT COALESCE(json_agg(row_to_json(t)), '[]'::json)
                        FROM (
                            SELECT id, name, status::text AS status, args, result, task_id, subtask_id
                            FROM toolcalls WHERE flow_id = ${flow_id} ORDER BY id
                        ) t
                    ),
                    'tasks', (
                        SELECT COALESCE(json_agg(row_to_json(t)), '[]'::json)
                        FROM (
                            SELECT id, status::text AS status, title, result
                            FROM tasks WHERE flow_id = ${flow_id} ORDER BY id
                        ) t
                    ),
                    'msgchains', (
                        SELECT COALESCE(json_agg(row_to_json(t)), '[]'::json)
                        FROM (
                            SELECT id, type::text AS type, usage_in, usage_out, chain
                            FROM msgchains WHERE flow_id = ${flow_id} ORDER BY id
                        ) t
                    )
                )::text;
            " > "$ARTIFACT_DIR/snapshots/${case_name}.json" \
                || die "case $case_name: could not snapshot flow $flow_id"
            echo "    flow $flow_id settled at '$flow_status' in ${duration}s"
        else
            echo "    flow $flow_id did not settle (last='$flow_status', ${duration}s)" >&2
        fi

        case_index=$((case_index + 1))
    done < "$ARTIFACT_DIR/cases.tsv"

    local finished_at
    finished_at="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
    echo
    echo "==> scorecard"

    set +e
    python3 "$EVAL_DIR/evaluate.py" \
        --cases "$CASES_FILE" \
        --artifacts "$ARTIFACT_DIR" \
        --results-json "$RESULTS_JSON" \
        --results-md "$RESULTS_MD" \
        --project "$PROJECT" \
        --llm "$LLM_MODE" \
        --started-at "$STARTED_AT" \
        --finished-at "$finished_at"
    local eval_code=$?
    set -e

    return "$eval_code"
}

# Run the suite in a subshell so `die`/`set -e` can stop it without skipping
# cleanup, then keep the subshell's status: an EXIT trap cannot carry a non-zero
# status through a bash function here (it reports 0), and losing the status would
# turn a red suite green.
set +e
( run_suite )
SUITE_STATUS=$?
set -e

cleanup

echo
if (( SUITE_STATUS == 0 )); then
    echo "eval: PASS (project $PROJECT)"
else
    echo "eval: FAIL (project $PROJECT)" >&2
fi

exit "$SUITE_STATUS"
