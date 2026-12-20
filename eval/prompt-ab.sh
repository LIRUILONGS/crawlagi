#!/usr/bin/env bash
# Compare crawler prompt variants across models with repeats. The probe is the
# only component that talks to a model; this script builds it once, runs every
# model x variant x repeat cell against one target, and ranks the variants.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="$(cd "$SCRIPT_DIR/.." && pwd)"

SHIPPED="backend/pkg/templates/prompts/crawler.tmpl"
DEFAULT_TARGET="http://127.0.0.1:8099/"
FIXTURE_NAME="prompt-ab-fixture"

MODELS="${MODELS:-deepseek-v4-flash}"
REPEATS="${REPEATS:-1}"
TARGET="${TARGET:-$DEFAULT_TARGET}"
SELF_CHECK="${SELF_CHECK:-0}"

if [[ "${1:-}" == "--self-check" ]]; then
    SELF_CHECK=1
elif [[ $# -gt 0 ]]; then
    echo "usage: [MODELS='...'] [VARIANTS='...'] [REPEATS=n] [TARGET=...] bash eval/prompt-ab.sh [--self-check]" >&2
    exit 2
fi

if ! [[ "$REPEATS" =~ ^[0-9]+$ ]] || (( REPEATS < 1 )); then
    echo "prompt-ab: REPEATS must be a positive integer, got '$REPEATS'" >&2
    exit 2
fi

if [[ -n "${VARIANTS:-}" ]]; then
    read -r -a variant_paths <<< "$VARIANTS"
else
    variant_paths=("$SHIPPED")
    shopt -s nullglob
    for file in "$REPO"/eval/prompts/*.tmpl; do
        variant_paths+=("${file#"$REPO"/}")
    done
    shopt -u nullglob
fi

read -r -a model_list <<< "$MODELS"
if (( ${#model_list[@]} == 0 )); then
    echo "prompt-ab: MODELS is empty" >&2
    exit 2
fi
if (( ${#variant_paths[@]} == 0 )); then
    echo "prompt-ab: VARIANTS is empty and eval/prompts/*.tmpl matched nothing" >&2
    exit 2
fi

declare -A label_seen=()
variant_labels=()
for index in "${!variant_paths[@]}"; do
    path="${variant_paths[$index]}"
    if [[ -f "$REPO/$path" ]]; then
        :
    elif [[ -f "$path" ]]; then
        path="$(cd "$(dirname "$path")" && pwd)/$(basename "$path")"
        variant_paths[$index]="$path"
    else
        echo "prompt-ab: variant not found: $path" >&2
        exit 2
    fi

    label="$(basename "$path" .tmpl)"
    base="$label"
    suffix=2
    while [[ -n "${label_seen[$label]:-}" ]]; do
        label="$base#$suffix"
        suffix=$((suffix + 1))
    done
    label_seen[$label]=1
    variant_labels+=("$label")
done

aggregate() {
    local prefix="$1"
    shift
    AB_MODELS="${AB_MODELS:-}" \
    AB_VARIANTS="${AB_VARIANTS:-}" \
    AB_TARGET="${AB_TARGET:-}" \
    AB_REPEATS="${AB_REPEATS:-1}" \
    AB_EXPECT="${AB_EXPECT:-}" \
        python3 - "$prefix" "$@" <<'PY'
import json
import os
import sys
from collections import defaultdict
from datetime import datetime, timezone
from pathlib import Path

prefix = sys.argv[1]
summary_paths = sys.argv[2:]

models = [line.strip() for line in os.environ.get("AB_MODELS", "").splitlines() if line.strip()]
variants = []
for line in os.environ.get("AB_VARIANTS", "").splitlines():
    if "|" in line:
        label, path = line.split("|", 1)
        variants.append((label.strip(), path.strip()))
label_by_path = {path: label for label, path in variants}
configured_labels = {label for label, _ in variants}


def load_runs(paths):
    runs = []
    for raw in paths:
        try:
            data = json.loads(Path(raw).read_text(encoding="utf-8"))
        except (OSError, json.JSONDecodeError) as exc:
            print(f"prompt-ab: skipping unreadable summary {raw}: {exc}", file=sys.stderr)
            continue
        if isinstance(data, dict):
            data = [data]
        if not isinstance(data, list):
            continue
        runs.extend(item for item in data if isinstance(item, dict))
    return runs


def path_stem(value):
    normalized = str(value).replace("\\", "/").rstrip("/")
    name = normalized.rsplit("/", 1)[-1]
    return name[:-5] if name.endswith(".tmpl") else name


def label_of(run):
    prompt = str(run.get("prompt", ""))
    if prompt in label_by_path:
        return label_by_path[prompt]
    stem = path_stem(prompt)
    for label, path in variants:
        if path_stem(path) == stem:
            return label
    return stem or "unknown"


def number(value):
    try:
        return float(value)
    except (TypeError, ValueError):
        return 0.0


def mean(values):
    return round(sum(values) / len(values), 3) if values else 0.0


def metrics(runs):
    count = len(runs)
    exits = {"0": 0, "2": 0, "3": 0}
    for run in runs:
        key = str(run.get("exit"))
        if key in exits:
            exits[key] += 1
    return {
        "runs": count,
        "crawl_first": round(sum(1 for run in runs if run.get("first_tool") == "crawl") / count, 3)
        if count
        else 0.0,
        "keywords_mean": mean([number(run.get("keywords")) for run in runs]),
        "turns_mean": mean([number(run.get("turns")) for run in runs]),
        "issues_mean": mean([len(run.get("payload_issues") or []) for run in runs]),
        "exits": exits,
    }


runs = load_runs(summary_paths)

by_cell = defaultdict(list)
by_variant = defaultdict(list)
for run in runs:
    label = label_of(run)
    by_cell[(str(run.get("model", "")), label)].append(run)
    by_variant[label].append(run)

unknown = sorted({label_of(run) for run in runs} - configured_labels)
for label in unknown:
    print(f"prompt-ab: ignoring runs for unconfigured variant {label}", file=sys.stderr)

if not models:
    models = sorted({str(run.get("model", "")) for run in runs})
if not variants:
    variants = [(label, label) for label in sorted({label_of(run) for run in runs})]

cell_rows = []
for model in models:
    for label, _ in variants:
        row = {"model": model, "variant": label}
        row.update(metrics(by_cell.get((model, label), [])))
        cell_rows.append(row)

verdict_rows = []
for label, _ in variants:
    row = {"variant": label}
    row.update(metrics(by_variant.get(label, [])))
    verdict_rows.append(row)

ranked = sorted(
    (row for row in verdict_rows if row["runs"] > 0),
    key=lambda row: (-row["crawl_first"], -row["keywords_mean"], row["turns_mean"], row["variant"]),
)
unranked = sorted((row for row in verdict_rows if row["runs"] == 0), key=lambda row: row["variant"])
ordered = ranked + unranked
for position, row in enumerate(ordered, start=1):
    row["rank"] = position if row["runs"] > 0 else None

best = ranked[0]["variant"] if ranked else ""
recommendation = (
    f"Recommendation: use {best} (ranked first on crawl_first, keywords_mean, turns_mean)."
    if best
    else "Recommendation: no completed runs; fix the harness before comparing variants."
)
ok = any(row["exits"]["0"] > 0 for row in cell_rows)


def display_rows(rows):
    rendered = []
    for row in rows:
        rendered.append(
            [
                str(row.get("model", "-")),
                row["variant"],
                str(row["runs"]),
                f'{row["crawl_first"]:.2f}',
                f'{row["keywords_mean"]:.2f}',
                f'{row["turns_mean"]:.2f}',
                f'{row["issues_mean"]:.2f}',
                f'{row["exits"]["0"]}/{row["exits"]["2"]}/{row["exits"]["3"]}',
            ]
        )
    return rendered


def verdict_display_rows(rows):
    rendered = []
    for row in rows:
        rendered.append(
            [
                "-" if row["rank"] is None else str(row["rank"]),
                row["variant"],
                str(row["runs"]),
                f'{row["crawl_first"]:.2f}',
                f'{row["keywords_mean"]:.2f}',
                f'{row["turns_mean"]:.2f}',
                f'{row["issues_mean"]:.2f}',
                f'{row["exits"]["0"]}/{row["exits"]["2"]}/{row["exits"]["3"]}',
            ]
        )
    return rendered


def text_table(headers, rows):
    widths = [len(header) for header in headers]
    for row in rows:
        for index, cell in enumerate(row):
            widths[index] = max(widths[index], len(str(cell)))
    lines = ["  ".join(str(header).ljust(widths[index]) for index, header in enumerate(headers))]
    lines.append("  ".join("-" * width for width in widths))
    for row in rows:
        lines.append("  ".join(str(cell).ljust(widths[index]) for index, cell in enumerate(row)))
    return "\n".join(lines)


def markdown_table(headers, rows):
    lines = ["| " + " | ".join(headers) + " |", "|" + "|".join("---" for _ in headers) + "|"]
    for row in rows:
        lines.append("| " + " | ".join(str(cell) for cell in row) + " |")
    return "\n".join(lines)


cell_headers = [
    "model",
    "variant",
    "runs",
    "crawl_first",
    "keywords_mean",
    "turns_mean",
    "issues_mean",
    "exits(0/2/3)",
]
verdict_headers = ["rank"] + cell_headers[1:]

print("Prompt A/B matrix")
print(f"models: {', '.join(models)}")
print(f"variants: {', '.join(label for label, _ in variants)}")
print(f"target: {os.environ.get('AB_TARGET', '')}  repeats: {os.environ.get('AB_REPEATS', '1')}")
print()
print("Per cell:")
print(text_table(cell_headers, display_rows(cell_rows)))
print()
print("Variant verdict (across models):")
print(text_table(verdict_headers, verdict_display_rows(ordered)))
print()
print(recommendation)

document = {
    "generated_at": datetime.now(timezone.utc).isoformat(timespec="seconds").replace("+00:00", "Z"),
    "target": os.environ.get("AB_TARGET", ""),
    "repeats": int(os.environ.get("AB_REPEATS", "1") or 1),
    "models": models,
    "variants": [label for label, _ in variants],
    "cells": cell_rows,
    "verdict": ordered,
    "recommendation": best,
    "ok": ok,
}

markdown = [
    "# Prompt A/B results",
    "",
    f"Generated: {document['generated_at']}",
    "",
    f"Models: {', '.join(models)}  ",
    f"Variants: {', '.join(document['variants'])}  ",
    f"Target: {document['target']}  ",
    f"Repeats: {document['repeats']}",
    "",
    "## Per cell",
    "",
    markdown_table(cell_headers, display_rows(cell_rows)),
    "",
    "## Variant verdict",
    "",
    markdown_table(verdict_headers, verdict_display_rows(ordered)),
    "",
    f"**{recommendation}**",
    "",
]

md_path = prefix + ".md"
json_path = prefix + ".json"
Path(md_path).write_text("\n".join(markdown), encoding="utf-8")
Path(json_path).write_text(json.dumps(document, indent=2) + "\n", encoding="utf-8")
print(f"\nprompt-ab: wrote {md_path} and {json_path}")

expected = os.environ.get("AB_EXPECT", "")
if expected:
    if best != expected:
        print(f"prompt-ab: self-check failed: recommendation is {best or 'none'}, want {expected}", file=sys.stderr)
        sys.exit(1)
    if not ok:
        print("prompt-ab: self-check failed: no canned cell reached exit 0", file=sys.stderr)
        sys.exit(1)

sys.exit(0 if ok else 1)
PY
}

if [[ "$SELF_CHECK" == "1" ]]; then
    work="$(mktemp -d)"
    trap 'rm -rf "$work"' EXIT

    python3 - "$work" <<'PY'
import json
import sys
from pathlib import Path

out = Path(sys.argv[1])
target = "http://127.0.0.1:8099/"


def run(model, label, first_tool, keywords, turns):
    return {
        "model": model,
        "prompt": f"eval/prompts/{label}.tmpl",
        "prompt_sha256": "0" * 64,
        "target": target,
        "exit": 0,
        "first_tool": first_tool,
        "crawl_calls": 1,
        "turns": turns,
        "deviations": 0,
        "gate_refusals": 0,
        "keywords": keywords,
        "payload_issues": [],
        "pages_collected": 5,
        "duration_s": 1.25,
        "started_at": "2026-01-01T00:00:00Z",
    }


cases = {
    "alpha": [("m-one", "crawl", 5, 3), ("m-two", "crawl", 4, 3)],
    "beta": [("m-one", "crawl", 3, 4), ("m-two", "crawl", 3, 4)],
    "gamma": [("m-one", "collect_result", 6, 5), ("m-two", "collect_result", 6, 5)],
}
for label, rows in cases.items():
    payload = [
        run(model, label, first_tool, keywords, turns)
        for _ in range(2)
        for model, first_tool, keywords, turns in rows
    ]
    (out / f"{label}.json").write_text(json.dumps(payload, indent=2) + "\n", encoding="utf-8")
PY

    AB_MODELS=$'m-one\nm-two'
    AB_VARIANTS=$'alpha|eval/prompts/alpha.tmpl\nbeta|eval/prompts/beta.tmpl\ngamma|eval/prompts/gamma.tmpl'
    AB_TARGET="$TARGET"
    AB_REPEATS="2"
    AB_EXPECT="alpha"

    aggregate "$work/results" "$work/alpha.json" "$work/beta.json" "$work/gamma.json"
    exit 0
fi

for name in LLM_SERVER_URL LLM_SERVER_KEY; do
    if [[ -z "${!name:-}" ]]; then
        echo "prompt-ab: $name is required to call a model" >&2
        exit 1
    fi
done

GO_BIN="${GO:-}"
if [[ -z "$GO_BIN" ]]; then
    if command -v go >/dev/null 2>&1; then
        GO_BIN="go"
    elif [[ -x "/mnt/c/Program Files/Go/bin/go.exe" ]]; then
        GO_BIN="/mnt/c/Program Files/Go/bin/go.exe"
    elif [[ -x "/c/Program Files/Go/bin/go.exe" ]]; then
        GO_BIN="/c/Program Files/Go/bin/go.exe"
    else
        echo "prompt-ab: no go binary found; install Go or set GO" >&2
        exit 1
    fi
fi

CONVERT_PATHS=0
CONVERT_CMD=""
case "$GO_BIN" in
    *.exe)
        CONVERT_PATHS=1
        case "$(uname -s)" in
            MINGW* | MSYS* | CYGWIN*) CONVERT_CMD="cygpath -w" ;;
            *) CONVERT_CMD="wslpath -w" ;;
        esac
        ;;
esac

to_host_path() {
    if (( CONVERT_PATHS )); then
        # shellcheck disable=SC2086
        $CONVERT_CMD "$1"
    else
        printf '%s' "$1"
    fi
}

PROBE="$REPO/build/crawlprobe.exe"
mkdir -p "$REPO/build"
echo "prompt-ab: building $PROBE"
if (( CONVERT_PATHS )); then
    (cd "$REPO/backend" && "$GO_BIN" build -o "$(to_host_path "$PROBE")" ./cmd/crawlprobe)
else
    (cd "$REPO/backend" && "$GO_BIN" build -o "$PROBE" ./cmd/crawlprobe)
fi

target_answers() {
    curl -fsS -o /dev/null --max-time 3 "$TARGET" >/dev/null 2>&1
}

if ! target_answers; then
    if [[ "$TARGET" != "$DEFAULT_TARGET" ]]; then
        echo "prompt-ab: TARGET $TARGET does not answer; start it yourself or leave TARGET unset to use the bundled fixture" >&2
        exit 1
    fi

    fixture_src="$REPO/eval/fixture"
    case "$(uname -s)" in
        MINGW* | MSYS* | CYGWIN*) fixture_src="$(cygpath -w "$fixture_src")" ;;
    esac

    if [[ -n "$(docker ps --filter "name=^${FIXTURE_NAME}$" --format '{{.Names}}' 2>/dev/null)" ]]; then
        echo "prompt-ab: reusing running fixture container $FIXTURE_NAME"
    elif [[ -n "$(docker ps -a --filter "name=^${FIXTURE_NAME}$" --format '{{.Names}}' 2>/dev/null)" ]]; then
        echo "prompt-ab: starting existing fixture container $FIXTURE_NAME"
        docker start "$FIXTURE_NAME" >/dev/null
    else
        echo "prompt-ab: starting fixture on $DEFAULT_TARGET (left running afterwards)"
        MSYS_NO_PATHCONV=1 docker run -d --name "$FIXTURE_NAME" \
            -p 127.0.0.1:8099:8099 \
            -v "${fixture_src}:/site:ro" \
            -w /site crawlagi/toolbox:latest python3 -m http.server 8099 >/dev/null
    fi

    for _ in $(seq 1 30); do
        if target_answers; then
            break
        fi
        sleep 1
    done
    if ! target_answers; then
        echo "prompt-ab: fixture did not answer at $TARGET" >&2
        docker logs --tail 20 "$FIXTURE_NAME" >&2 || true
        exit 1
    fi
fi

work="$(mktemp -d "$REPO/build/prompt-ab.XXXXXX")"
trap 'rm -rf "$work"' EXIT
summary_files=()
attempts=0
probe_wslenv="LLM_SERVER_URL:LLM_SERVER_KEY:LLM_SERVER_MODEL"
if [[ -n "${WSLENV:-}" ]]; then
    probe_wslenv="$WSLENV:$probe_wslenv"
fi

for model in "${model_list[@]}"; do
    for index in "${!variant_paths[@]}"; do
        label="${variant_labels[$index]}"
        path="${variant_paths[$index]}"
        if [[ "$path" == /* ]]; then
            probe_prompt="$(to_host_path "$path")"
        else
            probe_prompt="$path"
        fi
        for repeat in $(seq 1 "$REPEATS"); do
            attempts=$((attempts + 1))
            safe_model="${model//[^A-Za-z0-9._-]/_}"
            safe_label="${label//[^A-Za-z0-9._-]/_}"
            summary_path="$work/${safe_model}.${safe_label}.${repeat}.json"
            probe_summary="$(to_host_path "$summary_path")"

            status=0
            (
                cd "$REPO"
                WSLENV="$probe_wslenv" LLM_SERVER_MODEL="$model" "$PROBE" \
                    -target "$TARGET" \
                    -prompt "$probe_prompt" \
                    -summary "$probe_summary" \
                    -max-turns 8 \
                    -max-pages 5 \
                    -quiet
            ) || status=$?

            if [[ -f "$summary_path" ]]; then
                summary_files+=("$summary_path")
                echo "prompt-ab: model=$model variant=$label repeat=$repeat exit=$status"
            else
                echo "prompt-ab: model=$model variant=$label repeat=$repeat exit=$status, no summary written" >&2
            fi
        done
    done
done

models_env=""
for model in "${model_list[@]}"; do
    models_env+="$model"$'\n'
done
variants_env=""
for index in "${!variant_paths[@]}"; do
    variants_env+="${variant_labels[$index]}|${variant_paths[$index]}"$'\n'
done

AB_MODELS="$models_env"
AB_VARIANTS="$variants_env"
AB_TARGET="$TARGET"
AB_REPEATS="$REPEATS"
AB_EXPECT=""

agg_status=0
aggregate "$REPO/eval/prompt-ab-results" ${summary_files[@]+"${summary_files[@]}"} || agg_status=$?

if (( agg_status != 0 )); then
    echo "prompt-ab: broken harness: no model x variant cell reached exit 0 in $attempts attempt(s)" >&2
fi
exit "$agg_status"
