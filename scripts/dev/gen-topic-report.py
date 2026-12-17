#!/usr/bin/env python3
"""Build a consolidated report from collect_result payloads for a set of flow ids.

Usage: python3 scripts/dev/gen-topic-report.py 43,44,45 [output.md]
Reads through `docker exec ... psql`, so the crawlui-pg container must be running.
"""
import json
import subprocess
import sys
from datetime import datetime
from pathlib import Path

REPO = Path(__file__).resolve().parents[2]
FLOW_IDS = sys.argv[1] if len(sys.argv) > 1 else "24,25,27"
OUT = Path(sys.argv[2]) if len(sys.argv) > 2 else REPO / "exports" / "topic-collection-report.md"

SQL = (
    "select flow_id||'|'||args::text from toolcalls "
    f"where flow_id in ({FLOW_IDS}) and name='collect_result' order by flow_id, id"
)


def fetch_rows():
    proc = subprocess.run(
        ["docker", "exec", "crawlui-pg", "psql", "-U", "postgres", "-d", "crawlagidb", "-tAc", SQL],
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
    rows = fetch_rows()
    if not rows:
        print("no collect_result payloads found", file=sys.stderr)
        return 1

    grouped = {}
    for flow_id, payload in rows:
        grouped.setdefault(flow_id, []).append(payload)

    out = [
        f"# 热点话题采集报告（flows {FLOW_IDS}）",
        "",
        f"生成时间：{datetime.now().strftime('%Y-%m-%d %H:%M')}　数据来源：CrawlAGI 的 collect_result 载荷（真实页面）",
        "",
    ]

    for flow_id in sorted(grouped):
        out.append(f"## flow {flow_id}")
        out.append("")
        for p in grouped[flow_id]:
            out.append(f"### {p.get('title') or '(no title)'}")
            out.append("")
            out.append(f"- URL：{p.get('url', '')}")
            out.append(
                "- 页数：collected {0} / skipped {1}；语言 {2}；发布时间 {3}".format(
                    p.get("pages_collected", 0),
                    p.get("pages_skipped", 0),
                    p.get("language", ""),
                    p.get("published_at", "") or "未标注",
                )
            )
            keywords = p.get("keywords") or []
            if keywords:
                out.append("- 关键词：" + "、".join(keywords[:12]))
            signals = sorted(
                p.get("hot_signals") or [], key=lambda s: float(s.get("weight", 0)), reverse=True
            )
            if signals:
                out.append("- 热度信号：")
                for s in signals[:6]:
                    out.append(f"  - **{s.get('term')}** — {round(float(s.get('weight', 0)), 2)}（{s.get('source', '')}）")
            if p.get("excerpt"):
                out.append(f"- 摘录：{p['excerpt']}")
            out.append("")

    OUT.parent.mkdir(parents=True, exist_ok=True)
    OUT.write_text("\n".join(out), encoding="utf-8")
    print(f"written {OUT} ({OUT.stat().st_size} bytes, {len(rows)} payloads)")
    return 0


if __name__ == "__main__":
    sys.exit(main())
