#!/usr/bin/env python3
"""Export the structured `records` collected by one or more campaigns.

Usage:
    python3 scripts/dev/export-records.py --flow 81 --out exports/records.json
    python3 scripts/dev/export-records.py --flows 81,82 --out exports/records.json

Reads through `docker exec ... psql`, so the crawlui-pg container must be running.
"""
import argparse
import json
import subprocess
import sys
from pathlib import Path


def parse_args():
    parser = argparse.ArgumentParser(
        description="Export deduplicated collect_result records as a JSON array."
    )
    flows = parser.add_mutually_exclusive_group(required=True)
    flows.add_argument("--flow", help="a single flow id")
    flows.add_argument("--flows", help="comma-separated flow ids, e.g. 81,82")
    parser.add_argument("--out", required=True, help="path of the JSON array to write")
    args = parser.parse_args()

    raw = args.flow if args.flow is not None else args.flows
    flow_ids = list(dict.fromkeys(part.strip() for part in raw.split(",") if part.strip()))
    if not flow_ids:
        parser.error("name at least one flow id")
    if any(not flow_id.isdigit() or int(flow_id) < 1 for flow_id in flow_ids):
        parser.error("flow ids must be positive integers")
    return flow_ids, Path(args.out)


DATA_FILE_SUFFIXES = (".json", ".jsonl", ".csv")


def cited_data_files(payload):
    evidence = payload.get("evidence")
    if not isinstance(evidence, list):
        return []
    paths = []
    for entry in evidence:
        if not isinstance(entry, str):
            continue
        if Path(entry.replace("\\", "/")).suffix.lower() in DATA_FILE_SUFFIXES:
            paths.append(entry)
    return paths


def fetch_rows(flow_ids):
    sql = (
        "select flow_id||'|'||args::text from toolcalls "
        f"where flow_id in ({','.join(flow_ids)}) and name='collect_result' order by flow_id, id"
    )
    proc = subprocess.run(
        ["docker", "exec", "crawlui-pg", "psql", "-U", "postgres", "-d", "crawlagidb", "-tAc", sql],
        capture_output=True,
        check=True,
    )
    text = proc.stdout.decode("utf-8", errors="replace")
    rows = []
    for line in text.splitlines():
        if "|" not in line:
            continue
        flow_id, _, raw = line.partition("|")
        try:
            rows.append((flow_id.strip(), json.loads(raw)))
        except json.JSONDecodeError:
            continue
    return rows


def main():
    flow_ids, out = parse_args()
    rows = fetch_rows(flow_ids)
    if not rows:
        print(f"no collect_result payloads found for flows {','.join(flow_ids)}", file=sys.stderr)
        return 1

    records_by_flow = {flow_id: [] for flow_id in flow_ids}
    warnings = []
    for flow_id, payload in rows:
        if flow_id not in records_by_flow:
            continue
        records = payload.get("records")
        if isinstance(records, list):
            records_by_flow[flow_id].extend(r for r in records if isinstance(r, dict))
        if not isinstance(records, list) or not any(isinstance(r, dict) for r in records):
            for evidence_path in cited_data_files(payload):
                warnings.append((flow_id, evidence_path))

    unique = []
    seen = set()
    for flow_id in flow_ids:
        for record in records_by_flow[flow_id]:
            key = json.dumps(record, sort_keys=True, ensure_ascii=False, separators=(",", ":"))
            if key in seen:
                continue
            seen.add(key)
            unique.append(record)

    out.parent.mkdir(parents=True, exist_ok=True)
    out.write_text(json.dumps(unique, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")

    for flow_id, evidence_path in dict.fromkeys(warnings):
        print(
            f"warning: flow {flow_id} cites data file {evidence_path} in evidence but carries no records; the rows were lost",
            file=sys.stderr,
        )

    for flow_id in flow_ids:
        flow_records = records_by_flow[flow_id]
        flow_unique = {
            json.dumps(r, sort_keys=True, ensure_ascii=False, separators=(",", ":"))
            for r in flow_records
        }
        print(f"flow {flow_id}: {len(flow_records)} records ({len(flow_unique)} unique)")
    print(f"wrote {out}: {len(unique)} unique records from {len(flow_ids)} flow(s)")
    return 0


if __name__ == "__main__":
    sys.exit(main())
