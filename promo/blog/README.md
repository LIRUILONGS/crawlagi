# 技术博客（CSDN / 公众号）

- `crawlagi-tech-blog.md` — 正文，Markdown，直接粘贴到 CSDN 即可（图片在 `site/assets/screenshots/`，发布时上传/替换）。
- `crawlagi-tech-blog-wechat.html` — 公众号排版版：所有样式已内联（公众号编辑器会剥掉 `<style>`），浏览器打开后全选复制，粘贴进公众号图文编辑器即可，图片会随之上传。
- `build-wechat.cjs` — 由 Markdown 重新生成公众号 HTML：`node promo/blog/build-wechat.cjs`（依赖 `frontend/node_modules` 里的 marked）。

## 标题

主标题：**让 16 个 AI 替我爬数据：我开源了多 Agent 爬虫 CrawlAGI（架构 + 数据契约 + 踩坑复盘）**

备选：

1. 从"让 AI 读网页"到"交付一份数据集"：多 Agent 爬虫 CrawlAGI 设计复盘
2. 我开源了一个多 Agent 爬虫：16 个角色、Docker 沙箱和一条不能造假的记录契约
3. 20 个真实采集场景跑通宵，我把爬虫改成了一个多 Agent 平台

## CSDN 摘要（≤ 120 字）

> 开源的多 Agent 网页采集平台 CrawlAGI：16 个角色协作、Docker 沙箱抓取，交付可校验的结构化记录、关键词热度信号、报告和数据集。本文拆解四层架构、工具边界与数据契约，并复盘 20 个真实场景暴露的问题。

## 标签（选 5–8 个）

爬虫 · AI · 大模型 · Agent · 开源 · Go · 数据采集 · 自动化 · 后端 · 人工智能

## 封面

`promo/xiaohongshu/01-cover.png`（1080×1440，可裁成 16:9 或 3:4）或 `site/assets/screenshots/hero.webp`。

## 文内图片（按出现顺序，均来自线上 FPV 采集任务）

1. `site/assets/screenshots/flow-data.webp` — 数据页（ECharts + 数据集）
2. `site/assets/screenshots/flow-roles-dark.png` — 角色页
3. `site/assets/screenshots/flow-report.webp` — 报告页
4. `site/assets/screenshots/flow-collection.webp` — 采集记录页
5. `site/assets/screenshots/flow-keywords.webp` — 关键词页

## 发布步骤

- **CSDN**：新建 Markdown 文章 → 粘贴 `crawlagi-tech-blog.md` → 上传上面的 5 张图 → 填标题、摘要、标签、封面 → 原创声明 → 发布。
- **公众号**：打开 `crawlagi-tech-blog-wechat.html` → 全选复制 → 公众号后台「图文消息」正文里粘贴（图片会自动转存）→ 标题栏填上面的主标题 → 封面选 `01-cover.png` → 发布。公众号正文里的外链不能点击，GitHub / 官网地址已写成纯文本，可再放到「阅读原文」里。
- 也可以把 `crawlagi-tech-blog.md` 导入 mdnice（墨滴）等 markdown 排版工具再复制到公众号。

## 说明

- 文中数字来自真实运行记录：20 场景测试见 `docs/scenario-suite.md` 与 `docs/scenario-optimization-plan.md`；FPV 实测（21 次采集请求 / 474 页 / 跳过 2,104 页 / 73 关键词 / 82 条记录 / 1.5 万字报告）来自本地实例的 flow 83。
- 全文约 3,300 个汉字（连同代码、表格、链接约 8,500 字符），含 7 段代码、2 张表、5 张图。
