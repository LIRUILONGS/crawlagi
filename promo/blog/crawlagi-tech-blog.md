# 让 16 个 AI 替我爬数据：我开源了多 Agent 爬虫 CrawlAGI（架构 + 数据契约 + 踩坑复盘）

> 一句话概括：给它一个目标站点和"要采什么"，16 个 AI 角色自己拆任务、在独立的 Docker 沙箱里抓取、读页面，最后交付**结构化记录 + 关键词热度信号 + 报告 + 可下载的数据集**——每一条都能被检查出处。
>
> 项目地址：https://github.com/LIRUILONGS/crawlagi ｜ 官网：https://liruilongs.github.io/crawlagi/ ｜ MIT 许可，自托管。

## 为什么还要写一个爬虫

做数据采集的人大概都经历过这两段：

- **写传统爬虫**：选择器是写死的，站点一改版就得重写；分页、去重、robots、JS 渲染、反爬，每一项都是体力活。
- **直接让大模型读网页**：总结得很漂亮，但结果不可验证——数字可能是编的，链接可能是幻觉的，同样的目标跑两遍对不上。

CrawlAGI 走第三条路：**把"采集"当成一次有交付物的工程任务**。在它的模型里，一次采集任务（flow）结束后必须交出四样东西：

1. `collect_result.records`：一行一个实体的结构化 JSON，有 schema、有出处；
2. `keywords` 和 `hot_signals`：关键词，以及带 0–1 权重、来源和出现位置的热度信号；
3. 一份报告：抓了什么、跳过什么、为什么、证据在哪里；
4. 一份规约后的数据集：字段定义、去重后的条目、分组统计和备注。

这四样都是可以**对账**的：URL 是不是真的？`content_hash` 是不是那一页的？总行数和"请求的 N 条"对得上吗？报告的覆盖数和记录数一致吗？

项目基于 PentAGI（MIT）二次开发：把原来的"渗透测试"领域层换成了"数据采集"，保留它的多 Agent 运行时、Docker 沙箱和 PostgreSQL 状态机。

![数据页：ECharts 图表、数据集表与下载入口](../../site/assets/screenshots/flow-data.webp)

## 一、总体架构：四层，边界是硬的

| 层 | 负责 | 落在哪 |
|---|---|---|
| L0 模型 | 只做判断，不负责控制流、重试、状态 | `pkg/providers/`（13 家提供商，OpenAI 形状的走 `openaicompat`） |
| L1 Harness | 把一个目标变成一轮轮工具调用：上下文、摘要、超时、重试 | `pkg/providers/performer.go`、`pkg/tools/`、`pkg/cast/`、`pkg/csum/` |
| L2 控制面 | 状态机在 PostgreSQL 里，进程崩了能从库重建 worker | `pkg/controller/`、`pkg/database/`、`migrations/sql/` |
| L3 领域 | 采集的 SOP：谁干什么、结果长什么样、什么时候算完 | `pkg/templates/prompts/*.tmpl`、工具参数 schema `pkg/tools/args.go` |

边界规则很简单，但很关键：**能用 prompt 表达的策略放 L3；必须强制执行的放 L1。** 所以"记录必须带 `source_url`"不是 prompt 里的请求，而是 `collect_result` 的参数校验——return 一个错误，模型必须改。

```
flow（一次采集任务）
  ├─ primary_agent ── 拆任务
  ├─ generator / refiner ── 生成与重排子任务
  ├─ crawler / searcher / coder / installer / memorist ...
  │     ├─ crawl / browser ──▶ 独立 Docker 沙箱（每 flow 一个）+ scraper
  │     ├─ web_search ──▶ 多个搜索引擎
  │     └─ terminal / file ──▶ 沙箱内
  ├─ reporter ── report_result（覆盖 / 证据 / 关键词）
  └─ dataset_curator ── dataset_result（fields / items / groups / stats）
```

### 状态放数据库，崩溃恢复是"子任务级"的

- 启动时把 `running` / `waiting` 的 flow 重新注册；
- 崩溃时处于 `running` 的子任务会被重置为 `created` 重新执行——**恢复粒度是子任务，不是某一次工具调用**。对采集来说，这意味着某一页可能被多抓一次；
- 对话历史从 `msgchains` / `toolcalls` 重建，所以即使执行重新开始，上下文还在。

没有队列（no queue）的理由也很直接：worker 就是 goroutine，状态在库里，创建失败就标 `failed` 并把原因写到消息日志。

### 上下文：压缩，而不是堆窗口

`cast/` 把链解析成 AST，`csum/` 在窗口快满时摘要最老的段落；工具结果先落库，再给模型一个截断的节选 + handle——400KB 的 HTML 不会原样进模型。一个跑了几小时的采集任务能活下来，靠的不是上下文窗口大。

## 二、16 个角色，每个角色一个"退出工具"

| 角色 | 干什么 | 出口工具 |
|---|---|---|
| `primary_agent` | 指挥一次采集，拆分目标 | `done` |
| `generator` | 把目标变成任务和子任务 | `subtask_list` |
| `refiner` | 每个子任务完成后重排剩余计划 | `subtask_patch` |
| `crawler` | 抓取：`crawl` 走站点、`browser` 读单页、提关键词与热度 | `collect_result` |
| `searcher` | 找来源与候选关键词 | `search_result` |
| `coder` | 写并运行解析、清洗、合并脚本 | `code_result` |
| `installer` | 在沙箱里装缺失工具并验证 | `maintenance_result` |
| `memorist` | 回忆前面子任务已经知道的东西 | `memorist_result` |
| `enricher` | 补上下文：站点结构、更新频率、语言 | `enricher_result` |
| `reflector` | 复盘跑偏或失败的子任务，给修正方案 | `done` |
| `adviser` | 卡住时给建议（只给建议，不用工具） | 文本 |
| `reporter` | 写采集报告 | `report_result` |
| `dataset_curator` | 把记录归一成数据集 | `dataset_result` |
| `summarizer` / `tool_call_fixer` | 压缩长链 / 修复畸形工具调用 | 内部 |
| `assistant` | 挂在任务上的交互对话 | 聊天 |

**barrier 工具是唯一的退出方式。** 每个专家角色要结束一轮，只能调用自己的 `*_result` 工具；`executor.go` 会拦下它、按 JSON schema 校验参数，不合格就以"工具调用错误"返回给模型。这是"结构化交付"能成立的地基：不是模型愿意交什么就交什么，而是它只能通过这个口交。

## 三、工具层：给 Agent 的抓取能力，和只做兜底的上限

### crawl：默认安全，上限只是防失控

- 广度优先，按 canonical URL 去重，默认同主机；
- 默认遵守 robots.txt，按主机限速（`delay_ms` 下限 500ms）；
- 内容哈希判重，可截图；
- `allow_paths` / `deny_paths` 用 Go RE2 正则（不支持 lookahead，`^/(?!en-us)` 会直接报错）；
- 每个跳过的 URL 都带 `skipped_reason`：robots、off-host、duplicate、binary、budget……

```go
// backend/pkg/crawl/budget.go
const (
	defaultMaxDepth = 3
	minMaxDepth     = 1
	maxMaxDepth     = 10

	defaultMaxPages = 100
	minMaxPages     = 1
	maxMaxPages     = 1000

	defaultDelayMS = 1000
	minDelayMS     = 500
)
```

这些上限不是"采集配额"，而是**失控保护**：超过上限的请求会被 clamp，并在结果里返回 `clamped: true`。范围、深度、页数仍然由 agent 根据任务决定——判断留给模型，刹车归代码。

### browser、web_search、沙箱

- `browser`：读单个已知 URL，渲染 JS 重页面，返回文本 / 链接 / 截图；同样检查 robots（不可读时警告后放行，并写明原因）；
- `web_search`：一个工具背后是 DuckDuckGo、Google、Tavily、Firecrawl、Traversaal、Perplexity、SearXNG，另加一个浏览器驱动的内置引擎；
- `terminal` / `file`：agent 的 shell 和 `coder` 的脚本，全部在**每个 flow 独占的 Docker 沙箱**里跑（工具箱镜像）；沙箱的出口可以是 `internet`，也可以是 `none`（`DOCKER_SANDBOX_EGRESS`）；
- 沙箱默认以 uid 1000 运行，`/work` 归它所有（这里踩过一个大坑，见下文）。

![角色页（深色）：每个角色都有自己的提示词、模型配置与工具白名单](../../site/assets/screenshots/flow-roles-dark.png)

## 四、数据契约：别信模型说"我抓到了"

`collect_result` 的 `records` 是一组扁平 JSON 对象，服务端做了这些硬校验：

- `record_type` 必填，必须是小写 snake_case（如 `gpu_model`）；
- `source_url` 必填，`url` / `page_url` / `from_url` 可以作为别名自动归一；
- URL 字段必须是绝对 http(s) 地址，或缺省值（`unknown` / `n/a` / `null` / `none`）；
- `content_hash` 必须是 `sha256:<64 位小写 hex>`；
- 每个字段值不超过 4000 字符；单次最多 200 行 / 256 KiB；
- 重复行、只有元数据的行、缺少 `record_type` 的行都会被拒绝。

```go
// backend/pkg/tools/args.go
const (
	maxCollectRecords          = 200
	maxCollectRecordsBytes     = 256 << 10
	maxCollectRecordFieldChars = 4000
)

var (
	recordTypePattern  = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	contentHashPattern = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
)
```

而且**一次报出全部错误**——所有校验错误用 `errors.Join(errs...)` 合并返回。第一轮测试时 101 次 `collect_result` 有 47 次被拒，主要原因是"一次只告诉它一个错，改完再错下一个"，把模型当成了在猜校验规则。

关于 `content_hash` 还有一个真实的教训：第一轮里有一个 flow，模型提交了 8 个"看起来很像"的哈希（`sha256:2f1b6ad4...` 那种有规律的字符串）——**哈希是编的**。所以现在：服务端按抓到的页面字节算出这一任务的 sha256 集合，记录里的 `content_hash` 不在集合里就会被剥离，并在聚合里记成 unverified；要带哈希，就得是那一页真实的哈希。

关键词那边同理：`keywords` 是一组小写词，`hot_signals` 每条有 `term`、`weight`（0–1）、`source`（页面里的位置/证据）、`source_url`。权重必须由位置和新鲜度解释，而不是拍脑袋给一个"热"字。

## 五、报告与数据集：覆盖数是算出来的，不是写出来的

报告页的覆盖表不是 reporter 自由发挥的文本，而是服务端 `AggregateCoverage` 从工具调用记录里**算**出来的：抓取数、跳过数、按 `skipped_reason` 分组，再和已接受的记录、关键词对账。reporter 负责写叙述和证据，**改不了数**。

`dataset_curator` 在报告写完之后运行（每个任务一个），把该任务的 `collect_result.records` 归一成数据集：

```go
type DatasetResult struct {
	Message string
	Summary string
	Fields  []DatasetField   // 字段名、类型、说明
	Items   []map[string]any // 归一后的条目，按身份合并去重
	Groups  []DatasetGroup   // 按字段值分组计数
	Stats   map[string]any   // 算术统计，必须和 items 对得上
	Notes   []string         // 去重、缺失、口径说明
}
```

它的校验也是硬性的：任务有已接受记录时 `items` 不能为空，`stats.total` 必须等于 `len(items)`，元信息行不能混进条目。

界面上的"数据"页把这两层放在一起：上面用 ECharts 画采集量、跳过原因、关键词权重、条目分组；下面是数据集字段和条目表，可以下载 JSON / CSV。

![报告页：覆盖情况、证据与导出](../../site/assets/screenshots/flow-report.webp)

## 六、模型层：13 家提供商 + 多网关故障转移

- 支持 OpenAI、Anthropic、Gemini、Bedrock、Ollama、DeepSeek、GLM、Kimi、Qwen、MiniMax、Mistral、xAI，以及任意 OpenAI 兼容端点；
- `LLM_SERVER_URL` + `LLM_SERVER_KEY` 指向单个网关；`LLM_SERVER_URLS` / `LLM_SERVER_KEYS` / `LLM_SERVER_MODELS` 按优先级列出多个网关：

```bash
LLM_SERVER_URLS=http://gw1:8904/v1,http://gw2:8904/v1
LLM_SERVER_KEYS=key1,key2
LLM_SERVER_MODELS=deepseek-v4-flash,deepseek-v4-flash
```

- 可重试的错误（429、超时）切到下一个网关；认证错误这类"换个网关也一样"的错误立即返回，不做无意义重试；
- 连续失败 3 次后，这个网关会被冷却 60 秒，免得一个挂掉的网关给每次调用都加上一段超时。

```go
// backend/pkg/providers/multigateway/multigateway.go
const (
	defaultCooldown         = 60 * time.Second
	defaultFailureThreshold = 3
)
```

## 七、实测：20 个场景 + 4 个 FPV 采集任务

### 20 个场景，跑了一个通宵

场景集覆盖：中英文热点词、微博热搜/百度热搜、比价、GPU 规格表、招聘、维基表格、GitHub API、官方文档参数、版本发布记录、长文摘要、教程步骤、论坛讨论、FAQ、多语言对照、arXiv PDF、图片画廊、robots 尊重、Cloudflare 反爬、SPA 渲染。第一轮 20 个场景里，**12 个在截止时间前交出了报告**，其余卡在超时和端口冲突上——同时暴露出几类问题，这里挑 5 个最典型的：

1. **被拒绝的 `collect_result` 混进了聚合。** 101 次提交里 47 次被拒，但这 47 次里携带的 620 行记录、404 个关键词也被算进了总数（1514 行 / 949 个）。修法：所有聚合（报告覆盖、关键词、数据集、performer 循环、runner SQL）都只统计 `status = 'finished'` 的调用。
2. **数据集规约员产出空数据集或不一致的数据。** 有的任务 24 条已接受记录却产出了空数据集，有的 `items`、`stats.total`、报告里的数字三处对不上。修法：只喂已接受的记录；`items` 非空、`stats.total == len(items)`；元信息行不能当条目。
3. **哈希是编的**（前面讲过），改为服务端计算 + 核对。
4. **报告数字虚高。** 报告说"采集了 165 条"，实际交付的是 9 个 GPU 型号——把每个字段被当成一行。修法：`record_type` 成为必填的实体类型，报告按类型对账、声明"交付了多少个实体"。
5. **没有预算的长时间运行。** 有一个 flow 为了"两篇文章"跑了 7 小时 10 分，一个子任务在 `__pycache__` 上循环了 147 次工具调用。修法：子任务/flow 级别的墙钟与步数预算、重复调用检测、到期时先总结再收尾。
6. **沙箱里的权限与证据路径。** 沙箱以 uid 1000 运行，但 `/work` 由宿主以 root 创建、权限 0755，agent 写不进去；截图存在了宿主目录，沙箱里却看不到。修法：创建目录时就按容器用户的所有权落盘，截图目录同步到沙箱可读的位置。
7. **robots 只管住了 crawl。** 同一个 flow 里 `crawl` 遵守 robots 拒绝了 Reddit，转头 `browser` 和 `curl` 又去拉了同一批 URL。修法：`browser` 也接入同一个 robots 门；报告必须写明实际使用的抓取通道。

这些问题都不是模型"不聪明"，而是**两条原则没落实**：交付物要有可校验的契约；聚合只信"已完成"的调用。

### 4 个 FPV 采集任务（真实数据）

拿 FPV 穿越机零件做了一组真实采集（`补齐FPV零件技术参数`、`FPV术语故障数据采集`、`采集FPV零件实拍图URL`、`FPV装机配图采集`）。其中一个任务的数字：

- 21 次采集请求，抓取 474 页，跳过 2,104 页（robots / off-host / 重复 / 二进制都标了原因）；
- 73 个关键词、82 条已接受的结构化记录；
- 一份约 1.5 万字的报告。

跳过的页面比抓到的还多，这在真实采集里很正常——**重要的是每一个跳过都有理由**，报告能把"为什么少采了"讲清楚。

![采集记录页：每次抓取的页面数、跳过数与跳过原因](../../site/assets/screenshots/flow-collection.webp)

![关键词页：关键词、权重、来源数与最佳来源](../../site/assets/screenshots/flow-keywords.webp)

## 八、部署与体验

```bash
cp .env.example .env      # 填数据库口令、COOKIE_SIGNING_SALT、至少一个 LLM key
bash scripts/build-sandbox.sh   # 构建采集工具箱镜像 crawlagi/toolbox:latest
docker compose up -d
# 打开 https://localhost:8443，用 admin@crawlagi.com / admin 登录（首次要求改密）
```

- 数据库迁移（goose）**内嵌在二进制**里，启动时自动执行，失败直接中止启动，不会服务一个半迁移的库；
- 界面 5 种语言：简体中文、English、日本語、한국어、Español，默认简体中文（英文是源语言，非英文语言包按 key 对齐，CI 会拦缺 key）；
- 认证：本地账号、OAuth（Google / GitHub）、API 令牌；GraphQL + REST 都可用；
- 可选叠加 Langfuse、Graphiti、OpenTelemetry 监控。

## 九、三条可以复用的经验

1. **交付物 = 带 schema 的"退出工具"参数。** 不要指望 prompt 让模型"记得加 source_url"，把它做成 barrier 工具的必填参数 + 服务端校验，模型只能改到通过为止。
2. **聚合只信"已完成"的调用。** 被拒的提交里有数据、有幻觉、有重试，把它们算进总数，报告就永远是虚的。
3. **测试要跑真实站点。** mock 测不出 robots 绕过、Cloudflare、JS 渲染、7 小时的循环——这些只能在真实目标上暴露。

## 最后

CrawlAGI 目前是 MIT 开源、自托管、Docker 一键起：

- GitHub：https://github.com/LIRUILONGS/crawlagi
- 官网：https://liruilongs.github.io/crawlagi/
- 详细文档（架构 / 角色 / 工具 / 部署 / 测试）：仓库的 `docs/` 目录

它的定位很明确：**不是常驻爬虫**——没有调度器、没有周期性重采；一次 flow 就是操作员的一次明确动作。如果你需要的是"给定目标、拿回可校验的数据和一份能看的报告"，可以拿来试试；如果只是想定时抓几个页面，写个脚本可能更省事。

---

*本文里的截图来自本地部署的 CrawlAGI 实例（FPV 零件采集任务的真实数据）。*
