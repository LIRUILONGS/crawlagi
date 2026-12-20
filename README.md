<p align="center">
  <img src="assets/logo.svg" alt="CrawlAGI" width="112">
</p>

<h1 align="center">CrawlAGI</h1>

<p align="center"><b>自托管的多 Agent 自主网页采集与热点分析平台：Agent 规划采集任务，在隔离的 Docker 沙箱里抓取、阅读页面，交付结构化记录、带权重的热度信号和采集报告。</b></p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/github/license/LIRUILONGS/crawlagi" alt="License"></a>
  <a href="backend/go.mod"><img src="https://img.shields.io/github/go-mod/go-version/LIRUILONGS/crawlagi?filename=backend/go.mod" alt="Go"></a>
  <a href="https://liruilongs.github.io/crawlagi/"><img src="https://img.shields.io/badge/website-liruilongs.github.io%2Fcrawlagi-b2aeff" alt="网站"></a>
  <img src="https://img.shields.io/badge/%E7%95%8C%E9%9D%A2-5%20%E7%A7%8D%E8%AF%AD%E8%A8%80-5d4fb9" alt="界面支持 5 种语言">
  <a href="https://github.com/LIRUILONGS/crawlagi/commits/main"><img src="https://img.shields.io/github/last-commit/LIRUILONGS/crawlagi" alt="最近提交"></a>
</p>

<p align="center"><b>语言：</b> <a href="README.md">简体中文</a> · <a href="README.en.md">English</a> · <a href="README.ja.md">日本語</a> · <a href="README.ko.md">한국어</a> · <a href="README.es.md">Español</a></p>

<p align="center"><b>导航：</b> <a href="https://liruilongs.github.io/crawlagi/">网站</a> · <a href="#它是什么--与经典爬虫的区别">它是什么</a> · <a href="#架构">架构</a> · <a href="#界面语言">界面语言</a> · <a href="#快速开始">快速开始</a> · <a href="docs/">文档</a></p>

---

CrawlAGI 是一个自托管的多 Agent 平台，做自主网页采集与热点词分析。人给出目标站点和采集目标；一组专职 AI Agent 规划这次采集，在隔离的 Docker 沙箱里抓取目标，从读到的页面里提取关键词和热度信号，再写出一份报告。一次采集——代码和 API 里叫 `flow`——是操作员的一次明确行动，像一次安全评估那样：发起、观察、读报告。CrawlAGI 是 [PentAGI](https://github.com/vxcontrol/pentagi)（MIT 许可的多 Agent 渗透测试平台）的分支，把用途从“利用”改成了“采集”。

## 它是什么 / 与经典爬虫的区别

| 经典爬虫 | CrawlAGI |
|---|---|
| 顺着链接一直抓，直到站点或机器放弃 | 尽量把站点走一遍，然后报告采到了什么、跳过了什么以及为什么 |
| 流程就是程序 | Agent 规划这次采集，`refiner` 在每条子任务完成后重新规划剩下的部分 |
| 交给你一堆 HTML | 交给你页面——带规范 URL、内容哈希、摘录、关键词和带权重的热度信号 |
| 默认并行 | 每个主机一次一个请求，一个子任务一次只跑一个，一次只跑一个采集任务 |

差别不在抓取，而在判断落在哪里。选哪些源、信哪个源、多大样本才算够、哪个词才算真的热，这些是 Agent 做出的并记录下来的决定，不是配置文件里的选项。引擎只保留一条失控上限，高到不会限制真实采集，同时保证一个坏循环跑不到天荒地老。收尾报告里的每一条说法都能追回到一个采到的页面：URL、状态、哈希、摘录，以及抓过的话还有截图路径。

它刻意不做的事情同样是设计的一部分：没有调度器，没有周期性重抓，没有跨采集任务的去重，也没有持久化的排行榜。一次采集是操作员的一次明确行动；任何需要节奏的事情都应该放在平台之外，通过 REST API 驱动。

## 架构

CrawlAGI 分成四层。每项改动只属于其中一层，层决定它落在哪里。这样分的理由见 [docs/architecture.md](docs/architecture.md)。

| 层 | 职责 | 代码 |
|---|---|---|
| **L0 — 模型** | 只做判断：没有控制流、没有重试、没有状态。 | `backend/pkg/providers/` —— 每个厂商一扇门，大多数通过 `openaicompat` 走 OpenAI 形状 |
| **L1 — Harness（执行框架）** | 把一个目标变成一轮轮工具调用，负责上下文、摘要、重试和超时。 | `backend/pkg/providers/performer.go`、`backend/pkg/tools/`、`backend/pkg/crawl/`、`backend/pkg/cast/`、`backend/pkg/csum/` |
| **L2 — 控制面** | 状态机在 PostgreSQL 里；进程崩溃后 worker 从数据库重建。 | `backend/pkg/controller/`、`backend/pkg/database/`、`backend/migrations/sql/` |
| **L3 — 领域** | 采集的 SOP：谁做什么、结果长什么样、一次采集什么时候算结束。 | `backend/pkg/templates/prompts/*.tmpl`，以及 `backend/pkg/tools/args.go` 里工具与 barrier 的 schema |

这条边界是承重的：L3 的改动永远不需要碰 L1，L1 的改动永远不编码采集策略。一种行为如果能写进提示词，它属于 L3；如果必须被*强制执行*，它属于 L1。角色和各自的出口契约见 [docs/agents.md](docs/agents.md)，工具面见 [docs/tools.md](docs/tools.md)。

每个采集任务拥有一个沙箱容器，由 [`docker/sandbox/Dockerfile`](docker/sandbox/Dockerfile) 里的采集工具箱镜像构建：Python（含 `trafilatura`、`readability-lxml`、`jieba`、`pandas`），加上 `curl`、`jq`、`ripgrep`、`sqlite3` 和 Node 运行时。Agent 的 shell 操作——以及 `coder` 角色写的解析脚本——都在那里进行，永远不在宿主机上。

一次采集任务每次都走同一条路径：

1. `createFlow`（GraphQL）或 `POST /api/v1/flows`（REST）保存目标与目标站点集合。
2. `primary_agent` 把目标拆成任务；`generator` 为每个任务生成子任务，`refiner` 在每条子任务完成后重新规划剩余部分。
3. 子任务一次跑一个，每个子任务委派给一位专家——通常是 `crawler`，有时是 `searcher`、`coder` 或 `memorist`。
4. 专家调用 `crawl` 走站点，`browser` 读一个已知 URL 或截图，`web_search` 发现来源，`terminal` 或 `file` 解析抓到的内容，全部在沙箱内。
5. 每个结果和工具输出都会落库；`reporter` 根据团队记录的内容组装采集报告。
6. 进度通过 `backend/pkg/graph/subscriptions` 里的 GraphQL 订阅推给浏览器。

十六个角色承担这件事：`primary_agent`，规划组合 `generator`/`refiner`，专家（`crawler`、`searcher`、`coder`、`installer`、`memorist`、`enricher`、`adviser`、`reflector`、`reporter`），任务结束后的 `dataset_curator`，以及内部的 `summarizer`、`tool_call_fixer` 和 `assistant`。每位专家都以调用自己的 barrier 工具结束，那次调用的、经过校验的 payload *就是*它与调用者之间的契约。

## 快速开始

你需要 Docker（Compose v2）、至少 2 vCPU、4 GB 内存和大约 20 GB 磁盘。这套栈把 Web UI 发布在 `https://localhost:8443`，并挂载宿主机 Docker socket，让每个采集任务都能起自己的沙箱容器。

1. 复制环境模板：`cp .env.example .env`。
2. 在 `.env` 里设置数据库凭据和至少一个 LLM 提供商 key，并把 `COOKIE_SIGNING_SALT` 从示例值改掉。`CRAWLAGI_POSTGRES_USER`、`CRAWLAGI_POSTGRES_PASSWORD` 和 `CRAWLAGI_POSTGRES_DB` 默认是 `postgres`、`postgres` 和 `crawlagidb`；Compose 用它们拼出 `DATABASE_URL`。模型方面，`OPEN_AI_KEY`、`ANTHROPIC_API_KEY`、`GEMINI_API_KEY` 或 `DEEPSEEK_API_KEY` 之一即可；`LLM_SERVER_URL` 加 `LLM_SERVER_KEY` 可以把平台指向任何 OpenAI 兼容端点。提供商需要 embedding 模型时，再设置 `EMBEDDING_PROVIDER` 和 `EMBEDDING_KEY`。
3. 构建一次按采集任务使用的沙箱镜像：`bash scripts/build-sandbox.sh`。它打上 `crawlagi/toolbox:latest` 标签（`DOCKER_DEFAULT_IMAGE_FOR_PENTEST` 的默认值），Compose 不会替你拉取它。
4. 启动整套栈：`docker compose up -d`。服务包括 `crawlagi`、`pgvector`、`pgexporter` 和 `scraper`；首次启动会执行内嵌的 migration。
5. 打开 [https://localhost:8443](https://localhost:8443)，接受自签名证书。

种子管理员是 `admin@crawlagi.com`，初始密码是 `admin`，该账号被标记为首次登录必须修改密码。登录表单也接受短名 `admin`，指向同一个账号。这条记录由 [`backend/migrations/sql/20241026_115120_initial_state.sql`](backend/migrations/sql/20241026_115120_initial_state.sql) 插入，里面存的 bcrypt 哈希就是对 `admin` 的哈希。

如果你自己构建应用镜像而不是拉取——`./scripts/build-image.sh` 会打上 `local/crawlagi:<revision-or-version>`——在 `.env` 里用 `CRAWLAGI_IMAGE` 指向它，因为默认的 `liruilong/crawlagi:latest` 是 registry 引用。

## 界面语言

网页界面提供 **English、简体中文、日本語、한국어 和 Español** 五种语言。英文是源语言：每条界面文案都在 `frontend/src/locales/en/` 下（按区域分成 JSON 片段），其余四份语言包镜像它的 key 集合——在 `frontend/` 下跑 `pnpm run i18n:check`，缺 key 或多 key 都会失败。**默认界面语言是简体中文**：首次访问按浏览器语言选择，匹配不到就落在中文；选过之后记在 `localStorage` 里，随时可以在侧边栏的账号菜单或 **设置 → 账户** 里切换。`en` 和 `zh-CN` 随入口包发布，`ja`、`ko`、`es` 在首次选中时才加载。

## 配置

所有设置都是环境变量，读进 [`backend/pkg/config/config.go`](backend/pkg/config/config.go) 里那一个 `Config` 结构体。完整的带注释清单在 [`.env.example`](.env.example) 和 [`backend/docs/config.md`](backend/docs/config.md)；下面这些是真正会改变行为的。

**数据库**

| 变量 | 默认值 | 作用 |
|---|---|---|
| `CRAWLAGI_POSTGRES_USER` / `_PASSWORD` / `_DB` | `postgres` / `postgres` / `crawlagidb` | 只给 Compose 用来拼 `DATABASE_URL`；应用本身不读它们 |
| `DATABASE_URL` | `postgres://crawlagiuser:crawlagipass@pgvector:5432/crawlagidb?sslmode=disable` | 唯一的连接串，API、`sqlc` 和 `etester` 都需要 |
| `DATABASE_MAX_OPEN_CONNS` | `25` | 主数据库连接池上限 |
| `DATABASE_VECTOR_MAX_CONNS` | `10` | pgvector 存储的连接池上限 |

**LLM 提供商**

| 变量 | 默认值 | 作用 |
|---|---|---|
| `OPEN_AI_KEY` | *(空)* | OpenAI key；`OPEN_AI_SERVER_URL` 默认是 `https://api.openai.com/v1` |
| `ANTHROPIC_API_KEY` | *(空)* | Anthropic key；也可以用一组 `ANTHROPIC_FEDERATION_*` 变量做 Workload Identity Federation |
| `GEMINI_API_KEY` | *(空)* | Google Gemini key |
| `DEEPSEEK_API_KEY` | *(空)* | DeepSeek key；`DEEPSEEK_PROVIDER` 承载网关的模型前缀 |
| `OLLAMA_SERVER_URL` | *(空)* | 本地或远程的 Ollama 守护进程；`OLLAMA_SERVER_MODEL` 固定模型 |
| `LLM_SERVER_URL` / `_KEY` / `_MODEL` | *(空)* | 任何 OpenAI 兼容端点，包括自建网关 |
| `EMBEDDING_PROVIDER` | `openai` | 采集任务记忆用的 embedder；`EMBEDDING_URL` 和 `EMBEDDING_MODEL` 覆盖端点与模型 |

其余厂商门——GLM、Kimi、Qwen、MiniMax、Mistral、xAI 和 AWS Bedrock——都是同样的 `<NAME>_API_KEY`、`<NAME>_SERVER_URL`、`<NAME>_PROVIDER` 形状。权威列表是 [`backend/pkg/providers/registry.go`](backend/pkg/providers/registry.go) 里的 `providerRegistry`。

**抓取器（scraper）**

| 变量 | 默认值 | 作用 |
|---|---|---|
| `SCRAPER_PRIVATE_URL` | *(应用里为空；Compose 默认成 `https://someuser:somepass@scraper/`，`.env.example` 也是)* | 私有和回环目标用的 scraper，也是公共目标的回退 |
| `SCRAPER_PUBLIC_URL` | *(空)* | 公共目标用的 scraper；为空时私有 URL 兼做两者 |

DuckDuckGo 不需要 key，默认启用。Google、Tavily、Firecrawl、Traversaal、Perplexity 和 SearXNG 都各自需要 key 或 URL，`web_search` 才能用它们。

**爬取上限**

| 参数 | 默认值 | 失控上限 |
|---|---|---|
| `max_depth` | `3` | `10` |
| `max_pages` | `100` | `1000` |
| `delay_ms` | `1000` | 最低 `500` |

这些是 `crawl` 工具调用的参数，不是环境变量：没有哪个 `.env` 开关能挪动这些上限，钳制逻辑在 [`backend/pkg/crawl/budget.go`](backend/pkg/crawl/budget.go) 里。这条上限只是为了拦住失控循环，不是用来限制采集量；见[采集是怎么工作的](#采集是怎么工作的)。

**沙箱镜像与 Agent 上限**

| 变量 | 默认值 | 作用 |
|---|---|---|
| `DOCKER_DEFAULT_IMAGE_FOR_PENTEST` | `crawlagi/toolbox:latest` | 每个采集任务沙箱都从它构建的采集工具箱镜像；名字是上游留下的 |
| `DOCKER_DEFAULT_IMAGE` | `debian:latest` | 选择模式固定时使用的回退 worker 镜像 |
| `DOCKER_IMAGE_SELECTION_MODE` | `llm` | `llm` 让模型挑 worker 镜像，`fixed` 永远用工具箱 |
| `DOCKER_INSIDE` | `false` | 把宿主机 Docker socket 挂进每个沙箱，让 Agent 能起子容器；这是真实的提权，见 [`examples/guides/worker_node.md`](examples/guides/worker_node.md) |
| `MAX_GENERAL_AGENT_TOOL_CALLS` | `100` | 不受限 Agent 的工具调用上限 |
| `MAX_LIMITED_AGENT_TOOL_CALLS` | `20` | 受限 Agent 的工具调用上限 |
| `TERMINAL_TOOL_TIMEOUT` | `1200` | 一条 shell 命令在 terminal 工具结束它之前最多能跑多少秒（硬上限 10800） |
| `ASK_USER` | `false` | 打开 `ask` 工具，让 Agent 停下来向操作员提问 |

## 采集是怎么工作的

爬虫用两个工具加一个沙箱来采集。`crawl` 走一个站点——种子、深度、你选的页数、按内容哈希去重、robots 选项、按主机延时——并且可以截图。`browser` 读一个已知 URL，包括 JS 很重的页面，返回文本、链接或截图。两者都跑在每个采集任务的沙箱里；`terminal` 和 `file` 也在那里，爬虫想用 `curl` 或 `wget` 也可以，不过推荐走 `crawl`/`browser`，因为它们会去重、渲染 JavaScript、记录截图。

采集不设配额：`max_pages` 默认 100、`max_depth` 默认 3，唯一的上限（1000 页、深度 10）是为了拦住失控循环，不是决定一个站点能读多少。返回 `clamped` 就意味着那个失控断路器跳了。爬虫留下的每个页面都有规范 URL 和 `content_hash`，开了截图的话还有截图路径；收尾的 `collect_result` payload 就是报告的原料。

## 评测

`eval/run.sh` 跑一套带阈值的具名用例：一遍必须产出页面、关键词和报告的走查；一个 `Disallow: /` 的站点必须产出**零**页面和一条 `robots` 跳过；还有一个静态 fixture 必须把链接发现走通。默认是确定性的（mock LLM），设置了 `LLM_SERVER_URL`/`LLM_SERVER_KEY`/`LLM_SERVER_MODEL` 时对真实模型打分。见 [`docs/testing.md`](docs/testing.md#5-the-evaluation-suite)。

## 添加一个提供商

提供商刻意做成统一的形状：一扇厂商门就是一个目录加一个构造函数，harness 永远不需要知道厂商的名字。按 [CLAUDE.md](CLAUDE.md) 里“Adding a New LLM Provider”一节做，照最近新加的厂商抄，别抄旧的。

- 先声明类型，因为门的构造函数要引用它们：`backend/pkg/providers/provider/provider.go` 里的 `Provider<Name>` 与 `DefaultProviderName<Name>` 常量、`AllProviderTypes` 条目和 `ReasoningProvider()` 的分类。
- 在 `backend/pkg/config/config.go` 加 `<NAME>_API_KEY`、`<NAME>_SERVER_URL`、`<NAME>_PROVIDER`，同步到 `.env.example`、`docker-compose.yml` 和 `config_test.go` 的 `clearConfigEnv` 列表，并把所有凭据加进 `GetSecretPatterns()`，让它们在日志和 transcript 里被遮掉。
- 写一个 goose migration 重建 `PROVIDER_TYPE` enum，并把 `providers.type`、`flows.model_provider_type`、`assistants.model_provider_type` 重新指过去；PostgreSQL 不能在原地扩展这个 enum。之后再跑 `sqlc` 重新生成 `backend/pkg/database/`。
- 建 `backend/pkg/providers/<name>/`，放 `config.yml`、`models.yml` 和 `<name>.go`，导出 `DefaultProviderConfig`、`BuildProviderConfig`、`DefaultModels` 和 `New`。OpenAI 形状的厂商不用手写接口实现——`New` 返回 `openaicompat.New(openaicompat.Spec{…})`。
- 在三张必须一致的注册表里登记：`registry.go` 的 `providerRegistry`、`catalog.go` 的 `bundledCatalogs` 和 `routing.go` 的 `doorEndpoints`。漏一个，`backend/pkg/providers` 里的守卫测试会失败。
- 在 `backend/cmd/installer/wizard/` 下加安装器界面（不加也不会坏，只是向导永远不提供这个厂商），在 GraphQL 里加 `ProviderType` 枚举值和 resolver 分支，然后加前端 `settings-providers.tsx` 里的标签、图标，跑 `pnpm run graphql:generate`。
- 在 `backend/docs/config.md` 和 `backend/docs/database.md` 里写文档。守卫测试 `TestCatalog_ReadmeProviderSectionsMatchTheShippedConfig`（在 [`backend/pkg/providers/catalog_test.go`](backend/pkg/providers/catalog_test.go) 里）会从文档里解析厂商章节，所以这里的一节是测试依赖，不只是说明文字。

## 添加一个工具

工具在 `backend/pkg/tools/registry.go` 里声明，在 `executor.go` 里分发，参数 schema 在 `args.go` 里，像 API 那样评审。工具分三种：**agent**（委派给专家并等它的 barrier 结果）、**barrier**（专家链的出口，校验之后调用者才看得到）、**action**（在进程内或沙箱里干活）。下面是 [docs/tools.md](docs/tools.md) 里“Adding a tool”的简版；这次改动必须满足的规则在 [CLAUDE.md](CLAUDE.md) 里。

- 在 `registry.go` 里给工具起名字、定类型，在 `args.go` 加参数结构体和 `jsonschema` 标签——标签就是模型看到的东西，按公开 API 的标准评审。
- 把 handler 写在对应的 `*_tools.go` 里，接到该暴露它的 executor 上：采集动作接 `GetCrawlerExecutor`，别的角色拥有的接各自的 `Get*Executor`。把工具暴露给错误的角色是策略变更，不是接线细节。接进 crawler executor 的工具，从爬虫的第一个回合起就可用。
- 拒绝路径也要测，不只是顺利路径：失控钳制、robots 拒绝、跳外站、被 deny 的路径。
- 如果这个工具改变了某个角色能交回什么，就同时更新那个角色的提示词和它的 barrier schema——barrier 的 payload *就是*契约，调用者的提示词描述它应该期待什么。
- 在 [docs/tools.md](docs/tools.md) 里加一行，它是 registry 的人类可读对照。

## 测试

**后端**，在 `backend/` 下：`go test ./...` 是默认档，CI 还会用 `-race` 跑。

```bash
go test ./...
```

另一档在 build tag 后面，不加 tag 看不见：

```bash
CRAWLAGI_TEST_DSN=postgres://… go test -p 1 -tags postgres ./pkg/database/... ./pkg/timezone/... ./migrations/
```

变量没设它会失败。必须 `-p 1`，因为每个包迁移到自己在一个数据库里的 schema，而 `pg_trgm` 每个库只装一次。普通 `go test ./...` 里需要活依赖的套件会自己跳过（语句超时套件看 `TEST_DATABASE_URL`，`pkg/docker` 看 Dockerd 是否可达），而不加 `-v` 的跑法不打印 skip——所以一次绿的默认跑法不等于它们跑过。

**前端**，在 `frontend/` 下：

```bash
pnpm test            # Vitest，单元测试和 e2e/**/*.unit.test.ts 下的结构性门禁
pnpm run typescript  # tsc -b；根 tsconfig 是 files: []，所以 tsc --noEmit 什么也不查
```

**端到端**，按 `E2E_TIER` 分三档：

```bash
pnpm e2e                                                    # mock（默认）：生产构建，cassette 应答
./e2e/tools/run-local-tier.sh                               # local：隔离栈 + mock LLM
E2E_TIER=stand E2E_BASE_URL=https://… pnpm e2e              # 部署好的 stand，只跑 @stand 冒烟
pnpm e2e:visual                                             # 视觉快照，只在钉住的容器里跑
```

mock 档不需要后端、不需要 key、不需要网络，是 PR 的门。local 档用真实 Agent 循环打 mock LLM。stand 档需要一个部署实例的 URL 和凭据。视觉快照只在钉住的 Playwright 容器里生成，因为宿主机像素产出的基线 CI 永远对不上。验收结论看 `e2e/test-results/.last-run.json`，不要看被管道包过的命令的退出码；harness、cassette 和陷阱见 [frontend/docs/e2e.md](frontend/docs/e2e.md)。

## 开发

**后端**，在 `backend/` 下：

```bash
go mod download
go generate ./cmd/installer/files/            # 每次新 clone 一次，改动那里被链接的文件后再跑
go build -trimpath -o crawlagi ./cmd/crawlagi # 二进制的版本报告为 "ce"
golangci-lint run --timeout=5m
```

版本号有意义的构建需要 CI 传的 ldflags：`-ldflags "-X crawlagi/pkg/version.PackageVer=<ver> -X crawlagi/pkg/version.PackageRev=<short-sha>"`。

**前端**，在 `frontend/` 下：

```bash
nvm use            # Node 版本来自 .nvmrc；corepack 不管 Node
corepack enable    # 每装一次 Node 跑一次，启用 package.json 里钉的 pnpm
pnpm install
pnpm run dev       # http://localhost:8000；VITE_PORT、VITE_HOST、VITE_USE_HTTPS 可覆盖
pnpm run build
```

**镜像**，在仓库根目录：

```bash
./scripts/build-image.sh     # 应用镜像，按流水线的方式打版本戳
bash scripts/build-sandbox.sh # 每个采集任务的沙箱镜像，带工具冒烟测试
docker compose up -d          # 整套栈
```

Migration 在 `backend/migrations/sql/*.sql`，内嵌进二进制，启动时由 goose 执行——新增 migration 需要重新构建，不只是重启，且失败会中断启动。生成物是提交进仓库的：改了 `schema.graphqls` 就跑 gqlgen 再 `pnpm run graphql:generate`；改了 `backend/sqlc/models/*.sql` 就连一个活的 PostgreSQL 跑 `sqlc generate`。[CLAUDE.md](CLAUDE.md) 里有完整的命令表，以及测试、注释和 schema 的规则。

## 许可与归属

CrawlAGI 以 MIT 许可发布——见 [LICENSE](LICENSE)。它是 [PentAGI](https://github.com/vxcontrol/pentagi) 的分支，后者是 VXControl 与 PentAGI 开发团队做的全自动多 Agent 渗透测试平台；上游的版权声明保留在 `LICENSE` 里，上游条款随代码一起在 [EULA.md](EULA.md) 里。几乎全部 Agent 运行时、提供商层、沙箱管道和 Web 控制台都来自上游，这里只是把用途改向，而不是重写。

[NOTICE](NOTICE) 记录了唯一一个非 MIT 依赖：VXControl Cloud SDK，上游以 AGPL-3.0 加官方 PentAGI 项目例外的方式授权。如果你要基于这棵树发布，先读它。
