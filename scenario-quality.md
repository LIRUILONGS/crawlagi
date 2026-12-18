# Scenario quality checks

## hot-ai-news-en (flow 93)

- status=waiting records=261 unique=261 keywords=76 signals=20 evidence=19 reports=1 datasets=1 screenshots=6
- FLAG: 5 rejected collect_result call(s); rejected args held 118 records / 45 keywords
- FLAG: report_result #14941 mentions truncation
- FLAG: dataset #14971: stats.total=49 vs items=46
- FLAG: dataset #14971: per_source sum != items (46)
- FLAG: dataset #14971: per_type sum != items (46)
- FLAG: dataset #14971: some groups counts != items (46)
- FLAG: dataset #14971: declared fields absent from every item: ['opening_paragraph_url']
- FLAG: dataset #14971: item keys not declared in fields: ['license']
- FLAG: 76/76 keywords have no weight field
- FLAG: dataset items (46) != records (261)

## hot-ai-news-zh (flow 94)

- status=running records=34 unique=34 keywords=29 signals=13 evidence=15 reports=0 datasets=0 screenshots=16
- FLAG: 3 rejected collect_result call(s); rejected args held 28 records / 29 keywords
- FLAG: 1 task(s) not finished: [(66, 'running')]
- FLAG: no report_result
- FLAG: 29/29 keywords have no weight field

## hot-trends-weibo (flow 95)

- status=running records=73 unique=73 keywords=6 signals=5 evidence=6 reports=0 datasets=0 screenshots=1
- FLAG: 2 rejected collect_result call(s); rejected args held 106 records / 12 keywords
- FLAG: 1 task(s) not finished: [(68, 'running')]
- FLAG: last msglog error: crawl 两次种子都返回 error，改用 curl 观察原始状态码与响应体，判断是否被反爬重定向。
- FLAG: no report_result
- FLAG: 6/6 keywords have no weight field

## data-price-compare (flow 114)

- status=waiting records=31 unique=31 keywords=50 signals=20 evidence=28 reports=1 datasets=1 screenshots=59
- FLAG: 2 rejected collect_result call(s); rejected args held 17 records / 20 keywords
- FLAG: report_result #13541 mentions truncation
- FLAG: dataset #13568: stats.total=13 vs items=12
- FLAG: dataset #13568: per_type sum != items (12)
- FLAG: dataset #13568: some groups counts != items (12)
- FLAG: 50/50 keywords have no weight field
- FLAG: dataset items (12) != records (31)

## data-gpu-specs (flow 113)

- status=waiting records=77 unique=77 keywords=54 signals=20 evidence=33 reports=1 datasets=1 screenshots=1
- FLAG: 6 rejected collect_result call(s); rejected args held 88 records / 66 keywords
- FLAG: report_result #12136 mentions truncation
- FLAG: dataset #12145: some groups counts != items (9)
- FLAG: 54/54 keywords have no weight field
- FLAG: dataset items (9) != records (77)

## data-jobs (flow 115)

- status=waiting records=20 unique=20 keywords=25 signals=11 evidence=9 reports=1 datasets=1 screenshots=10
- FLAG: 2 rejected collect_result call(s); rejected args held 14 records / 15 keywords
- FLAG: report_result #14053 mentions truncation
- FLAG: dataset #14069: per_type sum != items (14)
- FLAG: dataset #14069: some groups counts != items (14)
- FLAG: 25/25 keywords have no weight field
- FLAG: dataset items (14) != records (20)

## data-wiki-table (flow 118)

- status=waiting records=11 unique=11 keywords=24 signals=13 evidence=3 reports=1 datasets=1 screenshots=1
- FLAG: 2 rejected collect_result call(s); rejected args held 1 records / 32 keywords
- FLAG: report_result #14210 mentions truncation
- FLAG: dataset #14214: some groups counts != items (11)
- FLAG: last msglog error: 本任务从 https://en.wikipedia.org/wiki/List_of_largest_software_companies 唯一一张排名表（「Forbes Global 2000」章节，51 行，列 `Rank | Organization | Revenue (B$) | Year | Market cap (B$) | Headquarters`）抽取前 10 行，完成 Mic
- FLAG: 24/24 keywords have no weight field

## data-github-api (flow 117)

- status=waiting records=13 unique=13 keywords=12 signals=2 evidence=12 reports=1 datasets=1 screenshots=0
- FLAG: 1 rejected collect_result call(s); rejected args held 2 records / 0 keywords
- FLAG: report_result #13862 mentions truncation
- FLAG: dataset #13872: some groups counts != items (20)
- FLAG: dataset #13872: 20 items from 13 records (invented rows?)
- FLAG: 12/12 keywords have no weight field
- FLAG: dataset items (20) != records (13)

## data-docs-extract (flow 116)

- status=waiting records=22 unique=22 keywords=27 signals=16 evidence=4 reports=1 datasets=1 screenshots=5
- FLAG: report_result #14078 mentions truncation
- FLAG: dataset #14110: stats.total=16 vs items=17
- FLAG: dataset #14110: some groups counts != items (17)
- FLAG: 27/27 keywords have no weight field
- FLAG: dataset items (17) != records (22)

## data-release-notes (flow 121)

- status=running records=13 unique=13 keywords=28 signals=13 evidence=6 reports=0 datasets=0 screenshots=18
- FLAG: 2 rejected collect_result call(s); rejected args held 3 records / 23 keywords
- FLAG: 1 task(s) not finished: [(82, 'running')]
- FLAG: no report_result
- FLAG: 28/28 keywords have no weight field

## article-longform (flow 119)

- status=running records=0 unique=0 keywords=0 signals=0 evidence=0 reports=0 datasets=0 screenshots=5
- FLAG: 2 rejected collect_result call(s); rejected args held 0 records / 0 keywords
- FLAG: 1 task(s) not finished: [(80, 'running')]
- FLAG: no report_result
- FLAG: collect_result(s) with no records
- FLAG: collect_result(s) with no keywords
- FLAG: collect_result(s) with no hot_signals

## article-tutorial (flow 120)

- status=running records=167 unique=167 keywords=68 signals=25 evidence=9 reports=0 datasets=0 screenshots=8
- FLAG: 5 rejected collect_result call(s); rejected args held 104 records / 28 keywords
- FLAG: 1 task(s) not finished: [(81, 'running')]
- FLAG: no report_result
- FLAG: 68/68 keywords have no weight field

## forum-thread (flow 105)

- status=failed records=0 unique=0 keywords=0 signals=0 evidence=0 reports=0 datasets=0 screenshots=0
- FLAG: last msglog error: This flow could not be started: failed to prepare flow resources: failed to launch container 'crawlagi-terminal-105': failed to start container: Error response from daemon: driver failed programming e
- FLAG: no report_result
- FLAG: no collect_result

## qa-faq (flow 122)

- status=running records=18 unique=18 keywords=24 signals=9 evidence=1 reports=0 datasets=0 screenshots=13
- FLAG: 1 rejected collect_result call(s); rejected args held 18 records / 24 keywords
- FLAG: 1 task(s) not finished: [(83, 'running')]
- FLAG: no report_result
- FLAG: 24/24 keywords have no weight field

## multilang-wiki (flow 107)

- status=waiting records=105 unique=105 keywords=59 signals=28 evidence=9 reports=1 datasets=1 screenshots=5
- FLAG: 3 rejected collect_result call(s); rejected args held 100 records / 55 keywords
- FLAG: report_result #12186 mentions truncation
- FLAG: dataset #12220: stats.total=73 vs items=69
- FLAG: dataset #12220: per_source sum != items (69)
- FLAG: dataset #12220: per_type sum != items (69)
- FLAG: dataset #12220: some groups counts != items (69)
- FLAG: dataset #12220: item keys not declared in fields: ['post_id']
- FLAG: dataset #12220: 1 non-URL url-field values
- FLAG: last msglog error: 逐个测试 langdetect、langid、cld3、langcodes、pycld2 是否可导入，并原样捕获所有 ImportError。
- FLAG: 59/59 keywords have no weight field
- FLAG: dataset items (69) != records (105)

## pdf-paper (flow 108)

- status=failed records=0 unique=0 keywords=0 signals=0 evidence=0 reports=0 datasets=0 screenshots=0
- FLAG: last msglog error: This flow could not be started: failed to prepare flow resources: failed to launch container 'crawlagi-terminal-108': failed to start container: Error response from daemon: driver failed programming e
- FLAG: no report_result
- FLAG: no collect_result

## images-gallery (flow 109)

- status=waiting records=24 unique=24 keywords=15 signals=7 evidence=8 reports=1 datasets=2 screenshots=22
- FLAG: 2 rejected collect_result call(s); rejected args held 16 records / 7 keywords
- FLAG: report_result #11526 mentions truncation
- FLAG: dataset #11543: stats.total=None vs items=0
- FLAG: dataset #11544: stats.total=None vs items=0
- FLAG: 15/15 keywords have no weight field
- FLAG: dataset items (0) != records (24)

## robots-respect (flow 110)

- status=waiting records=10 unique=10 keywords=19 signals=11 evidence=14 reports=1 datasets=1 screenshots=4
- FLAG: report_result #10829 mentions truncation
- FLAG: dataset #10852: stats.total=9 vs items=10
- FLAG: dataset #10852: some groups counts != items (10)
- FLAG: dataset #10852: 2 non-URL url-field values
- FLAG: 19/19 keywords have no weight field

## antibot-cloudflare (flow 111)

- status=waiting records=4 unique=4 keywords=19 signals=11 evidence=29 reports=1 datasets=1 screenshots=0
- FLAG: 4 rejected collect_result call(s); rejected args held 5 records / 34 keywords
- FLAG: report_result #11348 mentions truncation
- FLAG: dataset #11363: some groups counts != items (7)
- FLAG: dataset #11363: 7 items from 4 records (invented rows?)
- FLAG: 19/19 keywords have no weight field
- FLAG: dataset items (7) != records (4)

## spa-js-render (flow 112)

- status=waiting records=11 unique=11 keywords=10 signals=10 evidence=12 reports=1 datasets=2 screenshots=6
- FLAG: 5 rejected collect_result call(s); rejected args held 0 records / 14 keywords
- FLAG: report_result #11859 mentions truncation
- FLAG: dataset #11875: stats.total=None vs items=0
- FLAG: dataset #11876: stats.total=None vs items=0
- FLAG: last msglog error: Added the required subtasks array and message to resolve the missing subtasks error.
- FLAG: 10/10 keywords have no weight field
- FLAG: dataset items (0) != records (11)

