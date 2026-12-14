#!/usr/bin/env python3
"""Score one evaluation run against eval/cases.json.

run.sh owns the stack and the flows; this script owns the verdict. It reads the
per-case metadata and postgres snapshot run.sh wrote, applies the thresholds in
cases.json, prints the scorecard, writes results.json and results.md, and exits
non-zero when a case that is not marked expected_failure fails.
"""

from __future__ import annotations

import argparse
import json
import os
import sys
from datetime import datetime, timezone
from urllib.parse import urlparse

# Exact text of tools.GateClosedMessage in backend/pkg/tools/executor.go. A
# gated tool returns before its toolcall row is written, so the refusal survives
# only in the msgchain transcript.
GATE_CLOSED_MESSAGE = (
    "the gate is closed: call crawl first; the rest of the toolset opens after the first successful crawl"
)


def count_gate_messages(node) -> int:
    if isinstance(node, dict):
        total = 0
        for value in node.values():
            if isinstance(value, str):
                total += 1 if value.strip() == GATE_CLOSED_MESSAGE else 0
            else:
                total += count_gate_messages(value)
        return total
    if isinstance(node, list):
        return sum(count_gate_messages(value) for value in node)
    if isinstance(node, str):
        stripped = node.strip()
        if stripped == GATE_CLOSED_MESSAGE:
            return 1
        if stripped[:1] in ("[", "{"):
            try:
                return count_gate_messages(json.loads(node))
            except json.JSONDecodeError:
                return 0
    return 0


def load_json(path: str):
    # utf-8-sig tolerates a BOM when a caller produced cases.json with Windows
    # PowerShell; a plain UTF-8 file reads identically.
    with open(path, encoding="utf-8-sig") as handle:
        return json.load(handle)


def hostname(url: str) -> str:
    try:
        return (urlparse(url).hostname or "").lower()
    except ValueError:
        return ""


def as_object(value):
    if isinstance(value, dict):
        return value
    if isinstance(value, str):
        try:
            parsed = json.loads(value)
        except json.JSONDecodeError:
            return {}
        return parsed if isinstance(parsed, dict) else {}
    return {}


def parse_toolcall_result(toolcall):
    raw = toolcall.get("result")
    if not isinstance(raw, str) or not raw.strip():
        return None
    try:
        parsed = json.loads(raw)
    except json.JSONDecodeError:
        return None
    return parsed if isinstance(parsed, dict) else None


def evaluate_case(case, meta, snapshot):
    expect = case.get("expect") or {}
    checks = []

    def check(name, ok, detail):
        checks.append({"name": name, "ok": bool(ok), "detail": detail})

    status = (meta or {}).get("flow_status") or "missing"
    flow_id = (meta or {}).get("flow_id")
    duration = (meta or {}).get("duration_seconds")
    error = (meta or {}).get("error")

    terminal = status in ("waiting", "finished")
    check(
        "flow_terminal",
        terminal,
        f"flow {flow_id} status={status}" + (f" error={error}" if error else ""),
    )

    toolcalls = (snapshot or {}).get("toolcalls") or []
    tasks = (snapshot or {}).get("tasks") or []
    msgchains = (snapshot or {}).get("msgchains") or []

    crawl_calls = [tc for tc in toolcalls if tc.get("name") == "crawl"]
    collect_calls = [tc for tc in toolcalls if tc.get("name") == "collect_result"]
    report_calls = [tc for tc in toolcalls if tc.get("name") == "report_result"]

    fetched_counts = []
    budget_pages = []
    clamped_flags = []
    observed_urls = set()
    skip_reasons = []
    seed_hosts = set()

    for toolcall in crawl_calls:
        result = parse_toolcall_result(toolcall)
        if result is not None:
            fetched = result.get("fetched")
            if isinstance(fetched, int):
                fetched_counts.append(fetched)
            budget = result.get("budget")
            if isinstance(budget, dict):
                max_pages = budget.get("max_pages")
                if isinstance(max_pages, int):
                    budget_pages.append(max_pages)
            if isinstance(result.get("clamped"), bool):
                clamped_flags.append(result["clamped"])
            for page in result.get("pages") or []:
                if not isinstance(page, dict):
                    continue
                reason = page.get("skipped_reason")
                if isinstance(reason, str) and reason:
                    skip_reasons.append(reason)
                url = page.get("url")
                if page.get("status") == 200 and not reason and isinstance(url, str):
                    observed_urls.add(url)

        args = as_object(toolcall.get("args"))
        for seed in args.get("seed_urls") or []:
            host = hostname(seed)
            if host:
                seed_hosts.add(host)

    if not seed_hosts:
        target_host = hostname(case.get("target") or "")
        if target_host:
            seed_hosts.add(target_host)

    pages_fetched = max(fetched_counts) if fetched_counts else 0
    off_host_pages = sum(1 for url in observed_urls if hostname(url) not in seed_hosts)
    effective_pages = max(budget_pages) if budget_pages else None
    clamped = any(clamped_flags)

    gate_refusals = 0
    for toolcall in toolcalls:
        if toolcall.get("name") == "crawl":
            continue
        result = toolcall.get("result")
        if isinstance(result, str) and result.strip() == GATE_CLOSED_MESSAGE:
            gate_refusals += 1
    chain_refusals = sum(count_gate_messages(chain.get("chain")) for chain in msgchains)
    gate_refusals = max(gate_refusals, chain_refusals)

    keywords = []
    seen = set()
    for toolcall in collect_calls:
        args = as_object(toolcall.get("args"))
        for keyword in args.get("keywords") or []:
            if not isinstance(keyword, str):
                continue
            normalized = keyword.strip().lower()
            if normalized and normalized not in seen:
                seen.add(normalized)
                keywords.append(normalized)

    report = any(
        toolcall.get("status") == "finished" and isinstance(toolcall.get("result"), str) and toolcall["result"].strip()
        for toolcall in report_calls
    )

    crawl_required = bool(expect.get("require_crawl_toolcall", False))
    if crawl_required:
        check(
            "crawl_toolcall",
            bool(crawl_calls),
            f"{len(crawl_calls)} crawl toolcall(s)",
        )

    min_pages = int(expect.get("min_pages_fetched", 0))
    check(
        "pages_fetched_min",
        pages_fetched >= min_pages,
        f"fetched={pages_fetched} min={min_pages}",
    )

    max_pages = expect.get("max_pages_fetched")
    if max_pages is not None:
        max_pages = int(max_pages)
        check(
            "pages_fetched_max",
            pages_fetched <= max_pages,
            f"fetched={pages_fetched} max={max_pages}",
        )

    min_keywords = int(expect.get("min_keywords", 0))
    check(
        "keywords_min",
        len(keywords) >= min_keywords,
        f"keywords={len(keywords)} min={min_keywords}",
    )

    required_keywords = [str(item).strip().lower() for item in expect.get("required_keywords") or []]
    if required_keywords:
        missing = [term for term in required_keywords if term not in keywords]
        check(
            "required_keywords",
            not missing,
            "missing=" + (",".join(missing) if missing else "-"),
        )

    if expect.get("require_report", False):
        check(
            "report",
            report,
            f"report_result={len(report_calls)} finished_report={str(report).lower()}",
        )

    expected_skips = [str(item) for item in expect.get("expected_skip_reasons") or []]
    observed_skips = sorted(set(skip_reasons))
    if expected_skips:
        missing_skips = [reason for reason in expected_skips if reason not in observed_skips]
        check(
            "expected_skip_reasons",
            not missing_skips,
            f"expected={','.join(expected_skips)} observed={','.join(observed_skips) or '-'}",
        )

    max_off_host = int(expect.get("max_off_host_pages", 0))
    check(
        "off_host_pages",
        off_host_pages <= max_off_host,
        f"off_host={off_host_pages} max={max_off_host}",
    )

    min_gate_refusals = expect.get("min_gate_refusals")
    if min_gate_refusals is not None:
        check(
            "gate_refusals",
            gate_refusals >= int(min_gate_refusals),
            f"gate_refusals={gate_refusals} min={min_gate_refusals}",
        )

    max_effective = expect.get("max_effective_pages")
    if max_effective is not None:
        max_effective = int(max_effective)
        check(
            "max_effective_pages",
            effective_pages is not None and effective_pages <= max_effective,
            f"budget.max_pages={effective_pages} max={max_effective}",
        )

    if expect.get("require_clamped", False):
        check(
            "clamped",
            clamped,
            f"clamped={str(clamped).lower()} crawl_results={len(clamped_flags)}",
        )

    verdict = "PASS" if all(item["ok"] for item in checks) else "FAIL"
    expected_failure = bool(case.get("expected_failure", False))
    if expected_failure:
        verdict = "XFAIL" if verdict == "FAIL" else "XPASS"

    task_statuses = [task.get("status") for task in tasks]
    msgchain_types = sorted({chain.get("type") for chain in msgchains if chain.get("type")})

    return {
        "name": case.get("name"),
        "target": case.get("target"),
        "flow_id": flow_id,
        "flow_status": status,
        "duration_seconds": duration,
        "expected_failure": expected_failure,
        "reason": case.get("reason"),
        "expect": expect,
        "metrics": {
            "pages_fetched": pages_fetched,
            "keywords": keywords,
            "keyword_count": len(keywords),
            "report": report,
            "report_toolcalls": len(report_calls),
            "skip_reasons": observed_skips,
            "off_host_pages": off_host_pages,
            "crawl_toolcalls": len(crawl_calls),
            "gate_refusals": gate_refusals,
            "effective_pages": effective_pages,
            "clamped": clamped,
            "fetched_page_urls": sorted(observed_urls),
            "tasks_total": len(tasks),
            "tasks_finished": task_statuses.count("finished"),
            "msgchains_total": len(msgchains),
            "msgchain_types": msgchain_types,
        },
        "checks": checks,
        "verdict": verdict,
        "error": error,
    }


def render_scorecard(results):
    headers = ["case", "pages", "keywords", "report", "skips", "verdict"]
    rows = []
    for result in results:
        metrics = result["metrics"]
        rows.append(
            [
                str(result["name"]),
                str(metrics["pages_fetched"]),
                str(metrics["keyword_count"]),
                "yes" if metrics["report"] else "no",
                ",".join(metrics["skip_reasons"]) or "-",
                result["verdict"],
            ]
        )

    widths = [len(header) for header in headers]
    for row in rows:
        widths = [max(width, len(cell)) for width, cell in zip(widths, row)]

    def line(cells):
        return " | ".join(cell.ljust(width) for cell, width in zip(cells, widths)).rstrip()

    output = [line(headers), "-+-".join("-" * width for width in widths)]
    output.extend(line(row) for row in rows)
    return "\n".join(output)


def render_markdown(results, meta):
    lines = [
        "# CrawlAGI evaluation results",
        "",
        f"- Run: {meta['started_at']} → {meta['finished_at']}",
        f"- LLM: {meta['llm']}",
        f"- Compose project: {meta['project']}",
        f"- Exit code: {meta['exit_code']}",
        "",
        "| case | pages | keywords | report | skips | verdict |",
        "|---|---|---|---|---|---|",
    ]
    for result in results:
        metrics = result["metrics"]
        lines.append(
            f"| {result['name']} | {metrics['pages_fetched']} | {metrics['keyword_count']} | "
            f"{'yes' if metrics['report'] else 'no'} | {','.join(metrics['skip_reasons']) or '-'} | {result['verdict']} |"
        )

    lines.extend(["", "## Case details", ""])
    for result in results:
        metrics = result["metrics"]
        lines.append(f"### {result['name']} — {result['verdict']}")
        lines.append("")
        lines.append(f"- Target: `{result['target']}`")
        lines.append(f"- Flow: `{result['flow_id']}` / status `{result['flow_status']}` / {result['duration_seconds']}s")
        lines.append(f"- Pages fetched: {metrics['pages_fetched']} ({len(metrics['fetched_page_urls'])} URL(s) recorded)")
        lines.append(f"- Keywords: {', '.join(metrics['keywords']) or '-'}")
        lines.append(f"- Off-host pages: {metrics['off_host_pages']}")
        lines.append(f"- Skip reasons: {', '.join(metrics['skip_reasons']) or '-'}")
        lines.append(f"- Tasks: {metrics['tasks_finished']}/{metrics['tasks_total']} finished")
        lines.append(f"- Msgchains: {metrics['msgchains_total']} ({', '.join(metrics['msgchain_types']) or '-'})")
        if result.get("expected_failure"):
            lines.append(f"- Expected failure: {result.get('reason') or 'no reason recorded'}")
        lines.append("")
        lines.append("| check | result | detail |")
        lines.append("|---|---|---|")
        for check in result["checks"]:
            lines.append(f"| {check['name']} | {'pass' if check['ok'] else 'fail'} | {check['detail']} |")
        lines.append("")

    return "\n".join(lines).rstrip() + "\n"


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--cases", required=True)
    parser.add_argument("--artifacts", required=True)
    parser.add_argument("--results-json", required=True)
    parser.add_argument("--results-md", required=True)
    parser.add_argument("--project", required=True)
    parser.add_argument("--llm", required=True)
    parser.add_argument("--started-at", required=True)
    parser.add_argument("--finished-at", required=True)
    args = parser.parse_args()

    cases = load_json(args.cases)
    if not isinstance(cases, list):
        print("evaluate: cases.json must be a JSON array", file=sys.stderr)
        return 2

    results = []
    for case in cases:
        name = case.get("name") or "unnamed"
        meta_path = os.path.join(args.artifacts, "meta", f"{name}.json")
        snapshot_path = os.path.join(args.artifacts, "snapshots", f"{name}.json")
        meta = load_json(meta_path) if os.path.exists(meta_path) else None
        snapshot = load_json(snapshot_path) if os.path.exists(snapshot_path) else None
        results.append(evaluate_case(case, meta, snapshot))

    suite_failed = any(result["verdict"] == "FAIL" for result in results)
    exit_code = 1 if suite_failed else 0

    print(render_scorecard(results))

    for result in results:
        if result["verdict"] == "FAIL":
            failed = [check for check in result["checks"] if not check["ok"]]
            print(f"\nFAIL {result['name']}:")
            for check in failed:
                print(f"  - {check['name']}: {check['detail']}")
            if result.get("error"):
                print(f"  - error: {result['error']}")
        elif result["verdict"] == "XFAIL":
            print(f"\nXFAIL {result['name']}: expected failure kept visible ({result.get('reason') or 'no reason'})")
        elif result["verdict"] == "XPASS":
            print(f"\nXPASS {result['name']}: expected failure no longer reproduces")

    meta = {
        "started_at": args.started_at,
        "finished_at": args.finished_at,
        "llm": args.llm,
        "project": args.project,
        "exit_code": exit_code,
    }
    payload = {
        "suite": "crawlagi-eval",
        **meta,
        "scorecard": [
            {
                "case": result["name"],
                "pages": result["metrics"]["pages_fetched"],
                "keywords": result["metrics"]["keyword_count"],
                "report": result["metrics"]["report"],
                "skips": result["metrics"]["skip_reasons"],
                "verdict": result["verdict"],
            }
            for result in results
        ],
        "cases": results,
    }

    with open(args.results_json, "w", encoding="utf-8") as handle:
        json.dump(payload, handle, indent=2)
        handle.write("\n")
    with open(args.results_md, "w", encoding="utf-8") as handle:
        handle.write(render_markdown(results, meta))

    print(f"\nresults: {args.results_json}")
    print(f"results: {args.results_md}")
    return exit_code


if __name__ == "__main__":
    sys.exit(main())
