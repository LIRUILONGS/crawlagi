#!/usr/bin/env bash
# Builds the per-campaign sandbox image and proves its tooling in a throwaway container.
# Exits non-zero when the build fails or when any smoke check fails.
#
# Usage: bash scripts/build-sandbox.sh
#        SANDBOX_IMAGE=registry.example/crawlagi/toolbox:dev bash scripts/build-sandbox.sh
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CONTEXT="$REPO_ROOT/docker/sandbox"
IMAGE="${SANDBOX_IMAGE:-crawlagi/toolbox:latest}"

if [ ! -f "$CONTEXT/Dockerfile" ]; then
    echo "build-sandbox: no Dockerfile at $CONTEXT" >&2
    exit 1
fi

echo "==> building $IMAGE from $CONTEXT"
docker build --tag "$IMAGE" "$CONTEXT"

size_bytes="$(docker image inspect "$IMAGE" --format '{{.Size}}')"
size_human="$(docker images --format '{{.Size}}' "$IMAGE" | head -n 1)"
size_mib=$((size_bytes / 1048576))

echo
echo "==> image $IMAGE is $size_human ($size_bytes bytes, ${size_mib} MiB)"
if [ "$size_bytes" -gt 900000000 ]; then
    echo "warning: $size_human exceeds the ~900 MB budget for the sandbox image" >&2
fi

echo
echo "==> smoke test in a throwaway container"
if ! docker run --rm -i "$IMAGE" bash -s <<'SMOKE'
set -uo pipefail

failures=0
checks=0

ok() {
    checks=$((checks + 1))
    printf '  ok    %s\n' "$1"
}

bad() {
    checks=$((checks + 1))
    failures=$((failures + 1))
    printf '  FAIL  %s\n' "$1"
    if [ -n "${2:-}" ]; then
        printf '        %s\n' "$2"
    fi
}

check_cmd() {
    label="$1"
    shift
    if out="$("$@" 2>&1)"; then
        if [ -n "$out" ]; then
            ok "$label — ${out%%$'\n'*}"
        else
            ok "$label"
        fi
    else
        bad "$label" "${out:-no output}"
    fi
}

# Import checks print nothing on success. Re-running them on failure keeps the traceback
# as the diagnostic, while a package's own warnings do not become the check's headline.
check_quiet() {
    label="$1"
    shift
    if "$@" >/dev/null 2>&1; then
        ok "$label"
    else
        bad "$label" "$("$@" 2>&1 | tail -n 5)"
    fi
}

echo "identity and filesystem"
printf '  uid=%s user=%s home=%s workdir=%s\n' "$(id -u)" "$(id -un)" "$HOME" "$PWD"

if [ "$(id -u)" -eq 1000 ] && [ "$(id -un)" = "crawler" ]; then
    ok "runs as crawler (uid 1000)"
else
    bad "runs as crawler (uid 1000)"
fi

if [ "$HOME" = "/home/crawler" ]; then
    ok "HOME is /home/crawler"
else
    bad "HOME is /home/crawler" "$HOME"
fi

if [ "$PWD" = "/workspace" ]; then
    ok "WORKDIR is /workspace"
else
    bad "WORKDIR is /workspace" "$PWD"
fi

for dir in /workspace "$HOME"; do
    if touch "$dir/.smoke-write" 2>/dev/null; then
        rm -f "$dir/.smoke-write"
        ok "writable $dir"
    else
        bad "writable $dir"
    fi
done

echo
echo "python"
check_cmd "python3 --version" python3 --version
check_cmd "interpreter is 3.12" python3 -c "import sys; assert sys.version_info[:2] == (3, 12), sys.version"
check_quiet "import requests, httpx, bs4, lxml, trafilatura, readability, jieba, pandas, openpyxl, yaml, tldextract" python3 -c "import requests, httpx, bs4, lxml, trafilatura, readability, jieba, pandas, openpyxl, yaml, tldextract"
check_quiet "import urllib3, charset_normalizer, html5lib" python3 -c "import urllib3, charset_normalizer, html5lib"
check_cmd "pip" python3 -m pip --version
check_cmd "pip --user target is writable" python3 -c "import os, site; p = site.getusersitepackages(); os.makedirs(p, exist_ok=True); open(os.path.join(p, '.smoke'), 'w').close()"
check_cmd "ssl default context loads the CA bundle" python3 -c "import ssl; ssl.create_default_context()"

echo
echo "command line"
check_cmd "curl --version" curl --version
check_cmd "wget --version" wget --version
check_cmd "jq --version" jq --version
check_cmd "git --version" git --version
check_cmd "rg --version" rg --version
check_cmd "sqlite3 --version" sqlite3 --version
check_cmd "tidy -v" tidy -v
check_cmd "file --version" file --version
check_cmd "less --version" less --version
check_cmd "unzip -v" unzip -v
check_cmd "xz --version" xz --version
check_cmd "gpg --version" gpg --version
check_cmd "xmllint --version" xmllint --version

echo
echo "functional checks"
check_cmd "jq filters JSON" bash -c 'printf "{\"a\":1}" | jq -e ".a == 1" >/dev/null'
check_cmd "sqlite3 executes SQL" bash -c 'sqlite3 :memory: "select 1;" | grep -qx 1'
check_cmd "xmllint evaluates XPath" bash -c 'printf "<r><a>1</a></r>" | xmllint --xpath "string(/r/a)" - | grep -qx 1'
check_cmd "rg searches text" bash -c 'printf "alpha\nbeta\n" | rg -q "^beta$"'
check_cmd "git commits" bash -c 'd=$(mktemp -d) && git -C "$d" init -q && git -C "$d" config user.email smoke@example.invalid && git -C "$d" config user.name smoke && touch "$d/a" && git -C "$d" add a && git -C "$d" commit -qm smoke'

echo
echo "node"
if node_version="$(node --version 2>&1)" && npm_version="$(npm --version 2>&1)"; then
    ok "node --version && npm --version — node ${node_version}, npm ${npm_version}"
else
    bad "node --version && npm --version" "${node_version:-} ${npm_version:-}"
fi
check_cmd "node executes JavaScript" node -e "console.log(JSON.parse('[1,2]').length)"

echo
echo "assets and optional tools"
check_cmd "DejaVu Sans font present" test -f /usr/share/fonts/truetype/dejavu/DejaVuSans.ttf
check_cmd "CA bundle present" test -s /etc/ssl/certs/ca-certificates.crt

if command -v pup >/dev/null 2>&1; then
    if pup_out="$(printf '<div><p class="lead">hello</p></div>' | pup 'p.lead text{}' 2>&1)" && [ "$pup_out" = "hello" ]; then
        ok "pup parses HTML ($(command -v pup))"
    else
        bad "pup parses HTML" "$pup_out"
    fi
else
    printf '  skip  pup is not installed (optional release binary)\n'
fi

echo
echo "trafilatura extraction"
traf_err="$(mktemp)"
traf_out="$(python3 - 2>"$traf_err" <<'PY'
import trafilatura

html = """<!doctype html>
<html>
  <head><title>Collection budget</title></head>
  <body>
    <article>
      <h1>Collection budget</h1>
      <p>The crawler stops when its page budget is spent, not when a model asks for one more page.</p>
      <p>A campaign that outlives its budget was never scoped. The frontier is breadth-first, deduplicated by canonical URL, and refuses off-host redirects.</p>
      <p>Every accepted page is recorded with a status, a content hash and the depth that discovered it.</p>
    </article>
  </body>
</html>
"""

text = trafilatura.extract(html)
if not text:
    raise SystemExit("trafilatura extracted no text")
expected = "The crawler stops when its page budget is spent, not when a model asks for one more page."
if expected not in text:
    raise SystemExit("expected sentence missing from extraction: " + repr(text))
print(text)
PY
)"
traf_status=$?

expected="The crawler stops when its page budget is spent, not when a model asks for one more page."
if [ "$traf_status" -eq 0 ] && grep -qF "$expected" <<<"$traf_out"; then
    ok "extracts the expected sentence — $(head -n 1 <<<"$traf_out")"
else
    traf_detail="$(cat "$traf_err")"
    [ -n "$traf_detail" ] || traf_detail="$traf_out"
    bad "extracts the expected sentence" "$traf_detail"
fi
rm -f "$traf_err"

echo
if [ "$failures" -ne 0 ]; then
    printf 'smoke test: %d of %d checks failed\n' "$failures" "$checks" >&2
    exit 1
fi
printf 'smoke test: all %d checks passed\n' "$checks"
SMOKE
then
    echo "build-sandbox: smoke test failed" >&2
    exit 1
fi

echo
echo "==> checking that the default command keeps the container alive"
container_id="$(docker run --detach "$IMAGE")"
cleanup() {
    docker rm --force "$container_id" >/dev/null 2>&1 || true
}
trap cleanup EXIT INT TERM

sleep 2
state="$(docker inspect --format '{{.State.Running}}' "$container_id")"
if [ "$state" != "true" ]; then
    echo "  FAIL  container exited: $(docker logs "$container_id" 2>&1 | tail -n 5)" >&2
    exit 1
fi
echo "  ok    container still running after 2s (CMD tail -f /dev/null)"

cleanup
trap - EXIT INT TERM

echo
echo "==> $IMAGE is ready"
