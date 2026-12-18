#!/usr/bin/env python3
"""Mechanical quality checks on the scenario test flows.

Usage: python3 scripts/dev/judge-scenarios.py [--summary scenario-queue-summary.json] [--out scenario-quality]

Reads the database through `docker exec crawlui-pg psql`, evaluates the selected flow of each
scenario and writes scenario-quality.json plus a readable scenario-quality.md.
It flags mechanical problems only; the per-scenario verdicts are written by hand.
"""
import argparse
import json
import re
import subprocess
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
URL_FIELDS = ("url", "source_url", "page_url", "product_url", "link", "href", "image_url", "repo_url", "profile_url", "permalink")
JUNK_PATTERNS = [
    re.compile(r"see[-_ ]?records", re.I),
    re.compile(r"\ball\s+\d+\s+rows?\b", re.I),
    re.compile(r"^\s*[\w.-]+\.json\s*$", re.I),
    re.compile(r"^\s*[\w.-]+\.csv\s*$", re.I),
    re.compile(r"^\s*\[(.*)\]\s*$"),
]
URL_RE = re.compile(r"^https?://", re.I)


def psql(sql):
    out = subprocess.run(
        ["docker", "exec", "crawlui-pg", "psql", "-U", "postgres", "-d", "crawlagidb", "-tAc", sql],
        capture_output=True,
    )
    return out.stdout.decode("utf-8", "replace").strip()


FLOW_SQL = """
select json_build_object(
  'flow', (select row_to_json(f) from (select id, status, title, created_at, updated_at from flows where id=%(id)s) f),
  'tasks', (select coalesce(json_agg(json_build_object('id', id, 'status', status, 'title', title, 'result', result, 'input', input) order by id), '[]') from tasks where flow_id=%(id)s),
  'collects', (select coalesce(json_agg(json_build_object('id', id, 'status', status, 'result', result, 'args', args::jsonb) order by id), '[]') from toolcalls where flow_id=%(id)s and name='collect_result'),
  'reports', (select coalesce(json_agg(json_build_object('id', id, 'args', args::jsonb) order by id), '[]') from toolcalls where flow_id=%(id)s and name='report_result'),
  'datasets', (select coalesce(json_agg(json_build_object('id', id, 'args', args::jsonb) order by id), '[]') from toolcalls where flow_id=%(id)s and name='dataset_result'),
  'crawls', (select coalesce(json_agg(json_build_object('id', id, 'args', args::jsonb, 'result', result) order by id), '[]') from toolcalls where flow_id=%(id)s and name='crawl'),
  'screenshots', (select count(*) from screenshots where flow_id=%(id)s),
  'toolcalls', (select coalesce(json_object_agg(name, n), '{}') from (select name, count(*) n from toolcalls where flow_id=%(id)s group by name) x),
  'last_error', (select left(message, 300) from msglogs where flow_id=%(id)s and message ilike '%%error%%' order by id desc limit 1),
  'last_toolcall', (select json_build_object('name', name, 'created_at', created_at, 'updated_at', updated_at, 'status', status) from toolcalls where flow_id=%(id)s order by id desc limit 1)
)
"""


def is_url(value):
    return isinstance(value, str) and URL_RE.match(value.strip())


def scalar_nodes(obj, path=""):
    if isinstance(obj, dict):
        for k, v in obj.items():
            yield from scalar_nodes(v, f"{path}.{k}")
    elif isinstance(obj, list):
        for i, v in enumerate(obj):
            yield from scalar_nodes(v, f"{path}[{i}]")
    else:
        yield path, obj


def weight_info(items, term_keys=("term", "keyword", "word", "text", "name")):
    if not isinstance(items, list):
        return {"count": 0, "object_items": 0, "with_numeric_weight": 0, "unknown_weights": 0,
                "missing_weight": 0, "sample": None}
    out = {"count": len(items), "object_items": 0, "with_numeric_weight": 0, "unknown_weights": 0,
           "missing_weight": 0, "sample": items[:1]}
    for it in items:
        if not isinstance(it, dict):
            out["missing_weight"] += 1
            continue
        out["object_items"] += 1
        w = it.get("weight")
        if w is None:
            out["missing_weight"] += 1
        elif isinstance(w, (int, float)):
            out["with_numeric_weight"] += 1
        else:
            s = str(w).strip().lower()
            if s in ("unknown", "n/a", "none", "", "null", "未知"):
                out["unknown_weights"] += 1
            else:
                try:
                    float(s)
                    out["with_numeric_weight"] += 1
                except ValueError:
                    out["unknown_weights"] += 1
    return out


def judge(entry):
    fid = entry.get("flow")
    if not fid:
        return {"name": entry["name"], "flow": None, "status": "missing"}
    raw = psql(FLOW_SQL % {"id": fid})
    try:
        d = json.loads(raw)
    except json.JSONDecodeError:
        return {"name": entry["name"], "flow": fid, "status": "unreadable", "raw": raw[:1000]}

    flags = []
    collect = d["collects"]
    records = []
    keywords = []
    signals = []
    evidences = []
    pages_collected = pages_skipped = 0
    collect_calls = len(collect)
    rejected_calls = []
    rejected_totals = {"records": 0, "keywords": 0, "hot_signals": 0, "evidence": 0}
    for c in collect:
        a = c.get("args") or {}
        accepted = c.get("status") == "finished"
        for key, sink in (("records", records), ("keywords", keywords), ("hot_signals", signals), ("evidence", evidences)):
            v = a.get(key)
            if isinstance(v, list):
                if accepted:
                    sink.extend(v)
                else:
                    rejected_totals[key] += len(v)
        if not accepted:
            rejected_calls.append({
                "id": c.get("id"),
                "status": c.get("status"),
                "error": (c.get("result") or "")[:300],
            })
        for key, attr in (("pages_collected", "pages_collected"), ("pages_skipped", "pages_skipped")):
            try:
                n = int(a.get(key) or 0)
            except (TypeError, ValueError):
                n = 0
            if attr == "pages_collected":
                if accepted:
                    pages_collected += n
            else:
                if accepted:
                    pages_skipped += n
    if rejected_calls:
        flags.append(f"{len(rejected_calls)} rejected collect_result call(s); rejected args held "
                     f"{rejected_totals['records']} records / {rejected_totals['keywords']} keywords")

    dict_records = [r for r in records if isinstance(r, dict)]
    record_keys = {}
    for r in dict_records:
        for k in r:
            record_keys[k] = record_keys.get(k, 0) + 1
    url_fields_present = [k for k in record_keys if any(u in k.lower() for u in ("url", "link", "href"))]
    records_with_url = sum(1 for r in dict_records if any(is_url(r.get(k)) for k in url_fields_present))
    records_missing_url = len(dict_records) - records_with_url
    empty_word = ("", "unknown", "未知", "n/a", "none", "null", "-")
    records_with_empty = 0
    empty_fields = {}
    for r in dict_records:
        bad = False
        for k, v in r.items():
            if v is None or (isinstance(v, str) and v.strip().lower() in empty_word):
                bad = True
                empty_fields[k] = empty_fields.get(k, 0) + 1
        if bad:
            records_with_empty += 1
    sigs = {}
    for r in dict_records:
        sig = json.dumps(r, sort_keys=True, ensure_ascii=False, separators=(",", ":"))
        sigs[sig] = sigs.get(sig, 0) + 1
    dup_groups = {k: v for k, v in sigs.items() if v > 1}
    fields_missing_count = {}
    for r in dict_records:
        for k in r:
            if r[k] in (None, "", "unknown", "未知", "n/a", "none"):
                fields_missing_count[k] = fields_missing_count.get(k, 0) + 1

    kw_info = weight_info(keywords)
    sig_info = weight_info(signals)

    report_info = []
    for rep in d["reports"]:
        text = (rep.get("args") or {}).get("result") or ""
        report_info.append({
            "id": rep.get("id"),
            "length": len(text),
            "empty": not text.strip(),
            "has_error_word": bool(re.search(r"\b(error|failed|failure|exception|traceback)\b", text, re.I)),
            "has_robots": bool(re.search(r"robots", text, re.I)),
            "has_403": bool(re.search(r"\b403\b", text)),
            "has_cloudflare": bool(re.search(r"cloudflare|challenge|turnstile|captcha", text, re.I)),
            "has_screenshot": bool(re.search(r"screenshot|截图", text, re.I)),
            "has_dataset": bool(re.search(r"dataset|数据集|curated", text, re.I)),
            "truncated": bool(re.search(r"truncat|截断", text, re.I)),
        })
        if report_info[-1]["empty"]:
            flags.append(f"report_result #{rep.get('id')} has empty text")
        if report_info[-1]["truncated"]:
            flags.append(f"report_result #{rep.get('id')} mentions truncation")

    dataset_info = []
    for ds in d["datasets"]:
        a = ds.get("args") or {}
        items = a.get("items") if isinstance(a.get("items"), list) else []
        fields = a.get("fields") if isinstance(a.get("fields"), list) else []
        groups = a.get("groups") if isinstance(a.get("groups"), list) else []
        stats = a.get("stats") if isinstance(a.get("stats"), dict) else {}
        declared = [f.get("name") for f in fields if isinstance(f, dict) and f.get("name")]
        item_keys = sorted({k for it in items if isinstance(it, dict) for k in it})
        item_sigs = {}
        for it in items:
            s = json.dumps(it, sort_keys=True, ensure_ascii=False, separators=(",", ":"))
            item_sigs[s] = item_sigs.get(s, 0) + 1
        dup_items = sum(1 for v in item_sigs.values() if v > 1)
        junk = []
        for it in items:
            for path, val in scalar_nodes(it):
                if isinstance(val, str):
                    for pat in JUNK_PATTERNS:
                        if pat.search(val):
                            junk.append({"path": path, "value": val[:120], "pattern": pat.pattern})
                            break
        bad_urls = []
        for it in items:
            for path, val in scalar_nodes(it):
                key = path.rsplit(".", 1)[-1].rsplit("[", 1)[0].lower()
                if "url" in key and isinstance(val, str):
                    if not URL_RE.match(val.strip()) and val.strip():
                        bad_urls.append({"path": path, "value": val[:160]})
        stats_total = stats.get("total")
        stats_ok = isinstance(stats_total, int) and stats_total == len(items)
        per_source = stats.get("per_source") if isinstance(stats.get("per_source"), dict) else {}
        per_type = stats.get("per_type") if isinstance(stats.get("per_type"), dict) else {}
        per_source_ok = (not per_source) or sum(v for v in per_source.values() if isinstance(v, int)) == len(items)
        per_type_ok = (not per_type) or sum(v for v in per_type.values() if isinstance(v, int)) == len(items)
        group_sum = {}
        for g in groups:
            if isinstance(g, dict) and g.get("field") and isinstance(g.get("count"), int):
                group_sum[g["field"]] = group_sum.get(g["field"], 0) + g["count"]
        group_ok = all(v == len(items) for v in group_sum.values()) if group_sum else None
        missing_declared = sorted(set(declared) - set(item_keys)) if declared else []
        undeclared = sorted(set(item_keys) - set(declared)) if declared else []
        record_count = len(dict_records)
        item_count = len(items)
        if not stats_ok:
            flags.append(f"dataset #{ds.get('id')}: stats.total={stats_total!r} vs items={item_count}")
        if not per_source_ok:
            flags.append(f"dataset #{ds.get('id')}: per_source sum != items ({item_count})")
        if not per_type_ok:
            flags.append(f"dataset #{ds.get('id')}: per_type sum != items ({item_count})")
        if group_ok is False:
            flags.append(f"dataset #{ds.get('id')}: some groups counts != items ({item_count})")
        if item_count > record_count and record_count:
            flags.append(f"dataset #{ds.get('id')}: {item_count} items from {record_count} records (invented rows?)")
        if missing_declared:
            flags.append(f"dataset #{ds.get('id')}: declared fields absent from every item: {missing_declared}")
        if undeclared:
            flags.append(f"dataset #{ds.get('id')}: item keys not declared in fields: {undeclared}")
        if junk:
            flags.append(f"dataset #{ds.get('id')}: {len(junk)} junk-looking values")
        if bad_urls:
            flags.append(f"dataset #{ds.get('id')}: {len(bad_urls)} non-URL url-field values")
        if dup_items:
            flags.append(f"dataset #{ds.get('id')}: {dup_items} duplicated item payloads")
        dataset_info.append({
            "id": ds.get("id"),
            "items": item_count,
            "fields": len(fields),
            "groups": len(groups),
            "declared_fields": declared,
            "item_keys": item_keys,
            "stats_total": stats_total,
            "stats_ok": stats_ok,
            "per_source_ok": per_source_ok,
            "per_type_ok": per_type_ok,
            "group_counts_ok": group_ok,
            "duplicate_items": dup_items,
            "junk": junk[:10],
            "bad_urls": bad_urls[:10],
            "missing": a.get("message"),
            "summary": a.get("summary"),
            "notes_count": len(a.get("notes") or []),
            "records_at_dataset_time": record_count,
            "stats": stats,
        })

    crawl_info = []
    for cr in d["crawls"]:
        a = cr.get("args") or {}
        try:
            res = json.loads(cr.get("result") or "{}")
        except (json.JSONDecodeError, TypeError):
            res = {}
        pages = res.get("pages") if isinstance(res.get("pages"), list) else []
        reasons = {}
        for p in pages:
            if isinstance(p, dict) and p.get("skipped_reason"):
                reasons[p["skipped_reason"]] = reasons.get(p["skipped_reason"], 0) + 1
        err = res.get("error") or res.get("message") if isinstance(res, dict) else None
        crawl_info.append({
            "id": cr.get("id"),
            "args": a,
            "fetched": res.get("fetched"),
            "skipped": res.get("skipped"),
            "clamped": res.get("clamped"),
            "truncated": res.get("truncated"),
            "links_seen": res.get("links_seen"),
            "skipped_reasons": reasons,
            "error": err,
            "pages": len(pages),
        })

    tasks = d["tasks"]
    task_bad = [{"id": t["id"], "status": t["status"], "title": t["title"], "result_head": (t.get("result") or "")[:300]}
                for t in tasks if t.get("status") not in ("finished",)]
    if task_bad:
        flags.append(f"{len(task_bad)} task(s) not finished: {[(t['id'], t['status']) for t in task_bad]}")
    if d.get("last_error"):
        flags.append(f"last msglog error: {d['last_error'][:200]}")
    if not d["reports"]:
        flags.append("no report_result")
    if not collect:
        flags.append("no collect_result")
    if collect and not records:
        flags.append("collect_result(s) with no records")
    if collect and not keywords:
        flags.append("collect_result(s) with no keywords")
    if collect and not signals:
        flags.append("collect_result(s) with no hot_signals")
    if kw_info["count"] and kw_info["missing_weight"]:
        flags.append(f"{kw_info['missing_weight']}/{kw_info['count']} keywords have no weight field")
    if sig_info["count"] and sig_info["unknown_weights"]:
        flags.append(f"{sig_info['unknown_weights']}/{sig_info['count']} hot_signals carry a non-numeric weight")
    if d["datasets"] and dataset_info and dataset_info[0]["items"] != len(dict_records):
        flags.append(f"dataset items ({dataset_info[0]['items']}) != records ({len(dict_records)})")

    return {
        "name": entry["name"],
        "flow": fid,
        "flow_ids": entry.get("flowIds", [fid]),
        "status": (d.get("flow") or {}).get("status"),
        "status_in_summary": entry.get("status"),
        "expect": entry.get("expect", ""),
        "tasks": [{"id": t["id"], "status": t["status"], "title": t["title"], "result_len": len(t.get("result") or "")} for t in tasks],
        "task_bad": task_bad,
        "last_toolcall": d.get("last_toolcall"),
        "collect_calls": collect_calls,
        "collect_calls_accepted": collect_calls - len(rejected_calls),
        "rejected_calls": rejected_calls,
        "rejected_totals": rejected_totals,
        "records": len(dict_records),
        "records_unique": len(sigs),
        "duplicate_record_groups": len(dup_groups),
        "record_keys": record_keys,
        "url_fields_present": url_fields_present,
        "records_with_url": records_with_url,
        "records_missing_url": records_missing_url,
        "records_with_empty_fields": records_with_empty,
        "empty_field_counts": empty_fields,
        "pages_collected": pages_collected,
        "pages_skipped": pages_skipped,
        "keywords": {
            "raw_count": len(keywords),
            "unique": len({json.dumps(k, sort_keys=True, ensure_ascii=False) for k in keywords}),
            **{k: v for k, v in kw_info.items() if k != "sample"},
            "sample": keywords[:5],
        },
        "hot_signals": {
            "raw_count": len(signals),
            "unique": len({json.dumps(s, sort_keys=True, ensure_ascii=False) for s in signals}),
            **{k: v for k, v in sig_info.items() if k != "sample"},
            "sample": signals[:3],
        },
        "evidence": len(evidences),
        "reports": report_info,
        "datasets": dataset_info,
        "crawls": crawl_info,
        "screenshots": d.get("screenshots"),
        "toolcalls": d.get("toolcalls"),
        "flags": flags,
    }


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--summary", default=str(ROOT / "scenario-queue-summary.json"))
    ap.add_argument("--out", default=str(ROOT / "scenario-quality"))
    args = ap.parse_args()
    entries = json.loads(Path(args.summary).read_text(encoding="utf-8-sig"))
    results = [judge(e) for e in entries]
    out = Path(args.out)
    out.with_suffix(".json").write_text(json.dumps(results, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    lines = ["# Scenario quality checks", ""]
    for r in results:
        lines.append(f"## {r['name']} (flow {r.get('flow')})")
        lines.append("")
        if r.get("flow") is None:
            lines.append("- missing flow")
            lines.append("")
            continue
        lines.append(f"- status={r.get('status')} records={r.get('records')} unique={r.get('records_unique')} "
                     f"keywords={r['keywords']['raw_count']} signals={r['hot_signals']['raw_count']} "
                     f"evidence={r.get('evidence')} reports={len(r.get('reports') or [])} "
                     f"datasets={len(r.get('datasets') or [])} screenshots={r.get('screenshots')}")
        for flag in r.get("flags") or []:
            lines.append(f"- FLAG: {flag}")
        lines.append("")
    out.with_suffix(".md").write_text("\n".join(lines) + "\n", encoding="utf-8")
    print("\n".join(lines))


if __name__ == "__main__":
    main()
