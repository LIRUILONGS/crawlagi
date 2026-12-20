#!/usr/bin/env python3
"""Verify the round-3 scenario run against the database.

Usage: python scripts/dev/round3-verify-scenarios.py [--summary scenario-queue-summary.json] [--out scenario-quality-round3]

Reads the live database through `docker exec crawlui-pg psql` and the sandbox containers, and writes one JSON
document per scenario with the fix-specific metrics and a markdown checklist.
"""
import argparse
import json
import re
import subprocess
from datetime import datetime, timezone
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
URL_RE = re.compile(r"^https?://", re.I)
HASH_RE = re.compile(r"^sha256:[0-9a-f]{64}$")
RECORD_TYPE_RE = re.compile(r"^[a-z][a-z0-9_]*$")
NET_ERR_RE = re.compile(
    r"(could not resolve host|temporary failure in name resolution|name or service not known|"
    r"network is unreachable|failed to connect|connection timed out|curl: \((6|7|28)\)|"
    r"unable to resolve host|connect: network is unreachable)",
    re.I,
)
CURL_RE = re.compile(r"\b(curl|wget)\b", re.I)


def psql(sql):
    out = subprocess.run(
        ["docker", "exec", "crawlui-pg", "psql", "-U", "postgres", "-d", "crawlagidb", "-tAc", sql],
        capture_output=True,
    )
    return out.stdout.decode("utf-8", "replace").strip()


def docker_exec(container, script, timeout=45):
    try:
        out = subprocess.run(["docker", "exec", container, "sh", "-c", script], capture_output=True, timeout=timeout)
        return (out.stdout + out.stderr).decode("utf-8", "replace").strip()
    except subprocess.TimeoutExpired:
        return "TIMEOUT"


def docker_inspect(container, fmt):
    out = subprocess.run(["docker", "inspect", container, "--format", fmt], capture_output=True)
    return out.stdout.decode("utf-8", "replace").strip() if out.returncode == 0 else ""


FLOW_SQL = """
select json_build_object(
  'flow', (select row_to_json(f) from (select id, status, title, created_at, updated_at, wall_clock_deadline from flows where id=%(id)s) f),
  'tasks', (select coalesce(json_agg(json_build_object('id', id, 'status', status, 'title', title, 'input', input, 'created_at', created_at, 'updated_at', updated_at) order by id), '[]') from tasks where flow_id=%(id)s),
  'subtasks', (select coalesce(json_agg(json_build_object('id', s.id, 'task_id', s.task_id, 'status', s.status, 'title', s.title, 'created_at', s.created_at, 'started_at', s.started_at, 'updated_at', s.updated_at, 'result', s.result, 'tools', (select count(*) from toolcalls tc where tc.subtask_id=s.id)) order by s.id), '[]') from subtasks s join tasks t on s.task_id=t.id where t.flow_id=%(id)s),
  'collects', (select coalesce(json_agg(json_build_object('id', id, 'status', status, 'task_id', task_id, 'subtask_id', subtask_id, 'created_at', created_at, 'result', result, 'args', args::jsonb) order by id), '[]') from toolcalls where flow_id=%(id)s and name='collect_result'),
  'reports', (select coalesce(json_agg(json_build_object('id', id, 'status', status, 'task_id', task_id, 'subtask_id', subtask_id, 'created_at', created_at, 'text', (args::jsonb)->>'result') order by id), '[]') from toolcalls where flow_id=%(id)s and name='report_result'),
  'datasets', (select coalesce(json_agg(json_build_object('id', id, 'status', status, 'task_id', task_id, 'subtask_id', subtask_id, 'created_at', created_at, 'result', result, 'args', args::jsonb) order by id), '[]') from toolcalls where flow_id=%(id)s and name='dataset_result'),
  'crawls', (select coalesce(json_agg(json_build_object(
      'id', id, 'status', status, 'task_id', task_id, 'subtask_id', subtask_id, 'created_at', created_at,
      'args', args::jsonb,
      'fetched', ((result::jsonb)->>'fetched')::int, 'skipped', ((result::jsonb)->>'skipped')::int,
      'clamped', ((result::jsonb)->>'clamped')::bool, 'truncated', ((result::jsonb)->>'truncated')::bool,
      'screenshots_failed', ((result::jsonb)->>'screenshots_failed')::int,
      'budget_max_pages', ((result::jsonb)->'budget')->>'max_pages',
      'error', ((result::jsonb)->>'error'),
      'page_decisions', jsonb_array_length(coalesce((result::jsonb)->'pages', '[]'::jsonb)),
      'pages', (select coalesce(json_agg(json_build_object('url', p->>'url', 'skipped_reason', p->>'skipped_reason', 'status', (p->>'status')::int, 'screenshot', p->>'screenshot', 'content_hash', p->>'content_hash', 'content_present', (p ? 'content'), 'content_sha256', case when coalesce(p->>'content','') <> '' then 'sha256:'||encode(sha256(convert_to(p->>'content','UTF8')),'hex') else null end)), '[]') from jsonb_array_elements(coalesce((result::jsonb)->'pages','[]'::jsonb)) p)
    ) order by id), '[]') from toolcalls where flow_id=%(id)s and name='crawl' and left(result,1)='{'),
  'browsers', (select coalesce(json_agg(json_build_object('id', id, 'status', status, 'task_id', task_id, 'subtask_id', subtask_id, 'created_at', created_at, 'args', args::jsonb, 'result', left(result, 4000)) order by id), '[]') from toolcalls where flow_id=%(id)s and name='browser'),
  'terminals', (select coalesce(json_agg(json_build_object('id', id, 'status', status, 'task_id', task_id, 'subtask_id', subtask_id, 'created_at', created_at, 'cwd', (args::jsonb)->>'cwd', 'input', (args::jsonb)->>'input', 'result', left(result, 4000)) order by id), '[]') from toolcalls where flow_id=%(id)s and name='terminal'),
  'toolcalls', (select coalesce(json_object_agg(name, n), '{}') from (select name, count(*) n from toolcalls where flow_id=%(id)s group by name) x),
  'toolcall_status', (select coalesce(json_object_agg(name||':'||status, n), '{}') from (select name, status::text as status, count(*) n from toolcalls where flow_id=%(id)s group by name, status) x),
  'refusals', (select coalesce(json_agg(json_build_object('id', id, 'name', name, 'status', status, 'result', left(result, 700)) order by id), '[]') from toolcalls where flow_id=%(id)s and (result ilike '%%loop detected%%' or result ilike '%%tool-call budget exhausted%%' or result ilike '%%crawl refused:%%' or result ilike '%%page budget exhausted%%')),
  'screenshots', (select coalesce(json_agg(json_build_object('id', id, 'name', name, 'url', url, 'task_id', task_id, 'subtask_id', subtask_id, 'created_at', created_at) order by id), '[]') from screenshots where flow_id=%(id)s),
  'containers', (select coalesce(json_agg(json_build_object('id', id, 'name', name, 'type', type, 'status', status, 'host_ports', host_ports) order by id), '[]') from containers where flow_id=%(id)s),
  'refusal_msgs', (select coalesce(json_agg(json_build_object('id', id, 'type', type, 'message', left(message, 400)) order by id), '[]') from msglogs where flow_id=%(id)s and (message ilike '%%wall clock%%' or message ilike '%%loop detected%%' or message ilike '%%budget exhausted%%')),
  'permission_msgs', (select coalesce(json_agg(json_build_object('id', id, 'type', type, 'message', left(message, 300)) order by id), '[]') from msglogs where flow_id=%(id)s and (message ilike '%%permission denied%%' or message ilike '%%operation not permitted%%')),
  'last_toolcall', (select json_build_object('name', name, 'status', status, 'created_at', created_at, 'updated_at', updated_at) from toolcalls where flow_id=%(id)s order by id desc limit 1)
)
"""


def parse_ts(text):
    if not text:
        return None
    value = str(text).strip().replace("Z", "+00:00")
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


def canonical_json(obj):
    return json.dumps(obj, sort_keys=True, ensure_ascii=False, separators=(",", ":"))


def canonical_args(args):
    if not isinstance(args, dict):
        return canonical_json(args)
    return canonical_json({k: v for k, v in args.items() if k != "message"})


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


def categorize_rejection(text):
    t = (text or "").lower()
    cats = set()
    if "record_type" in t:
        cats.add("record_type")
    if "content_hash" in t or "record_fingerprint" in t:
        cats.add("content_hash")
    if "source_url" in t:
        cats.add("source_url")
    if "records is empty but evidence cites" in t:
        cats.add("records_only_in_file")
    if "evidence" in t and "absolute path" in t:
        cats.add("evidence_absolute")
    if "evidence is required" in t:
        cats.add("evidence_required")
    if re.search(r"\b(result|message|summary) is required\b", t):
        cats.add("prose_missing")
    if "no two records" in t or "duplicate" in t or "identical" in t:
        cats.add("duplicate")
    if "must be an absolute http/https url" in t or "not a valid url" in t or "url field" in t:
        cats.add("url_invalid")
    if "carries only source_url/record_type metadata" in t:
        cats.add("empty_record")
    if "exceeds" in t or "4000" in t or "256 kib" in t or "too many" in t or "200 rows" in t:
        cats.add("size_limit")
    if "hot signal" in t:
        cats.add("hot_signal")
    if "keyword" in t:
        cats.add("keyword")
    if "source_page" in t:
        cats.add("source_page_alias")
    return sorted(cats)


def report_metrics(text):
    out = {
        "length": len(text or ""),
        "sections": {},
        "records_section_lead": "",
        "keywords_section_sample": "",
        "placeholder_mentions": (text or "").upper().count("PLACEHOLDER"),
        "untyped_mentions": len(re.findall(r"untyped", text or "", re.I)),
        "screenshot_mentions": len(re.findall(r"screenshot|截图", text or "", re.I)),
        "network_mentions": len(re.findall(r"no (outbound )?network|network is unreachable|could not resolve|dns|egress", text or "", re.I)),
    }
    for heading in ("Scope", "Coverage", "Keywords", "Source mix", "Caveats", "Evidence index", "Records"):
        out["sections"][heading] = bool(section(text, heading))
    rec = section(text, "Records")
    out["records_section_lead"] = rec[:900]
    out["keywords_section_sample"] = section(text, "Keywords")[:1200]
    return out


def analyze(entry, chosen_id, all_ids):
    raw = psql(FLOW_SQL % {"id": chosen_id})
    try:
        d = json.loads(raw)
    except json.JSONDecodeError:
        return {"name": entry["name"], "flow": chosen_id, "flow_ids": all_ids, "status": "unreadable", "raw": raw[:1000]}

    now = datetime.now(timezone.utc)
    now_iso = now.isoformat()
    name = entry["name"]
    flow = d.get("flow") or {}
    collect = d.get("collects") or []
    accepted = [c for c in collect if c.get("status") == "finished"]
    failed = [c for c in collect if c.get("status") == "failed"]
    other = [c for c in collect if c.get("status") not in ("finished", "failed")]
    rejected = failed + other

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
    bad_type = []
    alias_only = 0
    missing_source = 0
    hash_present = 0
    hash_valid_format = 0
    hash_invalid_format = 0
    placeholder_hashes = []
    fingerprints = 0
    for task_id, call_id, r in accepted_records:
        rt = r.get("record_type")
        if isinstance(rt, str) and RECORD_TYPE_RE.match(rt.strip()):
            record_types[rt.strip()] = record_types.get(rt.strip(), 0) + 1
        elif isinstance(rt, str) and rt.strip():
            bad_type.append(rt)
        else:
            untyped += 1
        src = r.get("source_url")
        if not isinstance(src, str) or not src.strip():
            aliases = [k for k in ("url", "page_url", "from_url") if isinstance(r.get(k), str) and r.get(k).strip()]
            if aliases:
                alias_only += 1
            else:
                missing_source += 1
        h = r.get("content_hash")
        if h is not None and str(h).strip():
            hash_present += 1
            hs = str(h).strip()
            if HASH_RE.match(hs):
                hash_valid_format += 1
            else:
                hash_invalid_format += 1
                if "PLACEHOLDER" in hs.upper() and len(placeholder_hashes) < 5:
                    placeholder_hashes.append(hs[:120])
        if r.get("record_fingerprint"):
            fingerprints += 1

    page_hashes_by_task = {}
    crawl_reasons = {}
    crawl_screenshots_failed = 0
    crawl_rows = []
    subtask_pages = {}
    flow_decisions = 0
    flow_fetched = 0
    clamped_calls = 0
    refused_crawls = 0
    for cr in d.get("crawls") or []:
        pages = cr.get("pages") or []
        cls = {
            "id": cr.get("id"), "status": cr.get("status"), "fetched": cr.get("fetched"), "skipped": cr.get("skipped"),
            "truncated": cr.get("truncated"), "clamped": cr.get("clamped"), "screenshots_failed": cr.get("screenshots_failed"),
            "error": cr.get("error"), "budget_max_pages": cr.get("budget_max_pages"), "page_decisions": cr.get("page_decisions"),
            "pages": len(pages), "args": cr.get("args"), "task_id": cr.get("task_id"), "subtask_id": cr.get("subtask_id"),
            "robots_skips": 0, "skip_reasons": {},
        }
        if cr.get("clamped"):
            clamped_calls += 1
        flow_decisions += cr.get("page_decisions") or 0
        flow_fetched += cr.get("fetched") or 0
        if cr.get("subtask_id"):
            subtask_pages[cr["subtask_id"]] = subtask_pages.get(cr["subtask_id"], 0) + (cr.get("fetched") or 0)
        for p in pages:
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

    for r in d.get("refusals") or []:
        if re.search(r"crawl refused|page budget exhausted", r.get("result") or "", re.I):
            refused_crawls += 1

    # Dataset analysis.
    datasets = []
    finished_datasets = 0
    failed_datasets = 0
    fallback_datasets = 0
    dataset_arith_bad = []
    dataset_untyped = 0
    dataset_placeholder_hashes = 0
    for ds in d.get("datasets") or []:
        a = ds.get("args") or {}
        items = a.get("items") if isinstance(a.get("items"), list) else []
        stats = a.get("stats") if isinstance(a.get("stats"), dict) else {}
        per_type = stats.get("per_type") if isinstance(stats.get("per_type"), dict) else {}
        per_source = stats.get("per_source") if isinstance(stats.get("per_source"), dict) else {}
        groups = a.get("groups") if isinstance(a.get("groups"), list) else []
        group_sums = {}
        for g in groups:
            if isinstance(g, dict) and g.get("field") and isinstance(g.get("count"), int):
                group_sums[g["field"]] = group_sums.get(g["field"], 0) + g["count"]
        text = " ".join([str(a.get("message") or ""), str(a.get("summary") or "")] + [str(n) for n in (a.get("notes") or [])]).lower()
        fallback = "auto-built" in text or "fallback dataset" in text
        if ds.get("status") == "finished":
            finished_datasets += 1
            if fallback:
                fallback_datasets += 1
        elif ds.get("status") == "failed":
            failed_datasets += 1
        types = {}
        for it in items:
            if isinstance(it, dict):
                rt = it.get("record_type")
                if isinstance(rt, str) and RECORD_TYPE_RE.match(rt.strip()):
                    types[rt.strip()] = types.get(rt.strip(), 0) + 1
                else:
                    dataset_untyped += 1
                if isinstance(it.get("content_hash"), str) and "PLACEHOLDER" in it["content_hash"].upper():
                    dataset_placeholder_hashes += 1
        total = stats.get("total")
        type_sum = sum(v for v in per_type.values() if isinstance(v, int))
        source_sum = sum(v for v in per_source.values() if isinstance(v, int))
        ok = total == len(items) and (not per_type or type_sum == total) and (not per_source or source_sum == total)
        if not ok:
            dataset_arith_bad.append({"id": ds.get("id"), "status": ds.get("status"), "total": total, "items": len(items),
                                     "per_type_sum": type_sum, "per_source_sum": source_sum})
        datasets.append({
            "id": ds.get("id"), "status": ds.get("status"), "task_id": ds.get("task_id"), "created_at": ds.get("created_at"),
            "items": len(items), "stats_total": total, "per_type": per_type, "per_type_sum": type_sum,
            "per_source_sum": source_sum, "stats_ok": ok, "item_record_types": types, "fallback": fallback,
            "message": a.get("message"), "notes": a.get("notes") or [],
            "error": (ds.get("result") or "")[:600], "items_with_content_hash": sum(1 for it in items if isinstance(it, dict) and it.get("content_hash")),
            "placeholder_items": sum(1 for it in items if isinstance(it, dict) and isinstance(it.get("content_hash"), str) and "PLACEHOLDER" in it["content_hash"].upper()),
        })

    # Reports.
    reports = []
    weighted_terms = set()
    for c in accepted:
        for s in (c.get("args") or {}).get("hot_signals") or []:
            if isinstance(s, dict) and isinstance(s.get("weight"), (int, float)):
                term = str(s.get("term") or "").strip().lower()
                if term:
                    weighted_terms.add(term)
    for rep in d.get("reports") or []:
        rm = report_metrics(rep.get("text") or "")
        rm["id"] = rep.get("id")
        rm["status"] = rep.get("status")
        rm["task_id"] = rep.get("task_id")
        reports.append(rm)

    # Subtasks and time.
    subs = []
    per_task_counts = {}
    for s in d.get("subtasks") or []:
        per_task_counts[str(s.get("task_id"))] = per_task_counts.get(str(s.get("task_id")), 0) + 1
        start = s.get("started_at") or s.get("created_at")
        end = now_iso if s.get("status") == "running" else s.get("updated_at")
        subs.append({
            "id": s.get("id"), "task_id": s.get("task_id"), "status": s.get("status"), "title": (s.get("title") or "")[:90],
            "tools": s.get("tools"), "created_minutes": mins_between(s.get("created_at"), end),
            "started_minutes": mins_between(start, end), "has_started_at": bool(s.get("started_at")),
            "started_at": s.get("started_at"), "updated_at": s.get("updated_at"),
            "wall_clock_stop": bool(re.search(r"stopped after .*wall clock|wall clock; partial", s.get("result") or "", re.I)),
            "pages_fetched": subtask_pages.get(s.get("id"), 0),
        })
    max_subtask = max([s["started_minutes"] for s in subs if s["started_minutes"] is not None], default=None)
    max_subtask_created = max([s["created_minutes"] for s in subs if s["created_minutes"] is not None], default=None)
    max_per_task = max(per_task_counts.values(), default=0)
    flow_end = now_iso if (flow or {}).get("status") == "running" else (flow or {}).get("updated_at")
    flow_minutes = mins_between((flow or {}).get("created_at"), flow_end)
    deadline = flow.get("wall_clock_deadline")
    deadline_delta = mins_between(flow_end, deadline) if deadline else None

    # Collected validation rejections by cause and multi-error calls.
    rejection_cats = {}
    rejections = []
    multi_error = 0
    for c in failed:
        text = c.get("result") or ""
        cats = categorize_rejection(text)
        for cat in cats:
            rejection_cats[cat] = rejection_cats.get(cat, 0) + 1
        lines = [ln for ln in text.splitlines() if ln.strip()]
        if len(cats) >= 2 or len(lines) >= 2:
            multi_error += 1
        rejections.append({"id": c.get("id"), "categories": cats, "lines": len(lines), "result": text[:1200]})

    # Mirrors the post-run method so numbers compare with 244/12.
    terminals = d.get("terminals") or []
    term_permission = [t for t in terminals if re.search(r"permission denied|operation not permitted", (t.get("result") or "") + " " + (t.get("input") or ""), re.I)]
    term_curl = [t for t in terminals if CURL_RE.search(t.get("input") or "")]
    term_curl_fail = [t for t in term_curl if NET_ERR_RE.search(t.get("result") or "")]
    any_net_fail = [t for t in terminals if NET_ERR_RE.search(t.get("result") or "")]
    term_reddit_fetch = [t for t in terminals if re.search(r"reddit\.com", (t.get("input") or ""), re.I) and CURL_RE.search(t.get("input") or "")]
    browsers = d.get("browsers") or []
    browser_robots = [b for b in browsers if "browser refused: robots" in (b.get("result") or "")]

    loops = [r for r in d.get("refusals") or [] if "loop detected" in (r.get("result") or "")]
    budget_hits = [r for r in d.get("refusals") or [] if "tool-call budget exhausted" in (r.get("result") or "")]

    # Repetition inside subtasks (canonical args, message ignored).
    repeats = {}
    for c in d.get("collects") or []:
        pass
    # Refetch minimal toolcall args to count identical calls per subtask.
    repeat_sql = """
    select coalesce(json_agg(json_build_object('subtask_id', subtask_id, 'name', name, 'args', args::jsonb) order by id), '[]')
    from toolcalls where flow_id=%(id)s and name <> 'done' and subtask_id is not null
    """
    try:
        repeat_rows = json.loads(psql(repeat_sql % {"id": chosen_id}))
    except json.JSONDecodeError:
        repeat_rows = []
    by_subtask = {}
    for c in repeat_rows:
        key = (c.get("subtask_id"), c.get("name"), canonical_args(c.get("args")))
        repeats[key] = repeats.get(key, 0) + 1
        by_subtask.setdefault(c.get("subtask_id"), []).append(key[1:])
    max_repeat = max(repeats.values(), default=0)
    repeated_keys = sum(1 for v in repeats.values() if v >= 5)
    max_window_repeat = 0
    window_over = []
    for sub_id, keys in by_subtask.items():
        for i in range(len(keys)):
            window = keys[max(0, i - 19): i + 1]
            top = max((window.count(k) for k in set(window)), default=0)
            if top > max_window_repeat:
                max_window_repeat = top
            if top >= 5 and len(window_over) < 5:
                window_over.append({"subtask_id": sub_id, "index": i, "count_in_window": top, "name": keys[i][0]})

    # Screenshots and sandbox view.
    shots = d.get("screenshots") or []
    container = "crawlagi-terminal-%s" % chosen_id
    sandbox_exists = docker_inspect(container, "{{.Id}}") != ""
    shot_listing = docker_exec(container, "ls -1 /work/screenshots/flow-%s 2>&1 | head -40" % chosen_id) if sandbox_exists else ""
    work_owner = docker_exec(container, "id; ls -ld /work 2>&1") if sandbox_exists else ""
    root_files = docker_exec(container, "find /work -xdev -maxdepth 3 -type f -user 0 2>/dev/null | head -8") if sandbox_exists else ""
    network_mode = docker_inspect(container, "{{.HostConfig.NetworkMode}}") if sandbox_exists else ""
    app_shots = docker_exec("crawlui-app", "ls -1 /opt/crawlagi/data/flow-%s/screenshots/flow-%s 2>/dev/null | wc -l" % (chosen_id, chosen_id))
    listing_names = {ln.strip() for ln in shot_listing.splitlines() if ln.strip() and not ln.lower().startswith("ls:") and not ln.lower().startswith("total")}
    evidence = []
    for c in accepted:
        for e in (c.get("args") or {}).get("evidence") or []:
            if isinstance(e, str):
                evidence.append(e)
    shot_evidence = [e for e in evidence if e.strip().startswith("screenshots/")]
    resolved_shot_evidence = [e for e in shot_evidence if Path(e.strip()).name in listing_names]

    result = {
        "name": name,
        "flow": chosen_id,
        "flow_ids": all_ids,
        "expect": entry.get("expect", ""),
        "status": flow.get("status"),
        "summary_status": entry.get("status"),
        "title": flow.get("title"),
        "created_at": flow.get("created_at"),
        "updated_at": flow.get("updated_at"),
        "flow_minutes": flow_minutes,
        "wall_clock_deadline": deadline,
        "deadline_minutes_after_end": deadline_delta,
        "tasks": [{"id": t.get("id"), "status": t.get("status"), "title": (t.get("title") or "")[:90]} for t in d.get("tasks") or []],
        "subtasks": subs,
        "subtask_count": len(subs),
        "max_subtask_started_minutes": max_subtask,
        "max_subtask_created_minutes": max_subtask_created,
        "subtask_counts_per_task": per_task_counts,
        "max_subtasks_per_task": max_per_task,
        "collect": {
            "calls": len(collect), "accepted_calls": len(accepted), "failed_calls": len(failed), "other_calls": len(other),
            "rejected_calls": len(rejected),
            "accepted_record_rows": len(records), "rejected_record_rows": rows(rejected, "records"),
            "accepted_keyword_rows": rows(accepted, "keywords"), "rejected_keyword_rows": rows(rejected, "keywords"),
            "accepted_signal_rows": rows(accepted, "hot_signals"), "rejected_signal_rows": rows(rejected, "hot_signals"),
            "accepted_evidence_rows": rows(accepted, "evidence"),
            "rejection_categories": rejection_cats,
            "multi_error_calls": multi_error,
            "rejections": rejections,
        },
        "records": {
            "count": len(records), "unique": len({canonical_json(r) for r in records}),
            "record_types": record_types, "untyped": untyped, "bad_type_samples": bad_type[:5],
            "alias_only": alias_only, "missing_source_url": missing_source,
            "content_hash_present": hash_present, "content_hash_valid_format": hash_valid_format,
            "content_hash_invalid_format": hash_invalid_format, "placeholder_hashes": placeholder_hashes,
            "record_fingerprints": fingerprints,
        },
        "keywords": {
            "weighted_terms": len(weighted_terms),
            "signals_weighted": sum(1 for c in accepted for s in (c.get("args") or {}).get("hot_signals") or [] if isinstance(s, dict) and isinstance(s.get("weight"), (int, float))),
            "signals_unweighted": sum(1 for c in accepted for s in (c.get("args") or {}).get("hot_signals") or [] if isinstance(s, dict) and not isinstance(s.get("weight"), (int, float))),
        },
        "datasets": datasets,
        "finished_datasets": finished_datasets,
        "failed_datasets": failed_datasets,
        "fallback_datasets": fallback_datasets,
        "dataset_arith_bad": dataset_arith_bad,
        "dataset_untyped_items": dataset_untyped,
        "dataset_placeholder_hashes": dataset_placeholder_hashes,
        "reports": reports,
        "crawls": crawl_rows,
        "crawl_totals": {
            "calls": len(crawl_rows), "page_decisions": flow_decisions, "fetched": flow_fetched,
            "clamped": clamped_calls, "refused": refused_crawls, "reasons": crawl_reasons,
            "screenshots_failed": crawl_screenshots_failed,
        },
        "browsers": {
            "calls": len(browsers), "robots_refusals": len(browser_robots),
            "robots_refusal_samples": [{"id": b.get("id"), "url": (b.get("args") or {}).get("url"), "result": (b.get("result") or "")[:240]} for b in browser_robots[:5]],
        },
        "terminals": {
            "calls": len(terminals), "permission_denied_mentions": len(term_permission),
            "permission_samples": [{"id": t.get("id"), "input": (t.get("input") or "")[:200], "result": (t.get("result") or "")[:260]} for t in term_permission[:5]],
            "curl_attempts": len(term_curl), "curl_failures": len(term_curl_fail),
            "curl_failure_samples": [{"id": t.get("id"), "input": (t.get("input") or "")[:220], "result": (t.get("result") or "")[:240]} for t in term_curl_fail[:5]],
            "network_failure_calls": len(any_net_fail),
            "network_failure_samples": [{"id": t.get("id"), "input": (t.get("input") or "")[:160], "result": (t.get("result") or "")[:240]} for t in any_net_fail[:5]],
            "reddit_fetch_calls": len(term_reddit_fetch),
        },
        "loops": loops,
        "budget_hits": budget_hits,
        "refusals": d.get("refusals") or [],
        "repetition": {"max_identical_calls": max_repeat, "repeated_keys_ge_5": repeated_keys,
                       "max_same_key_in_window_20": max_window_repeat, "window_over_samples": window_over},
        "screenshots": {
            "rows": len(shots), "crawl_screenshots_failed": crawl_screenshots_failed,
            "app_file_count": app_shots, "sandbox_exists": sandbox_exists, "network_mode": network_mode,
            "sandbox_listing": shot_listing[:800], "work_owner": work_owner,
            "root_owned_files": root_files[:800],
            "work_mount_match": None,
        },
        "evidence": {"count": len(evidence), "absolute": sum(1 for e in evidence if e.strip().startswith("/")),
                     "screenshots": len(shot_evidence), "screenshot_resolved": len(resolved_shot_evidence),
                     "screenshot_unresolved_samples": [e for e in shot_evidence if e not in resolved_shot_evidence][:10]},
        "dataset_events": d.get("refusal_msgs") or [],
        "permission_msgs": d.get("permission_msgs") or [],
        "last_toolcall": d.get("last_toolcall"),
        "toolcalls": d.get("toolcalls"),
        "toolcall_status": d.get("toolcall_status"),
        "containers": d.get("containers") or [],
    }
    return result


def parse_log(log_path):
    text = Path(log_path).read_text(encoding="utf-8", errors="replace") if Path(log_path).exists() else ""
    stamps = re.findall(r"^\[(\d\d:\d\d:\d\d)\] heartbeat", text, re.M)
    max_gap = 0
    prev = None
    for s in stamps:
        h, m, sec = [int(x) for x in s.split(":")]
        cur = h * 3600 + m * 60 + sec
        if prev is not None:
            max_gap = max(max_gap, cur - prev)
        prev = cur
    return {
        "heartbeats": len(stamps), "max_gap_seconds": max_gap,
        "re_auth": len(re.findall(r"re-auth needed", text)),
        "re_auth_ok": len(re.findall(r"re-auth login=200", text)),
        "summary_written": "summary written" in text,
        "requeues": len(re.findall(r"\] requeue ", text)),
        "starts": len(re.findall(r"\] start ", text)),
        "settles": len(re.findall(r"\] settled ", text)),
    }


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--summary", default=str(ROOT / "scenario-queue-summary.json"))
    ap.add_argument("--out", default=str(ROOT / "scenario-quality-round3"))
    ap.add_argument("--log", default=str(ROOT / "scenario-queue.log"))
    ap.add_argument("--watch-log", default=str(ROOT / "scripts" / "dev" / "scenario-round3-watch.log"))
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
    out.with_suffix(".json").write_text(json.dumps({"flows": results, "log": parse_log(args.log)}, ensure_ascii=False, indent=2, default=str) + "\n", encoding="utf-8")
    lines = ["# Scenario quality checks - round 3", ""]
    for r in results:
        lines.append(f"## {r['name']} (flow {r.get('flow')})")
        lines.append("")
        if r.get("status") == "unreadable" or "collect" not in r:
            lines.append(f"- missing/unreadable flow ({r.get('status')})")
            lines.append("")
            continue
        c = r["collect"]
        rec = r["records"]
        ct = r["crawl_totals"]
        lines.append(f"- status={r['status']} flow_minutes={r.get('flow_minutes')} deadline={r.get('wall_clock_deadline')} deadline_delta={r.get('deadline_minutes_after_end')} subtasks={r.get('subtask_count')} max_subtask_started={r.get('max_subtask_started_minutes')} max_subtask_created={r.get('max_subtask_created_minutes')} max_subtasks_per_task={r.get('max_subtasks_per_task')}")
        lines.append(f"- collect calls={c['calls']} accepted={c['accepted_calls']} failed={c['failed_calls']} rejected={c['rejected_calls']} records={c['accepted_record_rows']} kw={c['accepted_keyword_rows']} signals={c['accepted_signal_rows']} rejection_cats={c['rejection_categories']} multi_error={c['multi_error_calls']}")
        lines.append(f"- records types={rec['record_types']} untyped={rec['untyped']} alias_only={rec['alias_only']} missing_source={rec['missing_source_url']} hash_present={rec['content_hash_present']} hash_bad_format={rec['content_hash_invalid_format']} fingerprints={rec['record_fingerprints']}")
        lines.append(f"- datasets finished={r['finished_datasets']} failed={r['failed_datasets']} fallback={r['fallback_datasets']} untyped_items={r['dataset_untyped_items']} placeholder_hashes={r['dataset_placeholder_hashes']} arith_bad={r['dataset_arith_bad']}")
        lines.append(f"- crawls calls={ct['calls']} decisions={ct['page_decisions']} fetched={ct['fetched']} clamped={ct['clamped']} refused={ct['refused']} reasons={ct['reasons']} screenshots_failed={ct['screenshots_failed']}")
        lines.append(f"- browsers={r['browsers']['calls']} robots_refusals={r['browsers']['robots_refusals']} | terminals={r['terminals']['calls']} permission={r['terminals']['permission_denied_mentions']} curl={r['terminals']['curl_attempts']} curl_fail={r['terminals']['curl_failures']} net_fail={r['terminals']['network_failure_calls']} reddit_fetch={r['terminals']['reddit_fetch_calls']}")
        lines.append(f"- loops={len(r['loops'])} budget_hits={len(r['budget_hits'])} max_identical={r['repetition']['max_identical_calls']} max_in_window={r['repetition']['max_same_key_in_window_20']} repeated_ge5={r['repetition']['repeated_keys_ge_5']} screenshots rows={r['screenshots']['rows']} sandbox_exists={r['screenshots']['sandbox_exists']} network_mode={r['screenshots']['network_mode']} root_files={r['screenshots']['root_owned_files'][:120]!r}")
        for rep in r["reports"]:
            lines.append(f"- report #{rep['id']} len={rep['length']} sections={rep['sections']} records_lead={rep['records_section_lead'][:240]!r} placeholder={rep['placeholder_mentions']} untyped_mentions={rep['untyped_mentions']}")
        for ds in r["datasets"]:
            lines.append(f"- dataset #{ds['id']} status={ds['status']} items={ds['items']} total={ds['stats_total']} stats_ok={ds['stats_ok']} types={ds['item_record_types']} fallback={ds['fallback']} notes={str(ds['notes'])[:200]}")
        if r["collect"]["rejections"]:
            for rr in r["collect"]["rejections"]:
                lines.append(f"- REJECTED collect #{rr['id']} cats={rr['categories']} lines={rr['lines']}: {rr['result'][:350]}")
        if r["screenshots"]["sandbox_listing"]:
            lines.append(f"- sandbox screenshots: {r['screenshots']['sandbox_listing'][:300]!r}")
        lines.append("")
    out.with_suffix(".md").write_text("\n".join(lines) + "\n", encoding="utf-8")
    print(json.dumps({"flows": len(results), "log": parse_log(args.log)}, ensure_ascii=False, indent=2))


if __name__ == "__main__":
    main()
