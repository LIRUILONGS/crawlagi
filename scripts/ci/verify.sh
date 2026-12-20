#!/usr/bin/env bash
# One command that decides whether CrawlAGI is shippable.
#
#   bash scripts/ci/verify.sh              # all gates
#   bash scripts/ci/verify.sh --quick      # gates 1-6 (no Docker)
#   bash scripts/ci/verify.sh --no-docker  # gates 1-6 (no Docker)
#   bash scripts/ci/verify.sh --json out.json
#
# It prints one PASS/FAIL/SKIP line per gate and exits non-zero on any FAIL.
# SKIP is a truthful "this host cannot run the gate" (no Docker daemon, missing
# project images, or CGO_ENABLED=0 for a package whose tests need go-sqlite3);
# it is never a hidden success. Run it from any working directory.
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"

QUICK=0
NO_DOCKER=0
JSON_PATH=""

usage() {
    cat <<'EOF'
Usage: bash scripts/ci/verify.sh [--quick] [--no-docker] [--json <path>]

  --quick          run the code gates only (backend + frontend, gates 1-6)
  --no-docker      skip the docker gates (7-8); same as --quick in effect
  --json <path>    write a machine-readable summary as [{gate,status,detail}]
  -h, --help       show this help
EOF
}

die() {
    echo "verify: $*" >&2
    exit 2
}

while [ $# -gt 0 ]; do
    case "$1" in
        --quick)
            QUICK=1
            shift
            ;;
        --no-docker)
            NO_DOCKER=1
            shift
            ;;
        --json)
            [ $# -ge 2 ] || die "--json needs a path"
            JSON_PATH="$2"
            shift 2
            ;;
        --json=*)
            JSON_PATH="${1#*=}"
            shift
            ;;
        -h | --help)
            usage
            exit 0
            ;;
        *)
            echo "verify: unknown argument: $1" >&2
            usage >&2
            exit 2
            ;;
    esac
done

if [ "$QUICK" -eq 1 ]; then
    NO_DOCKER=1
fi

# ---------------------------------------------------------------------------
# Toolchain detection (no hard-coded absolute path unless the host needs it)
# ---------------------------------------------------------------------------

GO_BIN=""
if command -v go >/dev/null 2>&1; then
    GO_BIN="$(command -v go)"
else
    for candidate in \
        "/c/Program Files/Go/bin/go.exe" \
        "/mnt/c/Program Files/Go/bin/go.exe" \
        "C:/Program Files/Go/bin/go.exe" \
        "/usr/local/go/bin/go" \
        "/usr/lib/go/bin/go" \
        "/opt/go/bin/go" \
        "${GOROOT:-}/bin/go" \
        "${HOME:-}/go/bin/go"; do
        if [ -n "$candidate" ] && [ -x "$candidate" ]; then
            GO_BIN="$candidate"
            break
        fi
    done
fi

# The module pins this toolchain; keep the run reproducible whether the host's
# go is newer (downloads the pinned one) or already matches.
export GOTOOLCHAIN="${GOTOOLCHAIN:-go1.26.5}"

# gofmt must come from the *active toolchain*, not from whatever `gofmt` is on
# PATH: a newer host go can format differently from the pinned one and report
# false drift. Resolve GOROOT through the same go binary the gates use.
resolve_gofmt() {
    [ -n "$GO_BIN" ] || return 1
    local groot gbin go_dir
    groot="$("$GO_BIN" env GOROOT 2>/dev/null || true)"
    if [ -n "$groot" ] && command -v cygpath >/dev/null 2>&1; then
        groot="$(cygpath -u "$groot" 2>/dev/null || printf '%s' "$groot")"
    fi
    if [ -n "$groot" ]; then
        for gbin in "$groot/bin/gofmt" "$groot/bin/gofmt.exe"; do
            if [ -x "$gbin" ]; then
                printf '%s' "$gbin"
                return 0
            fi
        done
    fi
    go_dir="$(dirname "$GO_BIN")"
    for gbin in "$go_dir/gofmt" "$go_dir/gofmt.exe"; do
        if [ -x "$gbin" ]; then
            printf '%s' "$gbin"
            return 0
        fi
    done
    command -v gofmt 2>/dev/null && return 0
    return 1
}

GOFMT_BIN="$(resolve_gofmt || true)"

# ---------------------------------------------------------------------------
# Result bookkeeping
# ---------------------------------------------------------------------------

GATE_NAMES=()
GATE_STATUSES=()
GATE_DETAILS=()

sanitize() {
    printf '%s' "$1" | LC_ALL=C tr -cd '\11\12\15\40-\176' | tr '\r\n\t' '   ' | tr -s ' ' | sed 's/^ *//; s/ *$//' | cut -c1-1000
}

tail_detail() {
    printf '%s\n' "$1" | grep -v '^[[:space:]]*$' | tail -n 8 | tr '\n' ' '
}

join_by() {
    local sep="$1"
    shift
    local out=""
    local item
    for item in "$@"; do
        if [ -z "$out" ]; then
            out="$item"
        else
            out="$out$sep$item"
        fi
    done
    printf '%s' "$out"
}

record() {
    local name="$1" status="$2" detail="${3:-}"
    detail="$(sanitize "$detail")"
    GATE_NAMES+=("$name")
    GATE_STATUSES+=("$status")
    GATE_DETAILS+=("$detail")
    printf '%-4s %-34s %s\n' "$status" "$name" "$detail"
}

json_escape() {
    local s="$1"
    s="${s//\\/\\\\}"
    s="${s//\"/\\\"}"
    printf '%s' "$s"
}

write_json() {
    [ -n "$JSON_PATH" ] || return 0
    local dir
    dir="$(dirname "$JSON_PATH")"
    [ -d "$dir" ] || mkdir -p "$dir"
    local total="${#GATE_NAMES[@]}"
    local i
    {
        printf '[\n'
        for ((i = 0; i < total; i++)); do
            printf '  {"gate": "%s", "status": "%s", "detail": "%s"}' \
                "$(json_escape "${GATE_NAMES[$i]}")" \
                "$(json_escape "${GATE_STATUSES[$i]}")" \
                "$(json_escape "${GATE_DETAILS[$i]}")"
            if [ "$i" -lt $((total - 1)) ]; then
                printf ','
            fi
            printf '\n'
        done
        printf ']\n'
    } >"$JSON_PATH"
    echo "verify: wrote JSON summary to $JSON_PATH"
}

# ---------------------------------------------------------------------------
# Gate 1 — backend: gofmt over tracked files (generated fs.go excluded)
# ---------------------------------------------------------------------------

tracked_go_files() {
    git -C "$REPO_ROOT" ls-files -z -- '*.go' | while IFS= read -r -d '' f; do
        [ "$f" = "backend/cmd/installer/files/fs.go" ] && continue
        printf '%s\0' "$f"
    done
}

gate_gofmt() {
    local name="backend: gofmt"
    if [ -z "$GO_BIN" ] || [ -z "$GOFMT_BIN" ]; then
        record "$name" FAIL "go/gofmt not found; install Go or add it to PATH"
        return
    fi
    local out="" rc=0
    if out="$(cd "$REPO_ROOT" && tracked_go_files | xargs -0 -r -n 100 "$GOFMT_BIN" -l 2>&1)"; then
        rc=0
    else
        rc=$?
    fi
    out="$(sanitize "$out")"
    if [ -n "$out" ]; then
        record "$name" FAIL "unformatted: $out"
    elif [ "$rc" -ne 0 ]; then
        record "$name" FAIL "gofmt exited $rc"
    else
        record "$name" PASS "all tracked Go files formatted"
    fi
}

# ---------------------------------------------------------------------------
# Backend gates that need a working Go toolchain
# ---------------------------------------------------------------------------

gate_vet() {
    local name="backend: go vet ./..."
    if [ -z "$GO_BIN" ]; then
        record "$name" FAIL "go not found; install Go or add it to PATH"
        return
    fi
    local out="" rc=0
    if out="$(cd "$REPO_ROOT/backend" && "$GO_BIN" vet ./... 2>&1)"; then
        rc=0
    else
        rc=$?
    fi
    if [ "$rc" -eq 0 ]; then
        record "$name" PASS "go vet clean"
    else
        record "$name" FAIL "$(tail_detail "$out")"
    fi
}

gate_build() {
    local name="backend: go build ./..."
    if [ -z "$GO_BIN" ]; then
        record "$name" FAIL "go not found; install Go or add it to PATH"
        return
    fi
    local out="" rc=0
    if out="$(cd "$REPO_ROOT/backend" && "$GO_BIN" build ./... 2>&1)"; then
        rc=0
    else
        rc=$?
    fi
    if [ "$rc" -eq 0 ]; then
        record "$name" PASS "go build clean"
    else
        record "$name" FAIL "$(tail_detail "$out")"
    fi
}

# A package whose tests link go-sqlite3 cannot run under CGO_ENABLED=0: the
# driver ships a stub that compiles but errors at run time ("requires cgo").
# Those failures are an environment limit, not a regression, so they are SKIP.
package_needs_cgo() {
    local import_path="$1" dir
    case "$import_path" in
        crawlagi) dir="$REPO_ROOT/backend" ;;
        crawlagi/*) dir="$REPO_ROOT/backend/${import_path#crawlagi/}" ;;
        *) return 1 ;;
    esac
    [ -d "$dir" ] || return 1
    grep -rqE 'github\.com/mattn/go-sqlite3|github\.com/jinzhu/gorm/dialects/sqlite' "$dir" 2>/dev/null
}

gate_test() {
    local name="backend: go test ./... -count=1"
    if [ -z "$GO_BIN" ]; then
        record "$name" FAIL "go not found; install Go or add it to PATH"
        return
    fi

    local cgo_enabled
    cgo_enabled="$("$GO_BIN" env CGO_ENABLED 2>/dev/null || true)"

    local out="" rc=0
    if out="$(cd "$REPO_ROOT/backend" && "$GO_BIN" test ./... -count=1 2>&1)"; then
        rc=0
    else
        rc=$?
    fi
    if [ "$rc" -eq 0 ]; then
        record "$name" PASS "all Go packages passed (CGO_ENABLED=${cgo_enabled:-unknown})"
        return
    fi

    local -a failed_pkgs=()
    local line rest pkg
    while IFS= read -r line; do
        case "$line" in
            FAIL[[:space:]]*)
                rest="${line#FAIL}"
                rest="${rest#"${rest%%[![:space:]]*}"}"
                pkg="${rest%%[[:space:]]*}"
                [ -n "$pkg" ] && failed_pkgs+=("$pkg")
                ;;
        esac
    done <<<"$out"

    if [ "${#failed_pkgs[@]}" -eq 0 ]; then
        record "$name" FAIL "$(tail_detail "$out")"
        return
    fi

    local -a cgo_skipped=() real_failed=()
    local -A seen=()
    for pkg in "${failed_pkgs[@]}"; do
        [ -n "${seen[$pkg]:-}" ] && continue
        seen["$pkg"]=1
        if [ "$cgo_enabled" = "0" ] && package_needs_cgo "$pkg"; then
            cgo_skipped+=("$pkg")
        else
            real_failed+=("$pkg")
        fi
    done

    if [ "${#real_failed[@]}" -gt 0 ]; then
        local detail="failed: $(join_by ', ' "${real_failed[@]}")"
        if [ "${#cgo_skipped[@]}" -gt 0 ]; then
            detail="$detail; cgo-unavailable skip: $(join_by ', ' "${cgo_skipped[@]}")"
        fi
        record "$name" FAIL "$detail"
    elif [ "${#cgo_skipped[@]}" -gt 0 ]; then
        record "$name" SKIP "CGO_ENABLED=0, cgo-bound package(s) cannot run: $(join_by ', ' "${cgo_skipped[@]}")"
    else
        record "$name" FAIL "$(tail_detail "$out")"
    fi
}

# ---------------------------------------------------------------------------
# Frontend gates
# ---------------------------------------------------------------------------

frontend_ready() {
    if ! command -v pnpm >/dev/null 2>&1; then
        record "$1" FAIL "pnpm not found; install pnpm (corepack enable) and run pnpm install in frontend/"
        return 1
    fi
    if [ ! -d "$REPO_ROOT/frontend/node_modules" ]; then
        record "$1" FAIL "frontend/node_modules missing; run pnpm install in frontend/"
        return 1
    fi
    return 0
}

gate_frontend_code() {
    local name="frontend: typescript + lint + build"
    frontend_ready "$name" || return
    local step out rc
    for step in typescript lint build; do
        rc=0
        if out="$(cd "$REPO_ROOT/frontend" && pnpm run "$step" 2>&1)"; then
            rc=0
        else
            rc=$?
        fi
        if [ "$rc" -ne 0 ]; then
            record "$name" FAIL "pnpm run $step failed: $(tail_detail "$out")"
            return
        fi
    done
    record "$name" PASS "tsc, eslint and vite build succeeded"
}

gate_frontend_test() {
    local name="frontend: test (vitest)"
    frontend_ready "$name" || return
    local out="" rc=0
    if out="$(cd "$REPO_ROOT/frontend" && pnpm run test 2>&1)"; then
        rc=0
    else
        rc=$?
    fi
    if [ "$rc" -eq 0 ]; then
        record "$name" PASS "vitest suite passed"
    else
        record "$name" FAIL "$(tail_detail "$out")"
    fi
}

# ---------------------------------------------------------------------------
# Docker gates
# ---------------------------------------------------------------------------

docker_cli_ready() {
    command -v docker >/dev/null 2>&1
}

docker_daemon_ready() {
    docker info >/dev/null 2>&1
}

# Echo the images (of the arguments) that are not present locally.
missing_images() {
    local img
    for img in "$@"; do
        if ! docker image inspect "$img" >/dev/null 2>&1; then
            printf '%s\n' "$img"
        fi
    done
}

docker_precheck() {
    local name="$1"
    shift
    local images=("$@")
    if ! docker_cli_ready; then
        record "$name" SKIP "docker CLI not found"
        return 1
    fi
    if ! docker_daemon_ready; then
        record "$name" SKIP "docker daemon not reachable"
        return 1
    fi
    if ! docker compose version >/dev/null 2>&1; then
        record "$name" SKIP "docker compose v2 not available"
        return 1
    fi
    local missing
    missing="$(missing_images "${images[@]}")"
    if [ -n "$missing" ]; then
        record "$name" SKIP "required image(s) missing: $(join_by ', ' $missing)"
        return 1
    fi
    return 0
}

gate_e2e() {
    local name="docker: e2e"
    local images=(
        "liruilong/crawlagi:latest"
        "crawlagi/toolbox:latest"
        "pgvector/pgvector:pg17"
        "vxcontrol/scraper:latest"
        "bkimminich/juice-shop:latest"
        "vulnerables/web-dvwa:latest"
    )
    docker_precheck "$name" "${images[@]}" || return
    local out="" rc=0
    if out="$(cd "$REPO_ROOT" && bash scripts/dev/e2e-crawl.sh 2>&1)"; then
        rc=0
    else
        rc=$?
    fi
    if [ "$rc" -eq 0 ]; then
        record "$name" PASS "campaign ran end to end and the postgres assertions held"
    else
        record "$name" FAIL "$(tail_detail "$out")"
    fi
}

gate_eval() {
    local name="docker: eval"
    local images=(
        "liruilong/crawlagi:latest"
        "crawlagi/toolbox:latest"
        "pgvector/pgvector:pg17"
        "vxcontrol/scraper:latest"
        "node:24-alpine"
        "vulnerables/web-dvwa:latest"
        "bkimminich/juice-shop:latest"
        "nginx:1.25"
    )
    docker_precheck "$name" "${images[@]}" || return
    local out="" rc=0
    if out="$(cd "$REPO_ROOT" && bash eval/run.sh 2>&1)"; then
        rc=0
    else
        rc=$?
    fi
    if [ "$rc" -eq 0 ]; then
        record "$name" PASS "evaluation suite passed every threshold"
    else
        record "$name" FAIL "$(tail_detail "$out")"
    fi
}

# ---------------------------------------------------------------------------
# Main
# ---------------------------------------------------------------------------

echo "verify: repo=$REPO_ROOT"
echo "verify: go=${GO_BIN:-<not found>} gofmt=${GOFMT_BIN:-<not found>} GOTOOLCHAIN=$GOTOOLCHAIN"
echo

gate_gofmt
gate_vet
gate_build
gate_test
gate_frontend_code
gate_frontend_test

if [ "$NO_DOCKER" -eq 1 ]; then
    record "docker: e2e" SKIP "skipped by --quick/--no-docker"
    record "docker: eval" SKIP "skipped by --quick/--no-docker"
else
    gate_e2e
    gate_eval
fi

write_json

echo
echo "== verify summary =="
pass=0
fail=0
skip=0
for status in "${GATE_STATUSES[@]}"; do
    case "$status" in
        PASS) pass=$((pass + 1)) ;;
        FAIL) fail=$((fail + 1)) ;;
        SKIP) skip=$((skip + 1)) ;;
    esac
done
echo "PASS=$pass FAIL=$fail SKIP=$skip"

if [ "$fail" -gt 0 ]; then
    echo "verify: FAIL ($fail gate(s) failed)" >&2
    exit 1
fi
echo "verify: PASS"
exit 0
