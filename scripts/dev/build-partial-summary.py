#!/usr/bin/env python3
"""Rebuild a runner-shaped summary from scenario-queue.log for scenarios that have settled.

Usage: python3 scripts/dev/build-partial-summary.py [--log scenario-queue.log] [--suite scripts/dev/scenarios-suite.json] [--out scenario-queue-summary.partial.json] [--complete-only]

Useful when the queue has not written its own summary yet. It picks flows the same way the
runner does: a flow with a report_result is best; otherwise the latest flow for the scenario.
Entries the runner has not settled are either omitted (--complete-only) or marked status
'unsettled' with flow null.
"""
import argparse
import json
import re
import subprocess
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]

START_RE = re.compile(r"start (?P<name>.+?) attempt=(?P<attempt>\d+) => flow=(?P<flow>\d+|$)")
SETTLE_RE = re.compile(r"settled (?P<name>.+?)=(?P<flow>\d+) -> (?P<status>\w+) \(reports=(?P<reports>\d+)\)")

META_SQL = """
select f.status||'|'||
 (select count(*) from toolcalls where flow_id=f.id and name='crawl')||'|'||
 (select count(*) from toolcalls where flow_id=f.id and name='browser')||'|'||
 (select count(*) from toolcalls where flow_id=f.id and name='terminal')||'|'||
 (select count(*) from toolcalls where flow_id=f.id and name='collect_result')||'|'||
 (select count(*) from toolcalls where flow_id=f.id and name='report_result')||'|'||
 (select count(*) from toolcalls where flow_id=f.id and name='dataset_result')||'|'||
 (select coalesce(sum(jsonb_array_length(coalesce((args::jsonb)->'records','[]'::jsonb))),0) from toolcalls where flow_id=f.id and name='collect_result')||'|'||
 (select coalesce(sum(jsonb_array_length(coalesce((args::jsonb)->'keywords','[]'::jsonb))),0) from toolcalls where flow_id=f.id and name='collect_result')
from flows f where f.id=%(id)s
"""


def psql(sql):
    out = subprocess.run(
        ["docker", "exec", "crawlui-pg", "psql", "-U", "postgres", "-d", "crawlagidb", "-tAc", sql],
        capture_output=True,
    )
    return out.stdout.decode("utf-8", "replace").strip()


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--log", default=str(ROOT / "scenario-queue.log"))
    ap.add_argument("--suite", default=str(ROOT / "scripts/dev/scenarios-suite.json"))
    ap.add_argument("--out", default=str(ROOT / "scenario-queue-summary.partial.json"))
    ap.add_argument("--complete-only", action="store_true")
    args = ap.parse_args()

    suite = json.loads(Path(args.suite).read_text(encoding="utf-8-sig"))
    flow_ids = {}
    settled = {}
    for line in Path(args.log).read_text(encoding="utf-8-sig").splitlines():
        m = START_RE.search(line)
        if m and m.group("flow"):
            flow_ids.setdefault(m.group("name"), []).append(int(m.group("flow")))
        m = SETTLE_RE.search(line)
        if m:
            name, fid, status, reports = m.group("name"), int(m.group("flow")), m.group("status"), int(m.group("reports"))
            settled.setdefault(name, []).append({"flow": fid, "status": status, "reports": reports})
            if fid not in flow_ids.setdefault(name, []):
                flow_ids[name].append(fid)

    summary = []
    for t in suite:
        name = t["name"]
        candidates = []
        for fid in flow_ids.get(name, []):
            meta = psql(META_SQL % {"id": fid})
            p = (meta.split("|") + [""] * 9)[:9]
            settled_flag = any(a["flow"] == fid for a in settled.get(name, []))
            candidates.append({"flow": fid, "status": p[0], "reports": int(p[5] or 0),
                               "p": p, "settled": settled_flag})
        chosen = None
        reported = [c for c in candidates if c["reports"] > 0]
        if reported:
            chosen = max(reported, key=lambda c: c["flow"])
        else:
            running = [c for c in candidates if c["status"] == "running"]
            if running:
                chosen = max(running, key=lambda c: c["flow"])
            elif candidates:
                chosen = max(candidates, key=lambda c: c["flow"])
        if chosen is None:
            if args.complete_only:
                continue
            summary.append({"name": name, "flow": None, "status": "not-started", "flowIds": [], "expect": t["expect"]})
            continue
        if args.complete_only and not chosen["settled"]:
            continue
        p = chosen["p"]
        summary.append({
            "name": name,
            "flow": chosen["flow"],
            "status": chosen["status"],
            "flowIds": flow_ids.get(name, [chosen["flow"]]),
            "crawls": int(p[1] or 0),
            "browsers": int(p[2] or 0),
            "terminals": int(p[3] or 0),
            "collects": int(p[4] or 0),
            "reports": int(p[5] or 0),
            "datasets": int(p[6] or 0),
            "records": int(p[7] or 0),
            "keywords": int(p[8] or 0),
            "settled": chosen["settled"],
            "expect": t["expect"],
        })
    Path(args.out).write_text(json.dumps(summary, ensure_ascii=False, indent=2), encoding="utf-8")
    print(f"wrote {args.out}: {len(summary)} entries ({sum(1 for s in summary if s['flow'])} with a flow, "
          f"{sum(1 for s in summary if s.get('settled'))} settled)")


if __name__ == "__main__":
    main()
