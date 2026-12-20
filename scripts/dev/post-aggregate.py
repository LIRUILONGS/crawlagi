#!/usr/bin/env python3
"""Aggregate the post-fix scenario checks and compare them with the pre-fix run.

Usage: python3 scripts/dev/post-aggregate.py [--post scenario-quality-post.json] [--pre scenario-quality.json] [--log scenario-queue.log]
"""
import argparse
import json
import re
from datetime import datetime
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]


def load(path):
    p = Path(path)
    if not p.exists():
        return []
    return json.loads(p.read_text(encoding="utf-8"))


def get(d, *keys, default=0):
    for key in keys:
        if isinstance(d, dict):
            d = d.get(key)
        else:
            return default
        if d is None:
            return default
    return d


def aggregate_post(results):
    out = {
        "scenarios": len(results), "settled": 0, "missing": 0,
        "collect_calls": 0, "collect_rejected": 0, "collect_accepted": 0,
        "accepted_records": 0, "rejected_records": 0, "accepted_keywords": 0, "rejected_keywords": 0,
        "accepted_signals": 0, "signal_weighted": 0, "signal_unweighted": 0,
        "reports": 0, "dataset_finished": 0, "dataset_failed": 0, "dataset_items": 0,
        "dataset_stats_mismatch": 0, "dataset_per_type_mismatch": 0, "dataset_per_source_mismatch": 0,
        "dataset_metadata_only": 0, "dataset_empty": 0,
        "content_hash_verified": 0, "content_hash_unverified": 0,
        "record_types": {}, "untyped_records": 0,
        "permission_denied_terminals": 0, "crawl_robots_skips": 0, "browser_robots_refusals": 0,
        "terminal_reddit_calls": 0, "terminal_reddit_fetch_calls": 0,
        "wall_clock_stops": 0, "loop_refusals": 0, "port_msgs": 0,
        "max_subtask_active_minutes": 0.0, "flow_minutes": 0.0,
        "report_keyword_rows": 0, "report_keyword_unknown_rows": 0,
        "screenshots_rows": 0, "screenshots_failed": 0,
        "subtasks": 0, "flows_with_work_permissions": 0, "flows_with_file_tool_writes": 0,
    }
    for r in results:
        if "collect" not in r:
            out["missing"] += 1
            continue
        out["settled"] += 1
        c = r["collect"]
        out["collect_calls"] += c["calls"]
        out["collect_rejected"] += c["rejected_calls"]
        out["collect_accepted"] += c["accepted_calls"]
        out["accepted_records"] += c["accepted_record_rows"]
        out["rejected_records"] += c["rejected_record_rows"]
        out["accepted_keywords"] += c["accepted_keyword_rows"]
        out["rejected_keywords"] += c["rejected_keyword_rows"]
        out["accepted_signals"] += c["accepted_signal_rows"]
        kw = r["keywords"]
        out["signal_weighted"] += kw["signals_weighted"]
        out["signal_unweighted"] += kw["signals_unweighted"]
        rec = r["records"]
        for k, v in rec["record_types"].items():
            out["record_types"][k] = out["record_types"].get(k, 0) + v
        out["untyped_records"] += rec["untyped"]
        out["content_hash_verified"] += rec["content_hash_verified"]
        out["content_hash_unverified"] += rec["content_hash_unverified"]
        out["reports"] += len(r["reports"])
        out["screenshots_rows"] += r["screenshots"]["rows"]
        out["screenshots_failed"] += r["screenshots"]["crawl_screenshots_failed"]
        for ds in r["datasets"]:
            if ds["status"] == "finished":
                out["dataset_finished"] += 1
            else:
                out["dataset_failed"] += 1
            if ds["status"] == "finished":
                out["dataset_items"] += ds["items"]
            if not ds["stats_total_ok"]:
                out["dataset_stats_mismatch"] += 1
            if not ds["per_type_ok"]:
                out["dataset_per_type_mismatch"] += 1
            if not ds["per_source_ok"]:
                out["dataset_per_source_mismatch"] += 1
            out["dataset_metadata_only"] += ds["metadata_only_items"]
            if ds["status"] == "finished" and ds["items"] == 0:
                out["dataset_empty"] += 1
        for rep in r["reports"]:
            out["report_keyword_rows"] += rep["keyword_rows"]
            out["report_keyword_unknown_rows"] += rep["keyword_unknown_rows"]
        out["permission_denied_terminals"] += r["terminals"]["permission_denied_mentions"]
        out["crawl_robots_skips"] += r["crawl_totals"]["reasons"].get("robots", 0)
        out["browser_robots_refusals"] += r["browsers"]["robots_refusals"]
        out["terminal_reddit_calls"] += r["terminals"]["reddit_calls"]
        out["terminal_reddit_fetch_calls"] += r["terminals"]["reddit_fetch_calls"]
        out["loop_refusals"] += len(r["loops"])
        out["port_msgs"] += len(r["port_msgs"])
        out["wall_clock_stops"] += sum(1 for s in r["subtasks"] if s.get("wall_clock_stop"))
        out["subtasks"] += len(r["subtasks"])
        out["max_subtask_active_minutes"] = max(out["max_subtask_active_minutes"], r.get("max_subtask_minutes") or 0)
        out["flow_minutes"] = max(out["flow_minutes"], r.get("flow_minutes") or 0)
        if r["terminals"]["permission_denied_mentions"]:
            out["flows_with_work_permissions"] += 1
    return out


def aggregate_pre(results):
    out = {
        "scenarios": len(results), "collect_calls": 0, "collect_rejected": 0, "collect_accepted": 0,
        "accepted_records": 0, "rejected_records": 0, "accepted_keywords": 0, "rejected_keywords": 0,
        "reports": 0, "datasets": 0, "empty_datasets": 0,
    }
    for r in results:
        if not r or r.get("flow") is None:
            continue
        out["collect_calls"] += r.get("collect_calls", 0)
        out["collect_rejected"] += len(r.get("rejected_calls") or [])
        out["collect_accepted"] += r.get("collect_calls_accepted", 0)
        out["accepted_records"] += r.get("records", 0)
        out["rejected_records"] += get(r, "rejected_totals", "records", default=0)
        out["accepted_keywords"] += get(r, "keywords", "raw_count", default=0)
        out["rejected_keywords"] += get(r, "rejected_totals", "keywords", default=0)
        out["reports"] += len(r.get("reports") or [])
        for ds in r.get("datasets") or []:
            out["datasets"] += 1
            if not ds.get("items"):
                out["empty_datasets"] += 1
    return out


def harness(log_path):
    p = Path(log_path)
    if not p.exists():
        return {}
    text = p.read_text(encoding="utf-8-sig", errors="replace")
    times = []
    reauth = 0
    starts = 0
    settles = 0
    requeues = 0
    for line in text.splitlines():
        m = re.match(r"\[(\d\d):(\d\d):(\d\d)\]", line)
        if m and "heartbeat" in line:
            h, mi, s = map(int, m.groups())
            times.append(h * 3600 + mi * 60 + s)
        if "re-auth needed" in line:
            reauth += 1
        if " start " in line:
            starts += 1
        if " settled " in line:
            settles += 1
        if " requeue " in line:
            requeues += 1
    gaps = [b - a for a, b in zip(times, times[1:])]
    return {
        "heartbeats": len(times), "max_gap_seconds": max(gaps) if gaps else None,
        "reauth_events": reauth, "starts": starts, "settles": settles, "requeues": requeues,
        "summary_written": "summary written" in text,
    }


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--post", default=str(ROOT / "scenario-quality-post.json"))
    ap.add_argument("--pre", default=str(ROOT / "scenario-quality.json"))
    ap.add_argument("--log", default=str(ROOT / "scenario-queue.log"))
    ap.add_argument("--out", default=str(ROOT / "scenario-quality-post-aggregate.json"))
    ap.add_argument("--exclude-running", action="store_true")
    args = ap.parse_args()
    post = load(args.post)
    if args.exclude_running:
        post = [r for r in post if r.get("status") != "running"]
    pre = load(args.pre)
    agg = {"post": aggregate_post(post), "pre": aggregate_pre(pre), "harness": harness(args.log)}
    Path(args.out).write_text(json.dumps(agg, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(json.dumps(agg, ensure_ascii=False, indent=2))


if __name__ == "__main__":
    main()
