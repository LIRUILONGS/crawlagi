#!/usr/bin/env python3
"""Summarise the scenario test flows from the CrawlAGI database.

Usage: python3 scripts/dev/analyze-scenarios.py [--summary scenario-queue-summary.json] [--out scenario-analysis]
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
  'flow', (select row_to_json(f) from (select id, status, title, created_at, updated_at from flows where id=%(id)s) f),
  'tasks', (select coalesce(json_agg(json_build_object('id', id, 'status', status, 'title', title, 'result_len', length(result))), '[]') from tasks where flow_id=%(id)s),
  'subtasks', (select count(*) from subtasks s join tasks t on s.task_id = t.id where t.flow_id=%(id)s),
  'toolcalls', (select coalesce(json_object_agg(name, n), '{}') from (select name, count(*) n from toolcalls where flow_id=%(id)s group by name) x),
  'crawl', (select json_build_object('calls', count(*), 'fetched', coalesce(sum(case when left(result,1)='{' then (result::jsonb->>'fetched')::int else 0 end), 0),
      'skipped', coalesce(sum(case when left(result,1)='{' then (result::jsonb->>'skipped')::int else 0 end), 0),
      'clamped', coalesce(sum(case when left(result,1)='{' and (result::jsonb->>'clamped')::bool then 1 else 0 end), 0),
      'truncated', coalesce(sum(case when left(result,1)='{' and (result::jsonb->>'truncated')::bool then 1 else 0 end), 0),
      'links_seen', coalesce(sum(case when left(result,1)='{' then (result::jsonb->>'links_seen')::int else 0 end), 0))
      from toolcalls where flow_id=%(id)s and name='crawl'),
  'crawl_reasons', (select coalesce(json_agg(r), '[]') from
      (select p->>'skipped_reason' r from toolcalls t, jsonb_array_elements(case when left(t.result,1)='{' then coalesce((t.result::jsonb)->'pages','[]'::jsonb) else '[]'::jsonb end) p
       where t.flow_id=%(id)s and t.name='crawl' and coalesce(p->>'skipped_reason','') <> '') z),
  'collect', (select json_build_object('calls', count(*),
      'records', coalesce(sum(jsonb_array_length(coalesce((args::jsonb)->'records','[]'::jsonb))), 0),
      'keywords', coalesce(sum(jsonb_array_length(coalesce((args::jsonb)->'keywords','[]'::jsonb))), 0),
      'hot_signals', coalesce(sum(jsonb_array_length(coalesce((args::jsonb)->'hot_signals','[]'::jsonb))), 0),
      'evidence', coalesce(sum(jsonb_array_length(coalesce((args::jsonb)->'evidence','[]'::jsonb))), 0),
      'pages', coalesce(sum(((args::jsonb)->>'pages_collected')::int), 0),
      'skipped', coalesce(sum(((args::jsonb)->>'pages_skipped')::int), 0))
      from toolcalls where flow_id=%(id)s and name='collect_result' and status='finished'),
  'report', (select json_build_object('calls', count(*), 'max_len', coalesce(max(length((args::jsonb)->>'result')), 0))
      from toolcalls where flow_id=%(id)s and name='report_result'),
  'dataset', (select json_build_object('calls', count(*),
      'items', coalesce(max(jsonb_array_length(coalesce((args::jsonb)->'items','[]'::jsonb))), 0),
      'fields', coalesce(max(jsonb_array_length(coalesce((args::jsonb)->'fields','[]'::jsonb))), 0),
      'groups', coalesce(max(jsonb_array_length(coalesce((args::jsonb)->'groups','[]'::jsonb))), 0))
      from toolcalls where flow_id=%(id)s and name='dataset_result'),
  'screenshots', (select count(*) from screenshots where flow_id=%(id)s),
  'agentlogs', (select count(*) from agentlogs where flow_id=%(id)s),
  'msglogs', (select count(*) from msglogs where flow_id=%(id)s),
  'last_error', (select left(message, 300) from msglogs where flow_id=%(id)s and message ilike '%%error%%' order by id desc limit 1)
)
"""


def analyze(entry):
    fid = entry.get("flow")
    if not fid:
        return {"name": entry["name"], "flow": None, "status": "missing", "expect": entry.get("expect", "")}
    row = psql(FLOW_SQL % {"id": fid})
    try:
        data = json.loads(row)
    except json.JSONDecodeError:
        return {"name": entry["name"], "flow": fid, "flow_id": fid, "status": "unreadable", "raw": row[:500], "toolcalls": {}}
    data["name"] = entry["name"]
    data["flow_id"] = fid
    data["expect"] = entry.get("expect", "")
    data["flow_ids"] = entry.get("flowIds", [fid])
    reasons = {}
    for r in data.get("crawl_reasons") or []:
        reasons[r] = reasons.get(r, 0) + 1
    data["crawl_reasons"] = reasons
    return data


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--summary", default=str(ROOT / "scenario-queue-summary.json"))
    ap.add_argument("--out", default=str(ROOT / "scenario-analysis"))
    args = ap.parse_args()
    entries = json.loads(Path(args.summary).read_text(encoding="utf-8-sig"))
    results = [analyze(e) for e in entries]
    out = Path(args.out)
    json_path = out if out.suffix.lower() == ".json" else out.with_suffix(".json")
    json_path.write_text(json.dumps(results, ensure_ascii=False, indent=2), encoding="utf-8")
    lines = [
        "# Scenario test analysis",
        "",
        "| scenario | flow | status | crawl | skipped | collect | records | kw | signals | report | dataset | shots |",
        "|---|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|",
    ]
    for r in results:
        if r.get("flow") is None:
            lines.append(f"| {r['name']} | - | missing | | | | | | | | | |")
            continue
        t = r.get("toolcalls", {})
        lines.append(
            "| {name} | {fid} | {status} | {crawl} | {skip} | {col} | {rec} | {kw} | {sig} | {rep} | {ds} | {shots} |".format(
                name=r["name"], fid=r["flow_id"], status=(r.get("flow") or {}).get("status"),
                crawl=t.get("crawl", 0), skip=(r.get("crawl") or {}).get("skipped", 0),
                col=t.get("collect_result", 0), rec=(r.get("collect") or {}).get("records", 0),
                kw=(r.get("collect") or {}).get("keywords", 0), sig=(r.get("collect") or {}).get("hot_signals", 0),
                rep=(r.get("report") or {}).get("max_len", 0), ds=(r.get("dataset") or {}).get("items", 0),
                shots=r.get("screenshots", 0),
            )
        )
    (out.with_suffix(".md")).write_text("\n".join(lines) + "\n", encoding="utf-8")
    print("\n".join(lines))


if __name__ == "__main__":
    main()
