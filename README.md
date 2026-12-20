<p align="center">
  <img src="assets/logo.svg" alt="CrawlAGI" width="112">
</p>

<h1 align="center">CrawlAGI</h1>

<p align="center"><b>自托管的多 Agent 自主网页采集与热点分析平台：Agent 规划采集任务，在隔离的 Docker 沙箱里抓取、阅读页面，交付结构化记录、带权重的热度信号、报告与规约后的数据集。</b></p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/github/license/LIRUILONGS/crawlagi" alt="License"></a>
  <a href="backend/go.mod"><img src="https://img.shields.io/github/go-mod/go-version/LIRUILONGS/crawlagi?filename=backend/go.mod" alt="Go"></a>
  <a href="https://liruilongs.github.io/crawlagi/"><img src="https://img.shields.io/badge/website-liruilongs.github.io%2Fcrawlagi-b2aeff" alt="网站"></a>
  <img src="https://img.shields.io/badge/%E7%95%8C%E9%9D%A2-5%20%E7%A7%8D%E8%AF%AD%E8%A8%80-5d4fb9" alt="界面支持 5 种语言">
  <a href="https://github.com/LIRUILONGS/crawlagi/commits/main"><img src="https://img.shields.io/github/last-commit/LIRUILONGS/crawlagi" alt="最近提交"></a>
</p>

<p align="center"><b>语言：</b> <a href="README.md">简体中文</a> · <a href="README.en.md">English</a> · <a href="README.ja.md">日本語</a> · <a href="README.ko.md">한국어</a> · <a href="README.es.md">Español</a></p>

<p align="center"><a href="#功能">功能</a> · <a href="#架构">架构</a> · <a href="#快速开始">快速开始</a> · <a href="#界面语言">界面语言</a> · <a href="#文档与开发">文档与开发</a> · <a href="https://liruilongs.github.io/crawlagi/">官网</a></p>

---

CrawlAGI 是一个自托管的多 Agent 平台，做自主网页采集与热点词分析。人给出目标站点和采集目标，一组专职 Agent 规划这次采集，在隔离的 Docker 沙箱里抓取目标，从读到的页面里提取结构化记录、关键词和热度信号，写出一份报告，再把记录规约成一份数据集。一次采集——代码和 API 里叫 `flow`——是操作员的一次明确行动，像一次安全评估：发起、观察、读结果。CrawlAGI 是 [PentAGI](https://github.com/vxcontrol/pentagi)（MIT 许可）的分支，把用途从“利用”改成了“采集”。

## 功能

- **多角色协作。** `primary_agent` 拆任务，`generator` 写子任务，`refiner` 每次完成后重排剩余计划；共 16 个角色（`crawler`、`searcher`、`coder`、`installer`、`memorist`、`enricher`、`adviser`、`reflector`、`reporter`、`dataset_curator` 等），每个角色有自己的提示词、模型配置和工具白名单，都以 barrier 工具交出经过校验的结果。
- **抓取工具。** `crawl` 广度优先走站点（默认同主机、遵守 robots、按主机延时、按内容哈希去重、allow/deny 路径、可截图，页数/深度只保留失控上限）；`browser` 读单个 URL（含 JS 渲染页）返回文本、链接或截图；`web_search` 接 DuckDuckGo、Google、Tavily、Firecrawl、Traversaal、Perplexity、SearXNG；`terminal` 与 `file` 在沙箱里解析已抓页面。
- **结构化记录。** `collect_result.records` 一行一个实体：`record_type` 与 `source_url` 必填，`content_hash` 必须是页面的 sha256，单次最多 200 行 / 256 KiB；校验一次报出全部缺陷，重复行、空行、非法 URL 与超长字段都会被拒绝。
- **关键词与热度信号。** 每页交回 `keywords` 与带 0–1 权重、来源和出现位置的 `hot_signals`；关键词页跨子任务聚合成表，可筛选、复制为 CSV；数据页用 ECharts 画出关键词权重与条目分组。
- **报告。** `reporter` 根据团队记录写采集报告，带覆盖情况（抓取/跳过/跳过原因）、关键词与证据，每条结论可追回 URL、状态、哈希或截图；支持复制、下载 Markdown 与 PDF。
- **数据集规约。** 任务结束、报告写完后，`dataset_curator` 把记录归一成一份有 schema 的数据集：`fields`、按身份合并去重后的 `items`、`groups`、`stats` 与 `notes`；数据页展示字段与条目表，支持筛选并下载 JSON / CSV。
- **界面。** 采集任务页有采集、关键词、数据、任务、角色、搜索、向量存储、文件、截图等视图；平台内置模板、资源库、知识库、向量库、助手与 API 令牌；网页界面提供 5 种语言（默认简体中文）。
- **模型。** 支持 OpenAI、Anthropic、Gemini、Bedrock、Ollama、DeepSeek、GLM、Kimi、Qwen、MiniMax、Mistral、xAI 与任意 OpenAI 兼容端点；可配置多个网关（`LLM_SERVER_URLS` / `LLM_SERVER_KEYS` / `LLM_SERVER_MODELS`），按优先级故障转移，并处理 429 与超时。
- **自托管与安全。** Docker Compose 起 `crawlagi`、`pgvector`、`pgexporter`、`scraper`；每个采集任务独占一个 Docker 沙箱；PostgreSQL + pgvector 保存状态与记忆，goose 迁移内嵌在二进制里；本地账号、OAuth（Google / GitHub）与 API 令牌；GraphQL + REST API；可叠加 Langfuse、Graphiti 与 OpenTelemetry 可观测性。
- **评测。** `eval/` 是确定性/真实模型的用例套件；`scripts/dev/scenarios-suite.json` 是 20 个场景的测试集（热点词、结构化数据、论坛、PDF、图片、robots、反爬、SPA 等）。

## 架构

CrawlAGI 分四层：**L0 模型**只做判断（`backend/pkg/providers/`）；**L1 Harness** 把目标变成一轮轮工具调用，管上下文、摘要、重试与超时（`pkg/providers/performer.go`、`pkg/tools/`、`pkg/crawl/`、`pkg/cast/`、`pkg/csum/`）；**L2 控制面**把状态机放在 PostgreSQL 里，崩了能从库重建 worker（`pkg/controller/`、`pkg/database/`、`migrations/`）；**L3 领域**是采集的 SOP——角色、工具与 barrier 的 schema（`pkg/templates/prompts/*.tmpl`、`pkg/tools/args.go`）。L3 的改动不用碰 L1，L1 的改动不编码采集策略；详见 [docs/architecture.md](docs/architecture.md)。

## 快速开始

需要 Docker（Compose v2）、至少 2 vCPU、4 GB 内存和约 20 GB 磁盘。栈把 Web UI 发布在 `https://localhost:8443`，并挂载宿主机 Docker socket 让每个采集任务起自己的沙箱。

1. `cp .env.example .env`，在 `.env` 里设置数据库凭据和至少一个模型 key，并改掉 `COOKIE_SIGNING_SALT`。`LLM_SERVER_URL` + `LLM_SERVER_KEY` 可指向任意 OpenAI 兼容端点；`LLM_SERVER_URLS` / `_KEYS` / `_MODELS` 配多个网关。
2. 构建一次沙箱镜像：`bash scripts/build-sandbox.sh`（打上 `crawlagi/toolbox:latest`，Compose 不会替你拉）。
3. `docker compose up -d`，首次启动会执行内嵌的迁移。
4. 打开 [https://localhost:8443](https://localhost:8443)，接受自签名证书。
5. 用 `admin@crawlagi.com` / `admin` 登录（登录表单也接受短名 `admin`），首次登录会要求改密码。

## 界面语言

网页界面提供 **简体中文、English、日本語、한국어、Español** 五种语言，**默认简体中文**：英文是源语言，每条文案都在 `frontend/src/locales/en/` 下（按区域分成 JSON），其余四份语言包镜像它的 key 集合，`pnpm run i18n:check` 会拦住缺 key 或多 key。首次访问按浏览器语言选择，匹配不到就落在中文；选择记在 `localStorage` 里，可在侧边栏账号菜单或 **设置 → 账户** 中切换。`en` 与 `zh-CN` 随入口包发布，`ja`、`ko`、`es` 首次选中时加载。

## 文档与开发

完整配置见 [`.env.example`](.env.example) 与 [`backend/docs/config.md`](backend/docs/config.md)；部署见 [docs/deployment.md](docs/deployment.md)；角色与出口契约见 [docs/agents.md](docs/agents.md)，工具面见 [docs/tools.md](docs/tools.md)，测试与评测见 [docs/testing.md](docs/testing.md)。命令表（构建、测试、加提供商/加工具、生成代码）与代码、注释、schema 的规则在 [CLAUDE.md](CLAUDE.md)。

```bash
cd backend && go test ./...                     # 后端测试
cd frontend && pnpm install && pnpm test       # 前端单测
cd frontend && pnpm run typescript && pnpm run lint
```

## 许可与归属

CrawlAGI 以 MIT 许可发布（见 [LICENSE](LICENSE)），是 [PentAGI](https://github.com/vxcontrol/pentagi) 的分支；上游版权声明在 `LICENSE` 里，上游条款随代码在 [EULA.md](EULA.md) 里。唯一非 MIT 依赖是 VXControl Cloud SDK（AGPL-3.0 + 官方 PentAGI 例外），见 [NOTICE](NOTICE)。
