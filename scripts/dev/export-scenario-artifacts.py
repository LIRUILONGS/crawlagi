#!/usr/bin/env python3
"""Export per-scenario artifacts from the scenario queue summary.

Usage: python3 scripts/dev/export-scenario-artifacts.py [--summary scenario-queue-summary.json] [--analysis scenario-analysis.json] [--out scenario-artifacts]

Writes scenario-artifacts/<name>/{report.md,dataset.json,collect.json,flow.json}.
Reads the database through `docker exec crawlui-pg psql`.
"""
import argparse
import json
import subprocess
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]


def psql(sql):
    out = subprocess.run(
        ["docker", "exec", "crawlui-pg", "psql", "-U", "postgres", "-d", "crawlagidb", "-tAc", sql],
        capture_output=True,
    )
    return out.stdout.decode("utf-8", "replace").strip()


FLOW_SQL = """
select json_build_object(
  'reports', (select coalesce(json_agg(json_build_object('id', id, 'created_at', created_at, 'text', (args::jsonb)->>'result') order by id), '[]')
              from toolcalls where flow_id=%(id)s and name='report_result'),
  'datasets', (select coalesce(json_agg(json_build_object('id', id, 'created_at', created_at, 'args', args::jsonb) order by id), '[]')
               from toolcalls where flow_id=%(id)s and name='dataset_result'),
  'collects', (select coalesce(json_agg(json_build_object('id', id, 'created_at', created_at, 'args', args::jsonb) order by id), '[]')
               from toolcalls where flow_id=%(id)s and name='collect_result'),
  'crawls', (select coalesce(json_agg(json_build_object('id', id, 'created_at', created_at, 'args', args::jsonb, 'result', result) order by id), '[]')
             from toolcalls where flow_id=%(id)s and name='crawl'),
  'browsers', (select coalesce(json_agg(json_build_object('id', id, 'created_at', created_at, 'args', args::jsonb, 'result', result) order by id), '[]')
               from toolcalls where flow_id=%(id)s and name='browser'),
  'tasks', (select coalesce(json_agg(json_build_object('id', id, 'status', status, 'title', title, 'input', input, 'result', result) order by id), '[]')
            from tasks where flow_id=%(id)s),
  'screenshots', (select coalesce(json_agg(json_build_object('id', id, 'name', name, 'url', url, 'created_at', created_at) order by id), '[]')
                  from screenshots where flow_id=%(id)s),
  'flow', (select row_to_json(f) from (select id, status, title, language, created_at, updated_at from flows where id=%(id)s) f)
)
"""


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--summary", default=str(ROOT / "scenario-queue-summary.json"))
    ap.add_argument("--analysis", default=str(ROOT / "scenario-analysis.json"))
    ap.add_argument("--out", default=str(ROOT / "scenario-artifacts"))
    args = ap.parse_args()

    summary = json.loads(Path(args.summary).read_text(encoding="utf-8-sig"))
    analysis = []
    apath = Path(args.analysis)
    if apath.exists():
        analysis = json.loads(apath.read_text(encoding="utf-8"))
    by_name = {item.get("name"): item for item in analysis}
    out = Path(args.out)
    out.mkdir(parents=True, exist_ok=True)

    for entry in summary:
        name = entry["name"]
        fid = entry.get("flow")
        dest = out / name
        dest.mkdir(parents=True, exist_ok=True)
        if not fid:
            (dest / "flow.json").write_text(
                json.dumps({"name": name, "flow": None, "status": "missing", "expect": entry.get("expect", "")}, ensure_ascii=False, indent=2)
                + "\n",
                encoding="utf-8",
            )
            continue
        row = psql(FLOW_SQL % {"id": fid})
        try:
            data = json.loads(row)
        except json.JSONDecodeError:
            (dest / "flow.json").write_text(
                json.dumps({"name": name, "flow": fid, "status": "unreadable", "raw": row[:2000]}, ensure_ascii=False, indent=2)
                + "\n",
                encoding="utf-8",
            )
            continue

        reports = data.get("reports") or []
        parts = []
        for i, rep in enumerate(reports, 1):
            text = rep.get("text") or ""
            header = "" if len(reports) == 1 else f"<!-- report_result toolcall {rep.get('id')} ({i}/{len(reports)}) -->\n\n"
            parts.append(header + text)
        (dest / "report.md").write_text("\n\n---\n\n".join(parts), encoding="utf-8")

        (dest / "dataset.json").write_text(
            json.dumps([d.get("args") for d in data.get("datasets") or []], ensure_ascii=False, indent=2) + "\n",
            encoding="utf-8",
        )
        (dest / "collect.json").write_text(
            json.dumps(
                [
                    {
                        "id": c.get("id"),
                        "args": c.get("args"),
                    }
                    for c in data.get("collects") or []
                ],
                ensure_ascii=False,
                indent=2,
            )
            + "\n",
            encoding="utf-8",
        )
        flow_doc = {
            "name": name,
            "flow": fid,
            "flowIds": entry.get("flowIds", [fid]),
            "summary": entry,
            "analysis": by_name.get(name),
            "tasks": [
                {
                    "id": t.get("id"),
                    "status": t.get("status"),
                    "title": t.get("title"),
                    "input": t.get("input"),
                    "result_len": len(t.get("result") or ""),
                }
                for t in data.get("tasks") or []
            ],
            "screenshots": data.get("screenshots") or [],
            "crawl_calls": [
                {"id": c.get("id"), "args": c.get("args"), "result": c.get("result")}
                for c in data.get("crawls") or []
            ],
            "browser_calls": [
                {"id": b.get("id"), "args": b.get("args"), "result": b.get("result")}
                for b in data.get("browsers") or []
            ],
        }
        (dest / "flow.json").write_text(json.dumps(flow_doc, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
        print(f"{name}: flow={fid} reports={len(reports)} datasets={len(data.get('datasets') or [])} collects={len(data.get('collects') or [])}")


if __name__ == "__main__":
    main()
