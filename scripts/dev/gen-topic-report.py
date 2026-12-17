#!/usr/bin/env python3
"""Build a consolidated topic report from the collect_result payloads in postgres.

Reads the payloads through `docker exec ... psql`, so it needs the crawlui-pg
container running. Writes exports/topic-collection-report.md as UTF-8.
"""
import json
import subprocess
import sys
from datetime import datetime
from pathlib import Path

REPO = Path(__file__).resolve().parents[2]
OUT = REPO / "exports" / "topic-collection-report.md"

FLOW_NAMES = {
    "24": "DeepSeek（中文）",
    "25": "DeepSeek（英文）",
    "27": "LLM 景观（英文）",
}

SQL = (
    "select flow_id||'|'||args::text from toolcalls "
    "where flow_id in (24,25,27) and name='collect_result' order by flow_id, id"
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
        "# 热点话题采集报告（DeepSeek / LLM）",
        "",
        f"生成时间：{datetime.now().strftime('%Y-%m-%d %H:%M')}　数据来源：CrawlAGI 采集的 collect_result 载荷（真实页面，非模拟）",
        "",
    ]

    for flow_id in sorted(grouped):
        out.append(f"## {flow_id} — {FLOW_NAMES.get(flow_id, flow_id)}")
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
