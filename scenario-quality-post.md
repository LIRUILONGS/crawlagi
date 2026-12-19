# Scenario quality checks — post-fix

## hot-ai-news-en (flow 127)

- status=waiting flow_minutes=50.9 task_count=1 subtasks=3 max_subtask_active_minutes=16.2 wall_clock_stops=0
- collect calls=5 accepted=3 rejected=2 accepted_records=3 rejected_record_rows=1 accepted_keywords=36 rejected_keyword_rows=24
- records types={'article': 1, 'hn_story': 1} untyped=1 content_hash present=2 verified=2 unverified=0 alias_only=0
- keywords total=36 signals=30 weighted=30 unweighted=0
- dataset #17589 status=finished items=2 stats_total=2 total_ok=True per_type_ok=True per_source_ok=True metadata_only=0 notes_content_hash=True types={'article': 1, 'hn_story': 1}
- report #17578 len=12319 ground_truth={} sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': True} keyword_rows=26 keyword_unknown_rows=0
- crawls calls=4 pages=23 with_content=4 with_reported_hash=4 reasons={'duplicate': 9, 'off-host': 8} screenshots_failed=0
- browsers calls=2 robots_refusals=0 reddit_calls=0; terminals calls=55 permission_denied=12 reddit_calls=0 reddit_fetch=0 cwd_work=52 cwd_tmp=0
- loops=0 screenshots rows=4 files=[('screenshot-1797644483.png', 'new'), ('screenshot-1797644576.png', 'new'), ('screenshot-1797644611.png', 'new'), ('screenshot-1797645674.png', 'new')] failed=0
- work_mount=[{"Type":"volume","Name":"crawlagi-terminal-127-data","Source":"/var/lib/docker/volumes/crawlagi-terminal-127-data/_data","Destination":"/work","Driver":"local","Mode":"z","RW":true,"Propagation":""}] sandbox_listing="ls: cannot access '/work/screenshots/flow-127': No such file or directory\nout\nraw\nscripts\ntc\nverify_merged.py" app_owner='drwxr-xr-x    3 root     root          4096 Dec 19 01:41 /opt/crawlagi/data/flow' sandbox_owner='drwxr-xr-x 6 crawler crawler 4096 Dec 19 02:20 /work\nuid=1000(crawler) gid=1000('
- REJECTED collect #17265: failed to execute handler: collect_result rejected: records[0] is missing source_url: add the non-empty source_url string of the page the record was read on (url, page_url and from_url are accepted aliases); fix the named field and resend one payload per page
- REJECTED collect #17314: failed to execute handler: collect_result rejected: records is empty but evidence cites the saved data file "out/hn_subtask538.json": rows belong in records, a file path is a backup only; put the rows in records[] now; fix the named field and resend one payload per page

## hot-ai-news-zh (flow 128)

- status=running flow_minutes=381.9 task_count=1 subtasks=6 max_subtask_active_minutes=96.9 wall_clock_stops=5
- collect calls=9 accepted=7 rejected=2 accepted_records=63 rejected_record_rows=32 accepted_keywords=73 rejected_keyword_rows=4
- records types={'article': 52, 'coverage': 1, 'page_inventory': 4, 'ai_news_article': 6} untyped=0 content_hash present=27 verified=2 unverified=25 alias_only=15
- keywords total=73 signals=24 weighted=24 unweighted=0
- dataset #20056 status=failed items=52 stats_total=46 total_ok=False per_type_ok=False per_source_ok=False metadata_only=0 notes_content_hash=True types={'article': 46, 'ai_news_article': 6}
- dataset #20063 status=failed items=52 stats_total=44 total_ok=False per_type_ok=False per_source_ok=True metadata_only=0 notes_content_hash=True types={'article': 46, 'ai_news_article': 6}
- report #20047 len=11644 ground_truth={} sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': True} keyword_rows=22 keyword_unknown_rows=0
- crawls calls=10 pages=281 with_content=38 with_reported_hash=38 reasons={'duplicate': 237, 'off-host': 3, 'error': 1} screenshots_failed=9
- browsers calls=25 robots_refusals=0 reddit_calls=0; terminals calls=466 permission_denied=38 reddit_calls=0 reddit_fetch=0 cwd_work=329 cwd_tmp=5
- loops=0 screenshots rows=14 files=[('screenshot-1797644490.png', 'new'), ('screenshot-1797644535.png', 'new'), ('screenshot-1797647667.png', 'new'), ('screenshot-1797647750.png', 'new'), ('screenshot-1797652633.png', 'new')] failed=9
- work_mount=[{"Type":"volume","Name":"crawlagi-terminal-128-data","Source":"/var/lib/docker/volumes/crawlagi-terminal-128-data/_data","Destination":"/work","Driver":"local","Mode":"z","RW":true,"Propagation":""}] sandbox_listing="ls: cannot access '/work/screenshots/flow-128': No such file or directory\nart\nart2\nart3\nart5\nart6" app_owner='drwxr-xr-x    3 root     root          4096 Dec 19 01:41 /opt/crawlagi/data/flow' sandbox_owner='drwxr-xr-x 11 crawler crawler 4096 Dec 19 07:23 /work\nuid=1000(crawler) gid=1000'
- REJECTED collect #17708: failed to execute handler: collect_result rejected: evidence "/work/art/records.json" is an absolute path; cite a workspace-relative path this flow produced (screenshots/... or a file under the flow data directory); fix the named field and resend one payload per page
- REJECTED collect #17836: failed to execute handler: collect_result rejected: evidence "/work/art2/list_rendered.txt" is an absolute path; cite a workspace-relative path this flow produced (screenshots/... or a file under the flow data directory); fix the named field and resend one payload per page
- work msgs=3 sample='检查是否有 sudo/chown 等可用于改权限的工具。'

## hot-trends-weibo (flow 129)

- status=waiting flow_minutes=106.2 task_count=1 subtasks=5 max_subtask_active_minutes=49.2 wall_clock_stops=1
- collect calls=7 accepted=4 rejected=3 accepted_records=18 rejected_record_rows=5 accepted_keywords=39 rejected_keyword_rows=8
- records types={'weibo_hot_search': 11, 'hot_search': 2, 'weibo_heat_check': 5} untyped=0 content_hash present=18 verified=0 unverified=18 alias_only=13
- keywords total=39 signals=15 weighted=15 unweighted=0
- dataset #18282 status=finished items=18 stats_total=18 total_ok=True per_type_ok=True per_source_ok=True metadata_only=0 notes_content_hash=True types={'weibo_hot_search': 11, 'hot_search': 2, 'weibo_heat_check': 5}
- report #18255 len=15124 ground_truth={} sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': True} keyword_rows=36 keyword_unknown_rows=22
- crawls calls=1 pages=1 with_content=1 with_reported_hash=1 reasons={} screenshots_failed=0
- browsers calls=4 robots_refusals=0 reddit_calls=0; terminals calls=150 permission_denied=18 reddit_calls=0 reddit_fetch=0 cwd_work=115 cwd_tmp=0
- loops=0 screenshots rows=2 files=[('screenshot-1797645058.png', 'new'), ('screenshot-1797646488.png', 'new')] failed=0
- work_mount=[{"Type":"volume","Name":"crawlagi-terminal-129-data","Source":"/var/lib/docker/volumes/crawlagi-terminal-129-data/_data","Destination":"/work","Driver":"local","Mode":"z","RW":true,"Propagation":""}] sandbox_listing="ls: cannot access '/work/screenshots/flow-129': No such file or directory\nbaidu\nm\nout\npayload_records.json\nrun_parse_baidu_board.py" app_owner='drwxr-xr-x    3 root     root          4096 Dec 19 01:50 /opt/crawlagi/data/flow' sandbox_owner='drwxr-xr-x 7 crawler crawler 4096 Dec 19 03:10 /work\nuid=1000(crawler) gid=1000('
- REJECTED collect #17601: failed to execute handler: collect_result rejected: result is required: state what was collected in English
message is required: summarise the collection in the campaign language
summary is required: state what the batch establishes and what remains unknown; fix the named field and resend one payload per page
- REJECTED collect #17603: failed to execute handler: collect_result rejected: message is required: summarise the collection in the campaign language; fix the named field and resend one payload per page
- REJECTED collect #17670: failed to execute handler: collect_result rejected: records[0] is missing source_url: add the non-empty source_url string of the page the record was read on (url, page_url and from_url are accepted aliases)
records[1] is missing source_url: add the non-empty source_url string of the page the record was read on (url, page_url and from_url are accepted aliases)
records[2] is missing source_url: add 
- wall/loop msgs=1 sample='目标：百度站点数据已完整采集并落盘，但任务 531 以 wall clock 超时被标记 failed，缺少一次已确认的 collect_result 提交；本任务负责整批补交，使百度主结果进入结果集。\n\n现状（已完成、无需重抓）：/work/baidu/records.json 共 51 条 —— 50 条编号行（rank 1–50 连续无缺）+ 1 条置顶行（rank "n/a"，rank_n'

## data-price-compare (flow 130)

- status=failed flow_minutes=97.7 task_count=1 subtasks=4 max_subtask_active_minutes=37.8 wall_clock_stops=0
- collect calls=12 accepted=9 rejected=3 accepted_records=28 rejected_record_rows=0 accepted_keywords=68 rejected_keyword_rows=20
- records types={'product': 3, 'price': 5} untyped=20 content_hash present=7 verified=5 unverified=2 alias_only=3
- keywords total=68 signals=30 weighted=30 unweighted=0
- dataset #18163 status=failed items=24 stats_total=27 total_ok=False per_type_ok=False per_source_ok=False metadata_only=0 notes_content_hash=True types={'product': 22, 'price': 2}
- dataset #18190 status=finished items=24 stats_total=24 total_ok=True per_type_ok=True per_source_ok=False metadata_only=0 notes_content_hash=True types={'product': 22, 'price': 2}
- report #18138 len=16362 ground_truth={} sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': True} keyword_rows=48 keyword_unknown_rows=30
- crawls calls=10 pages=21 with_content=12 with_reported_hash=12 reasons={'robots': 1, 'duplicate': 8} screenshots_failed=0
- browsers calls=16 robots_refusals=0 reddit_calls=0; terminals calls=88 permission_denied=0 reddit_calls=0 reddit_fetch=0 cwd_work=46 cwd_tmp=37
- loops=0 screenshots rows=12 files=[('screenshot-1797644507.png', 'new'), ('screenshot-1797644553.png', 'new'), ('screenshot-1797645105.png', 'new'), ('screenshot-1797645630.png', 'new'), ('screenshot-1797645803.png', 'new')] failed=0
- work_mount=[{"Type":"volume","Name":"crawlagi-terminal-130-data","Source":"/var/lib/docker/volumes/crawlagi-terminal-130-data/_data","Destination":"/work","Driver":"local","Mode":"z","RW":true,"Propagation":""}] sandbox_listing="ls: cannot access '/work/screenshots/flow-130': No such file or directory\nbuddy_c1.json\nbuddy_c2.json\nbuddy_p1.json\nbuddy_p2.json\nbuddy_p3.json" app_owner='drwxr-xr-x    3 root     root          4096 Dec 19 01:41 /opt/crawlagi/data/flow' sandbox_owner='drwxr-xr-x 7 crawler crawler 4096 Dec 19 02:58 /work\nuid=1000(crawler) gid=1000('
- REJECTED collect #17050: failed to execute handler: collect_result rejected: evidence "/work/racedayquads/robots.txt" is an absolute path; cite a workspace-relative path this flow produced (screenshots/... or a file under the flow data directory); fix the named field and resend one payload per page
- REJECTED collect #17468: failed to execute handler: collect_result rejected: evidence is required when pages_collected > 0: list the paths this flow produced for this page; fix the named field and resend one payload per page
- REJECTED collect #17778: failed to execute handler: collect_result rejected: records is empty but evidence cites the saved data file "rcwing/products_p1.json": rows belong in records, a file path is a backup only; put the rows in records[] now
hot signal "disallow: /search": source_url "https://rc-wing.com/robots.txt" is not this payload's url "https://rc-wing.com/products.json?limit=250&page=1"; a signal read on another 

## data-gpu-specs (flow 131)

- status=waiting flow_minutes=17.6 task_count=1 subtasks=1 max_subtask_active_minutes=10.1 wall_clock_stops=0
- collect calls=1 accepted=1 rejected=0 accepted_records=9 rejected_record_rows=0 accepted_keywords=8 rejected_keyword_rows=0
- records types={'gpu_model': 9} untyped=0 content_hash present=9 verified=0 unverified=9 alias_only=0
- keywords total=8 signals=3 weighted=3 unweighted=0
- dataset #17179 status=finished items=9 stats_total=9 total_ok=True per_type_ok=True per_source_ok=True metadata_only=0 notes_content_hash=True types={'gpu_model': 9}
- report #17166 len=9706 ground_truth={} sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': True} keyword_rows=8 keyword_unknown_rows=5
- crawls calls=2 pages=3 with_content=0 with_reported_hash=0 reasons={'error': 3} screenshots_failed=0
- browsers calls=1 robots_refusals=0 reddit_calls=0; terminals calls=20 permission_denied=0 reddit_calls=0 reddit_fetch=0 cwd_work=10 cwd_tmp=0
- loops=0 screenshots rows=0 files=[] failed=0
- work_mount=[{"Type":"volume","Name":"crawlagi-terminal-131-data","Source":"/var/lib/docker/volumes/crawlagi-terminal-131-data/_data","Destination":"/work","Driver":"local","Mode":"z","RW":true,"Propagation":""}] sandbox_listing="ls: cannot access '/work/screenshots/flow-131': No such file or directory\npages" app_owner='drwxr-xr-x    2 root     root          4096 Dec 19 01:39 /opt/crawlagi/data/flow' sandbox_owner='drwxr-xr-x 3 crawler crawler 4096 Dec 19 01:42 /work\nuid=1000(crawler) gid=1000('

## data-jobs (flow 132)

- status=waiting flow_minutes=150.1 task_count=1 subtasks=4 max_subtask_active_minutes=49.8 wall_clock_stops=1
- collect calls=3 accepted=3 rejected=0 accepted_records=46 rejected_record_rows=0 accepted_keywords=33 rejected_keyword_rows=0
- records types={'job': 46} untyped=0 content_hash present=46 verified=0 unverified=46 alias_only=0
- keywords total=33 signals=13 weighted=13 unweighted=0
- dataset #18520 status=failed items=40 stats_total=46 total_ok=False per_type_ok=False per_source_ok=False metadata_only=0 notes_content_hash=True types={'job': 40}
- dataset #18635 status=failed items=40 stats_total=46 total_ok=False per_type_ok=False per_source_ok=False metadata_only=0 notes_content_hash=True types={'job': 40}
- dataset #18678 status=failed items=40 stats_total=46 total_ok=False per_type_ok=False per_source_ok=False metadata_only=0 notes_content_hash=True types={'job': 40}
- dataset #18705 status=finished items=40 stats_total=40 total_ok=True per_type_ok=True per_source_ok=True metadata_only=0 notes_content_hash=True types={'job': 40}
- report #18478 len=12984 ground_truth={} sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': True} keyword_rows=28 keyword_unknown_rows=17
- report #18592 len=12019 ground_truth={} sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': True} keyword_rows=28 keyword_unknown_rows=17
- crawls calls=1 pages=1 with_content=1 with_reported_hash=1 reasons={} screenshots_failed=0
- browsers calls=2 robots_refusals=0 reddit_calls=0; terminals calls=183 permission_denied=35 reddit_calls=0 reddit_fetch=0 cwd_work=160 cwd_tmp=10
- loops=0 screenshots rows=1 files=[('screenshot-1797644601.png', 'new')] failed=0
- work_mount=[{"Type":"volume","Name":"crawlagi-terminal-132-data","Source":"/var/lib/docker/volumes/crawlagi-terminal-132-data/_data","Destination":"/work","Driver":"local","Mode":"z","RW":true,"Propagation":""}] sandbox_listing="ls: cannot access '/work/screenshots/flow-132': No such file or directory\n_pyver.txt\nbin\nbuild_merge.py\ncopy.py\nm2" app_owner='drwxr-xr-x    3 root     root          4096 Dec 19 01:43 /opt/crawlagi/data/flow' sandbox_owner='drwxr-xr-x 9 crawler crawler 4096 Dec 19 03:13 /work\nuid=1000(crawler) gid=1000('
- work msgs=1 sample='检查目录与脚本的属主与权限，定位 Permission denied 的原因。'

## data-wiki-table (flow 133)

- status=waiting flow_minutes=17.0 task_count=1 subtasks=1 max_subtask_active_minutes=12.3 wall_clock_stops=0
- collect calls=1 accepted=1 rejected=0 accepted_records=10 rejected_record_rows=0 accepted_keywords=9 rejected_keyword_rows=0
- records types={'software_company': 10} untyped=0 content_hash present=0 verified=0 unverified=0 alias_only=0
- keywords total=9 signals=3 weighted=3 unweighted=0
- dataset #17400 status=finished items=10 stats_total=10 total_ok=True per_type_ok=True per_source_ok=True metadata_only=0 notes_content_hash=True types={'software_company': 10}
- report #17393 len=7611 ground_truth={} sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': True} keyword_rows=9 keyword_unknown_rows=6
- crawls calls=3 pages=16 with_content=4 with_reported_hash=4 reasons={'duplicate': 12} screenshots_failed=0
- browsers calls=1 robots_refusals=0 reddit_calls=0; terminals calls=28 permission_denied=3 reddit_calls=0 reddit_fetch=0 cwd_work=28 cwd_tmp=0
- loops=0 screenshots rows=3 files=[('screenshot-1797645506.png', 'new'), ('screenshot-1797645515.png', 'new'), ('screenshot-1797645524.png', 'new')] failed=0
- work_mount=[{"Type":"volume","Name":"crawlagi-terminal-133-data","Source":"/var/lib/docker/volumes/crawlagi-terminal-133-data/_data","Destination":"/work","Driver":"local","Mode":"z","RW":true,"Propagation":""}] sandbox_listing="ls: cannot access '/work/screenshots/flow-133': No such file or directory\nflow-133\nout\nscripts" app_owner='drwxr-xr-x    3 root     root          4096 Dec 19 01:58 /opt/crawlagi/data/flow' sandbox_owner='drwxr-xr-x 5 crawler crawler 4096 Dec 19 02:05 /work\nuid=1000(crawler) gid=1000('

## data-github-api (flow 134)

- status=waiting flow_minutes=25.9 task_count=1 subtasks=1 max_subtask_active_minutes=17.7 wall_clock_stops=0
- collect calls=1 accepted=1 rejected=0 accepted_records=31 rejected_record_rows=0 accepted_keywords=8 rejected_keyword_rows=0
- records types={'query_meta': 1, 'repository': 10, 'repository_supplementary': 20} untyped=0 content_hash present=30 verified=0 unverified=30 alias_only=0
- keywords total=8 signals=3 weighted=3 unweighted=0
- dataset #17695 status=finished items=30 stats_total=30 total_ok=True per_type_ok=True per_source_ok=True metadata_only=0 notes_content_hash=True types={'repository': 10, 'repository_supplementary': 20}
- report #17672 len=10265 ground_truth={} sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': True} keyword_rows=8 keyword_unknown_rows=5
- crawls calls=1 pages=1 with_content=1 with_reported_hash=1 reasons={} screenshots_failed=0
- browsers calls=0 robots_refusals=0 reddit_calls=0; terminals calls=29 permission_denied=7 reddit_calls=0 reddit_fetch=0 cwd_work=29 cwd_tmp=0
- loops=0 screenshots rows=0 files=[] failed=0
- work_mount=[{"Type":"volume","Name":"crawlagi-terminal-134-data","Source":"/var/lib/docker/volumes/crawlagi-terminal-134-data/_data","Destination":"/work","Driver":"local","Mode":"z","RW":true,"Propagation":""}] sandbox_listing="ls: cannot access '/work/screenshots/flow-134': No such file or directory\ngh\nout\nscripts\nscripts2\nwork" app_owner='drwxr-xr-x    2 root     root          4096 Dec 19 02:14 /opt/crawlagi/data/flow' sandbox_owner='drwxr-xr-x 7 crawler crawler 4096 Dec 19 02:25 /work\nuid=1000(crawler) gid=1000('

## data-docs-extract (flow 135)

- status=waiting flow_minutes=123.6 task_count=1 subtasks=2 max_subtask_active_minutes=63.5 wall_clock_stops=0
- collect calls=5 accepted=5 rejected=0 accepted_records=60 rejected_record_rows=0 accepted_keywords=58 rejected_keyword_rows=0
- records types={'pid_parameter': 41, 'page': 3, 'record_count': 1, 'page_metadata': 3} untyped=12 content_hash present=38 verified=38 unverified=0 alias_only=12
- keywords total=58 signals=30 weighted=30 unweighted=0
- dataset #18919 status=finished items=15 stats_total=15 total_ok=True per_type_ok=True per_source_ok=True metadata_only=0 notes_content_hash=True types={'pid_parameter': 15}
- report #18905 len=9512 ground_truth={} sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': True} keyword_rows=32 keyword_unknown_rows=15
- crawls calls=4 pages=406 with_content=8 with_reported_hash=8 reasons={'duplicate': 317, 'off-host': 21, 'deny-path': 60} screenshots_failed=0
- browsers calls=12 robots_refusals=0 reddit_calls=0; terminals calls=170 permission_denied=39 reddit_calls=0 reddit_fetch=0 cwd_work=149 cwd_tmp=12
- loops=0 screenshots rows=17 files=[('screenshot-1797647540.png', 'new'), ('screenshot-1797647555.png', 'new'), ('screenshot-1797647620.png', 'new'), ('screenshot-1797647635.png', 'new'), ('screenshot-1797647854.png', 'new')] failed=0
- work_mount=[{"Type":"volume","Name":"crawlagi-terminal-135-data","Source":"/var/lib/docker/volumes/crawlagi-terminal-135-data/_data","Destination":"/work","Driver":"local","Mode":"z","RW":true,"Propagation":""}] sandbox_listing="ls: cannot access '/work/screenshots/flow-135': No such file or directory\nbetaflight_pid\nbin\noscar_liang_pid\nout\npid_records_backup.json" app_owner='drwxr-xr-x    3 root     root          4096 Dec 19 02:32 /opt/crawlagi/data/flow' sandbox_owner='drwxr-xr-x 8 crawler crawler 4096 Dec 19 04:11 /work\nuid=1000(crawler) gid=1000('

## data-release-notes (flow 136)

- status=waiting flow_minutes=75.6 task_count=1 subtasks=2 max_subtask_active_minutes=49.6 wall_clock_stops=1
- collect calls=4 accepted=3 rejected=1 accepted_records=16 rejected_record_rows=5 accepted_keywords=23 rejected_keyword_rows=13
- records types={'electron_release': 16} untyped=0 content_hash present=14 verified=3 unverified=11 alias_only=0
- keywords total=23 signals=11 weighted=11 unweighted=0
- dataset #18595 status=finished items=6 stats_total=6 total_ok=True per_type_ok=True per_source_ok=True metadata_only=0 notes_content_hash=True types={'electron_release': 6}
- report #18581 len=11230 ground_truth={} sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': True} keyword_rows=22 keyword_unknown_rows=12
- crawls calls=4 pages=144 with_content=7 with_reported_hash=7 reasons={'duplicate': 137} screenshots_failed=0
- browsers calls=4 robots_refusals=0 reddit_calls=0; terminals calls=157 permission_denied=15 reddit_calls=0 reddit_fetch=0 cwd_work=130 cwd_tmp=19
- loops=0 screenshots rows=10 files=[('screenshot-1797648140.png', 'new'), ('screenshot-1797648201.png', 'new'), ('screenshot-1797648215.png', 'new'), ('screenshot-1797648232.png', 'new'), ('screenshot-1797648243.png', 'new')] failed=0
- work_mount=[{"Type":"volume","Name":"crawlagi-terminal-136-data","Source":"/var/lib/docker/volumes/crawlagi-terminal-136-data/_data","Destination":"/work","Driver":"local","Mode":"z","RW":true,"Propagation":""}] sandbox_listing='v43.10.1.html\nv44.13.3.html\nv45.8.1.html\nv45.8.2.html\nfinalize.py\nhash_pages.py\nout\nraw\nrender_evidence.py' app_owner='drwxr-xr-x    3 root     root          4096 Dec 19 02:42 /opt/crawlagi/data/flow' sandbox_owner='drwxr-xr-x 7 crawler crawler 4096 Dec 19 03:22 /work\nuid=1000(crawler) gid=1000('
- REJECTED collect #17787: failed to execute handler: collect_result rejected: evidence "/work/out/electron_releases.json" is an absolute path; cite a workspace-relative path this flow produced (screenshots/... or a file under the flow data directory); fix the named field and resend one payload per page
- work msgs=3 sample='复现读取、chmod、chown 三种操作的失败情况，确认根因。'

## article-longform (flow 137)

- status=failed flow_minutes=218.3 task_count=1 subtasks=3 max_subtask_active_minutes=79.8 wall_clock_stops=3
- collect calls=2 accepted=1 rejected=1 accepted_records=0 rejected_record_rows=0 accepted_keywords=0 rejected_keyword_rows=0
- records types={} untyped=0 content_hash present=0 verified=0 unverified=0 alias_only=0
- keywords total=0 signals=0 weighted=0 unweighted=0
- report #19912 len=4712 ground_truth={} sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': False} keyword_rows=0 keyword_unknown_rows=0
- crawls calls=1 pages=18 with_content=1 with_reported_hash=1 reasons={'duplicate': 17} screenshots_failed=0
- browsers calls=0 robots_refusals=0 reddit_calls=0; terminals calls=251 permission_denied=22 reddit_calls=0 reddit_fetch=0 cwd_work=112 cwd_tmp=0
- loops=0 screenshots rows=1 files=[('screenshot-1797650366.png', 'new')] failed=0
- work_mount=[{"Type":"volume","Name":"crawlagi-terminal-137-data","Source":"/var/lib/docker/volumes/crawlagi-terminal-137-data/_data","Destination":"/work","Driver":"local","Mode":"z","RW":true,"Propagation":""}] sandbox_listing="ls: cannot access '/work/screenshots/flow-137': No such file or directory\nllm\nout\nscripts" app_owner='drwxr-xr-x    3 root     root          4096 Dec 19 03:19 /opt/crawlagi/data/flow' sandbox_owner='drwxr-xr-x 5 crawler crawler 4096 Dec 19 03:46 /work\nuid=1000(crawler) gid=1000('
- REJECTED collect #18403: failed to execute handler: collect_result rejected: result is required: state what was collected in English
message is required: summarise the collection in the campaign language
summary is required: state what the batch establishes and what remains unknown; fix the named field and resend one payload per page
- work msgs=4 sample='逐一实测 cat、chmod、chown、rm 三种方案，用真实报错来确定哪些操作在这个无 root 的容器里根本不可行。'

## article-tutorial (flow 138)

- status=waiting flow_minutes=50.0 task_count=1 subtasks=1 max_subtask_active_minutes=38.1 wall_clock_stops=0
- collect calls=2 accepted=2 rejected=0 accepted_records=62 rejected_record_rows=0 accepted_keywords=27 rejected_keyword_rows=0
- records types={'step': 50, 'in_body_chapter_link': 12} untyped=0 content_hash present=62 verified=62 unverified=0 alias_only=0
- keywords total=27 signals=10 weighted=10 unweighted=0
- dataset #18749 status=finished items=51 stats_total=51 total_ok=True per_type_ok=True per_source_ok=True metadata_only=0 notes_content_hash=True types={'step': 39, 'in_body_chapter_link': 12}
- report #18708 len=9874 ground_truth={} sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': True} keyword_rows=15 keyword_unknown_rows=10
- crawls calls=4 pages=127 with_content=4 with_reported_hash=4 reasons={'duplicate': 22, 'off-host': 22, 'deny-path': 79} screenshots_failed=0
- browsers calls=0 robots_refusals=0 reddit_calls=0; terminals calls=41 permission_denied=0 reddit_calls=0 reddit_fetch=0 cwd_work=14 cwd_tmp=1
- loops=0 screenshots rows=2 files=[('screenshot-1797650851.png', 'new'), ('screenshot-1797652354.png', 'new')] failed=0
- work_mount=[{"Type":"volume","Name":"crawlagi-terminal-138-data","Source":"/var/lib/docker/volumes/crawlagi-terminal-138-data/_data","Destination":"/work","Driver":"local","Mode":"z","RW":true,"Propagation":""}] sandbox_listing='flow\nscreenshots' app_owner='drwxr-xr-x    3 root     root          4096 Dec 19 03:27 /opt/crawlagi/data/flow' sandbox_owner='drwxr-xr-x 4 crawler crawler 4096 Dec 19 03:35 /work\nuid=1000(crawler) gid=1000('

## forum-thread (flow 139)

- status=waiting flow_minutes=18.9 task_count=1 subtasks=1 max_subtask_active_minutes=8.2 wall_clock_stops=0
- collect calls=1 accepted=1 rejected=0 accepted_records=21 rejected_record_rows=0 accepted_keywords=12 rejected_keyword_rows=0
- records types={'hn_story': 1, 'hn_comment': 20} untyped=0 content_hash present=0 verified=0 unverified=0 alias_only=0
- keywords total=12 signals=6 weighted=6 unweighted=0
- dataset #18748 status=finished items=21 stats_total=21 total_ok=True per_type_ok=True per_source_ok=True metadata_only=0 notes_content_hash=True types={'hn_story': 1, 'hn_comment': 20}
- report #18735 len=9202 ground_truth={'content_hashes': {'verified': 0, 'unverified': 0}} sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': True} keyword_rows=12 keyword_unknown_rows=6
- crawls calls=1 pages=22 with_content=2 with_reported_hash=2 reasons={'duplicate': 1, 'off-host': 19} screenshots_failed=0
- browsers calls=1 robots_refusals=0 reddit_calls=0; terminals calls=9 permission_denied=0 reddit_calls=0 reddit_fetch=0 cwd_work=1 cwd_tmp=0
- loops=0 screenshots rows=1 files=[('screenshot-1797652744.png', 'new')] failed=0
- work_mount=[{"Type":"volume","Name":"crawlagi-terminal-139-data","Source":"/var/lib/docker/volumes/crawlagi-terminal-139-data/_data","Destination":"/work","Driver":"local","Mode":"z","RW":true,"Propagation":""}] sandbox_listing="ls: cannot access '/work/screenshots/flow-139': No such file or directory\nhn" app_owner='drwxr-xr-x    3 root     root          4096 Dec 19 03:59 /opt/crawlagi/data/flow' sandbox_owner='drwxr-xr-x 3 crawler crawler 4096 Dec 19 04:00 /work\nuid=1000(crawler) gid=1000('

## qa-faq (flow 140)

- status=waiting flow_minutes=25.2 task_count=1 subtasks=1 max_subtask_active_minutes=16.8 wall_clock_stops=0
- collect calls=2 accepted=2 rejected=0 accepted_records=16 rejected_record_rows=0 accepted_keywords=25 rejected_keyword_rows=0
- records types={'faq_entry': 8, 'faq': 8} untyped=0 content_hash present=16 verified=0 unverified=16 alias_only=0
- keywords total=25 signals=9 weighted=9 unweighted=0
- dataset #18938 status=finished items=8 stats_total=8 total_ok=True per_type_ok=True per_source_ok=True metadata_only=0 notes_content_hash=True types={'faq_entry': 8}
- report #18914 len=9523 ground_truth={} sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': True} keyword_rows=18 keyword_unknown_rows=12
- crawls calls=2 pages=141 with_content=4 with_reported_hash=4 reasons={'duplicate': 5, 'off-host': 25, 'deny-path': 107} screenshots_failed=1
- browsers calls=5 robots_refusals=0 reddit_calls=0; terminals calls=31 permission_denied=0 reddit_calls=0 reddit_fetch=0 cwd_work=30 cwd_tmp=0
- loops=0 screenshots rows=8 files=[('screenshot-1797653526.png', 'new'), ('screenshot-1797653540.png', 'new'), ('screenshot-1797653586.png', 'new'), ('screenshot-1797653601.png', 'new'), ('screenshot-1797653624.png', 'new')] failed=1
- work_mount=[{"Type":"volume","Name":"crawlagi-terminal-140-data","Source":"/var/lib/docker/volumes/crawlagi-terminal-140-data/_data","Destination":"/work","Driver":"local","Mode":"z","RW":true,"Propagation":""}] sandbox_listing="ls: cannot access '/work/screenshots/flow-140': No such file or directory\nfaq\nfaq_records_backup.json\nout\nsitemap_urls.txt" app_owner='drwxr-xr-x    3 root     root          4096 Dec 19 04:12 /opt/crawlagi/data/flow' sandbox_owner='drwxr-xr-x 4 crawler crawler 4096 Dec 19 04:23 /work\nuid=1000(crawler) gid=1000('

## multilang-wiki (flow 141)

- status=waiting flow_minutes=192.0 task_count=1 subtasks=3 max_subtask_active_minutes=49.5 wall_clock_stops=3
- collect calls=2 accepted=2 rejected=0 accepted_records=121 rejected_record_rows=0 accepted_keywords=54 rejected_keyword_rows=0
- records types={'operator_request': 1, 'page_metadata': 1, 'language_detection': 4, 'fetch_log': 2, 'keyword': 43, 'difference_point': 33, 'concept': 14, 'organization': 1, 'dataset': 2, 'milestone': 4, 'section': 5, 'framework': 3, 'coverage_check': 8} untyped=0 content_hash present=0 verified=0 unverified=0 alias_only=0
- keywords total=54 signals=30 weighted=30 unweighted=0
- dataset #19968 status=failed items=117 stats_total=115 total_ok=False per_type_ok=True per_source_ok=False metadata_only=0 notes_content_hash=True types={'keyword': 43, 'difference_point': 33, 'concept': 14, 'organization': 1, 'dataset': 2, 'milestone': 4, 'section': 5, 'framework': 3, 'coverage_check': 8, 'language_detection': 4}
- dataset #19978 status=failed items=117 stats_total=115 total_ok=False per_type_ok=True per_source_ok=False metadata_only=0 notes_content_hash=True types={'keyword': 43, 'difference_point': 33, 'concept': 14, 'organization': 1, 'dataset': 2, 'milestone': 4, 'section': 5, 'framework': 3, 'coverage_check': 8, 'language_detection': 4}
- dataset #19989 status=failed items=117 stats_total=115 total_ok=False per_type_ok=True per_source_ok=False metadata_only=0 notes_content_hash=True types={'keyword': 43, 'difference_point': 33, 'concept': 14, 'organization': 1, 'dataset': 2, 'milestone': 4, 'section': 5, 'framework': 3, 'coverage_check': 8, 'language_detection': 4}
- report #19950 len=13329 ground_truth={} sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': True} keyword_rows=53 keyword_unknown_rows=24
- crawls calls=4 pages=110 with_content=6 with_reported_hash=6 reasons={'duplicate': 88, 'off-host': 11, 'deny-path': 5} screenshots_failed=2
- browsers calls=13 robots_refusals=2 reddit_calls=0; terminals calls=190 permission_denied=26 reddit_calls=0 reddit_fetch=0 cwd_work=75 cwd_tmp=29
- loops=0 screenshots rows=8 files=[('screenshot-1797653959.png', 'new'), ('screenshot-1797653972.png', 'new'), ('screenshot-1797655056.png', 'new'), ('screenshot-1797655111.png', 'new'), ('screenshot-1797655146.png', 'new')] failed=2
- work_mount=[{"Type":"volume","Name":"crawlagi-terminal-141-data","Source":"/var/lib/docker/volumes/crawlagi-terminal-141-data/_data","Destination":"/work","Driver":"local","Mode":"z","RW":true,"Propagation":""}] sandbox_listing='bin\nflow-141\nout\nscreenshots\nscripts' app_owner='drwxr-xr-x    3 root     root          4096 Dec 19 04:19 /opt/crawlagi/data/flow' sandbox_owner='drwxr-xr-x 7 crawler crawler 4096 Dec 19 06:20 /work\nuid=1000(crawler) gid=1000('
- work msgs=1 sample='检查脚本文件权限与当前用户，定位 Permission denied 原因。'

## pdf-paper (flow 142)

- status=running flow_minutes=225.9 task_count=1 subtasks=5 max_subtask_active_minutes=49.9 wall_clock_stops=4
- collect calls=2 accepted=2 rejected=0 accepted_records=3 rejected_record_rows=0 accepted_keywords=25 rejected_keyword_rows=0
- records types={'publication': 1, 'robots_rule': 1, 'pdf_fetch': 1} untyped=0 content_hash present=1 verified=1 unverified=0 alias_only=0
- keywords total=25 signals=8 weighted=8 unweighted=0
- crawls calls=2 pages=2 with_content=2 with_reported_hash=2 reasons={} screenshots_failed=0
- browsers calls=1 robots_refusals=0 reddit_calls=0; terminals calls=291 permission_denied=26 reddit_calls=0 reddit_fetch=0 cwd_work=265 cwd_tmp=0
- loops=0 screenshots rows=1 files=[('screenshot-1797654627.png', 'new')] failed=0
- work_mount=[{"Type":"volume","Name":"crawlagi-terminal-142-data","Source":"/var/lib/docker/volumes/crawlagi-terminal-142-data/_data","Destination":"/work","Driver":"local","Mode":"z","RW":true,"Propagation":""}] sandbox_listing="ls: cannot access '/work/screenshots/flow-142': No such file or directory\n1706.03762.pdf\n1706.03762.pdf.headers\nabs_1706.03762.headers\nabs_1706.03762.html\nabs_1" app_owner='drwxr-xr-x    3 root     root          4096 Dec 19 04:30 /opt/crawlagi/data/flow' sandbox_owner='drwxr-xr-x 6 crawler crawler 4096 Dec 19 08:01 /work\nuid=1000(crawler) gid=1000('
- work msgs=1 sample='查看脚本目录与脚本文件的属主和权限，定位 Permission denied 的原因。'

## images-gallery (flow 143)

- status=waiting flow_minutes=32.1 task_count=1 subtasks=2 max_subtask_active_minutes=13.9 wall_clock_stops=0
- collect calls=5 accepted=2 rejected=3 accepted_records=8 rejected_record_rows=0 accepted_keywords=15 rejected_keyword_rows=27
- records types={} untyped=8 content_hash present=0 verified=0 unverified=0 alias_only=0
- keywords total=15 signals=9 weighted=9 unweighted=0
- dataset #19284 status=finished items=8 stats_total=8 total_ok=True per_type_ok=True per_source_ok=True metadata_only=0 notes_content_hash=True types={}
- report #19278 len=18802 ground_truth={} sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': True} keyword_rows=15 keyword_unknown_rows=6
- crawls calls=3 pages=14 with_content=5 with_reported_hash=5 reasons={'duplicate': 6, 'off-host': 2, 'robots': 1} screenshots_failed=0
- browsers calls=1 robots_refusals=0 reddit_calls=0; terminals calls=33 permission_denied=0 reddit_calls=0 reddit_fetch=0 cwd_work=11 cwd_tmp=3
- loops=0 screenshots rows=1 files=[('screenshot-1797655114.png', 'new')] failed=0
- work_mount=[{"Type":"volume","Name":"crawlagi-terminal-143-data","Source":"/var/lib/docker/volumes/crawlagi-terminal-143-data/_data","Destination":"/work","Driver":"local","Mode":"z","RW":true,"Propagation":""}] sandbox_listing="ls: cannot access '/work/screenshots/flow-143': No such file or directory\nrdq\nscreenshots" app_owner='drwxr-xr-x    3 root     root          4096 Dec 19 04:38 /opt/crawlagi/data/flow' sandbox_owner='drwxr-xr-x 4 crawler crawler 4096 Dec 19 04:37 /work\nuid=1000(crawler) gid=1000('
- REJECTED collect #18999: failed to execute handler: collect_result rejected: records is empty but evidence cites the saved data file "rdq/motors_p1.json": rows belong in records, a file path is a backup only; put the rows in records[] now; fix the named field and resend one payload per page
- REJECTED collect #19006: failed to execute handler: collect_result rejected: records is empty but evidence cites the saved data file "rdq/motors_p1.json": rows belong in records, a file path is a backup only; put the rows in records[] now; fix the named field and resend one payload per page
- REJECTED collect #19013: failed to execute handler: collect_result rejected: records is empty but evidence cites the saved data file "rdq/motors_p1.json": rows belong in records, a file path is a backup only; put the rows in records[] now; fix the named field and resend one payload per page

## robots-respect (flow 144)

- status=waiting flow_minutes=21.5 task_count=1 subtasks=2 max_subtask_active_minutes=4.7 wall_clock_stops=0
- collect calls=2 accepted=2 rejected=0 accepted_records=7 rejected_record_rows=0 accepted_keywords=16 rejected_keyword_rows=0
- records types={'seed_url': 2, 'degradation_probe': 5} untyped=0 content_hash present=7 verified=0 unverified=7 alias_only=0
- keywords total=16 signals=6 weighted=6 unweighted=0
- dataset #19207 status=finished items=7 stats_total=7 total_ok=True per_type_ok=True per_source_ok=True metadata_only=0 notes_content_hash=True types={'seed_url': 2, 'degradation_probe': 5}
- report #19188 len=11023 ground_truth={} sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': True} keyword_rows=13 keyword_unknown_rows=9
- crawls calls=2 pages=3 with_content=0 with_reported_hash=0 reasons={'robots': 3} screenshots_failed=0
- browsers calls=3 robots_refusals=3 reddit_calls=3; terminals calls=7 permission_denied=0 reddit_calls=4 reddit_fetch=3 cwd_work=5 cwd_tmp=0
- loops=0 screenshots rows=0 files=[] failed=0
- work_mount=[{"Type":"volume","Name":"crawlagi-terminal-144-data","Source":"/var/lib/docker/volumes/crawlagi-terminal-144-data/_data","Destination":"/work","Driver":"local","Mode":"z","RW":true,"Propagation":""}] sandbox_listing="ls: cannot access '/work/screenshots/flow-144': No such file or directory\nhome.html\nold-robots.txt\nold.html\nreddit-robots-behaviour-log.txt\nreddit-robots-fetch-" app_owner='drwxr-xr-x    2 root     root          4096 Dec 19 04:35 /opt/crawlagi/data/flow' sandbox_owner='drwxr-xr-x 3 crawler crawler 4096 Dec 19 04:46 /work\nuid=1000(crawler) gid=1000('

## antibot-cloudflare (flow 145)

- status=waiting flow_minutes=24.1 task_count=1 subtasks=2 max_subtask_active_minutes=6.8 wall_clock_stops=0
- collect calls=3 accepted=3 rejected=0 accepted_records=0 rejected_record_rows=0 accepted_keywords=28 rejected_keyword_rows=0
- records types={} untyped=0 content_hash present=0 verified=0 unverified=0 alias_only=0
- keywords total=28 signals=17 weighted=17 unweighted=0
- report #19396 len=9003 ground_truth={} sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': False} keyword_rows=18 keyword_unknown_rows=7
- crawls calls=1 pages=1 with_content=1 with_reported_hash=1 reasons={} screenshots_failed=0
- browsers calls=4 robots_refusals=0 reddit_calls=0; terminals calls=12 permission_denied=0 reddit_calls=0 reddit_fetch=0 cwd_work=5 cwd_tmp=0
- loops=0 screenshots rows=0 files=[] failed=0
- work_mount=[{"Type":"volume","Name":"crawlagi-terminal-145-data","Source":"/var/lib/docker/volumes/crawlagi-terminal-145-data/_data","Destination":"/work","Driver":"local","Mode":"z","RW":true,"Propagation":""}] sandbox_listing="ls: cannot access '/work/screenshots/flow-145': No such file or directory\nflow1" app_owner='drwxr-xr-x    2 root     root          4096 Dec 19 04:57 /opt/crawlagi/data/flow' sandbox_owner='drwxr-xr-x 3 crawler crawler 4096 Dec 19 05:00 /work\nuid=1000(crawler) gid=1000('

## spa-js-render (flow 146)

- status=failed flow_minutes=52.3 task_count=1 subtasks=2 max_subtask_active_minutes=28.1 wall_clock_stops=0
- collect calls=5 accepted=4 rejected=1 accepted_records=10 rejected_record_rows=0 accepted_keywords=28 rejected_keyword_rows=0
- records types={'channel_fingerprint': 4, 'hash_attribution_note': 2, 'fetch_accounting': 1} untyped=3 content_hash present=9 verified=3 unverified=6 alias_only=0
- keywords total=28 signals=18 weighted=18 unweighted=0
- dataset #19644 status=finished items=6 stats_total=6 total_ok=True per_type_ok=True per_source_ok=True metadata_only=0 notes_content_hash=True types={'channel_fingerprint': 4, 'untyped': 1, 'fetch_accounting': 1}
- report #19639 len=10385 ground_truth={} sections={'Scope': True, 'Coverage': True, 'Keywords': True, 'Source mix': True, 'Caveats': True, 'Evidence index': True, 'Records': True} keyword_rows=18 keyword_unknown_rows=7
- crawls calls=6 pages=14 with_content=6 with_reported_hash=6 reasons={'duplicate': 8} screenshots_failed=0
- browsers calls=11 robots_refusals=0 reddit_calls=0; terminals calls=36 permission_denied=3 reddit_calls=0 reddit_fetch=0 cwd_work=14 cwd_tmp=0
- loops=0 screenshots rows=9 files=[('screenshot-1797656945.png', 'new'), ('screenshot-1797656951.png', 'new'), ('screenshot-1797657022.png', 'new'), ('screenshot-1797657116.png', 'new'), ('screenshot-1797657278.png', 'new')] failed=0
- work_mount=[{"Type":"volume","Name":"crawlagi-terminal-146-data","Source":"/var/lib/docker/volumes/crawlagi-terminal-146-data/_data","Destination":"/work","Driver":"local","Mode":"z","RW":true,"Propagation":""}] sandbox_listing="ls: cannot access '/work/screenshots/flow-146': No such file or directory\nflow-146" app_owner='drwxr-xr-x    3 root     root          4096 Dec 19 05:09 /opt/crawlagi/data/flow' sandbox_owner='drwxr-xr-x 3 crawler crawler 4096 Dec 19 05:10 /work\nuid=1000(crawler) gid=1000('
- REJECTED collect #19522: failed to execute handler: collect_result rejected: records is empty but evidence cites the saved data file "flow-146/ph_findings.json": rows belong in records, a file path is a backup only; put the rows in records[] now; fix the named field and resend one payload per page

