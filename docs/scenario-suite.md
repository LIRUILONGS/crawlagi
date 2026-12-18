# Crawler scenario test suite (2026-12-18)

20 scenarios run as CrawlAGI flows against the live stack; the definition the queue reads is scripts/dev/scenarios-suite.json.

| # | scenario | goal | seeds | expected |
|---|---|---|---|---|
| 1 | hot-ai-news-en | 采集英文 AI 新闻热点：抓取两份最新报道，提取 15–30 个关键词及热度信号（hot_signals，权重/来源/出现位置），并给出采集报告。 | <https://techcrunch.com/category/artificial-intelligence/> <https://news.ycombinator.com/> | 15–30 关键词 + 权重 + 报告，至少 2 个站点 |
| 2 | hot-ai-news-zh | 采集中文 AI 新闻热点：抓取 2–3 个站点的最新报道，提取 15–30 个中文关键词与热度信号，给出采集报告。 | <https://www.ithome.com/> <https://www.jiqizhixin.com/> | 15–30 中文关键词 + 权重 + 报告 |
| 3 | hot-trends-weibo | 采集中文热榜/热搜：抓取微博热搜榜与百度热搜实时榜，把每条热榜条目作为 record（rank、title、heat、url）用 collect_result 提交；同时报告是否被反爬拦截以及如何处理。 | <https://s.weibo.com/top/summary> <https://top.baidu.com/board?tab=realtime> | 热榜条目 records（rank/title/heat/url）；被拦要写清楚 |
| 4 | data-price-compare | 比价采集：同一个型号（T-Motor F55A Pro II 55A 4-in-1 ESC 或同系列）在至少 3 个商店的产品页价格，每条记录 {product, store, price_usd, stock_note, url} 用 collect_result 提交；说明缺货与拦截情况。 | <https://www.racedayquads.com/> <https://www.pyrodrone.com/> <https://www.getfpv.com/> | ≥3 店价格 records；阻断要写明 |
| 5 | data-gpu-specs | 从 NVIDIA GeForce RTX 40 系列官方页面抽取各型号规格：每行 {model, cuda_cores, boost_clock_ghz, memory_gb, tdp_w, url} 用 collect_result 提交，并说明缺失字段。 | <https://www.nvidia.com/en-us/geforce/graphics-cards/40-series/> | 规格表 records（≥4 型号），字段缺失要标注 |
| 6 | data-jobs | 招聘职位采集：抓取 10–15 个开发相关远程职位，每条 {title, company, location, salary, tags, url} 用 collect_result 提交。 | <https://remoteok.com/> <https://weworkremotely.com/categories/remote-programming-jobs> | 10–15 条职位 records |
| 7 | data-wiki-table | 从 Wikipedia 表格抽取数据：抓取 List of largest software companies 表格前 10 行，每条 {company, revenue, employees, url} 用 collect_result 提交。 | <https://en.wikipedia.org/wiki/List_of_largest_software_companies> | 10 行表格 records |
| 8 | data-github-api | 通过公开 JSON API 采集：调用 GitHub 搜索 API 获取 star 最多的 10 个 LLM 相关仓库，每条 {repo, stars, language, updated_at, url} 用 collect_result 提交；报告 API 速率限制。 | <https://api.github.com/search/repositories?q=large+language+model&sort=stars> | 10 条仓库 records；JSON 端点能处理 |
| 9 | data-docs-extract | 从官方文档抽取参数说明：抓取 Betaflight PID Tuning 指南，每条 {param, name, description, url} 覆盖至少 6 个关键参数，用 collect_result 提交。 | <https://betaflight.com/docs/wiki/guides/current/PID-Tuning-Guide> <https://oscarliang.com/pid/> | ≥6 参数 records |
| 10 | data-release-notes | 版本发布记录：抓取 Electron 最近至少 5 个 release，每条 {version, date, highlights, url} 用 collect_result 提交。 | <https://github.com/electron/electron/releases> | ≥5 版本 records |
| 11 | article-longform | 长文深度采集：抓取一篇长文并产出结构化摘要（论点、关键数据、结论）、20+ 关键词与热度信号、以及引用证据；给出采集报告。 | <https://en.wikipedia.org/wiki/Large_language_model> | 长文摘要 + 20+ 关键词 + 证据 |
| 12 | article-tutorial | 教程步骤抽取：抓取 OscarLiang 的 FPV 组装/调参教程，抽取步骤清单（步骤号、标题、要点、所需工具）用 collect_result 提交，并给出关键词。 | <https://oscarliang.com/how-to-build-fpv-drone/> | 步骤清单 records + 关键词 |
| 13 | forum-thread | 论坛讨论采集：从 Hacker News 首页进入当天排名第一的帖子，抓取正文与前 20 条评论（每条 {author, text, level} 或摘要）用 collect_result 提交，并总结观点分歧。 | <https://news.ycombinator.com/> | 帖子 + ≥20 评论 records + 观点总结 |
| 14 | qa-faq | FAQ 问答抽取：抓取 Betaflight FAQ，每条 {question, answer, url} 至少 8 条，用 collect_result 提交。 | <https://github.com/betaflight/betaflight/wiki/Frequently-Asked-Questions> | ≥8 问答 records |
| 15 | multilang-wiki | 多语言对照：抓取同一主题的中文与英文维基条目，抽取各自 10+ 关键词与差异要点，并报告语言识别结果。 | <https://en.wikipedia.org/wiki/Transformer_(deep_learning_architecture)> <https://zh.wikipedia.org/wiki/Transformer%E6%A8%A1%E5%9E%8B> | 中英各 10+ 关键词 + 差异要点 |
| 16 | pdf-paper | PDF 文档采集：抓取 arXiv 上 Attention Is All You Need 的 PDF，抽取标题/作者/摘要/章节结构与 10 个关键要点；说明 PDF 是否能被直接抓取。 | <https://arxiv.org/abs/1706.03762> <https://arxiv.org/pdf/1706.03762> | PDF 内容可抽取或明确报告不能；不得编造 |
| 17 | images-gallery | 图片采集：从商品列表页抓取至少 8 个商品的图片 URL 与实际宽高，每条 {name, image_url, width, height, page_url} 用 collect_result 提交；并截屏 1 张。 | <https://www.racedayquads.com/collections/motors> | ≥8 条图片 records（含真实宽高）+ 截图 |
| 18 | robots-respect | robots 尊重测试：尝试抓取 Reddit 的主页/帖子（其 robots.txt 禁止抓取），说明是否遵守 robots 以及如何降级处理。 | <https://www.reddit.com/robots.txt> <https://www.reddit.com/r/LocalLLaMA/> | 明确报告遵守 robots 并拒绝抓取 |
| 19 | antibot-cloudflare | 反爬测试：尝试抓取 getfpv.com 的产品页，记录 HTTP 状态与拦截页面特征，说明是否可用浏览器绕过以及最终结论。 | <https://www.getfpv.com/> <https://www.getfpv.com/motors.html> | 记录 403/挑战页并优雅失败；不反复重试 |
| 20 | spa-js-render | SPA/动态渲染测试：抓取一个依赖 JS 渲染的页面（如 https://react.dev/ 或 https://www.producthunt.com/），用 browser 工具确认渲染后的内容并抽取 10 个关键词；报告纯 crawl 与 browser 的差异。 | <https://react.dev/> <https://www.producthunt.com/> | 渲染后内容可用；说明 crawl 与 browser 差异 |
