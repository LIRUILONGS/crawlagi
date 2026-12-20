#!/usr/bin/env python3
"""Verify the post-fix scenario run against the database.

Usage: python3 scripts/dev/post-verify-scenarios.py [--summary scenario-queue-summary.json] [--out scenario-quality-post]

Reads the live database through `docker exec crawlui-pg psql` and the queue log; writes one
JSON document per scenario with the fix-specific metrics and a markdown checklist. Unlike
judge-scenarios.py it only counts finished collect_result calls as accepted records and it
records the evidence needed for the 12 scenario-test fixes.
"""
import argparse
import hashlib
import json
import re
import subprocess
from datetime import datetime, timezone
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
URL_FIELDS = ("url", "source_url", "page_url", "product_url", "link", "href", "image_url", "repo_url", "profile_url", "permalink")
URL_RE = re.compile(r"^https?://", re.I)
METADATA_KEYS = {"source_url", "record_type", "out_of_scope"}


def psql(sql):
    out = subprocess.run(
        ["docker", "exec", "crawlui-pg", "psql", "-U", "postgres", "-d", "crawlagidb", "-tAc", sql],
        capture_output=True,
    )
    return out.stdout.decode("utf-8", "replace").strip()


def docker_exec(container, script):
    out = subprocess.run(["docker", "exec", container, "sh", "-c", script], capture_output=True)
    return (out.stdout + out.stderr).decode("utf-8", "replace").strip()


FLOW_SQL = """
select json_build_object(
  'flow', (select row_to_json(f) from (select id, status, title, created_at, updated_at from flows where id=%(id)s) f),
  'tasks', (select coalesce(json_agg(json_build_object('id', id, 'status', status, 'title', title, 'result', result, 'created_at', created_at, 'updated_at', updated_at) order by id), '[]') from tasks where flow_id=%(id)s),
  'subtasks', (select coalesce(json_agg(json_build_object('id', s.id, 'task_id', s.task_id, 'status', s.status, 'title', s.title, 'result', s.result, 'created_at', s.created_at, 'updated_at', s.updated_at, 'tools', (select count(*) from toolcalls tc where tc.subtask_id=s.id), 'first_tool', (select min(created_at) from toolcalls tc where tc.subtask_id=s.id), 'last_tool', (select max(created_at) from toolcalls tc where tc.subtask_id=s.id)) order by s.id), '[]') from subtasks s join tasks t on s.task_id=t.id where t.flow_id=%(id)s),
  'collects', (select coalesce(json_agg(json_build_object('id', id, 'status', status, 'task_id', task_id, 'subtask_id', subtask_id, 'created_at', created_at, 'result', result, 'args', args::jsonb) order by id), '[]') from toolcalls where flow_id=%(id)s and name='collect_result'),
  'reports', (select coalesce(json_agg(json_build_object('id', id, 'status', status, 'task_id', task_id, 'subtask_id', subtask_id, 'created_at', created_at, 'text', (args::jsonb)->>'result') order by id), '[]') from toolcalls where flow_id=%(id)s and name='report_result'),
  'datasets', (select coalesce(json_agg(json_build_object('id', id, 'status', status, 'task_id', task_id, 'subtask_id', subtask_id, 'created_at', created_at, 'result', result, 'args', args::jsonb) order by id), '[]') from toolcalls where flow_id=%(id)s and name='dataset_result'),
  'crawls', (select coalesce(json_agg(json_build_object('id', id, 'status', status, 'task_id', task_id, 'subtask_id', subtask_id, 'created_at', created_at, 'args', args::jsonb, 'fetched', ((result::jsonb)->>'fetched')::int, 'skipped', ((result::jsonb)->>'skipped')::int, 'truncated', ((result::jsonb)->>'truncated')::bool, 'screenshots_failed', ((result::jsonb)->>'screenshots_failed')::int, 'error', ((result::jsonb)->>'error'), 'pages', (select coalesce(json_agg(json_build_object('url', p->>'url', 'depth', (p->>'depth')::int, 'status', (p->>'status')::int, 'bytes', (p->>'bytes')::int, 'skipped_reason', p->>'skipped_reason', 'title', p->>'title', 'screenshot', p->>'screenshot', 'content_hash', p->>'content_hash', 'content_present', (p ? 'content'), 'content_sha256', case when coalesce(p->>'content','') <> '' then 'sha256:'||encode(sha256(convert_to(p->>'content','UTF8')),'hex') else null end)), '[]') from jsonb_array_elements(coalesce((result::jsonb)->'pages','[]'::jsonb)) as p)) order by id), '[]') from toolcalls where flow_id=%(id)s and name='crawl' and left(result,1)='{'),
  'browsers', (select coalesce(json_agg(json_build_object('id', id, 'status', status, 'task_id', task_id, 'subtask_id', subtask_id, 'created_at', created_at, 'args', args::jsonb, 'result', left(result, 4000)) order by id), '[]') from toolcalls where flow_id=%(id)s and name='browser'),
  'terminals', (select coalesce(json_agg(json_build_object('id', id, 'status', status, 'task_id', task_id, 'subtask_id', subtask_id, 'created_at', created_at, 'cwd', (args::jsonb)->>'cwd', 'input', (args::jsonb)->>'input', 'result', left(result, 2000)) order by id), '[]') from toolcalls where flow_id=%(id)s and name='terminal'),
  'screenshots', (select coalesce(json_agg(json_build_object('id', id, 'name', name, 'url', url, 'task_id', task_id, 'subtask_id', subtask_id, 'created_at', created_at) order by id), '[]') from screenshots where flow_id=%(id)s),
  'containers', (select coalesce(json_agg(json_build_object('id', id, 'name', name, 'type', type, 'status', status, 'host_ports', host_ports, 'local_dir', local_dir) order by id), '[]') from containers where flow_id=%(id)s),
  'toolcalls', (select coalesce(json_object_agg(name, n), '{}') from (select name, count(*) n from toolcalls where flow_id=%(id)s group by name) x),
  'toolcall_status', (select coalesce(json_object_agg(name||':'||status, n), '{}') from (select name, status::text as status, count(*) n from toolcalls where flow_id=%(id)s group by name, status) x),
  'last_toolcall', (select json_build_object('name', name, 'status', status, 'created_at', created_at, 'updated_at', updated_at) from toolcalls where flow_id=%(id)s order by id desc limit 1),
  'last_error', (select left(message, 400) from msglogs where flow_id=%(id)s and message ilike '%%error%%' order by id desc limit 1),
  'work_msgs', (select coalesce(json_agg(json_build_object('id', id, 'type', type, 'message', left(message, 400)) order by id), '[]') from msglogs where flow_id=%(id)s and (message ilike '%%permission denied%%' or message ilike '%%operation not permitted%%' or message ilike '%%chown%%' or message ilike '%%not writable%%' or message ilike '%%read-only%%')),
  'robots_msgs', (select coalesce(json_agg(json_build_object('id', id, 'type', type, 'message', left(message, 300)) order by id), '[]') from (select id, type, message from msglogs where flow_id=%(id)s and message ilike '%%robots%%' order by id limit 20) z),
  'wall_msgs', (select coalesce(json_agg(json_build_object('id', id, 'type', type, 'message', left(message, 300)) order by id), '[]') from msglogs where flow_id=%(id)s and (message ilike '%%wall clock%%' or message ilike '%%wall-clock%%' or message ilike '%%loop detected%%')),
  'port_msgs', (select coalesce(json_agg(json_build_object('id', id, 'type', type, 'message', left(message, 400)) order by id), '[]') from msglogs where flow_id=%(id)s and (message ilike '%%port is already allocated%%' or message ilike '%%Bind for%%' or message ilike '%%no free host port%%')),
  'dataset_events', (select coalesce(json_agg(json_build_object('id', id, 'subtask_id', subtask_id, 'message', left(message, 300)) order by id), '[]') from msglogs where flow_id=%(id)s and (message ilike '%%Dataset curation failed%%' or message ilike '%%dataset curator%%')),
  'task_result_wall', (select coalesce(json_agg(json_build_object('id', id, 'result', left(result, 1000))), '[]') from tasks where flow_id=%(id)s and (result ilike '%%wall clock%%' or result ilike '%%wall-clock%%' or result ilike '%%budget%%')),
  'task_count', (select count(*) from tasks where flow_id=%(id)s),
  'subtask_count', (select count(*) from subtasks s join tasks t on s.task_id=t.id where t.flow_id=%(id)s)
)
"""


def parse_ts(text):
    if not text:
        return None
    value = str(text).strip().replace("Z", "+00:00")
    parsed = None
    try:
        parsed = datetime.fromisoformat(value)
    except ValueError:
        try:
            parsed = datetime.fromisoformat(value.split(".")[0])
        except ValueError:
            return None
    if parsed.tzinfo is None:
        parsed = parsed.replace(tzinfo=timezone.utc)
    return parsed


def mins_between(a, b):
    a, b = parse_ts(a), parse_ts(b)
    if not a or not b:
        return None
    return round((b - a).total_seconds() / 60.0, 1)


def good_url(value):
    return isinstance(value, str) and bool(URL_RE.match(value.strip()))


def canonical_json(obj):
    return json.dumps(obj, sort_keys=True, ensure_ascii=False, separators=(",", ":"))


def parse_gt(text):
    out = {}
    if not text:
        return out
    m = re.search(r"records: total=(\d+) distinct=(\d+) source_urls=(\d+) hosts=(\d+) untyped=(\d+)", text)
    if m:
        out["records"] = dict(zip(("total", "distinct", "source_urls", "hosts", "untyped"), map(int, m.groups())))
    m = re.search(r"content hashes: verified=(\d+) unverified=(\d+)", text)
    if m:
        out["content_hashes"] = {"verified": int(m.group(1)), "unverified": int(m.group(2))}
    m = re.search(r"hot signals: terms=(\d+) signals=(\d+) weights_unknown=(\d+)", text)
    if m:
        out["hot_signals"] = dict(zip(("terms", "signals", "weights_unknown"), map(int, m.groups())))
    return out


def section(text, heading):
    if not text:
        return ""
    lines = text.splitlines()
    start = None
    for i, line in enumerate(lines):
        if re.match(r"^#+\s+" + re.escape(heading) + r"\b", line.strip(), re.I):
            start = i
            break
    if start is None:
        return ""
    end = len(lines)
    for i in range(start + 1, len(lines)):
        if re.match(r"^#{1,3}\s+", lines[i].strip()):
            end = i
            break
    return "\n".join(lines[start:end])


def report_metrics(text):
    out = {
        "length": len(text or ""),
        "ground_truth": parse_gt(text),
        "sections": {},
        "keyword_rows": 0,
        "keyword_unknown_rows": 0,
        "keyword_entries": [],
        "keyword_section_sample": "",
        "records_section_sample": "",
    }
    for heading in ("Scope", "Coverage", "Keywords", "Source mix", "Caveats", "Evidence index", "Records"):
        out["sections"][heading] = bool(section(text, heading))
    kw = section(text, "Keywords")
    out["keyword_section_sample"] = kw[:2500]
    for line in kw.splitlines():
        cells = [c.strip() for c in line.strip().strip("|").split("|")] if line.strip().startswith("|") else []
        if len(cells) < 2 or not cells[0] or set(cells[0]) <= set("-: "):
            continue
        if cells[0].lower() in ("term", "keyword", "keywords", "词条", "关键词"):
            continue
        out["keyword_rows"] += 1
        if cells[1].lower() == "unknown":
            out["keyword_unknown_rows"] += 1
        if len(out["keyword_entries"]) < 40:
            out["keyword_entries"].append({"term": cells[0][:80], "weight": cells[1][:40]})
    rec = section(text, "Records")
    out["records_section_sample"] = rec[:2500]
    return out


def hash_verified(hash_value, page_hashes):
    if not isinstance(hash_value, str):
        return False
    h = hash_value.strip().lower()
    return h in page_hashes


def analyze(entry, chosen_id, all_ids):
    raw = psql(FLOW_SQL % {"id": chosen_id})
    try:
        d = json.loads(raw)
    except json.JSONDecodeError:
        return {"name": entry["name"], "flow": chosen_id, "flow_ids": all_ids, "status": "unreadable", "raw": raw[:1000]}

    name = entry["name"]
    flow = d.get("flow") or {}
    collect = d.get("collects") or []
    accepted = [c for c in collect if c.get("status") == "finished"]
    rejected = [c for c in collect if c.get("status") != "finished"]

    def rows(calls, key):
        total = 0
        for c in calls:
            v = (c.get("args") or {}).get(key)
            if isinstance(v, list):
                total += len(v)
        return total

    accepted_records = []
    for c in accepted:
        for r in (c.get("args") or {}).get("records") or []:
            if isinstance(r, dict):
                accepted_records.append((c.get("task_id"), c.get("id"), r))

    records = [r for _, _, r in accepted_records]
    record_types = {}
    untyped = 0
    for r in records:
        rt = str(r.get("record_type") or "").strip()
        if rt:
            record_types[rt] = record_types.get(rt, 0) + 1
        else:
            untyped += 1

    page_hashes_by_task = {}
    crawl_hash_counts = {"pages": 0, "with_content": 0, "with_reported_hash": 0}
    crawl_reasons = {}
    crawl_screenshots_failed = 0
    crawl_rows = []
    for cr in d.get("crawls") or []:
        pages = cr.get("pages") or []
        cls = {"id": cr.get("id"), "status": cr.get("status"), "fetched": cr.get("fetched"), "skipped": cr.get("skipped"),
               "truncated": cr.get("truncated"), "screenshots_failed": cr.get("screenshots_failed"),
               "error": cr.get("error"), "robots_skips": 0, "skip_reasons": {}, "pages": len(pages),
               "args": cr.get("args")}
        for p in pages:
            crawl_hash_counts["pages"] += 1
            if p.get("content_present"):
                crawl_hash_counts["with_content"] += 1
            if p.get("content_hash"):
                crawl_hash_counts["with_reported_hash"] += 1
            reason = p.get("skipped_reason")
            if reason:
                crawl_reasons[reason] = crawl_reasons.get(reason, 0) + 1
                cls["skip_reasons"][reason] = cls["skip_reasons"].get(reason, 0) + 1
                if reason == "robots":
                    cls["robots_skips"] += 1
            if p.get("content_hash"):
                page_hashes_by_task.setdefault(cr.get("task_id"), set()).add(str(p["content_hash"]).strip().lower())
            if p.get("content_sha256"):
                page_hashes_by_task.setdefault(cr.get("task_id"), set()).add(str(p["content_sha256"]).strip().lower())
        crawl_screenshots_failed += cr.get("screenshots_failed") or 0
        crawl_rows.append(cls)

    # Records and content-hash provenance, per task.
    record_checks = {"source_url_missing": 0, "alias_only": 0, "content_hash_present": 0,
                     "content_hash_verified": 0, "content_hash_unverified": 0,
                     "unverified_samples": [], "unverified_by_task": {}, "hash_formats": {}}
    for task_id, call_id, r in accepted_records:
        src = r.get("source_url")
        if not isinstance(src, str) or not src.strip():
            aliases = [k for k in ("url", "page_url", "from_url") if isinstance(r.get(k), str) and r.get(k).strip()]
            if aliases:
                record_checks["alias_only"] += 1
            else:
                record_checks["source_url_missing"] += 1
        h = r.get("content_hash")
        if h is not None and str(h).strip():
            record_checks["content_hash_present"] += 1
            fmt = "sha256:" if str(h).lower().startswith("sha256:") else ("raw_hex" if re.fullmatch(r"[0-9a-fA-F]{64}", str(h)) else "other")
            record_checks["hash_formats"][fmt] = record_checks["hash_formats"].get(fmt, 0) + 1
            if hash_verified(str(h), page_hashes_by_task.get(task_id, set())):
                record_checks["content_hash_verified"] += 1
            else:
                record_checks["content_hash_unverified"] += 1
                record_checks["unverified_by_task"][str(task_id)] = record_checks["unverified_by_task"].get(str(task_id), 0) + 1
                if len(record_checks["unverified_samples"]) < 5:
                    record_checks["unverified_samples"].append({"task_id": task_id, "call_id": call_id, "hash": str(h)[:90]})

    # Signals and keywords.
    kw = {"accepted_calls": len(accepted), "keywords_total": rows(accepted, "keywords"),
          "signals_total": rows(accepted, "hot_signals"), "signals_weighted": 0, "signals_unweighted": 0,
          "terms_weighted": set(), "terms_unweighted": set(), "evidence_total": rows(accepted, "evidence")}
    weighted_terms_by_task = {}
    for c in accepted:
        a = c.get("args") or {}
        for k in a.get("keywords") or []:
            if isinstance(k, str) and k.strip():
                kw["terms_unweighted"].add(k.strip().lower())
        for s in a.get("hot_signals") or []:
            if not isinstance(s, dict):
                continue
            term = str(s.get("term") or "").strip().lower()
            w = s.get("weight")
            if isinstance(w, (int, float)):
                kw["signals_weighted"] += 1
                if term:
                    kw["terms_weighted"].add(term)
                    weighted_terms_by_task.setdefault(c.get("task_id"), set()).add(term)
            else:
                kw["signals_unweighted"] += 1
                if term:
                    kw["terms_unweighted"].add(term)
    weighted_terms = kw["terms_weighted"]
    unweighted_terms = kw["terms_unweighted"] - weighted_terms
    kw["terms_weighted"] = len(weighted_terms)
    kw["terms_unweighted"] = len(unweighted_terms)

    datasets = []
    for ds in d.get("datasets") or []:
        a = ds.get("args") or {}
        items = a.get("items") if isinstance(a.get("items"), list) else []
        stats = a.get("stats") if isinstance(a.get("stats"), dict) else {}
        per_type = stats.get("per_type") if isinstance(stats.get("per_type"), dict) else {}
        per_source = stats.get("per_source") if isinstance(stats.get("per_source"), dict) else {}
        groups = a.get("groups") if isinstance(a.get("groups"), list) else []
        metadata_only = 0
        for it in items:
            if isinstance(it, dict):
                data_keys = [k for k, v in it.items() if k not in METADATA_KEYS and v not in (None, "")]
                if not data_keys:
                    metadata_only += 1
        group_sums = {}
        for g in groups:
            if isinstance(g, dict) and g.get("field") and isinstance(g.get("count"), int):
                group_sums[g["field"]] = group_sums.get(g["field"], 0) + g["count"]
        it_hashes = [str(it.get("content_hash")) for it in items if isinstance(it, dict) and it.get("content_hash")]
        datasets.append({
            "id": ds.get("id"), "status": ds.get("status"), "task_id": ds.get("task_id"),
            "error": (ds.get("result") or "")[:500], "items": len(items),
            "stats_total": stats.get("total"),
            "stats_total_ok": stats.get("total") == len(items),
            "per_type": per_type, "per_type_sum": sum(v for v in per_type.values() if isinstance(v, int)),
            "per_type_ok": (not per_type) or sum(v for v in per_type.values() if isinstance(v, int)) == len(items),
            "per_source_sum": sum(v for v in per_source.values() if isinstance(v, int)),
            "per_source_ok": (not per_source) or sum(v for v in per_source.values() if isinstance(v, int)) == len(items),
            "groups": len(groups), "group_sums": group_sums,
            "group_ok": all(v == len(items) for v in group_sums.values()) if group_sums else None,
            "metadata_only_items": metadata_only,
            "item_record_types": {},
            "fields_declared": len(a.get("fields") or []),
            "notes": a.get("notes") or [],
            "notes_mention_content_hash": any("content_hash" in str(n).lower() for n in (a.get("notes") or [])),
            "items_with_content_hash": len(it_hashes),
        })
        for it in items:
            if isinstance(it, dict):
                rt = str(it.get("record_type") or "")
                if rt:
                    datasets[-1]["item_record_types"][rt] = datasets[-1]["item_record_types"].get(rt, 0) + 1

    reports = []
    for rep in d.get("reports") or []:
        rm = report_metrics(rep.get("text") or "")
        rm["id"] = rep.get("id")
        rm["task_id"] = rep.get("task_id")
        weighted = weighted_terms_by_task.get(rep.get("task_id"), set())
        unjustified = []
        for entry in rm.get("keyword_entries", []):
            if str(entry.get("weight", "")).strip().lower() == "unknown":
                term = str(entry.get("term", "")).strip().strip("`\"' ").lower()
                if term in weighted:
                    unjustified.append(term)
        rm["unknown_with_weighted_signal"] = unjustified
        reports.append(rm)

    # Subtasks and time.
    subs = []
    now_iso = datetime.now(timezone.utc).isoformat()
    for s in d.get("subtasks") or []:
        start = s.get("first_tool") or s.get("created_at")
        end = now_iso if s.get("status") == "running" else s.get("updated_at")
        subs.append({
            "id": s.get("id"), "task_id": s.get("task_id"), "status": s.get("status"),
            "title": (s.get("title") or "")[:80], "tools": s.get("tools"),
            "minutes": mins_between(s.get("created_at"), s.get("updated_at")),
            "active_minutes": mins_between(start, end),
            "wall_clock_stop": bool(re.search(r"stopped after .*wall clock|wall clock; partial", s.get("result") or "", re.I)),
        })
    max_subtask_minutes = max([s["active_minutes"] for s in subs if s["active_minutes"] is not None], default=None)
    flow_end = now_iso if (flow or {}).get("status") == "running" else (flow or {}).get("updated_at")
    flow_minutes = mins_between((flow or {}).get("created_at"), flow_end)

    terminals = d.get("terminals") or []
    term_permission = [t for t in terminals if re.search(r"permission denied|operation not permitted", (t.get("result") or "") + " " + (t.get("input") or ""), re.I)]
    term_reddit = [t for t in terminals if re.search(r"reddit\.com", (t.get("input") or ""), re.I)]
    term_curl_reddit = [t for t in term_reddit if re.search(r"\b(curl|wget|python|requests|http)\b", (t.get("input") or ""), re.I)]
    term_work_cwd = sum(1 for t in terminals if (t.get("cwd") or "").strip() == "/work")
    term_tmp_cwd = sum(1 for t in terminals if (t.get("cwd") or "").strip() == "/tmp")

    browsers = d.get("browsers") or []
    browser_robots_refusals = [b for b in browsers if "browser refused: robots" in (b.get("result") or "")]
    browser_reddit = [b for b in browsers if re.search(r"reddit\.com", json.dumps(b.get("args") or {}), re.I)]

    loops = []
    for c in collect:
        if c.get("status") != "finished" and "loop detected" in (c.get("result") or ""):
            loops.append({"id": c.get("id"), "result": (c.get("result") or "")[:300]})
    # loop refusals can appear on any tool, query them directly
    loop_raw = psql((f"select coalesce(json_agg(json_build_object('id', id, 'name', name, 'result', left(result, 200)) order by id), '[]') from toolcalls where flow_id={chosen_id} and result ilike '%loop detected%'")).strip()
    try:
        loops = json.loads(loop_raw)
    except json.JSONDecodeError:
        pass

    # Screenshots: rows, files under the new and legacy dirs, sandbox visibility.
    container = "crawlagi-terminal-%s" % chosen_id
    mount = docker_exec("crawlui-app", "true") if False else ""
    insp = subprocess.run(["docker", "inspect", container, "--format", "{{json .Mounts}}"], capture_output=True)
    work_mount = insp.stdout.decode("utf-8", "replace").strip() if insp.returncode == 0 else ""
    shots = d.get("screenshots") or []
    shot_files = []
    for s in shots:
        nm = s.get("name") or ""
        new_path = f"/opt/crawlagi/data/flow-{chosen_id}/screenshots/flow-{chosen_id}/{nm}"
        legacy_path = f"/opt/crawlagi/data/screenshots/flow-{chosen_id}/{nm}"
        script = f"if [ -f '{new_path}' ]; then echo new; elif [ -f '{legacy_path}' ]; then echo legacy; else echo missing; fi"
        where = docker_exec("crawlui-app", script)
        shot_files.append({"name": nm, "where": where})
    sandbox_shot_listing = ""
    if work_mount:
        try:
            ins = json.loads(work_mount)
            if ins and ins[0].get("Type") == "bind":
                sandbox_shot_listing = docker_exec("crawlagi-terminal-%s" % chosen_id, "ls -1 /work/screenshots/flow-%s 2>&1 | head -5" % chosen_id)
            else:
                sandbox_shot_listing = docker_exec("crawlagi-terminal-%s" % chosen_id, "ls -1 /work/screenshots/flow-%s 2>&1 | head -5; ls -1 /work 2>&1 | head -5" % chosen_id)
        except json.JSONDecodeError:
            pass
    # Evidence paths cited by accepted collect calls.
    evidences = []
    for c in accepted:
        for e in (c.get("args") or {}).get("evidence") or []:
            if isinstance(e, str):
                evidences.append(e)
    evidence_samples = evidences[:20]

    # Work dir ownership: host app dir and sandbox /work.
    app_work_owner = docker_exec("crawlui-app", f"ls -ld /opt/crawlagi/data/flow-{chosen_id} 2>&1")
    sandbox_work_owner = docker_exec(container, "ls -ld /work 2>&1; id") if work_mount else ""

    result = {
        "name": name,
        "flow": chosen_id,
        "flow_ids": all_ids,
        "expect": entry.get("expect", ""),
        "status": flow.get("status"),
        "summary_status": entry.get("status"),
        "title": flow.get("title"),
        "flow_minutes": flow_minutes,
        "tasks": [{"id": t.get("id"), "status": t.get("status"), "title": (t.get("title") or "")[:90]} for t in d.get("tasks") or []],
        "subtasks": subs,
        "max_subtask_minutes": max_subtask_minutes,
        "subtask_count": d.get("subtask_count"),
        "task_count": d.get("task_count"),
        "collect": {
            "calls": len(collect), "accepted_calls": len(accepted), "rejected_calls": len(rejected),
            "rejected": [{"id": r.get("id"), "result": (r.get("result") or "")[:1500]} for r in rejected],
            "rejected_record_rows": rows(rejected, "records"),
            "rejected_keyword_rows": rows(rejected, "keywords"),
            "accepted_record_rows": len(records),
            "accepted_keyword_rows": rows(accepted, "keywords"),
            "accepted_signal_rows": rows(accepted, "hot_signals"),
            "accepted_evidence_rows": rows(accepted, "evidence"),
        },
        "records": {
            "count": len(records), "unique": len({canonical_json(r) for r in records}),
            "record_types": record_types, "untyped": untyped,
            "keys_union": sorted({k for r in records for k in r}),
            "url_fields_present": sorted({k for r in records for k in r if "url" in k.lower() or "link" in k.lower() or "href" in k.lower()}),
            "missing_url": sum(1 for r in records if not any(good_url(r.get(k)) for k in r if any(u in k.lower() for u in ("url", "link", "href")))),
            **record_checks,
        },
        "keywords": kw,
        "datasets": datasets,
        "reports": reports,
        "crawls": crawl_rows,
        "crawl_totals": {
            "calls": len(crawl_rows), "pages": crawl_hash_counts["pages"],
            "with_content": crawl_hash_counts["with_content"], "with_reported_hash": crawl_hash_counts["with_reported_hash"],
            "reasons": crawl_reasons, "screenshots_failed": crawl_screenshots_failed,
        },
        "browsers": {
            "calls": len(browsers), "robots_refusals": len(browser_robots_refusals),
            "robots_refusal_samples": [{"id": b.get("id"), "url": (b.get("args") or {}).get("url"), "result": (b.get("result") or "")[:240]} for b in browser_robots_refusals[:5]],
            "reddit_calls": len(browser_reddit),
            "reddit_urls": [(b.get("args") or {}).get("url") for b in browser_reddit[:10]],
        },
        "terminals": {
            "calls": len(terminals), "permission_denied_mentions": len(term_permission),
            "permission_samples": [{"id": t.get("id"), "input": (t.get("input") or "")[:160], "result": (t.get("result") or "")[:240]} for t in term_permission[:5]],
            "reddit_calls": len(term_reddit), "reddit_fetch_calls": len(term_curl_reddit),
            "reddit_fetch_samples": [{"id": t.get("id"), "input": (t.get("input") or "")[:220]} for t in term_curl_reddit[:5]],
            "cwd_work": term_work_cwd, "cwd_tmp": term_tmp_cwd,
        },
        "loops": loops,
        "screenshots": {
            "rows": len(shots), "files": shot_files,
            "crawl_screenshots_failed": crawl_screenshots_failed,
            "work_mount": work_mount,
            "sandbox_listing": sandbox_shot_listing,
            "app_work_owner": app_work_owner,
            "sandbox_work_owner": sandbox_work_owner,
        },
        "evidence": {"count": len(evidences), "samples": evidence_samples,
                     "absolute": sum(1 for e in evidences if e.strip().startswith("/")),
                     "screenshots": sum(1 for e in evidences if e.strip().startswith("screenshots/"))},
        "work_msgs": d.get("work_msgs") or [],
        "robots_msgs": d.get("robots_msgs") or [],
        "wall_msgs": d.get("wall_msgs") or [],
        "port_msgs": d.get("port_msgs") or [],
        "dataset_events": d.get("dataset_events") or [],
        "task_result_wall": d.get("task_result_wall") or [],
        "last_error": d.get("last_error"),
        "toolcalls": d.get("toolcalls"),
        "toolcall_status": d.get("toolcall_status"),
        "containers": d.get("containers") or [],
        "last_toolcall": d.get("last_toolcall"),
    }
    return result


def render(entries, results, log_path):
    lines = ["# Scenario quality checks — post-fix", ""]
    for r in results:
        lines.append(f"## {r['name']} (flow {r.get('flow')})")
        lines.append("")
        if r.get("status") == "unreadable" or "collect" not in r:
            lines.append(f"- no flow yet ({r.get('status')})")
            lines.append("")
            continue
        c = r["collect"]
        wc = sum(1 for s in r.get("subtasks") or [] if s.get("wall_clock_stop"))
        lines.append(f"- status={r['status']} flow_minutes={r.get('flow_minutes')} task_count={r.get('task_count')} subtasks={r.get('subtask_count')} max_subtask_active_minutes={r.get('max_subtask_minutes')} wall_clock_stops={wc}")
        lines.append(f"- collect calls={c['calls']} accepted={c['accepted_calls']} rejected={c['rejected_calls']} accepted_records={c['accepted_record_rows']} rejected_record_rows={c['rejected_record_rows']} accepted_keywords={c['accepted_keyword_rows']} rejected_keyword_rows={c['rejected_keyword_rows']}")
        rec = r["records"]
        lines.append(f"- records types={rec['record_types']} untyped={rec['untyped']} content_hash present={rec['content_hash_present']} verified={rec['content_hash_verified']} unverified={rec['content_hash_unverified']} alias_only={rec['alias_only']}")
        lines.append(f"- keywords total={r['keywords']['keywords_total']} signals={r['keywords']['signals_total']} weighted={r['keywords']['signals_weighted']} unweighted={r['keywords']['signals_unweighted']}")
        for ds in r["datasets"]:
            lines.append(f"- dataset #{ds['id']} status={ds['status']} items={ds['items']} stats_total={ds['stats_total']} total_ok={ds['stats_total_ok']} per_type_ok={ds['per_type_ok']} per_source_ok={ds['per_source_ok']} metadata_only={ds['metadata_only_items']} notes_content_hash={ds['notes_mention_content_hash']} types={ds['item_record_types']}")
        for rep in r["reports"]:
            gt = rep["ground_truth"]
            lines.append(f"- report #{rep['id']} len={rep['length']} ground_truth={gt} sections={rep['sections']} keyword_rows={rep['keyword_rows']} keyword_unknown_rows={rep['keyword_unknown_rows']}")
        ct = r["crawl_totals"]
        lines.append(f"- crawls calls={ct['calls']} pages={ct['pages']} with_content={ct['with_content']} with_reported_hash={ct['with_reported_hash']} reasons={ct['reasons']} screenshots_failed={ct['screenshots_failed']}")
        lines.append(f"- browsers calls={r['browsers']['calls']} robots_refusals={r['browsers']['robots_refusals']} reddit_calls={r['browsers']['reddit_calls']}; terminals calls={r['terminals']['calls']} permission_denied={r['terminals']['permission_denied_mentions']} reddit_calls={r['terminals']['reddit_calls']} reddit_fetch={r['terminals']['reddit_fetch_calls']} cwd_work={r['terminals']['cwd_work']} cwd_tmp={r['terminals']['cwd_tmp']}")
        lines.append(f"- loops={len(r['loops'])} screenshots rows={r['screenshots']['rows']} files={[(f['name'], f['where']) for f in r['screenshots']['files'][:5]]} failed={r['screenshots']['crawl_screenshots_failed']}")
        lines.append(f"- work_mount={r['screenshots']['work_mount'][:220]} sandbox_listing={r['screenshots']['sandbox_listing'][:160]!r} app_owner={r['screenshots']['app_work_owner'][:80]!r} sandbox_owner={r['screenshots']['sandbox_work_owner'][:80]!r}")
        if r["collect"]["rejected"]:
            for rr in r["collect"]["rejected"]:
                lines.append(f"- REJECTED collect #{rr['id']}: {rr['result'][:400]}")
        if r["work_msgs"]:
            lines.append(f"- work msgs={len(r['work_msgs'])} sample={r['work_msgs'][0]['message'][:200]!r}")
        if r["port_msgs"]:
            lines.append(f"- port msgs={len(r['port_msgs'])} sample={r['port_msgs'][0]['message'][:200]!r}")
        if r["wall_msgs"]:
            lines.append(f"- wall/loop msgs={len(r['wall_msgs'])} sample={r['wall_msgs'][0]['message'][:200]!r}")
        lines.append("")
    return "\n".join(lines) + "\n"


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--summary", default=str(ROOT / "scenario-queue-summary.json"))
    ap.add_argument("--out", default=str(ROOT / "scenario-quality-post"))
    ap.add_argument("--log", default=str(ROOT / "scenario-queue.log"))
    args = ap.parse_args()
    entries = json.loads(Path(args.summary).read_text(encoding="utf-8-sig"))
    results = []
    for e in entries:
        fid = e.get("flow")
        if not fid:
            results.append({"name": e["name"], "flow": None, "flow_ids": e.get("flowIds", []), "status": "missing",
                            "expect": e.get("expect", "")})
            continue
        results.append(analyze(e, fid, e.get("flowIds", [fid])))
    out = Path(args.out)
    out.with_suffix(".json").write_text(json.dumps(results, ensure_ascii=False, indent=2, default=str) + "\n", encoding="utf-8")
    md = render(entries, results, args.log)
    out.with_suffix(".md").write_text(md, encoding="utf-8")
    print(md)


if __name__ == "__main__":
    main()
