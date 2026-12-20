<p align="center">
  <img src="assets/logo.svg" alt="CrawlAGI" width="112">
</p>

<h1 align="center">CrawlAGI</h1>

<p align="center"><b>セルフホスト型のマルチエージェント自律ウェブ収集・ホットキーワード分析プラットフォーム：エージェントが収集キャンペーンを計画し、隔離された Docker サンドボックス内でクロールしてページを読み、構造化レコード、重み付きホットシグナル、レポート、キュレーションされたデータセットを届ける。</b></p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/github/license/LIRUILONGS/crawlagi" alt="ライセンス"></a>
  <a href="backend/go.mod"><img src="https://img.shields.io/github/go-mod/go-version/LIRUILONGS/crawlagi?filename=backend/go.mod" alt="Go"></a>
  <a href="https://liruilongs.github.io/crawlagi/"><img src="https://img.shields.io/badge/website-liruilongs.github.io%2Fcrawlagi-b2aeff" alt="ウェブサイト"></a>
  <img src="https://img.shields.io/badge/%E7%95%8C%E9%9D%A2-5%20%E7%A7%8D%E8%AF%AD%E8%A8%80-5d4fb9" alt="5 言語のインターフェース">
  <a href="https://github.com/LIRUILONGS/crawlagi/commits/main"><img src="https://img.shields.io/github/last-commit/LIRUILONGS/crawlagi" alt="最終コミット"></a>
</p>

<p align="center"><b>言語：</b> <a href="README.md">简体中文</a> · <a href="README.en.md">English</a> · <a href="README.ja.md">日本語</a> · <a href="README.ko.md">한국어</a> · <a href="README.es.md">Español</a></p>

<p align="center"><a href="#機能">機能</a> · <a href="#アーキテクチャ">アーキテクチャ</a> · <a href="#クイックスタート">クイックスタート</a> · <a href="#インターフェース言語">インターフェース言語</a> · <a href="#ドキュメントと開発">ドキュメントと開発</a> · <a href="https://liruilongs.github.io/crawlagi/">ウェブサイト</a></p>

---

CrawlAGI は、自律的なウェブ収集とホットキーワード分析を行うセルフホスト型のマルチエージェントプラットフォームです。人間が対象サイトと収集目標を示すと、専門化されたエージェントのチームがこの収集を計画し、隔離された Docker サンドボックス内で対象をクロールし、読んだページから構造化レコード、キーワード、ホットシグナルを抽出し、レポートを書き、最後にレコードをデータセットへ整形します。1 回の収集——コードと API では `flow`——は、セキュリティ評価と同じように、オペレーターによる 1 回の明示的な行動です。開始し、観察し、結果を読む。CrawlAGI は [PentAGI](https://github.com/vxcontrol/pentagi)（MIT ライセンス）のフォークで、用途を「悪用」から「収集」へ転換しています。

## 機能

- **複数ロールの協働。** `primary_agent` がタスクを分解し、`generator` がサブタスクを書き、`refiner` が完了のたびに残りの計画を組み直す。全 16 ロール（`crawler`、`searcher`、`coder`、`installer`、`memorist`、`enricher`、`adviser`、`reflector`、`reporter`、`dataset_curator` など）がそれぞれ独自のプロンプト、モデル設定、ツールの許可リストを持ち、barrier ツールで検証済みの結果を返す。
- **収集ツール。** `crawl` はサイトを幅優先で歩く（デフォルトで同一ホスト、robots を遵守、ホストごとの遅延、コンテンツハッシュによる重複排除、allow/deny パス、スクリーンショット対応、ページ数／深さは暴走を止める上限のみ）。`browser` は単一 URL（JS で描画されるページを含む）を読み、テキスト、リンク、スクリーンショットを返す。`web_search` は DuckDuckGo、Google、Tavily、Firecrawl、Traversaal、Perplexity、SearXNG に対応する。`terminal` と `file` は取得済みページをサンドボックス内で解析する。
- **構造化レコード。** `collect_result.records` は 1 行を 1 エンティティとする：`record_type` と `source_url` は必須、`content_hash` はページの sha256 でなければならず、1 回の上限は 200 行 / 256 KiB。検証はすべての欠陥をまとめて報告し、重複行、空行、不正な URL、長すぎるフィールドは拒否される。
- **キーワードとホットシグナル。** 各ページは `keywords` と、0–1 の重み・出典・出現位置を持つ `hot_signals` を返す。キーワードページはサブタスクをまたいで表に集約し、絞り込みや CSV へのコピーができる。データページは ECharts でキーワードの重みと項目グループを描画する。
- **レポート。** `reporter` はチームの記録から収集レポートを書き、網羅状況（取得／スキップ／スキップ理由）、キーワード、証拠を含める。各結論は URL、ステータス、ハッシュ、スクリーンショットへ追跡できる。コピー、Markdown と PDF のダウンロードに対応する。
- **データセットのキュレーション。** タスクが終わり、レポートが書き終わると、`dataset_curator` がレコードをスキーマ付きのデータセットに正規化する：`fields`、識別子で統合・重複排除した `items`、`groups`、`stats`、`notes`。データページはフィールドと項目の表を表示し、絞り込みと JSON / CSV のダウンロードに対応する。
- **インターフェース。** キャンペーンページには、収集、キーワード、データ、タスク、ロール、検索、ベクトルストア、ファイル、スクリーンショットなどのビューがある。プラットフォームにはテンプレート、リソースライブラリ、ナレッジベース、ベクトルストア、アシスタント、API トークンが組み込まれている。Web インターフェースは 5 言語を提供する（既定は簡体字中国語）。
- **モデル。** OpenAI、Anthropic、Gemini、Bedrock、Ollama、DeepSeek、GLM、Kimi、Qwen、MiniMax、Mistral、xAI、および任意の OpenAI 互換エンドポイントに対応する。複数のゲートウェイを設定でき（`LLM_SERVER_URLS` / `LLM_SERVER_KEYS` / `LLM_SERVER_MODELS`）、優先順位に従ってフェイルオーバーし、429 とタイムアウトを処理する。
- **セルフホストとセキュリティ。** Docker Compose で `crawlagi`、`pgvector`、`pgexporter`、`scraper` を起動する。各収集キャンペーンは専用の Docker サンドボックスを持つ。PostgreSQL + pgvector が状態と記憶を保存し、goose の migration はバイナリーに埋め込まれている。ローカルアカウント、OAuth（Google / GitHub）、API トークン、GraphQL + REST API を備え、Langfuse、Graphiti、OpenTelemetry の可観測性を重ねられる。
- **評価。** `eval/` は決定論的実行と実モデル実行のためのケーススイート。`scripts/dev/scenarios-suite.json` は 20 シナリオのテストセット（ホットキーワード、構造化データ、フォーラム、PDF、画像、robots、アンチボット、SPA など）。

## アーキテクチャ

CrawlAGI は 4 層に分かれる：**L0 モデル**は判断だけを行い（`backend/pkg/providers/`）、**L1 ハーネス**は目標をツール呼び出しのラウンドに変え、コンテキスト、要約、リトライ、タイムアウトを担い（`pkg/providers/performer.go`、`pkg/tools/`、`pkg/crawl/`、`pkg/cast/`、`pkg/csum/`）、**L2 コントロールプレーン**は状態機械を PostgreSQL に置いてクラッシュした worker をデータベースから再構築し（`pkg/controller/`、`pkg/database/`、`migrations/`）、**L3 ドメイン**は収集の SOP——ロール、ツール、barrier のスキーマ（`pkg/templates/prompts/*.tmpl`、`pkg/tools/args.go`）である。L3 の変更は L1 に触れず、L1 の変更は収集ポリシーを実装しない。詳しくは [docs/architecture.md](docs/architecture.md) を参照。

## クイックスタート

Docker（Compose v2）、少なくとも 2 vCPU、4 GB のメモリ、約 20 GB のディスクが必要です。このスタックは Web UI を `https://localhost:8443` に公開し、ホストの Docker socket をマウントして、各収集キャンペーンが独自のサンドボックスを起動できるようにします。

1. `cp .env.example .env`。`.env` でデータベースの認証情報と少なくとも 1 つのモデルキーを設定し、`COOKIE_SIGNING_SALT` を変更する。`LLM_SERVER_URL` + `LLM_SERVER_KEY` で任意の OpenAI 互換エンドポイントを指せる。`LLM_SERVER_URLS` / `_KEYS` / `_MODELS` で複数のゲートウェイを設定する。
2. サンドボックスイメージを一度ビルドする：`bash scripts/build-sandbox.sh`（`crawlagi/toolbox:latest` をタグ付けする。Compose は代わりに取得しない）。
3. `docker compose up -d`。初回起動時に埋め込み migration が実行される。
4. [https://localhost:8443](https://localhost:8443) を開き、自己署名証明書を受け入れる。
5. `admin@crawlagi.com` / `admin` でログインする（ログインフォームは短い名前 `admin` も受け付ける）。初回ログインではパスワード変更を求められる。

## インターフェース言語

CrawlAGI の Web インターフェースは **简体中文、English、日本語、한국어、Español** の 5 言語を提供し、**既定は簡体字中国語**である。英語がソース言語で、すべての文言は `frontend/src/locales/en/` の下（領域ごとの JSON に分割）にあり、残り 4 つの言語バンドルはそのキー集合をそのまま持つ。`pnpm run i18n:check` はキーの欠落や余分を検出して止める。初回アクセスではブラウザー言語で選択し、一致しなければ中国語になる。選択は `localStorage` に保存され、サイドバーのアカウントメニューまたは **設定 → アカウント** で切り替えられる。`en` と `zh-CN` はエントリーバンドルに含まれ、`ja`、`ko`、`es` は最初に選択したときに読み込まれる。

## ドキュメントと開発

完全な設定は [`.env.example`](.env.example) と [`backend/docs/config.md`](backend/docs/config.md) に、デプロイは [docs/deployment.md](docs/deployment.md) に、ロールと出口契約は [docs/agents.md](docs/agents.md) に、ツール面は [docs/tools.md](docs/tools.md) に、テストと評価は [docs/testing.md](docs/testing.md) にあります。コマンド表（ビルド、テスト、プロバイダー／ツールの追加、コード生成）と、コード、コメント、スキーマの規則は [CLAUDE.md](CLAUDE.md) にあります。

```bash
cd backend && go test ./...                     # バックエンドのテスト
cd frontend && pnpm install && pnpm test       # フロントエンドの単体テスト
cd frontend && pnpm run typescript && pnpm run lint
```

## ライセンスと帰属

CrawlAGI は MIT ライセンスで配布され（[LICENSE](LICENSE) を参照）、[PentAGI](https://github.com/vxcontrol/pentagi) のフォークです。上流の著作権表示は `LICENSE` に、上流の条項はコードとともに [EULA.md](EULA.md) にあります。MIT ではない唯一の依存は VXControl Cloud SDK（AGPL-3.0 + 公式 PentAGI 例外）で、[NOTICE](NOTICE) を参照してください。
