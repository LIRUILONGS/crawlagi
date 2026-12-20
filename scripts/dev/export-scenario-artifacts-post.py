#!/usr/bin/env python3
"""Export post-fix per-scenario artifacts, including rejected calls.

Usage: python3 scripts/dev/export-scenario-artifacts-post.py [--summary scenario-queue-summary.json] [--analysis scenario-analysis-post.json] [--out scenario-artifacts-post]

Writes scenario-artifacts-post/<name>/{report.md,dataset.json,collect.json,flow.json}.
collect.json lists every collect_result call with its status and result message, so the
accepted rows and the rejected payloads can be told apart.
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
  'reports', (select coalesce(json_agg(json_build_object('id', id, 'status', status, 'created_at', created_at, 'text', (args::jsonb)->>'result') order by id), '[]') from toolcalls where flow_id=%(id)s and name='report_result'),
  'datasets', (select coalesce(json_agg(json_build_object('id', id, 'status', status, 'created_at', created_at, 'result', result, 'args', args::jsonb) order by id), '[]') from toolcalls where flow_id=%(id)s and name='dataset_result'),
  'collects', (select coalesce(json_agg(json_build_object('id', id, 'status', status, 'task_id', task_id, 'subtask_id', subtask_id, 'created_at', created_at, 'result', left(result, 4000), 'args', args::jsonb) order by id), '[]') from toolcalls where flow_id=%(id)s and name='collect_result'),
  'crawls', (select coalesce(json_agg(json_build_object('id', id, 'status', status, 'created_at', created_at, 'args', args::jsonb, 'result', left(result, 20000)) order by id), '[]') from toolcalls where flow_id=%(id)s and name='crawl'),
  'browsers', (select coalesce(json_agg(json_build_object('id', id, 'status', status, 'created_at', created_at, 'args', args::jsonb, 'result', left(result, 8000)) order by id), '[]') from toolcalls where flow_id=%(id)s and name='browser'),
  'tasks', (select coalesce(json_agg(json_build_object('id', id, 'status', status, 'title', title, 'input', left(input, 6000), 'result', left(result, 6000), 'created_at', created_at, 'updated_at', updated_at) order by id), '[]') from tasks where flow_id=%(id)s),
  'subtasks', (select coalesce(json_agg(json_build_object('id', s.id, 'task_id', s.task_id, 'status', s.status, 'title', s.title, 'description', left(s.description, 4000), 'result', left(s.result, 4000), 'created_at', s.created_at, 'updated_at', s.updated_at, 'tools', (select count(*) from toolcalls tc where tc.subtask_id=s.id)) order by s.id), '[]') from subtasks s join tasks t on s.task_id=t.id where t.flow_id=%(id)s),
  'screenshots', (select coalesce(json_agg(json_build_object('id', id, 'name', name, 'url', url, 'created_at', created_at) order by id), '[]') from screenshots where flow_id=%(id)s),
  'containers', (select coalesce(json_agg(json_build_object('id', id, 'name', name, 'status', status, 'host_ports', host_ports, 'local_dir', local_dir) order by id), '[]') from containers where flow_id=%(id)s),
  'flows', (select coalesce(json_agg(json_build_object('id', id, 'status', status, 'title', title, 'created_at', created_at, 'updated_at', updated_at) order by id), '[]') from flows where id = any(%(ids)s)),
  'flow', (select row_to_json(f) from (select id, status, title, language, created_at, updated_at from flows where id=%(id)s) f)
)
"""


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--summary", default=str(ROOT / "scenario-queue-summary.json"))
    ap.add_argument("--analysis", default=str(ROOT / "scenario-analysis-post.json"))
    ap.add_argument("--out", default=str(ROOT / "scenario-artifacts-post"))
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
                json.dumps({"name": name, "flow": None, "status": "missing", "expect": entry.get("expect", "")}, ensure_ascii=False, indent=2) + "\n",
                encoding="utf-8",
            )
            continue
        ids = entry.get("flowIds") or [fid]
        ids_sql = "array[" + ",".join(str(int(x)) for x in ids) + "]"
        row = psql(FLOW_SQL % {"id": fid, "ids": ids_sql})
        try:
            data = json.loads(row)
        except json.JSONDecodeError:
            (dest / "flow.json").write_text(
                json.dumps({"name": name, "flow": fid, "status": "unreadable", "raw": row[:2000]}, ensure_ascii=False, indent=2) + "\n",
                encoding="utf-8",
            )
            continue

        reports = data.get("reports") or []
        parts = []
        for i, rep in enumerate(reports, 1):
            text = rep.get("text") or ""
            header = "" if len(reports) == 1 else f"<!-- report_result toolcall {rep.get('id')} status={rep.get('status')} ({i}/{len(reports)}) -->\n\n"
            parts.append(header + text)
        (dest / "report.md").write_text("\n\n---\n\n".join(parts), encoding="utf-8")

        (dest / "dataset.json").write_text(json.dumps(data.get("datasets") or [], ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
        (dest / "collect.json").write_text(json.dumps(data.get("collects") or [], ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
        flow_doc = {
            "name": name,
            "flow": fid,
            "flowIds": ids,
            "summary": entry,
            "analysis": by_name.get(name),
            "flows": data.get("flows") or [],
            "tasks": [
                {k: t.get(k) for k in ("id", "status", "title", "created_at", "updated_at")}
                for t in data.get("tasks") or []
            ],
            "subtasks": data.get("subtasks") or [],
            "screenshots": data.get("screenshots") or [],
            "containers": data.get("containers") or [],
            "crawl_calls": data.get("crawls") or [],
            "browser_calls": data.get("browsers") or [],
        }
        (dest / "flow.json").write_text(json.dumps(flow_doc, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
        print(f"{name}: flow={fid} reports={len(reports)} datasets={len(data.get('datasets') or [])} collects={len(data.get('collects') or [])}")


if __name__ == "__main__":
    main()
