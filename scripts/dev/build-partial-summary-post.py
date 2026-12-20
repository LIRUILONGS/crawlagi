#!/usr/bin/env python3
"""Rebuild a runner-shaped summary for the post-fix run, with finished-only counts.

Usage: python3 scripts/dev/build-partial-summary-post.py [--log scenario-queue.log] [--suite scripts/dev/scenarios-suite.json] [--out scenario-queue-summary.partial-post.json]

The runner writes its own summary after each start or settle. For scenarios still running at a
cutoff the runner's counts are stale; this rebuilds them from the database the way the fixed
runner does, counting only finished collect_result calls.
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
 (select coalesce(sum(jsonb_array_length(coalesce((args::jsonb)->'records','[]'::jsonb))),0) from toolcalls where flow_id=f.id and name='collect_result' and status='finished')||'|'||
 (select coalesce(sum(jsonb_array_length(coalesce((args::jsonb)->'keywords','[]'::jsonb))),0) from toolcalls where flow_id=f.id and name='collect_result' and status='finished')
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
    ap.add_argument("--out", default=str(ROOT / "scenario-queue-summary.partial-post.json"))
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
            name, fid = m.group("name"), int(m.group("flow"))
            settled.setdefault(name, []).append({"flow": fid, "status": m.group("status"), "reports": int(m.group("reports"))})
            if fid not in flow_ids.setdefault(name, []):
                flow_ids[name].append(fid)

    rows = []
    for topic in suite:
        name = topic["name"]
        candidates = []
        for fid in flow_ids.get(name, []):
            meta = psql(META_SQL % {"id": fid})
            p = (meta.split("|") + [""] * 9)[:9]
            if not meta:
                continue
            candidates.append({"flow": fid, "status": p[0], "reports": int(p[5] or 0), "p": p,
                               "settled": any(a["flow"] == fid for a in settled.get(name, []))})
        chosen = None
        reported = [c for c in candidates if c["reports"] > 0]
        if reported:
            chosen = max(reported, key=lambda c: c["flow"])
        else:
            running = [c for c in candidates if c["status"] == "running"]
            chosen = max(running, key=lambda c: c["flow"]) if running else (max(candidates, key=lambda c: c["flow"]) if candidates else None)
        if chosen is None:
            rows.append({"name": name, "flow": None, "status": "not-started", "flowIds": flow_ids.get(name, []),
                         "expect": topic.get("expect", "")})
            continue
        p = chosen["p"]
        rows.append({
            "name": name, "flow": chosen["flow"], "status": chosen["status"],
            "flowIds": flow_ids.get(name, [chosen["flow"]]),
            "crawls": int(p[1] or 0), "browsers": int(p[2] or 0), "terminals": int(p[3] or 0),
            "collects": int(p[4] or 0), "reports": int(p[5] or 0), "datasets": int(p[6] or 0),
            "records": int(p[7] or 0), "keywords": int(p[8] or 0),
            "settled": chosen["settled"], "expect": topic.get("expect", ""),
        })
    Path(args.out).write_text(json.dumps(rows, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(f"wrote {args.out}: {len(rows)} entries, {sum(1 for r in rows if r['flow'])} with a flow, {sum(1 for r in rows if r.get('settled'))} settled")


if __name__ == "__main__":
    main()
