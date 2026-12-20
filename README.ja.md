<p align="center">
  <img src="assets/logo.svg" alt="CrawlAGI" width="112">
</p>

<h1 align="center">CrawlAGI</h1>

<p align="center"><b>セルフホスト型のマルチエージェント自律ウェブ収集・ホットキーワード分析プラットフォーム：エージェントが収集キャンペーンを計画し、隔離された Docker サンドボックス内でクロールしてページを読み、構造化レコード、重み付きホットシグナル、収集レポートを届ける。</b></p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/github/license/LIRUILONGS/crawlagi" alt="ライセンス"></a>
  <a href="backend/go.mod"><img src="https://img.shields.io/github/go-mod/go-version/LIRUILONGS/crawlagi?filename=backend/go.mod" alt="Go"></a>
  <a href="https://liruilongs.github.io/crawlagi/"><img src="https://img.shields.io/badge/website-liruilongs.github.io%2Fcrawlagi-b2aeff" alt="ウェブサイト"></a>
  <img src="https://img.shields.io/badge/%E7%95%8C%E9%9D%A2-5%20%E7%A7%8D%E8%AF%AD%E8%A8%80-5d4fb9" alt="5 言語のインターフェース">
  <a href="https://github.com/LIRUILONGS/crawlagi/commits/main"><img src="https://img.shields.io/github/last-commit/LIRUILONGS/crawlagi" alt="最終コミット"></a>
</p>

<p align="center"><b>言語：</b> <a href="README.md">简体中文</a> · <a href="README.en.md">English</a> · <a href="README.ja.md">日本語</a> · <a href="README.ko.md">한국어</a> · <a href="README.es.md">Español</a></p>

<p align="center"><b>ナビゲーション：</b> <a href="https://liruilongs.github.io/crawlagi/">ウェブサイト</a> · <a href="#crawlagi-とは--従来のクローラーとの違い">CrawlAGI とは</a> · <a href="#アーキテクチャ">アーキテクチャ</a> · <a href="#インターフェース言語">インターフェース言語</a> · <a href="#クイックスタート">クイックスタート</a> · <a href="docs/">ドキュメント</a></p>

---

CrawlAGI は、自律的なウェブ収集とホットキーワード分析を行うセルフホスト型のマルチエージェントプラットフォームです。人間が対象サイトと収集目標を示すと、専門化された AI エージェントのチームがキャンペーンを計画し、隔離された Docker サンドボックス内で対象をクロールし、読んだページからキーワードとホットシグナルを抽出し、レポートを書きます。1 回の収集——コードと API では `flow`——は、セキュリティ評価と同じように、オペレーターによる 1 回の明示的な行為です。開始し、観察し、レポートを読む。CrawlAGI は [PentAGI](https://github.com/vxcontrol/pentagi)（MIT ライセンスのマルチエージェントペネトレーションテストプラットフォーム）のフォークであり、用途を「悪用」から「収集」へ転換しています。

## CrawlAGI とは / 従来のクローラーとの違い

| 従来のクローラー | CrawlAGI |
|---|---|
| サイトかマシンが音を上げるまでリンクをたどり続ける | サイトをできるだけ広く歩き、何を収集し、何をスキップし、なぜそうしたかを報告する |
| パイプラインがプログラムそのもの | エージェントがキャンペーンを計画し、`refiner` が各サブタスクの完了ごとに残りを再計画する |
| HTML の山を渡す | 正規 URL、コンテンツハッシュ、抜粋、キーワード、重み付きホットシグナルを備えたページを渡す |
| デフォルトで並列 | 1 ホストにつき 1 リクエストずつ、1 サブタスクずつ、1 キャンペーンずつ |

違いは取得ではなく、判断がどこに置かれるかにあります。どのソースを選ぶか、どのソースを信じるか、サンプルとして結論を出すのに十分な量はどれだけか、どの語が本当にホットか——これらは設定ファイルのオプションではなく、エージェントが下し、書き留める決定です。エンジンが残すのは暴走を止める上限だけで、本物の収集を制限しないほど高く設定されており、壊れたループが永遠に走ることはありません。締めくくりのレポートの主張はすべて、収集したページ——URL、ステータス、ハッシュ、抜粋、撮影した場合はスクリーンショットのパス——へ追跡できます。

意図的にやらないことも設計の一部です。スケジューラーも、定期的な再クロールも、キャンペーンをまたぐ重複排除も、永続的なランキングテーブルもありません。キャンペーンはオペレーターによる 1 回の明示的な行為であり、リズムが必要なものはプラットフォームの外に置き、REST API で駆動すべきです。

## アーキテクチャ

CrawlAGI は 4 つの層で構成されます。すべての変更はそのうちのちょうど 1 つに属し、層がその置き場所を決めます。この分割の理由は [docs/architecture.md](docs/architecture.md) にあります。

| 層 | 責務 | コード |
|---|---|---|
| **L0 — モデル** | 判断のみ：制御フローなし、リトライなし、状態なし。 | `backend/pkg/providers/` —— ベンダーごとに 1 つのドア、そのほとんどが `openaicompat` を通る OpenAI 形状 |
| **L1 — ハーネス** | 1 つの目標をツール呼び出しのラウンドに変え、コンテキスト、要約、リトライ、タイムアウトを担当する。 | `backend/pkg/providers/performer.go`、`backend/pkg/tools/`、`backend/pkg/crawl/`、`backend/pkg/cast/`、`backend/pkg/csum/` |
| **L2 — コントロールプレーン** | 状態機械は PostgreSQL にあり、プロセスがクラッシュするとワーカーはデータベースから再構築される。 | `backend/pkg/controller/`、`backend/pkg/database/`、`backend/migrations/sql/` |
| **L3 — ドメイン** | 収集の SOP：誰が何をするか、結果はどうなっているか、キャンペーンがいつ終わるか。 | `backend/pkg/templates/prompts/*.tmpl`、および `backend/pkg/tools/args.go` のツールと barrier のスキーマ |

この境界は構造の要です。L3 の変更が L1 の編集を必要とすることはなく、L1 の変更が収集ポリシーを実装することもありません。ある振る舞いをプロンプトで表現できるなら L3 に属し、*強制*する必要があるなら L1 に属します。役割とそれぞれの出口契約は [docs/agents.md](docs/agents.md)、ツールの面は [docs/tools.md](docs/tools.md) にあります。

各キャンペーンは 1 つのサンドボックスコンテナを持ち、[`docker/sandbox/Dockerfile`](docker/sandbox/Dockerfile) の収集ツールボックスイメージから構築されます。Python（`trafilatura`、`readability-lxml`、`jieba`、`pandas`）に加え、`curl`、`jq`、`ripgrep`、`sqlite3` と Node ランタイム。エージェントのシェル作業——および `coder` ロールが書く解析スクリプト——はそこで行われ、ホスト上では決して行われません。

キャンペーンは毎回同じ経路を通ります：

1. `createFlow`（GraphQL）または `POST /api/v1/flows`（REST）が目標と対象サイトの集合を保存する。
2. `primary_agent` が目標をタスクに分解し、`generator` が各タスクのサブタスクを生成し、`refiner` が各サブタスクの完了ごとに残りを再計画する。
3. サブタスクは 1 つずつ実行され、それぞれが専門家——通常は `crawler`、時には `searcher`、`coder`、`memorist`——に委譲される。
4. 専門家は `crawl` でサイトを歩き、`browser` で既知の URL を読むかスクリーンショットを撮り、`web_search` でソースを見つけ、`terminal` または `file` で取得した内容を解析する。すべてサンドボックス内。
5. すべての結果とツール出力は永続化され、`reporter` がチームが記録した内容からキャンペーンレポートを組み立てる。
6. 進捗は `backend/pkg/graph/subscriptions` の GraphQL サブスクリプションでブラウザに届く。

16 のロールがこれを担います：`primary_agent`、計画ペアの `generator`/`refiner`、専門家（`crawler`、`searcher`、`coder`、`installer`、`memorist`、`enricher`、`adviser`、`reflector`、`reporter`）、タスク後の `dataset_curator`、そして内部の `summarizer`、`tool_call_fixer`、`assistant`。各専門家は自分の barrier ツールを呼んで終わり、その呼び出しの検証済み payload が*まさに*呼び出し側との契約です。

## クイックスタート

Docker（Compose v2）、少なくとも 2 vCPU、4 GB のメモリ、約 20 GB のディスクが必要です。このスタックは Web UI を `https://localhost:8443` に公開し、ホストの Docker socket をマウントして、各キャンペーンが独自のサンドボックスコンテナを起動できるようにします。

1. 環境テンプレートをコピー：`cp .env.example .env`。
2. `.env` でデータベースの認証情報と少なくとも 1 つの LLM プロバイダーキーを設定し、`COOKIE_SIGNING_SALT` をサンプル値から変える。`CRAWLAGI_POSTGRES_USER`、`CRAWLAGI_POSTGRES_PASSWORD`、`CRAWLAGI_POSTGRES_DB` のデフォルトは `postgres`、`postgres`、`crawlagidb` で、Compose がそこから `DATABASE_URL` を組み立てる。モデルについては `OPEN_AI_KEY`、`ANTHROPIC_API_KEY`、`GEMINI_API_KEY`、`DEEPSEEK_API_KEY` のいずれかで足り、`LLM_SERVER_URL` と `LLM_SERVER_KEY` でプラットフォームを任意の OpenAI 互換エンドポイントに向けられる。プロバイダーが embedding モデルを必要とする場合は `EMBEDDING_PROVIDER` と `EMBEDDING_KEY` も設定する。
3. キャンペーンごとのサンドボックスイメージを 1 回ビルド：`bash scripts/build-sandbox.sh`。`DOCKER_DEFAULT_IMAGE_FOR_PENTEST` のデフォルト値である `crawlagi/toolbox:latest` をタグ付けし、Compose はあなたの代わりにプルしない。
4. スタックを起動：`docker compose up -d`。サービスは `crawlagi`、`pgvector`、`pgexporter`、`scraper` で、初回起動時に埋め込み migration が実行される。
5. [https://localhost:8443](https://localhost:8443) を開き、自己署名証明書を受け入れる。

シードされた管理者は `admin@crawlagi.com`、初期パスワードは `admin` で、初回ログイン時にパスワード変更を必須とするフラグが付いています。ログインフォームは同じアカウントの短い名前 `admin` も受け付けます。このレコードは [`backend/migrations/sql/20241026_115120_initial_state.sql`](backend/migrations/sql/20241026_115120_initial_state.sql) が挿入し、そこに保存された bcrypt ハッシュは `admin` のハッシュです。

アプリケーションイメージをプルせず自分でビルドする場合——`./scripts/build-image.sh` は `local/crawlagi:<revision-or-version>` をタグ付けする——`.env` の `CRAWLAGI_IMAGE` でそれを指し示してください。デフォルトの `liruilong/crawlagi:latest` はレジストリ参照だからです。

## インターフェース言語

Web インターフェースは **English、简体中文、日本語、한국어、Español** の 5 言語を提供します。英語がソース言語です。すべての UI 文字列は `frontend/src/locales/en/` の下にあり（エリアごとに JSON フラグメントが 1 つ）、残り 4 つのバンドルがそのキー集合をミラーします——`frontend/` で `pnpm run i18n:check` を実行すると、キーの欠落や余分がある場合に失敗します。**既定のインターフェース言語は簡体字中国語**です。初回アクセス時はブラウザー言語から選択し、一致しなければ中国語にフォールバックします、選択は `localStorage` に保存され、サイドバーのアカウントメニューまたは **設定 → アカウント** からいつでも変更できます。`en` と `zh-CN` はエントリバンドルに含まれ、`ja`、`ko`、`es` は初回選択時に読み込まれます。

## 設定

すべての設定は環境変数で、[`backend/pkg/config/config.go`](backend/pkg/config/config.go) の 1 つの `Config` 構造体に読み込まれます。注釈付きの完全な一覧は [`.env.example`](.env.example) と [`backend/docs/config.md`](backend/docs/config.md) にあります。以下は実際に動作を変えるものです。

**データベース**

| 変数 | デフォルト | 役割 |
|---|---|---|
| `CRAWLAGI_POSTGRES_USER` / `_PASSWORD` / `_DB` | `postgres` / `postgres` / `crawlagidb` | Compose が `DATABASE_URL` を組み立てるためだけの入力。アプリケーション自体は読まない |
| `DATABASE_URL` | `postgres://crawlagiuser:crawlagipass@pgvector:5432/crawlagidb?sslmode=disable` | 唯一の接続文字列。API、`sqlc`、`etester` が必要とする |
| `DATABASE_MAX_OPEN_CONNS` | `25` | プライマリデータベースの接続プール上限 |
| `DATABASE_VECTOR_MAX_CONNS` | `10` | pgvector ストアの接続プール上限 |

**LLM プロバイダー**

| 変数 | デフォルト | 役割 |
|---|---|---|
| `OPEN_AI_KEY` | *（空）* | OpenAI キー。`OPEN_AI_SERVER_URL` のデフォルトは `https://api.openai.com/v1` |
| `ANTHROPIC_API_KEY` | *（空）* | Anthropic キー。`ANTHROPIC_FEDERATION_*` 変数群による Workload Identity Federation も使える |
| `GEMINI_API_KEY` | *（空）* | Google Gemini キー |
| `DEEPSEEK_API_KEY` | *（空）* | DeepSeek キー。`DEEPSEEK_PROVIDER` はゲートウェイのモデル接頭辞を保持する |
| `OLLAMA_SERVER_URL` | *（空）* | ローカルまたはリモートの Ollama デーモン。`OLLAMA_SERVER_MODEL` がモデルを固定する |
| `LLM_SERVER_URL` / `_KEY` / `_MODEL` | *（空）* | 自作ゲートウェイを含む任意の OpenAI 互換エンドポイント |
| `EMBEDDING_PROVIDER` | `openai` | キャンペーンメモリ用の embedder。`EMBEDDING_URL` と `EMBEDDING_MODEL` がエンドポイントとモデルを上書きする |

ほかのベンダーのドア——GLM、Kimi、Qwen、MiniMax、Mistral、xAI、AWS Bedrock——も同じ `<NAME>_API_KEY`、`<NAME>_SERVER_URL`、`<NAME>_PROVIDER` の形に従います。正式な一覧は [`backend/pkg/providers/registry.go`](backend/pkg/providers/registry.go) の `providerRegistry` です。

**スクレイパー（scraper）**

| 変数 | デフォルト | 役割 |
|---|---|---|
| `SCRAPER_PRIVATE_URL` | *（アプリケーションでは空。Compose のデフォルトは `https://someuser:somepass@scraper/`、`.env.example` も同様）* | プライベートおよびループバック対象用のスクレイパー。パブリック対象のフォールバックでもある |
| `SCRAPER_PUBLIC_URL` | *（空）* | パブリック対象用のスクレイパー。空の場合はプライベート URL が両方を兼ねる |

DuckDuckGo はキー不要で、デフォルトで有効です。Google、Tavily、Firecrawl、Traversaal、Perplexity、SearXNG はそれぞれキーまたは URL が必要で、`web_search` がそれらを使えるようになります。

**クロール上限**

| パラメーター | デフォルト | 暴走上限 |
|---|---|---|
| `max_depth` | `3` | `10` |
| `max_pages` | `100` | `1000` |
| `delay_ms` | `1000` | 最小 `500` |

これらは `crawl` ツール呼び出しの引数であり、環境変数ではありません。上限を動かす `.env` のスイッチはなく、クランプは [`backend/pkg/crawl/budget.go`](backend/pkg/crawl/budget.go) にあります。この上限は制御不能なループを止めるためだけのもので、収集量を制限するためのものではありません。詳しくは[収集の仕組み](#収集の仕組み)を参照してください。

**サンドボックスイメージとエージェント上限**

| 変数 | デフォルト | 役割 |
|---|---|---|
| `DOCKER_DEFAULT_IMAGE_FOR_PENTEST` | `crawlagi/toolbox:latest` | 各キャンペーンサンドボックスの基になる収集ツールボックスイメージ。名前は上流からの名残 |
| `DOCKER_DEFAULT_IMAGE` | `debian:latest` | 選択モードが固定の場合に使うフォールバックワーカーイメージ |
| `DOCKER_IMAGE_SELECTION_MODE` | `llm` | `llm` はモデルにワーカーイメージを選ばせ、`fixed` は常にツールボックスを使う |
| `DOCKER_INSIDE` | `false` | ホストの Docker socket を各サンドボックスにマウントし、エージェントが子コンテナを起動できるようにする。実際の権限拡大であり、[`examples/guides/worker_node.md`](examples/guides/worker_node.md) に記載 |
| `MAX_GENERAL_AGENT_TOOL_CALLS` | `100` | 制限されないエージェントのツール呼び出し上限 |
| `MAX_LIMITED_AGENT_TOOL_CALLS` | `20` | 制限されたエージェントのツール呼び出し上限 |
| `TERMINAL_TOOL_TIMEOUT` | `1200` | terminal ツールが終了させるまでにシェルコマンドを実行できる最大秒数（ハード上限 10800） |
| `ASK_USER` | `false` | `ask` ツールを有効にし、エージェントが止まってオペレーターに質問できるようにする |

## 収集の仕組み

クローラーは 2 つのツールと 1 つのサンドボックスで収集します。`crawl` はサイトを歩き——シード、深さ、選んだページ数、コンテンツハッシュによる重複排除、robots オプション、ホストごとの遅延——スクリーンショットも撮れます。`browser` は既知の URL（JavaScript の重いページを含む）を読み、テキスト、リンク、またはスクリーンショットを返します。どちらも各キャンペーンのサンドボックス内で実行されます。`terminal` と `file` もそこにあり、クローラーは `curl` や `wget` を使うこともできますが、重複排除し、JavaScript をレンダリングし、スクリーンショットを記録する `crawl`/`browser` が推奨の経路です。

収集に割り当てはありません。`max_pages` のデフォルトは 100、`max_depth` は 3 で、唯一の上限（1000 ページ、深さ 10）は制御不能なループを止めるためであり、サイトをどこまで読めるかを決めるためではありません。`clamped` が返るのは、その暴走ブレーカーが作動したという意味です。クローラーが残す各ページには正規 URL と `content_hash` があり、スクリーンショットが有効ならスクリーンショットのパスも付きます。締めくくりの `collect_result` payload がレポートの材料です。

## 評価

`eval/run.sh` はしきい値付きの名前付きケース群を実行します。ページ、キーワード、レポートを必ず生み出すウォーク。`Disallow: /` のサイトでは**ゼロ**ページと `robots` スキップを生み出すこと。リンク発見をうまく通す静的フィクスチャー。デフォルトでは決定的（mock LLM）で、`LLM_SERVER_URL`/`LLM_SERVER_KEY`/`LLM_SERVER_MODEL` を設定すると実モデルを採点します。詳しくは [`docs/testing.md`](docs/testing.md#5-the-evaluation-suite) を参照してください。

## プロバイダーの追加

プロバイダーは意図的に統一された形をしています。ベンダーのドアは 1 つのディレクトリと 1 つのコンストラクターで、ハーネスがベンダー名を知ることはありません。[CLAUDE.md](CLAUDE.md) の「Adding a New LLM Provider」の節に従い、古いものではなく最近追加されたプロバイダーを写してください。

- 型を先に宣言する（ドアのコンストラクターが参照するため）：`backend/pkg/providers/provider/provider.go` の `Provider<Name>` と `DefaultProviderName<Name>` 定数、`AllProviderTypes` のエントリー、`ReasoningProvider()` の分類。
- `backend/pkg/config/config.go` に `<NAME>_API_KEY`、`<NAME>_SERVER_URL`、`<NAME>_PROVIDER` を追加し、`.env.example`、`docker-compose.yml`、`config_test.go` の `clearConfigEnv` リストに反映し、すべての認証情報を `GetSecretPatterns()` に加えてログやトランスクリプトでマスクする。
- goose migration を書き、`PROVIDER_TYPE` enum を作り直して `providers.type`、`flows.model_provider_type`、`assistants.model_provider_type` を指し直す。PostgreSQL はこの enum をその場で拡張できない。あとで `sqlc` を実行して `backend/pkg/database/` を再生成する。
- `backend/pkg/providers/<name>/` を作り、`config.yml`、`models.yml`、`<name>.go` を置き、`DefaultProviderConfig`、`BuildProviderConfig`、`DefaultModels`、`New` をエクスポートする。OpenAI 形状のベンダーはインターフェースを手で実装せず、`New` は `openaicompat.New(openaicompat.Spec{…})` を返す。
- 一致していなければならない 3 つのテーブルに登録する：`registry.go` の `providerRegistry`、`catalog.go` の `bundledCatalogs`、`routing.go` の `doorEndpoints`。1 つでも漏れると `backend/pkg/providers` のガードテストが失敗する。
- `backend/cmd/installer/wizard/` の下にインストーラー画面を追加し（スキップしても壊れはしないが、ウィザードがそのベンダーを提供しなくなる）、GraphQL の `ProviderType` enum 値と resolver の分岐、フロントエンドの `settings-providers.tsx` のラベルとアイコンを追加し、`pnpm run graphql:generate` を実行する。
- `backend/docs/config.md` と `backend/docs/database.md` に文書化する。ガードテスト `TestCatalog_ReadmeProviderSectionsMatchTheShippedConfig`（[`backend/pkg/providers/catalog_test.go`](backend/pkg/providers/catalog_test.go)）はこの README からもベンダー節を解析するので、ここでの 1 節は説明文ではなくテストの依存です。

## ツールの追加

ツールは `backend/pkg/tools/registry.go` で宣言され、`executor.go` でディスパッチされ、引数スキーマは `args.go` にあり、API と同じようにレビューされます。ツールは 3 種類です：**agent**（専門家に委譲し、その barrier の結果を待つ）、**barrier**（専門家チェーンの出口で、検証後に呼び出し側に見える）、**action**（プロセス内またはサンドボックスで作業する）。以下は [docs/tools.md](docs/tools.md) の「Adding a tool」の簡略版です。この変更が満たすべき規則は [CLAUDE.md](CLAUDE.md) にあります。

- `registry.go` でツールの名前と種類を決め、`args.go` に引数構造体と `jsonschema` タグを追加する。タグはモデルが見るものなので、公開 API と同じ基準でレビューする。
- handler を対応する `*_tools.go` に書き、それを公開すべき executor に接続する：収集アクションは `GetCrawlerExecutor`、他のロールが持つものはそれぞれの `Get*Executor`。ツールを誤ったロールに公開するのはポリシー変更であり、接続の詳細ではありません。crawler executor に接続されたツールは、クローラーの最初のターンから利用できます。
- 拒否経路もテストする：暴走クランプ、robots の拒否、ホスト外へのスキップ、deny されたパス。
- ツールがロールの返せるものを変えるなら、そのロールのプロンプトと barrier スキーマを同時に更新する。barrier の payload が*契約そのもの*であり、呼び出し側のプロンプトが期待を記述する。
- [docs/tools.md](docs/tools.md) に行を追加する。これは registry の人間が読める対応物です。

## テスト

**バックエンド**、`backend/` で：`go test ./...` がデフォルトのティアで、CI は `-race` 付きでも実行します。

```bash
go test ./...
```

別のティアは build tag の後ろにあり、タグなしでは見えません：

```bash
CRAWLAGI_TEST_DSN=postgres://… go test -p 1 -tags postgres ./pkg/database/... ./pkg/timezone/... ./migrations/
```

変数が設定されていないと失敗します。`-p 1` が必要なのは、各パッケージが 1 つのデータベースの各自のスキーマへ migration する一方、`pg_trgm` はデータベースごとに 1 回だけインストールされるためです。素の `go test ./...` では、ライブの依存を必要とするスイートが自分でスキップします（文タイムアウトスイートは `TEST_DATABASE_URL`、`pkg/docker` は Docker デーモンへの到達性を見る）。`-v` なしの実行はスキップを表示しないので、緑のデフォルト実行がそれらを実行したとは限りません。

**フロントエンド**、`frontend/` で：

```bash
pnpm test            # Vitest、単体テストと e2e/**/*.unit.test.ts 以下の構造的ゲート
pnpm run typescript  # tsc -b；ルート tsconfig は files: [] なので、tsc --noEmit は何も検査しない
```

**エンドツーエンド**、`E2E_TIER` で 3 ティアに分かれます：

```bash
pnpm e2e                                                    # mock（デフォルト）：プロダクションバンドル、cassette が応答
./e2e/tools/run-local-tier.sh                               # local：隔離スタック + mock LLM
E2E_TIER=stand E2E_BASE_URL=https://… pnpm e2e              # デプロイ済みの stand、@stand スモークのみ
pnpm e2e:visual                                             # ビジュアルスナップショット、固定コンテナー内のみ
```

mock ティアはバックエンドもキーもネットワークも不要で、PR のゲートです。local ティアは実エージェントループを mock LLM に対して実行します。stand ティアはデプロイ済みインスタンスの URL と認証情報が必要です。ビジュアルスナップショットは固定された Playwright コンテナー内でのみ生成します。ホストのピクセルが作るベースラインは CI と永遠に一致しないからです。受け入れ判定はパイプされたコマンドの終了コードではなく `e2e/test-results/.last-run.json` から読み、ハーネス、cassette、罠については [frontend/docs/e2e.md](frontend/docs/e2e.md) を参照してください。

## 開発

**バックエンド**、`backend/` で：

```bash
go mod download
go generate ./cmd/installer/files/            # 新規 clone ごとに 1 回、そこのリンクされたファイルを変更した後にも
go build -trimpath -o crawlagi ./cmd/crawlagi # バイナリーはバージョン "ce" を報告する
golangci-lint run --timeout=5m
```

報告されるバージョンが意味を持つバイナリーには、CI が渡す ldflags が必要です：`-ldflags "-X crawlagi/pkg/version.PackageVer=<ver> -X crawlagi/pkg/version.PackageRev=<short-sha>"`。

**フロントエンド**、`frontend/` で：

```bash
nvm use            # Node のバージョンは .nvmrc から。corepack は Node を管理しない
corepack enable    # Node のインストールごとに 1 回、package.json に固定された pnpm を有効にする
pnpm install
pnpm run dev       # http://localhost:8000；VITE_PORT、VITE_HOST、VITE_USE_HTTPS で上書き可能
pnpm run build
```

**イメージ**、リポジトリのルートで：

```bash
./scripts/build-image.sh     # アプリケーションイメージ、パイプラインと同じ方式でバージョンを刻印
bash scripts/build-sandbox.sh # キャンペーンごとのサンドボックスイメージ、ツールのスモークテスト付き
docker compose up -d          # スタック全体
```

Migration は `backend/migrations/sql/*.sql` にあり、バイナリーに埋め込まれ、起動時に goose が実行します——新しい migration は再起動ではなく再ビルドが必要で、失敗すると起動が中断されます。生成物はコミットされています：`schema.graphqls` を変更したら gqlgen を実行してから `pnpm run graphql:generate`、`backend/sqlc/models/*.sql` を変更したらライブの PostgreSQL に対して `sqlc generate`。完全なコマンド表と、テスト、コメント、スキーマの規則は [CLAUDE.md](CLAUDE.md) にあります。

## ライセンスと帰属

CrawlAGI は MIT ライセンスで配布されます——[LICENSE](LICENSE) を参照してください。これは [PentAGI](https://github.com/vxcontrol/pentagi) のフォークで、VXControl と PentAGI 開発チームが作った完全自律型のマルチエージェントペネトレーションテストプラットフォームです。上流の著作権表示は `LICENSE` に保たれ、上流の条項はコードとともに [EULA.md](EULA.md) にあります。エージェントランタイム、プロバイダー層、サンドボックスの配管、Web コンソールのほとんどは上流の成果で、ここでは書き直したのではなく用途を転換しています。

[NOTICE](NOTICE) は MIT ではない唯一の依存——VXControl Cloud SDK——を記録しています。上流はこれを AGPL-3.0 と公式 PentAGI プロジェクト向けの例外でライセンスしています。このツリーを基にリリースするなら、先に読んでください。
