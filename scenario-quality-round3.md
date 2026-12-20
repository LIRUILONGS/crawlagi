# Scenario quality checks - round 3

## hot-ai-news-en (flow 173)

- status=waiting flow_minutes=60.1 deadline=None deadline_delta=None subtasks=3 max_subtask_started=17.5 max_subtask_created=18.1 max_subtasks_per_task=3
- collect calls=4 accepted=3 failed=1 rejected=1 records=37 kw=55 signals=49 rejection_cats={'evidence_absolute': 1} multi_error=0
- records types={'keyword': 25, 'hn_story': 6, 'article_page': 1, 'comment_snippet': 5} untyped=0 alias_only=0 missing_source=0 hash_present=32 hash_bad_format=0 fingerprints=0
- datasets finished=1 failed=0 fallback=0 untyped_items=0 placeholder_hashes=0 arith_bad=[]
- crawls calls=7 decisions=119 fetched=12 clamped=0 refused=0 reasons={'duplicate': 102, 'off-host': 4, 'deny-path': 1} screenshots_failed=1
- browsers=7 robots_refusals=0 | terminals=77 permission=0 curl=0 curl_fail=0 net_fail=0 reddit_fetch=0
- loops=0 budget_hits=0 max_identical=2 max_in_window=2 repeated_ge5=0 screenshots rows=14 sandbox_exists=True network_mode=none root_files=''
- report #23397 len=11283 sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': True} records_lead='## Records\n\n运营方要求的关键词交付物为 **30 行关键词**（`record_type=keyword`，由 `## Keywords` 表中的 30 个词承载）。\n\n本轮采集共落盘 37 条结构化记录（total=37），去重后仍为 37 行（distinct=37），`record_type` 分布为：`keyword`=25、`hn_story`=6、`comment_snippet`=5、`article_page`=1，无未标注类型的记录（untype' placeholder=0 untyped_mentions=1
- dataset #23416 status=finished items=31 total=31 stats_ok=True types={'keyword': 25, 'hn_story': 6} fallback=False notes=['去重：37 条已接受记录的身份键（keyword 记录取 keyword；hn_story 记录取 hn_item_url）互不重复，去重后仍为 31 个实体（25 条 keyword + 6 条 hn_story），无合并、无取值冲突。', 'keyword 记录的身份键取 `keyword` 字段（记录无 id / partId / part_id / articleId）；同一文章来源页
- REJECTED collect #23176 cats=['evidence_absolute'] lines=1: failed to execute handler: collect_result rejected: evidence "/work/out/hn_article.md" is an absolute path; cite a workspace-relative path this flow produced (screenshots/... or a file under the flow data directory); fix the named field and resend one payload per page
- sandbox screenshots: 'screenshot-1797743596.png\nscreenshot-1797743633.png\nscreenshot-1797743666.png\nscreenshot-1797743692.png\nscreenshot-1797743723.png\nscreenshot-1797743752.png\nscreenshot-1797744101.png\nscreenshot-1797744120.png\nscreenshot-1797744166.png\nscreenshot-1797744190.png\nscreenshot-1797744687.png\nscreenshot-179'

## hot-ai-news-zh (flow 154)

- status=waiting flow_minutes=270.7 deadline=None deadline_delta=None subtasks=6 max_subtask_started=50.0 max_subtask_created=161.3 max_subtasks_per_task=6
- collect calls=8 accepted=5 failed=3 rejected=3 records=63 kw=40 signals=17 rejection_cats={'content_hash': 2, 'evidence_absolute': 1} multi_error=1
- records types={'article': 20, 'list_page': 3, 'homepage_card': 4, 'article_page_attempt': 3, 'keyword_count': 29, 'probe_page': 3, 'probe_verdict': 1} untyped=0 alias_only=2 missing_source=0 hash_present=27 hash_bad_format=0 fingerprints=5
- datasets finished=1 failed=6 fallback=1 untyped_items=0 placeholder_hashes=0 arith_bad=[{'id': 23277, 'status': 'failed', 'total': 57, 'items': 56, 'per_type_sum': 57, 'per_source_sum': 60}, {'id': 23298, 'status': 'failed', 'total': 56, 'items': 56, 'per_type_sum': 57, 'per_source_sum': 53}, {'id': 23313, 'status': 'failed', 'total': 56, 'items': 56, 'per_type_sum': 56, 'per_source_sum': 53}, {'id': 23349, 'status': 'failed', 'total': 61, 'items': 56, 'per_type_sum': 61, 'per_source_sum': 51}, {'id': 23379, 'status': 'failed', 'total': 56, 'items': 56, 'per_type_sum': 57, 'per_source_sum': 51}, {'id': 23394, 'status': 'failed', 'total': 56, 'items': 56, 'per_type_sum': 57, 'per_source_sum': 52}]
- crawls calls=21 decisions=218 fetched=46 clamped=0 refused=0 reasons={'duplicate': 168, 'off-host': 3, 'binary': 1} screenshots_failed=6
- browsers=44 robots_refusals=2 | terminals=302 permission=3 curl=14 curl_fail=10 net_fail=36 reddit_fetch=0
- loops=0 budget_hits=0 max_identical=5 max_in_window=3 repeated_ge5=1 screenshots rows=33 sandbox_exists=True network_mode=none root_files=''
- report #23242 len=14518 sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': True} records_lead='## Records\n\n**运营方指定的交付物是 15–30 个中文关键词**：`## Keywords` 实际交付 **37 个去重词条**（15 个带权重、22 个为无权重词），**超出上界 30 的部分为 7 个纯 `unknown` 行**——它们在表中完整保留，未做截断。\n\n结构化记录总量与构成（均抄自 `GROUND TRUTH`）：\n\n- **总记录数（total rows）**：**63**\n- **去重后记录数（distinct rows）**：**63**' placeholder=0 untyped_mentions=1
- dataset #23277 status=failed items=56 total=57 stats_ok=False types={'article': 14, 'keyword_count': 29, 'homepage_card': 4, 'list_page': 3, 'probe_page': 3, 'article_page_attempt': 3} fallback=False notes=['合并去重：https://www.ithome.com/1/044/671.htm 出现两次（同一 content_hash c9a6e25d… 与同一标题），合并为 1 个条目；hot_signals 的表述不同（一处为「评论 1；打分不足 5 人不显示得分；阅读数缺失」，另一处为「评论：1；文章价值得分：缺失…」），取信息更完整的一份，screenshot 保留「截图未在本批次留存」。',
- dataset #23298 status=failed items=56 total=56 stats_ok=False types={'article': 14, 'keyword_count': 29, 'homepage_card': 4, 'list_page': 3, 'probe_page': 3, 'article_page_attempt': 3} fallback=False notes=['合并去重：https://www.ithome.com/1/044/671.htm 出现两次（同一 content_hash c9a6e25d… 与同一标题），合并为 1 个条目；hot_signals 的表述不同（一处为「评论 1；打分不足 5 人不显示得分；阅读数缺失」，另一处为「评论：1；文章价值得分：缺失…」），取信息更完整的一份，screenshot 保留「截图未在本批次留存」。',
- dataset #23313 status=failed items=56 total=56 stats_ok=False types={'article': 14, 'keyword_count': 29, 'homepage_card': 4, 'list_page': 3, 'probe_page': 3, 'article_page_attempt': 3} fallback=False notes=['合并去重：https://www.ithome.com/1/044/671.htm 出现两次（同一 content_hash c9a6e25d… 与同一标题），合并为 1 个条目；hot_signals 的表述不同（一处为「评论 1；打分不足 5 人不显示得分；阅读数缺失」，另一处为「评论：1；文章价值得分：缺失…」），取信息更完整的一份，screenshot 保留「截图未在本批次留存」。',
- dataset #23349 status=failed items=56 total=61 stats_ok=False types={'article': 14, 'homepage_card': 4, 'keyword_count': 29, 'list_page': 3, 'article_page_attempt': 3, 'probe_page': 2, 'probe_verdict': 1} fallback=False notes=['合并去重：https://www.ithome.com/1/044/671.htm 的两条 article 记录（远洋，评论 1）合并为 1 条，摘录取更完整的含订阅层级版本；两条 content_hash 一致。', '合并去重：https://www.ithome.com/1/044/645.htm 的列表页候选（fetch_status=unfetched_candidate，conte
- dataset #23379 status=failed items=56 total=56 stats_ok=False types={'article': 14, 'homepage_card': 4, 'keyword_count': 29, 'list_page': 3, 'article_page_attempt': 3, 'probe_page': 2, 'probe_verdict': 1} fallback=False notes=['合并去重：https://www.ithome.com/1/044/671.htm 的两条 article 记录（远洋，评论 1）合并为 1 条，摘录取更完整的含订阅层级版本；两条 content_hash 一致。', '合并去重：https://www.ithome.com/1/044/645.htm 的列表页候选（fetch_status=unfetched_candidate，conte
- dataset #23394 status=failed items=56 total=56 stats_ok=False types={'article': 14, 'homepage_card': 4, 'keyword_count': 29, 'list_page': 3, 'article_page_attempt': 3, 'probe_page': 2, 'probe_verdict': 1} fallback=False notes=['合并去重：https://www.ithome.com/1/044/671.htm 的两条 article 记录（远洋，评论 1）合并为 1 条，摘录取更完整的含订阅层级版本；两条 content_hash 一致。', '合并去重：https://www.ithome.com/1/044/645.htm 的列表页候选（fetch_status=unfetched_candidate，conte
- dataset #23414 status=finished items=63 total=63 stats_ok=True types={'article': 20, 'list_page': 3, 'homepage_card': 4, 'article_page_attempt': 3, 'keyword_count': 29, 'probe_page': 3, 'probe_verdict': 1} fallback=True notes=["The dataset curator failed after two attempts (failed to get dataset curator result: failed to exec function 'dataset_result': reached max retries to call function: failed to execute handler: invali
- REJECTED collect #20472 cats=['content_hash'] lines=5: failed to execute handler: collect_result rejected: records[5] content_hash is "sha256:missing-not-fetched-044645": a content_hash must be the page's sha256 as sha256:<64 lowercase hex> (matches ^sha256:[0-9a-f]{64}$); any entity or record identity value belongs in the separate optional record_fingerprint field (a free string)
records[6] content_ha
- REJECTED collect #20788 cats=['evidence_absolute'] lines=1: failed to execute handler: collect_result rejected: evidence "/work/jiqizhixin_list_stage.json" is an absolute path; cite a workspace-relative path this flow produced (screenshots/... or a file under the flow data directory); fix the named field and resend one payload per page
- REJECTED collect #22905 cats=['content_hash'] lines=1: failed to execute handler: collect_result rejected: records[1] content_hash is "missing": a content_hash must be the page's sha256 as sha256:<64 lowercase hex> (matches ^sha256:[0-9a-f]{64}$); any entity or record identity value belongs in the separate optional record_fingerprint field (a free string); fix the named field and resend one payload per
- sandbox screenshots: 'screenshot-1797730981.png\nscreenshot-1797730990.png\nscreenshot-1797731000.png\nscreenshot-1797731016.png\nscreenshot-1797731025.png\nscreenshot-1797731246.png\nscreenshot-1797731705.png\nscreenshot-1797731713.png\nscreenshot-1797731757.png\nscreenshot-1797731978.png\nscreenshot-1797731987.png\nscreenshot-179'

## hot-trends-weibo (flow 155)

- status=waiting flow_minutes=44.2 deadline=None deadline_delta=None subtasks=2 max_subtask_started=17.3 max_subtask_created=17.6 max_subtasks_per_task=2
- collect calls=4 accepted=4 failed=0 rejected=0 records=100 kw=15 signals=7 rejection_cats={} multi_error=0
- records types={'hot_search_entry': 100} untyped=0 alias_only=0 missing_source=0 hash_present=0 hash_bad_format=0 fingerprints=0
- datasets finished=1 failed=0 fallback=0 untyped_items=0 placeholder_hashes=0 arith_bad=[]
- crawls calls=4 decisions=138 fetched=3 clamped=0 refused=0 reasons={'error': 3, 'deny-path': 132} screenshots_failed=0
- browsers=30 robots_refusals=2 | terminals=32 permission=0 curl=9 curl_fail=5 net_fail=9 reddit_fetch=0
- loops=0 budget_hits=0 max_identical=5 max_in_window=4 repeated_ge5=1 screenshots rows=10 sandbox_exists=True network_mode=none root_files=''
- report #20950 len=10196 sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': True} records_lead='## Records\n\n**运营方要求的热榜条目：50 条 `hot_search_entry` 记录**（`rank`、`title`、`heat`、`url`），全部来自百度热搜实时榜 `https://top.baidu.com/board?tab=realtime`；微博侧提交为空数组，0 条。\n\n- 记录总数（total rows）：100\n- 去重后行数（distinct）：63\n- 记录类型（record types）：`hot_search_entry=100' placeholder=0 untyped_mentions=1
- dataset #20978 status=finished items=50 total=50 stats_ok=True types={'hot_search_entry': 50} fallback=False notes=['去重：100 条已接受记录中，同一份百度实时榜被提交两次（rank 1–50 各出现两次）。按 rank 作为实体标识合并后得到 50 个唯一条目；两次提交的 title、heat 完全一致，无需在两值间取舍。', '合并细节：第二次提交中部分 url 把标题中 BMC 的空格编码为 %20，而较早一次提交及另一批记录使用 + （如 rank 8、17、20、27、28、48 等）；两值均能解
- sandbox screenshots: 'screenshot-1797731107.png\nscreenshot-1797731164.png\nscreenshot-1797731191.png\nscreenshot-1797731198.png\nscreenshot-1797731330.png\nscreenshot-1797732098.png\nscreenshot-1797732205.png\nscreenshot-1797732236.png\nscreenshot-1797732269.png\nscreenshot-1797732323.png'

## data-price-compare (flow 156)

- status=waiting flow_minutes=31.6 deadline=None deadline_delta=None subtasks=3 max_subtask_started=9.6 max_subtask_created=9.9 max_subtasks_per_task=3
- collect calls=7 accepted=5 failed=2 rejected=2 records=3 kw=38 signals=14 rejection_cats={'evidence_required': 2, 'keyword': 2} multi_error=2
- records types={'price': 3} untyped=0 alias_only=0 missing_source=0 hash_present=3 hash_bad_format=0 fingerprints=1
- datasets finished=1 failed=0 fallback=0 untyped_items=0 placeholder_hashes=0 arith_bad=[]
- crawls calls=8 decisions=371 fetched=15 clamped=0 refused=0 reasons={'duplicate': 351, 'off-host': 4, 'robots': 1} screenshots_failed=0
- browsers=12 robots_refusals=0 | terminals=7 permission=0 curl=2 curl_fail=1 net_fail=1 reddit_fetch=0
- loops=0 budget_hits=0 max_identical=2 max_in_window=2 repeated_ge5=0 screenshots rows=5 sandbox_exists=True network_mode=none root_files=''
- report #20784 len=12455 sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': True} records_lead='## Records\n\n本轮交付的是运营方点名的 **price 实体**：**3 条 `record_type=price` 记录**（RaceDayQuads 1 条、PyroDrone 1 条，GetFPV 因 Cloudflare 拦截无记录）。按运营方要求的「至少 3 个商店」，实际覆盖 **2 个商店**，因此 price 交付为 **2/3**。\n\n- 记录总数（total rows）：**3**\n- 去重后记录数（distinct）：**3**\n- 记录类型：' placeholder=0 untyped_mentions=1
- dataset #20796 status=finished items=2 total=2 stats_ok=True types={'price': 2} fallback=False notes=['去重合并：RaceDayQuads 的两条记录携带相同 source_url 与产品页内容哈希（sha256:3a4724f7…a26422），按实体标识（record_fingerprint=racedayquads|t-motor-f55a-pro-iii-…、SKU 21381）合并为 1 条 item；两条记录的 price_usd（149.99）与 stock_note（Out of
- REJECTED collect #20672 cats=['evidence_required', 'keyword'] lines=2: failed to execute handler: collect_result rejected: hot_signals is required when pages_collected > 0: judge the keywords of this page
evidence is required when pages_collected > 0: list the paths this flow produced for this page; fix the named field and resend one payload per page
- REJECTED collect #20712 cats=['evidence_required', 'keyword'] lines=3: failed to execute handler: collect_result rejected: keywords is required when pages_collected > 0: list the phrases this page contains
hot_signals is required when pages_collected > 0: judge the keywords of this page
evidence is required when pages_collected > 0: list the paths this flow produced for this page; fix the named field and resend one pa
- sandbox screenshots: 'screenshot-1797731162.png\nscreenshot-1797731190.png\nscreenshot-1797731250.png\nscreenshot-1797731747.png\nscreenshot-1797731796.png'

## data-gpu-specs (flow 157)

- status=failed flow_minutes=28.9 deadline=None deadline_delta=None subtasks=1 max_subtask_started=23.9 max_subtask_created=24.1 max_subtasks_per_task=1
- collect calls=2 accepted=2 failed=0 rejected=0 records=0 kw=7 signals=2 rejection_cats={} multi_error=0
- records types={} untyped=0 alias_only=0 missing_source=0 hash_present=0 hash_bad_format=0 fingerprints=0
- datasets finished=0 failed=0 fallback=0 untyped_items=0 placeholder_hashes=0 arith_bad=[]
- crawls calls=6 decisions=6 fetched=1 clamped=0 refused=0 reasons={'error': 5} screenshots_failed=0
- browsers=17 robots_refusals=0 | terminals=29 permission=2 curl=8 curl_fail=4 net_fail=10 reddit_fetch=0
- loops=0 budget_hits=0 max_identical=7 max_in_window=5 repeated_ge5=1 screenshots rows=4 sandbox_exists=True network_mode=none root_files=''
- report #20770 len=9238 sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': True} records_lead='## Records\n\n运营者请求的交付物是 **型号规格行**，本次交付 **0 条 `gpu_model` 行**（六字段 {model, cuda_cores, boost_clock_ghz, memory_gb, tdp_w, url} 全部无取值）。\n\n- 记录总数（total rows）：**0**\n- 去重后行数（distinct rows）：**0**\n- 记录类型（record types）：**none recorded**\n- content-hash' placeholder=0 untyped_mentions=0
- sandbox screenshots: 'screenshot-1797731794.png\nscreenshot-1797731800.png\nscreenshot-1797731840.png\nscreenshot-1797731883.png'

## data-jobs (flow 158)

- status=waiting flow_minutes=96.6 deadline=None deadline_delta=None subtasks=2 max_subtask_started=48.1 max_subtask_created=48.5 max_subtasks_per_task=2
- collect calls=4 accepted=4 failed=0 rejected=0 records=21 kw=25 signals=13 rejection_cats={} multi_error=0
- records types={'job': 21} untyped=0 alias_only=0 missing_source=0 hash_present=11 hash_bad_format=0 fingerprints=10
- datasets finished=1 failed=1 fallback=0 untyped_items=0 placeholder_hashes=0 arith_bad=[{'id': 21592, 'status': 'failed', 'total': 18, 'items': 17, 'per_type_sum': 18, 'per_source_sum': 17}]
- crawls calls=18 decisions=314 fetched=43 clamped=0 refused=0 reasons={'duplicate': 154, 'deny-path': 100, 'off-host': 17} screenshots_failed=11
- browsers=37 robots_refusals=0 | terminals=94 permission=0 curl=13 curl_fail=7 net_fail=7 reddit_fetch=0
- loops=0 budget_hits=0 max_identical=3 max_in_window=2 repeated_ge5=0 screenshots rows=25 sandbox_exists=True network_mode=none root_files=''
- report #21567 len=12696 sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': True} records_lead='## Records\n\n运营方要求的是 **10–15 条开发相关远程职位**，本次实际交付 **21 条 `job` 行**，落在目标区间内并超出下限。\n\n- **记录总数（`record_type=job`）**：21 行\n- **去重后行数**：21 行（`distinct=21`，与总数一致，两站零重复）\n- **记录类型**：`job=21`（无其他类型，`untyped=0`）\n- **内容哈希校验**：`verified=0`、`unverified=11` —' placeholder=1 untyped_mentions=1
- dataset #21592 status=failed items=17 total=18 stats_ok=False types={'job': 17} fallback=False notes=['去重：21 条原始记录按 id（remoteok 侧）与 url（WWR 侧）合并后得到 18 条唯一职位；AppGate Cybersecurity（id 1139215）、CrowdStrike 的 Full Stack Engineer III（id 1139237）、CrowdStrike 的 Software Engineer III（id 1139276）、Motorola Sol
- dataset #21619 status=finished items=17 total=17 stats_ok=True types={'job': 17} fallback=False notes=['去重：21 条原始记录按 id（remoteok 侧）与 url（WWR 侧）合并后得到 17 条唯一职位；AppGate Cybersecurity（id 1139215）、CrowdStrike 的 Full Stack Engineer III（id 1139237）、CrowdStrike 的 Software Engineer III（id 1139276）、Motorola Sol
- sandbox screenshots: 'screenshot-1797730992.png\nscreenshot-1797730998.png\nscreenshot-1797731099.png\nscreenshot-1797731171.png\nscreenshot-1797731217.png\nscreenshot-1797731229.png\nscreenshot-1797731255.png\nscreenshot-1797731332.png\nscreenshot-1797731372.png\nscreenshot-1797731423.png\nscreenshot-1797731482.png\nscreenshot-179'

## data-wiki-table (flow 159)

- status=waiting flow_minutes=14.2 deadline=None deadline_delta=None subtasks=1 max_subtask_started=8.8 max_subtask_created=9.0 max_subtasks_per_task=1
- collect calls=1 accepted=1 failed=0 rejected=0 records=10 kw=8 signals=4 rejection_cats={} multi_error=0
- records types={'company': 10} untyped=0 alias_only=0 missing_source=0 hash_present=10 hash_bad_format=0 fingerprints=0
- datasets finished=1 failed=0 fallback=0 untyped_items=0 placeholder_hashes=0 arith_bad=[]
- crawls calls=2 decisions=39 fetched=3 clamped=0 refused=0 reasons={'duplicate': 36} screenshots_failed=0
- browsers=2 robots_refusals=0 | terminals=10 permission=0 curl=2 curl_fail=0 net_fail=0 reddit_fetch=0
- loops=0 budget_hits=0 max_identical=1 max_in_window=1 repeated_ge5=0 screenshots rows=4 sandbox_exists=True network_mode=none root_files=''
- report #20964 len=7780 sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': True} records_lead='## Records\n\n**10 条 `company` 记录（`record_type = company`）** — 运营方要求的前 10 行公司数据，按表格显示顺序 row_index 1–10 全部提交，无缺口、无重复。\n\n| 行 | company | revenue（B$，2025） | employees | url |\n|---|---|---|---|---|\n| 1 | Microsoft | 261.8 | null | https://en.wikip' placeholder=0 untyped_mentions=1
- dataset #20971 status=finished items=10 total=10 stats_ok=True types={'company': 10} fallback=False notes=['10 条记录的身份字段互不重复（company + row_index 组合唯一），因此没有发生任何合并，distinct=10，交付条目也是 10 条。', '`employees` 在全部 10 行中为 null，原因是源表（Forbes Global 2000 wikitable）本身没有员工的列，而非解析失败；为不凭空造值，该字段保持 null。', '记录中的 `employees_
- sandbox screenshots: 'screenshot-1797732707.png\nscreenshot-1797732757.png\nscreenshot-1797732903.png\nscreenshot-1797732926.png'

## data-github-api (flow 160)

- status=waiting flow_minutes=38.4 deadline=None deadline_delta=None subtasks=1 max_subtask_started=32.7 max_subtask_created=32.9 max_subtasks_per_task=1
- collect calls=1 accepted=1 failed=0 rejected=0 records=12 kw=0 signals=0 rejection_cats={} multi_error=0
- records types={'github_repository': 10, 'rate_limit': 2} untyped=0 alias_only=0 missing_source=0 hash_present=0 hash_bad_format=0 fingerprints=10
- datasets finished=1 failed=0 fallback=0 untyped_items=0 placeholder_hashes=0 arith_bad=[]
- crawls calls=0 decisions=0 fetched=0 clamped=0 refused=0 reasons={} screenshots_failed=0
- browsers=25 robots_refusals=2 | terminals=62 permission=1 curl=12 curl_fail=5 net_fail=10 reddit_fetch=0
- loops=0 budget_hits=0 max_identical=3 max_in_window=2 repeated_ge5=0 screenshots rows=14 sandbox_exists=True network_mode=none root_files=''
- report #21315 len=8288 sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': True} records_lead='## Records\n\n**本次操作者请求的交付物：10 条仓库记录**（`github_repository`，`record_type=github_repository`），即 `large+language+model` 查询按 stars 降序的前 10 位，`json_index` 0–9 顺序完整，每条含 `{repo, stars, language, updated_at, url}`。\n\n- **记录总数（total rows）**：12\n- **去重后行' placeholder=0 untyped_mentions=1
- dataset #21327 status=finished items=12 total=12 stats_ok=True types={'github_repository': 10, 'rate_limit': 2} fallback=False notes=['按身份去重：12 条记录的身份（github_repository 用 repo，rate_limit 用 bucket）两两不同，未发生合并，交付 12 条即原始 12 条；`QwenLM/Qwen3` 与 `QwenLM/Qwen` 是同一组织下两个不同仓库，未视作重复。', '`stars` 由记录中的字符串转为数字（85852 → 21831 严格降序，由 `json_index` 0
- sandbox screenshots: 'screenshot-1797732930.png\nscreenshot-1797732937.png\nscreenshot-1797732953.png\nscreenshot-1797733123.png\nscreenshot-1797733239.png\nscreenshot-1797733284.png\nscreenshot-1797733316.png\nscreenshot-1797733332.png\nscreenshot-1797733446.png\nscreenshot-1797733469.png\nscreenshot-1797733771.png\nscreenshot-179'

## data-docs-extract (flow 161)

- status=waiting flow_minutes=42.6 deadline=None deadline_delta=None subtasks=2 max_subtask_started=17.2 max_subtask_created=17.6 max_subtasks_per_task=2
- collect calls=4 accepted=4 failed=0 rejected=0 records=48 kw=62 signals=36 rejection_cats={} multi_error=0
- records types={'pid_parameter': 48} untyped=0 alias_only=26 missing_source=0 hash_present=48 hash_bad_format=0 fingerprints=0
- datasets finished=1 failed=1 fallback=0 untyped_items=0 placeholder_hashes=0 arith_bad=[{'id': 21475, 'status': 'failed', 'total': 17, 'items': 19, 'per_type_sum': 17, 'per_source_sum': 17}]
- crawls calls=6 decisions=144 fetched=19 clamped=0 refused=0 reasons={'duplicate': 18, 'deny-path': 85, 'off-host': 22} screenshots_failed=0
- browsers=14 robots_refusals=0 | terminals=32 permission=0 curl=8 curl_fail=5 net_fail=5 reddit_fetch=0
- loops=0 budget_hits=0 max_identical=4 max_in_window=3 repeated_ge5=0 screenshots rows=21 sandbox_exists=True network_mode=none root_files=''
- report #21455 len=15623 sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': True} records_lead='## Records\n\n**操作员要求的交付物本身：48 条 `pid_parameter` 记录**，全部为 `record_type = pid_parameter`，每条形如 `{param, name, description, url}` 并附 content_hash。操作员的基线是「覆盖至少 6 个关键参数」，本次交付 48 条记录、覆盖 **12 个不同参数名**（P/P gain、I/I gain、D/D gain、feedforward、PID loop ' placeholder=0 untyped_mentions=1
- dataset #21475 status=failed items=19 total=17 stats_ok=False types={'pid_parameter': 19} fallback=False notes=['原始 48 行按 param + source_url 去重合并为 17 条记录：betaflight.com 侧由 37 行合并为 11 条，oscarliang.com 侧由 11 行合并为 6 条。', '同一参数的多个表述（基础说明、过高/过低说明、公式说明）视为同一实体的不同描述，合并时保留最完整的一条说明，其余文字未单独成项。', 'param 键大小写与连字符统一为 snake_
- dataset #21493 status=finished items=19 total=19 stats_ok=True types={'pid_parameter': 19} fallback=False notes=['原始 48 行按 param + source_url 去重合并为 19 条记录：betaflight.com 侧由 37 行合并为 13 条，oscarliang.com 侧由 11 行合并为 6 条。', '同一参数的多个表述（基础说明、过高/过低说明、公式说明）视为同一实体的不同描述，合并时保留最完整的一条说明，其余文字未单独成项。', 'param 键大小写与连字符统一为 snake_
- sandbox screenshots: 'screenshot-1797733557.png\nscreenshot-1797733578.png\nscreenshot-1797733589.png\nscreenshot-1797733599.png\nscreenshot-1797733615.png\nscreenshot-1797733627.png\nscreenshot-1797733749.png\nscreenshot-1797733804.png\nscreenshot-1797734045.png\nscreenshot-1797734052.png\nscreenshot-1797734466.png\nscreenshot-179'

## data-release-notes (flow 162)

- status=waiting flow_minutes=20.1 deadline=None deadline_delta=None subtasks=1 max_subtask_started=14.8 max_subtask_created=14.9 max_subtasks_per_task=1
- collect calls=2 accepted=1 failed=1 rejected=1 records=10 kw=8 signals=5 rejection_cats={'content_hash': 1} multi_error=1
- records types={'electron_release': 10} untyped=0 alias_only=0 missing_source=0 hash_present=5 hash_bad_format=0 fingerprints=5
- datasets finished=1 failed=0 fallback=0 untyped_items=0 placeholder_hashes=0 arith_bad=[]
- crawls calls=2 decisions=131 fetched=6 clamped=0 refused=0 reasons={'duplicate': 70, 'deny-path': 43, 'off-host': 2, 'binary': 9, 'robots': 1} screenshots_failed=0
- browsers=13 robots_refusals=1 | terminals=11 permission=0 curl=1 curl_fail=1 net_fail=1 reddit_fetch=0
- loops=0 budget_hits=0 max_identical=3 max_in_window=2 repeated_ge5=0 screenshots rows=14 sandbox_exists=True network_mode=none root_files=''
- report #21260 len=8763 sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': True} records_lead='## Records\n\n**本次的结构化交付为 10 条 electron_release 记录**，操作员要求 10-15 个 release（下限 5 条），交付数量已达下限并超出。\n\n- 记录总数（total rows）：**10**\n- 去重后行数（distinct rows）：**10**\n- 记录类型（record types）：**electron_release=10**，无其他类型，未标注类型的行 0 条\n- content_hash 校验：**verifi' placeholder=0 untyped_mentions=0
- dataset #21272 status=finished items=10 total=10 stats_ok=True types={'electron_release': 10} fallback=False notes=['共收到 10 条 collect_result 记录，按 version 去重后仍为 10 条，无合并、无版本号冲突。所有记录均为 record_type=electron_release，非实体行（关键词行、日期行、缺失字段说明、页面元数据）未作为 item 提交。', '去掉内容哈希：报告说明部分 content_hash 并非逐页校验值（4 条为按版本区分的哨兵值 [empty-rele
- REJECTED collect #21058 cats=['content_hash'] lines=5: failed to execute handler: collect_result rejected: records[5] content_hash is "not captured": a content_hash must be the page's sha256 as sha256:<64 lowercase hex> (matches ^sha256:[0-9a-f]{64}$); any entity or record identity value belongs in the separate optional record_fingerprint field (a free string)
records[6] content_hash is "not captured":
- sandbox screenshots: 'screenshot-1797733620.png\nscreenshot-1797733634.png\nscreenshot-1797733705.png\nscreenshot-1797733716.png\nscreenshot-1797733890.png\nscreenshot-1797733921.png\nscreenshot-1797733925.png\nscreenshot-1797733973.png\nscreenshot-1797734012.png\nscreenshot-1797734020.png\nscreenshot-1797734138.png\nscreenshot-179'

## article-longform (flow 163)

- status=waiting flow_minutes=149.0 deadline=None deadline_delta=None subtasks=3 max_subtask_started=50.0 max_subtask_created=50.3 max_subtasks_per_task=3
- collect calls=5 accepted=5 failed=0 rejected=0 records=73 kw=100 signals=41 rejection_cats={} multi_error=0
- records types={'thesis': 16, 'data': 20, 'conclusion': 7, 'external_link': 4, 'section_anchor': 8, 'citation_link': 14, 'collection_note': 4} untyped=0 alias_only=0 missing_source=0 hash_present=54 hash_bad_format=0 fingerprints=16
- datasets finished=1 failed=3 fallback=0 untyped_items=0 placeholder_hashes=0 arith_bad=[{'id': 22909, 'status': 'failed', 'total': 62, 'items': 63, 'per_type_sum': 62, 'per_source_sum': 62}, {'id': 22940, 'status': 'failed', 'total': 63, 'items': 63, 'per_type_sum': 62, 'per_source_sum': 63}, {'id': 22973, 'status': 'failed', 'total': 63, 'items': 63, 'per_type_sum': 62, 'per_source_sum': 63}]
- crawls calls=3 decisions=812 fetched=5 clamped=0 refused=0 reasons={'duplicate': 51, 'off-host': 187, 'deny-path': 569} screenshots_failed=0
- browsers=35 robots_refusals=5 | terminals=171 permission=0 curl=8 curl_fail=3 net_fail=7 reddit_fetch=0
- loops=0 budget_hits=0 max_identical=5 max_in_window=5 repeated_ge5=1 screenshots rows=32 sandbox_exists=True network_mode=none root_files=''
- report #22869 len=12767 sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': True} records_lead='## Records\n\n运营方要求的关键词维度交付 **73 行关键词记录**（`GROUND TRUTH` 计 `keywords=73`）。在此之后，才是本轮的记录总量：**73 条**（`data=20`、`thesis=16`、`citation_link=14`、`section_anchor=8`、`conclusion=7`、`collection_note=4`、`external_link=4`），去重后 **73 条**（distinct=73，无重复行）' placeholder=0 untyped_mentions=1
- dataset #22909 status=failed items=63 total=62 stats_ok=False types={'thesis': 9, 'data': 17, 'conclusion': 7, 'section_anchor': 8, 'citation_link': 14, 'external_link': 4, 'collection_note': 4} fallback=False notes=['语言：本次策展说明使用中文，键名、id、URL 与原文片段保持原样。', '去重：TH-001/TH-002/TH-003/TH-004 各有三份（无 id 版、record_fingerprint 版、record_id 版），已按身份串各合并为 1 条；DA-001 的 record_fingerprint 版与 record_id 版合并为 1 条；CO-001/CO-002 各两版合一
- dataset #22940 status=failed items=63 total=63 stats_ok=False types={'thesis': 9, 'data': 17, 'conclusion': 7, 'section_anchor': 8, 'citation_link': 14, 'external_link': 4, 'collection_note': 4} fallback=False notes=['语言：本次策展说明使用中文，键名、id、URL 与原文片段保持原样。', '去重：TH-001/TH-002/TH-003/TH-004 各有三份（无 id 版、record_fingerprint 版、record_id 版），已按身份串各合并为 1 条；DA-001 的 record_fingerprint 版与 record_id 版合并为 1 条；CO-001/CO-002 各两版合一
- dataset #22973 status=failed items=63 total=63 stats_ok=False types={'thesis': 9, 'data': 17, 'conclusion': 7, 'section_anchor': 8, 'citation_link': 14, 'external_link': 4, 'collection_note': 4} fallback=False notes=['语言：本次策展说明使用中文，键名、id、URL 与原文片段保持原样。', '去重：TH-001/TH-002/TH-003/TH-004 各有三份（无 id 版、record_fingerprint 版、record_id 版），已按身份串各合并为 1 条；DA-001 的 record_fingerprint 版与 record_id 版合并为 1 条；CO-001/CO-002 各两版合一
- dataset #23033 status=finished items=51 total=51 stats_ok=True types={'thesis': 9, 'data': 11, 'conclusion': 5, 'section_anchor': 8, 'citation_link': 14, 'external_link': 4} fallback=False notes=['合并：TH-001 到 TH-006 在三个 payload 中分别以 record_fingerprint / record_id 各出现一次，并按同一身份键合并为 6 条论点条目；合并时 TH-005 与 TH-004 的 excerpt 对「benchmarks 与偏见数据」的切分不同，采用 record_id 版记录的更完整表述。', '合并：DA-001、DA-002、DA-003、
- sandbox screenshots: 'screenshot-1797734881.png\nscreenshot-1797734889.png\nscreenshot-1797734906.png\nscreenshot-1797734953.png\nscreenshot-1797735019.png\nscreenshot-1797735104.png\nscreenshot-1797735298.png\nscreenshot-1797735339.png\nscreenshot-1797735368.png\nscreenshot-1797735405.png\nscreenshot-1797735502.png\nscreenshot-179'

## article-tutorial (flow 164)

- status=failed flow_minutes=73.8 deadline=None deadline_delta=None subtasks=2 max_subtask_started=50.0 max_subtask_created=50.2 max_subtasks_per_task=2
- collect calls=3 accepted=3 failed=0 rejected=0 records=49 kw=48 signals=20 rejection_cats={} multi_error=0
- records types={'tutorial_step': 22, 'assembly_tool': 9, 'page_keyword': 15, 'gap_fetch_attempt': 3} untyped=0 alias_only=0 missing_source=0 hash_present=13 hash_bad_format=0 fingerprints=0
- datasets finished=1 failed=4 fallback=0 untyped_items=0 placeholder_hashes=0 arith_bad=[{'id': 22215, 'status': 'failed', 'total': None, 'items': 0, 'per_type_sum': 0, 'per_source_sum': 0}, {'id': 22239, 'status': 'failed', 'total': 40, 'items': 38, 'per_type_sum': 40, 'per_source_sum': 38}]
- crawls calls=13 decisions=940 fetched=14 clamped=0 refused=0 reasons={'duplicate': 179, 'off-host': 155, 'deny-path': 591, 'error': 1} screenshots_failed=0
- browsers=49 robots_refusals=2 | terminals=46 permission=0 curl=10 curl_fail=3 net_fail=10 reddit_fetch=0
- loops=0 budget_hits=0 max_identical=3 max_in_window=2 repeated_ge5=0 screenshots rows=40 sandbox_exists=True network_mode=none root_files=''
- report #22194 len=10258 sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': True} records_lead='## Records\n\n操作员要求的交付物是**步骤清单**（步骤号、标题、要点、所需工具）。本次共入库 **22 条 `tutorial_step` 行**，覆盖 11 个页内步骤中的 9 个（第 1-5、8-11 步），第 6、7 步因正文不可达而未生成行。\n\n- 记录总数（所有类型）：**49 行**\n- 去重后行数：**49 行**（无重复）\n- 记录类型：`tutorial_step` = 22、`page_keyword` = 15、`assembly_tool`' placeholder=0 untyped_mentions=0
- dataset #22215 status=failed items=0 total=None stats_ok=False types={} fallback=False notes=[]
- dataset #22217 status=failed items=0 total=0 stats_ok=True types={} fallback=False notes=[]
- dataset #22219 status=failed items=0 total=0 stats_ok=True types={} fallback=False notes=[]
- dataset #22239 status=failed items=38 total=40 stats_ok=False types={'tutorial_step': 11, 'assembly_tool': 9, 'page_keyword': 15, 'gap_fetch_attempt': 3} fallback=False notes=["步骤去重：tutorial_step 共收到 22 条原始行，按 step_number 合并为 11 条。第 3、4、5 步各出现两次（前一轮记录 key_point 取自截断前片段并标注 're-verify'，后一轮带 anchor 与 content_status='complete'），合并时以上一轮带 anchor 的版本为更具体的一方，冲突仅在文本措辞上（如第 3 步 key_p
- dataset #22263 status=finished items=38 total=38 stats_ok=True types={'tutorial_step': 11, 'assembly_tool': 9, 'page_keyword': 15, 'gap_fetch_attempt': 3} fallback=False notes=["步骤去重：tutorial_step 共收到 22 条原始行，按 step_number 合并为 11 条。第 3、4、5 步各出现两次（前一轮记录 key_point 取自截断前片段并标注 're-verify'，后一轮带 anchor 与 content_status='complete'），合并时以上一轮带 anchor 的版本为更具体的一方，冲突仅在文本措辞上，未改变事实内容。", '
- sandbox screenshots: 'screenshot-1797735190.png\nscreenshot-1797735206.png\nscreenshot-1797735256.png\nscreenshot-1797735398.png\nscreenshot-1797735452.png\nscreenshot-1797735724.png\nscreenshot-1797736169.png\nscreenshot-1797736193.png\nscreenshot-1797736225.png\nscreenshot-1797736247.png\nscreenshot-1797736287.png\nscreenshot-179'

## forum-thread (flow 165)

- status=waiting flow_minutes=59.7 deadline=None deadline_delta=None subtasks=3 max_subtask_started=29.3 max_subtask_created=29.6 max_subtasks_per_task=3
- collect calls=7 accepted=5 failed=2 rejected=2 records=59 kw=50 signals=18 rejection_cats={'content_hash': 1, 'records_only_in_file': 1} multi_error=0
- records types={'hn_homepage_entry': 10, 'robots_policy': 2, 'page_manifest': 2, 'hn_post': 2, 'article': 3, 'comment': 20, 'hn_comment': 20} untyped=0 alias_only=0 missing_source=0 hash_present=12 hash_bad_format=0 fingerprints=0
- datasets finished=1 failed=0 fallback=0 untyped_items=0 placeholder_hashes=0 arith_bad=[]
- crawls calls=3 decisions=875 fetched=4 clamped=0 refused=0 reasons={'duplicate': 5, 'off-host': 11, 'deny-path': 855} screenshots_failed=1
- browsers=8 robots_refusals=0 | terminals=69 permission=0 curl=6 curl_fail=3 net_fail=3 reddit_fetch=0
- loops=0 budget_hits=0 max_identical=3 max_in_window=3 repeated_ge5=0 screenshots rows=10 sandbox_exists=True network_mode=none root_files=''
- report #22055 len=9585 sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': True} records_lead='## Records\n\n操作者要求的是**前 20 条带 `{author, text, level}` 的评论**：`comment` 与 `hn_comment` 两类合计 **40 行**（同一批 20 条评论以两种记录类型各存一份），20 条目标评论全部到齐，缺失数为 0。\n\n- **记录总数**：59 行（`records: total=59`），**去重后 59 行**（`distinct=59`），无 `untyped` 行（`untyped=0`）。\n- **' placeholder=0 untyped_mentions=2
- dataset #22093 status=finished items=35 total=35 stats_ok=True types={'hn_homepage_entry': 10, 'hn_post': 2, 'hn_comment': 20, 'article': 3} fallback=False notes=['comment 与 hn_comment 两类记录描述的是同一批 20 条评论，按评论序号（index 1–20）一一对应合并为 20 个 hn_comment 条目：以位置更具体的 hn_comment 记录（含 is_reply_to_index、原文 text）为准，comment 记录里的“(summary)”摘要版本不再单独保留。', '合并时发现两处评论文本位置差异：record 
- REJECTED collect #21633 cats=['content_hash'] lines=1: failed to execute handler: collect_result rejected: records[1] content_hash is "unavailable": a content_hash must be the page's sha256 as sha256:<64 lowercase hex> (matches ^sha256:[0-9a-f]{64}$); any entity or record identity value belongs in the separate optional record_fingerprint field (a free string); fix the named field and resend one payload
- REJECTED collect #21746 cats=['records_only_in_file'] lines=1: failed to execute handler: collect_result rejected: records is empty but evidence cites the saved data file "hn/task643_article_gap.json": rows belong in records, a file path is a backup only; put the rows in records[] now; fix the named field and resend one payload per page
- sandbox screenshots: 'screenshot-1797735292.png\nscreenshot-1797735685.png\nscreenshot-1797735717.png\nscreenshot-1797735770.png\nscreenshot-1797735858.png\nscreenshot-1797735901.png\nscreenshot-1797736068.png\nscreenshot-1797736400.png\nscreenshot-1797736482.png\nscreenshot-1797736548.png'

## qa-faq (flow 166)

- status=waiting flow_minutes=27.0 deadline=None deadline_delta=None subtasks=2 max_subtask_started=10.5 max_subtask_created=10.8 max_subtasks_per_task=2
- collect calls=3 accepted=2 failed=1 rejected=1 records=19 kw=29 signals=12 rejection_cats={'evidence_absolute': 1} multi_error=0
- records types={'faq_entry': 19} untyped=0 alias_only=0 missing_source=0 hash_present=19 hash_bad_format=0 fingerprints=0
- datasets finished=1 failed=0 fallback=0 untyped_items=0 placeholder_hashes=0 arith_bad=[]
- crawls calls=6 decisions=366 fetched=7 clamped=0 refused=0 reasons={'duplicate': 128, 'off-host': 48, 'deny-path': 183} screenshots_failed=0
- browsers=21 robots_refusals=2 | terminals=10 permission=0 curl=10 curl_fail=3 net_fail=3 reddit_fetch=0
- loops=0 budget_hits=0 max_identical=5 max_in_window=5 repeated_ge5=1 screenshots rows=20 sandbox_exists=True network_mode=none root_files=''
- report #21799 len=11244 sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': True} records_lead='## Records\n**本次交付物：`faq_entry` 记录 19 条**（`record_type=faq_entry`）——运营商要求 ≥8 条 `{question, answer, url}`，**以 2.4 倍余量达成**。\n\n- 记录总数：**19** 行\n- 去重后记录数：**19**（distinct=19，无重复记录）\n- 记录类型：`faq_entry`=19，其中 untyped=0\n- content-hash 校验：**已验证 19，未验证 0' placeholder=0 untyped_mentions=1
- dataset #21828 status=finished items=19 total=19 stats_ok=True types={'faq_entry': 19} fallback=False notes=['19 条记录的 id 均由问题标题（url 中的锚点）唯一确定，彼此无重复，未发生任何合并。', '全部 19 条记录取自同一页面 https://betaflight.com/docs/wiki/getting-started/troubleshooting，其 url 字段均为该页加问题锚点的绝对 http/https URL，URL 形状字段校验通过。', '记录未携带 license 
- REJECTED collect #21748 cats=['evidence_absolute'] lines=1: failed to execute handler: collect_result rejected: evidence "/work/bf/report.md" is an absolute path; cite a workspace-relative path this flow produced (screenshots/... or a file under the flow data directory); fix the named field and resend one payload per page
- sandbox screenshots: 'screenshot-1797736200.png\nscreenshot-1797736217.png\nscreenshot-1797736264.png\nscreenshot-1797736321.png\nscreenshot-1797736327.png\nscreenshot-1797736422.png\nscreenshot-1797736470.png\nscreenshot-1797736480.png\nscreenshot-1797736604.png\nscreenshot-1797736619.png\nscreenshot-1797736650.png\nscreenshot-179'

## multilang-wiki (flow 167)

- status=waiting flow_minutes=180.8 deadline=None deadline_delta=None subtasks=4 max_subtask_started=48.8 max_subtask_created=75.9 max_subtasks_per_task=4
- collect calls=4 accepted=4 failed=0 rejected=0 records=186 kw=97 signals=53 rejection_cats={} multi_error=0
- records types={'language_identification': 1, 'page_metadata': 1, 'robots_rule': 2, 'section_heading': 61, 'keyword': 65, 'proper_noun': 8, 'reference_profile': 4, 'coverage_focus': 3, 'barrier': 4, 'article': 1, 'english_term': 29, 'language_signal': 2, 'section': 5} untyped=0 alias_only=0 missing_source=0 hash_present=46 hash_bad_format=0 fingerprints=0
- datasets finished=1 failed=5 fallback=0 untyped_items=0 placeholder_hashes=0 arith_bad=[{'id': 23380, 'status': 'failed', 'total': 75, 'items': 56, 'per_type_sum': 75, 'per_source_sum': 75}, {'id': 23393, 'status': 'failed', 'total': 61, 'items': 56, 'per_type_sum': 61, 'per_source_sum': 61}, {'id': 23404, 'status': 'failed', 'total': 61, 'items': 56, 'per_type_sum': 61, 'per_source_sum': 61}, {'id': 23438, 'status': 'failed', 'total': 57, 'items': 59, 'per_type_sum': 57, 'per_source_sum': 57}, {'id': 23447, 'status': 'failed', 'total': 57, 'items': 59, 'per_type_sum': 57, 'per_source_sum': 57}]
- crawls calls=9 decisions=3931 fetched=20 clamped=0 refused=0 reasons={'duplicate': 767, 'off-host': 570, 'deny-path': 2574} screenshots_failed=2
- browsers=29 robots_refusals=4 | terminals=180 permission=0 curl=9 curl_fail=6 net_fail=22 reddit_fetch=0
- loops=0 budget_hits=0 max_identical=4 max_in_window=3 repeated_ge5=0 screenshots rows=27 sandbox_exists=True network_mode=none root_files=''
- report #23357 len=15506 sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': True} records_lead='## Records\n\n操作方要求的是**关键词**与**差异要点**，而非实体行；`## Keywords` 已交付 **57 个关键词行**（33 带权重、24 权重 `unknown`）。以下为支撑这一交付的结构化记录。\n\n- **记录总数**：186 行（`total=186`）\n- **去重后行数**：186 行（`distinct=186`，无重复）\n- **来源 URL 数**：3（`source_urls=3`）；**主机数**：2（`hosts=2`，`un' placeholder=0 untyped_mentions=2
- dataset #23380 status=failed items=56 total=75 stats_ok=False types={'keyword': 42, 'english_term': 14} fallback=False notes=['去重规则：keyword 按 (source_url, term) 合并，english_term 按 (source_url, english/term) 合并；keyword 共 57 个词项，english_term 共 18 个术语，与报告的「57 个词项 + 18 行英文术语」一致。', '频次冲突：中文另有 24 条第一轮计数记录（基数 1,475 字符，未标注 content_h
- dataset #23393 status=failed items=56 total=61 stats_ok=False types={'keyword': 42, 'english_term': 14} fallback=False notes=['去重规则：keyword 按 (source_url, term) 合并，english_term 按 (source_url, english/term) 合并；keyword 共 43 个词项，english_term 共 18 个术语，共 61 条记录，与 stats.total 一致。', '频次冲突：中文另有 24 条第一轮计数记录（基数 1,475 字符，未标注 content_h
- dataset #23404 status=failed items=56 total=61 stats_ok=False types={'keyword': 42, 'english_term': 14} fallback=False notes=['去重规则：keyword 按 (source_url, term) 合并，english_term 按 (source_url, english/term) 合并；keyword 共 43 个词项，english_term 共 18 个术语，共 61 条记录，与 stats.total 一致。', '频次冲突：中文另有 24 条第一轮计数记录（基数 1,475 字符，未标注 content_h
- dataset #23438 status=failed items=59 total=57 stats_ok=False types={'keyword': 59} fallback=False notes=['交付主体为 keyword 词项：中文条目 40 项、英文条目 17 项，合计 57 项，与任务报告的 57 个词项一致；stats.per_type 与 stats.per_source 均已按交付 items 重新核对，和等于 total=57。', '去重合并：中文条目同一词项在两条 keyword 记录中出现（例如 注意力机制 在 section 记录中为 10 次、在第二轮 1573
- dataset #23447 status=failed items=59 total=57 stats_ok=False types={'keyword': 59} fallback=False notes=['交付主体为 keyword 词项：中文条目 40 项（实际交付 40 项）、英文条目 17 项，合计 57 项；stats.per_type 与 stats.per_source 均已按交付 items 重新核对，和等于 total=57。', '去重合并：中文条目同一词项在两条 keyword 记录中出现（例如 注意力机制 在 section 记录中为 10 次、在第二轮 1573 字符窗口
- dataset #23450 status=finished items=59 total=59 stats_ok=True types={'keyword': 59} fallback=False notes=['交付主体为 keyword 词项：中文条目 42 项、英文条目 17 项，合计 59 项；stats.per_type 与 stats.per_source 均已按交付 items 重新核对，和等于 total=59。', '去重合并：中文条目同一词项在两条 keyword 记录中出现（例如 注意力机制 在 section 记录中为 10 次、在第二轮 1573 字符窗口中为 7 次）。为避免
- sandbox screenshots: 'screenshot-1797736856.png\nscreenshot-1797736928.png\nscreenshot-1797736993.png\nscreenshot-1797737048.png\nscreenshot-1797737160.png\nscreenshot-1797737329.png\nscreenshot-1797737408.png\nscreenshot-1797737537.png\nscreenshot-1797737599.png\nscreenshot-1797737654.png\nscreenshot-1797738062.png\nscreenshot-179'

## pdf-paper (flow 168)

- status=waiting flow_minutes=57.7 deadline=None deadline_delta=None subtasks=2 max_subtask_started=36.8 max_subtask_created=37.1 max_subtasks_per_task=2
- collect calls=3 accepted=3 failed=0 rejected=0 records=94 kw=34 signals=17 rejection_cats={} multi_error=0
- records types={'canonical_url': 1, 'content_hash': 1, 'title': 1, 'authors': 1, 'abstract': 1, 'arxiv_id': 1, 'date': 7, 'subjects': 1, 'comments': 1, 'pdf_link': 1, 'keyword_hit': 4, 'fetch_probe': 1, 'section_heading': 52, 'key_point': 20, 'pdf_endpoint_check': 1} untyped=0 alias_only=0 missing_source=0 hash_present=1 hash_bad_format=0 fingerprints=0
- datasets finished=1 failed=2 fallback=0 untyped_items=0 placeholder_hashes=0 arith_bad=[{'id': 22514, 'status': 'failed', 'total': 72, 'items': 90, 'per_type_sum': 90, 'per_source_sum': 72}, {'id': 22557, 'status': 'failed', 'total': 90, 'items': 90, 'per_type_sum': 90, 'per_source_sum': 72}]
- crawls calls=5 decisions=9 fetched=5 clamped=0 refused=0 reasons={'duplicate': 4} screenshots_failed=1
- browsers=17 robots_refusals=0 | terminals=51 permission=2 curl=7 curl_fail=6 net_fail=19 reddit_fetch=0
- loops=0 budget_hits=0 max_identical=4 max_in_window=2 repeated_ge5=0 screenshots rows=14 sandbox_exists=True network_mode=none root_files=''
- report #22475 len=12623 sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': True} records_lead='## Records\n\n操作员要求的交付物为 **10 条关键要点**，`key_point` 类型在结构化记录中记 **20 行**（PDF 归属面与 HTML 交叉核验面各 10 行）；正文侧则为 **24 项章节结构**（`section_heading` 记 52 行，含层级展开）。\n\n- 记录总数：**94** 行\n- 去重后行数：**94**（无重复行）\n- 记录类型分布：`section_heading`=52、`key_point`=20、`date`=7、`' placeholder=0 untyped_mentions=0
- dataset #22514 status=failed items=90 total=72 stats_ok=False types={'canonical_url': 1, 'content_hash': 1, 'title': 1, 'authors': 1, 'abstract': 1, 'arxiv_id': 1, 'date': 7, 'subjects': 1, 'comments': 1, 'pdf_link': 1, 'fetch_probe': 1, 'pdf_endpoint_check': 1, 'section_heading': 52, 'key_point': 20} fallback=False notes=['交付 72 条条目，来自 94 行已接受记录中的 90 行；其余 4 行为 keyword_hit 类型（title/authors/abstract/pdf_link 四个命中位），仅记录关键词在页面中的落点、不含实体自身的数据字段，按「元数据行」规则剔除，未成为条目。', '去重：section_heading 共 52 行，按 (heading, source_url) 视为同一实体，P
- dataset #22557 status=failed items=90 total=90 stats_ok=False types={'canonical_url': 1, 'content_hash': 1, 'title': 1, 'authors': 1, 'abstract': 1, 'arxiv_id': 1, 'date': 7, 'subjects': 1, 'comments': 1, 'pdf_link': 1, 'fetch_probe': 1, 'pdf_endpoint_check': 1, 'section_heading': 52, 'key_point': 20} fallback=False notes=['交付 90 条条目，来自 94 行已接受记录中的 90 行；其余 4 行为 keyword_hit 类型（title/authors/abstract/pdf_link 四个命中位），仅记录关键词在页面中的落点、不含实体自身的数据字段，按「元数据行」规则剔除，未成为条目。', '去重：section_heading 共 52 行，按 (heading, source_url) 视为同一实体，P
- dataset #22587 status=finished items=90 total=90 stats_ok=True types={'canonical_url': 1, 'content_hash': 1, 'title': 1, 'authors': 1, 'abstract': 1, 'arxiv_id': 1, 'date': 7, 'subjects': 1, 'comments': 1, 'pdf_link': 1, 'fetch_probe': 1, 'pdf_endpoint_check': 1, 'section_heading': 52, 'key_point': 20} fallback=False notes=['交付 90 条条目，来自 94 行已接受记录中的 90 行；其余 4 行为 keyword_hit 类型（title/authors/abstract/pdf_link 四个命中位），仅记录关键词在页面中的落点、不含实体自身的数据字段，按「元数据行」规则剔除，未成为条目。', '去重：section_heading 共 52 行，按 (heading, source_url) 视为同一实体，P
- sandbox screenshots: 'screenshot-1797737813.png\nscreenshot-1797737825.png\nscreenshot-1797738136.png\nscreenshot-1797738452.png\nscreenshot-1797738605.png\nscreenshot-1797738999.png\nscreenshot-1797739271.png\nscreenshot-1797739431.png\nscreenshot-1797739439.png\nscreenshot-1797739484.png\nscreenshot-1797739662.png\nscreenshot-179'

## images-gallery (flow 169)

- status=failed flow_minutes=165.0 deadline=None deadline_delta=None subtasks=5 max_subtask_started=48.9 max_subtask_created=49.1 max_subtasks_per_task=5
- collect calls=14 accepted=9 failed=5 rejected=5 records=58 kw=78 signals=29 rejection_cats={'content_hash': 3, 'hot_signal': 1, 'source_url': 1, 'evidence_absolute': 1} multi_error=4
- records types={'motor_image': 7, 'product_image': 42, 'motor_product': 9} untyped=0 alias_only=40 missing_source=0 hash_present=0 hash_bad_format=0 fingerprints=18
- datasets finished=1 failed=1 fallback=0 untyped_items=0 placeholder_hashes=0 arith_bad=[{'id': 23475, 'status': 'failed', 'total': None, 'items': 0, 'per_type_sum': 0, 'per_source_sum': 0}]
- crawls calls=9 decisions=2394 fetched=32 clamped=0 refused=0 reasons={'duplicate': 1338, 'binary': 1, 'off-host': 6, 'deny-path': 1017} screenshots_failed=1
- browsers=80 robots_refusals=0 | terminals=164 permission=1 curl=18 curl_fail=9 net_fail=17 reddit_fetch=0
- loops=0 budget_hits=1 max_identical=4 max_in_window=3 repeated_ge5=0 screenshots rows=78 sandbox_exists=True network_mode=none root_files=''
- report #23474 len=14176 sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': True} records_lead='## Records\n\n运营方要求的交付物是**商品图片记录**。`GROUND TRUTH` 记录总数 **58** 行，去重后 **58** 行（`distinct=58`），来源 URL **15** 个，来源主机 **1** 个。\n\n- **`motor_product` 9 行**：运营方要求的 9 个商品实体（≥8 达标）。这是交付物的主体\n- **`product_image` 42 行**、**`motor_image` 7 行**：支撑性字段行，不计入 9 ' placeholder=0 untyped_mentions=1
- dataset #23475 status=failed items=0 total=None stats_ok=False types={} fallback=False notes=[]
- dataset #23476 status=finished items=1 total=1 stats_ok=True types={'entity': 1} fallback=False notes=[]
- REJECTED collect #22687 cats=['content_hash'] lines=7: failed to execute handler: collect_result rejected: records[0] content_hash is "unavailable (DNS failure, image not downloaded)": a content_hash must be the page's sha256 as sha256:<64 lowercase hex> (matches ^sha256:[0-9a-f]{64}$); any entity or record identity value belongs in the separate optional record_fingerprint field (a free string)
records
- REJECTED collect #22908 cats=['hot_signal', 'source_url'] lines=3: failed to execute handler: collect_result rejected: hot signal "aos rc supernova": source_url "https://www.racedayquads.com/products/aos-rc-supernova-2207-fpv-motor-1570kv" is not this payload's url "https://www.racedayquads.com/collections/22xx-brushless-motors"; a signal read on another page belongs in that page's own payload
hot signal "1570kv":
- REJECTED collect #22949 cats=['evidence_absolute'] lines=1: failed to execute handler: collect_result rejected: evidence "/tmp/shots/racedayquads_motors.png" is an absolute path; cite a workspace-relative path this flow produced (screenshots/... or a file under the flow data directory); fix the named field and resend one payload per page
- REJECTED collect #23129 cats=['content_hash'] lines=2: failed to execute handler: collect_result rejected: records[0] content_hash is "hash pending": a content_hash must be the page's sha256 as sha256:<64 lowercase hex> (matches ^sha256:[0-9a-f]{64}$); any entity or record identity value belongs in the separate optional record_fingerprint field (a free string)
records[1] content_hash is "hash pending":
- REJECTED collect #23181 cats=['content_hash'] lines=9: failed to execute handler: collect_result rejected: records[0] content_hash is "hash pending": a content_hash must be the page's sha256 as sha256:<64 lowercase hex> (matches ^sha256:[0-9a-f]{64}$); any entity or record identity value belongs in the separate optional record_fingerprint field (a free string)
records[1] content_hash is "hash pending":
- sandbox screenshots: 'screenshot-1797738784.png\nscreenshot-1797738914.png\nscreenshot-1797738946.png\nscreenshot-1797738958.png\nscreenshot-1797739250.png\nscreenshot-1797739258.png\nscreenshot-1797739288.png\nscreenshot-1797739333.png\nscreenshot-1797739341.png\nscreenshot-1797739350.png\nscreenshot-1797739400.png\nscreenshot-179'

## robots-respect (flow 170)

- status=failed flow_minutes=47.8 deadline=None deadline_delta=None subtasks=2 max_subtask_started=23.3 max_subtask_created=23.6 max_subtasks_per_task=2
- collect calls=2 accepted=2 failed=0 rejected=0 records=0 kw=0 signals=0 rejection_cats={} multi_error=0
- records types={} untyped=0 alias_only=0 missing_source=0 hash_present=0 hash_bad_format=0 fingerprints=0
- datasets finished=0 failed=0 fallback=0 untyped_items=0 placeholder_hashes=0 arith_bad=[]
- crawls calls=3 decisions=3 fetched=0 clamped=0 refused=0 reasons={'robots': 3} screenshots_failed=0
- browsers=18 robots_refusals=15 | terminals=62 permission=0 curl=16 curl_fail=13 net_fail=26 reddit_fetch=13
- loops=0 budget_hits=0 max_identical=5 max_in_window=2 repeated_ge5=1 screenshots rows=3 sandbox_exists=True network_mode=none root_files=''
- report #22854 len=6656 sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': False} records_lead='' placeholder=0 untyped_mentions=0
- sandbox screenshots: 'screenshot-1797740035.png\nscreenshot-1797740046.png\nscreenshot-1797740556.png'

## antibot-cloudflare (flow 171)

- status=waiting flow_minutes=37.4 deadline=None deadline_delta=None subtasks=2 max_subtask_started=21.2 max_subtask_created=21.5 max_subtasks_per_task=2
- collect calls=5 accepted=3 failed=2 rejected=2 records=27 kw=20 signals=11 rejection_cats={'evidence_absolute': 2} multi_error=0
- records types={'probe_url': 5, 'barrier': 3, 'http_probe': 5, 'barrier_summary': 1, 'browser_load': 4, 'http_request': 2, 'ua_variant_comparison': 2, 'barrier_field': 5} untyped=0 alias_only=0 missing_source=0 hash_present=12 hash_bad_format=0 fingerprints=5
- datasets finished=1 failed=0 fallback=0 untyped_items=0 placeholder_hashes=0 arith_bad=[]
- crawls calls=9 decisions=22 fetched=10 clamped=0 refused=0 reasons={'off-host': 12} screenshots_failed=3
- browsers=9 robots_refusals=0 | terminals=40 permission=1 curl=6 curl_fail=3 net_fail=12 reddit_fetch=0
- loops=0 budget_hits=0 max_identical=2 max_in_window=1 repeated_ge5=0 screenshots rows=0 sandbox_exists=True network_mode=none root_files=''
- report #22968 len=8961 sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': True} records_lead='## Records\n\n本次战役的交付物是**关键词行**：`## Keywords` 中共交付 **12 行**（4 行带权重、8 行权重 `unknown`）。以下结构化记录为支撑该测试的探测行，**不计入关键词交付**。\n\n- 记录总数（total rows）：29\n- 去重后行数（distinct）：27\n- 记录类型：`barrier_field=5`、`http_probe=5`、`probe_url=5`、`browser_load=4`、`barrier=3`' placeholder=0 untyped_mentions=0
- dataset #22993 status=finished items=16 total=16 stats_ok=True types={'http_probe': 5, 'browser_load': 4, 'http_request': 2, 'probe_url': 5} fallback=False notes=['身份归并：以 source_url 加传输方式（crawl 客户端、浏览器 action=html / action=markdown、curl 默认 UA、curl 浏览器 UA、plain crawl client）作为实体身份，把同一页面在多种传输下的探测行合并到同一 URL 下的条目族；共 27 条原始记录整理为 16 个条目。', '内容冲突一：https://www.getfpv.
- REJECTED collect #22709 cats=['evidence_absolute'] lines=1: failed to execute handler: collect_result rejected: evidence "/work/http_probe/evidence.json" is an absolute path; cite a workspace-relative path this flow produced (screenshots/... or a file under the flow data directory); fix the named field and resend one payload per page
- REJECTED collect #22813 cats=['evidence_absolute'] lines=1: failed to execute handler: collect_result rejected: evidence "/work/http_probe/evidence.json" is an absolute path; cite a workspace-relative path this flow produced (screenshots/... or a file under the flow data directory); fix the named field and resend one payload per page
- sandbox screenshots: "ls: cannot access '/work/screenshots/flow-171': No such file or directory"

## spa-js-render (flow 172)

- status=waiting flow_minutes=44.0 deadline=None deadline_delta=None subtasks=2 max_subtask_started=17.1 max_subtask_created=17.5 max_subtasks_per_task=2
- collect calls=9 accepted=6 failed=3 rejected=3 records=89 kw=22 signals=14 rejection_cats={'prose_missing': 1, 'content_hash': 2} multi_error=2
- records types={'page_record': 7, 'keyword': 10, 'diff_row': 5, 'product_entry': 8, 'atom_feed_page': 1, 'feed_entry': 8, 'product': 50} untyped=0 alias_only=0 missing_source=0 hash_present=4 hash_bad_format=0 fingerprints=3
- datasets finished=1 failed=3 fallback=0 untyped_items=0 placeholder_hashes=0 arith_bad=[{'id': 23130, 'status': 'failed', 'total': 78, 'items': 80, 'per_type_sum': 78, 'per_source_sum': 78}, {'id': 23138, 'status': 'failed', 'total': 78, 'items': 80, 'per_type_sum': 78, 'per_source_sum': 78}, {'id': 23157, 'status': 'failed', 'total': 80, 'items': 80, 'per_type_sum': 79, 'per_source_sum': 79}]
- crawls calls=3 decisions=5 fetched=3 clamped=0 refused=0 reasons={'duplicate': 2} screenshots_failed=0
- browsers=17 robots_refusals=0 | terminals=15 permission=0 curl=3 curl_fail=3 net_fail=4 reddit_fetch=0
- loops=0 budget_hits=0 max_identical=4 max_in_window=4 repeated_ge5=0 screenshots rows=6 sandbox_exists=True network_mode=none root_files=''
- report #23111 len=10599 sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': True} records_lead='## Records\n\n- **关键词行交付 10 条**（`react.dev` 侧的 10 个抽取关键词，全部在 crawl 与 browser 两侧命中；即操作方「抽取 10 个关键词」这一要求已达成）。\n- 记录总数：**89 行**，去重后 **89 行**（`distinct=89`，无重复行；`untyped=0`）。\n- 来源 URL 数：**4**；来源主机数：**2**（`www.producthunt.com`=71、`react.dev`=18）。\n-' placeholder=0 untyped_mentions=1
- dataset #23130 status=failed items=80 total=78 stats_ok=False types={'keyword': 10, 'page_record': 7, 'diff_row': 5, 'feed_entry': 8, 'product': 50} fallback=False notes=['原始记录共 89 行，其中 product=50、keyword=10、feed_entry=8、product_entry=8、page_record=7、diff_row=5、atom_feed_page=1。', '去除 8 条 product_entry 行：它们与 feed_entry 一一对应（同一 feed 前 8 个位置），只是字段名不同（name 对 product_name
- dataset #23138 status=failed items=80 total=78 stats_ok=False types={'keyword': 10, 'page_record': 7, 'diff_row': 5, 'feed_entry': 8, 'product': 50} fallback=False notes=['原始记录共 89 行，其中 product=50、keyword=10、feed_entry=8、product_entry=8、page_record=7、diff_row=5、atom_feed_page=1。', '去除 8 条 product_entry 行：它们与 feed_entry 一一对应（同一 feed 前 8 个位置），只是字段名不同（name 对 product_name
- dataset #23157 status=failed items=80 total=80 stats_ok=False types={'keyword': 10, 'page_record': 7, 'diff_row': 5, 'feed_entry': 8, 'product': 50} fallback=False notes=['原始记录共 89 行，其中 product=50、keyword=10、feed_entry=8、product_entry=8、page_record=7、diff_row=5、atom_feed_page=1。', '去除 8 条 product_entry 行：它们与 feed_entry 一一对应（同一 feed 前 8 个位置），只是字段名不同（name 对 product_name
- dataset #23186 status=finished items=77 total=77 stats_ok=True types={'keyword': 10, 'atom_feed_page': 1, 'product': 50, 'product_entry': 8, 'feed_entry': 8} fallback=False notes=['按规则 6 剔除 7 条 page_record 元数据行：react.dev 的 crawl/markdown/html 三次抓取页面记录（仅含 page_bytes、visible_text_length、link_count 等页面级字段）与 producthunt.com 首页、/leaderboard/daily 的 4 条挑战页记录（title 均为 Just a moment..
- REJECTED collect #22950 cats=['prose_missing'] lines=3: failed to execute handler: collect_result rejected: result is required: state what was collected in English
message is required: summarise the collection in the campaign language
summary is required: state what the batch establishes and what remains unknown; fix the named field and resend one payload per page
- REJECTED collect #22975 cats=['content_hash'] lines=3: failed to execute handler: collect_result rejected: records[1] content_hash is "no hash in browser mode": a content_hash must be the page's sha256 as sha256:<64 lowercase hex> (matches ^sha256:[0-9a-f]{64}$); any entity or record identity value belongs in the separate optional record_fingerprint field (a free string)
records[2] content_hash is "no 
- REJECTED collect #23035 cats=['content_hash'] lines=1: failed to execute handler: collect_result rejected: records[0] content_hash is "no hash in browser mode": a content_hash must be the page's sha256 as sha256:<64 lowercase hex> (matches ^sha256:[0-9a-f]{64}$); any entity or record identity value belongs in the separate optional record_fingerprint field (a free string); fix the named field and resend
- sandbox screenshots: 'screenshot-1797742584.png\nscreenshot-1797742592.png\nscreenshot-1797743398.png\nscreenshot-1797743408.png\nscreenshot-1797743555.png\nscreenshot-1797743818.png'

