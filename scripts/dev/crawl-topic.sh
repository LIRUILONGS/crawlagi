#!/usr/bin/env bash
# Start one collection campaign from the CLI and follow it to a terminal state.
#
#   BASE=https://127.0.0.1:8543 GOAL='...' SEEDS='https://a/,https://b/' bash scripts/dev/crawl-topic.sh
#
# Exits 0 when the campaign reaches a terminal state, 1 when the flow fails.
set -euo pipefail

BASE="${BASE:-https://127.0.0.1:8543}"
USER_MAIL="${USER_MAIL:-admin@crawlagi.com}"
USER_PASS="${USER_PASS:-admin}"
PROVIDER="${PROVIDER:-custom}"
GOAL="${GOAL:?set GOAL to the collection goal}"
SEEDS="${SEEDS:?set SEEDS to a comma-separated list of seed URLs}"
POLL_SECONDS="${POLL_SECONDS:-30}"
TIMEOUT_SECONDS="${TIMEOUT_SECONDS:-3600}"

jar="$(mktemp)"
trap 'rm -f "$jar"' EXIT

login_body="$(printf '{"mail":"%s","password":"%s"}' "$USER_MAIL" "$USER_PASS")"
code="$(curl -sk -o /dev/null -w '%{http_code}' --max-time 30 -X POST "$BASE/api/v1/auth/login" \
    -H 'Content-Type: application/json' --data-binary "$login_body" -c "$jar" -b "$jar")"
[[ "$code" == "200" ]] || { echo "login failed: HTTP $code" >&2; exit 1; }

input="$GOAL 种子站点：$SEEDS"
create_body="$(printf '%s' "$input" | python3 -c 'import json,sys; print(json.dumps({"input": sys.stdin.read(), "provider": sys.argv[1]}))' "$PROVIDER")"
response="$(curl -sk --max-time 60 -X POST "$BASE/api/v1/flows/" -H 'Content-Type: application/json' \
    --data-binary "$create_body" -c "$jar" -b "$jar")"
flow_id="$(printf '%s' "$response" | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["id"])')"
echo "flow=$flow_id created"

deadline=$(( $(date +%s) + TIMEOUT_SECONDS ))
while :; do
    status="$(curl -sk --max-time 20 -c "$jar" -b "$jar" "$BASE/api/v1/flows/$flow_id" \
        | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["status"])')"
    echo "[$(date +%H:%M:%S)] $status"
    case "$status" in
        finished|failed|waiting) break ;;
    esac
    (( $(date +%s) < deadline )) || { echo "timeout waiting for flow $flow_id" >&2; exit 1; }
    sleep "$POLL_SECONDS"
done

echo "campaign $flow_id settled at '$status'; open $BASE/flows/$flow_id"
