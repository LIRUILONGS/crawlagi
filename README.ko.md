<p align="center">
  <img src="assets/logo.svg" alt="CrawlAGI" width="112">
</p>

<h1 align="center">CrawlAGI</h1>

<p align="center"><b>셀프 호스팅 멀티 에이전트 자율 웹 수집 및 핫 키워드 분석 플랫폼: 에이전트가 수집 캠페인을 계획하고, 격리된 Docker 샌드박스 안에서 크롤링하고 페이지를 읽은 뒤, 구조화된 레코드와 가중치가 있는 핫 시그널, 수집 보고서를 제공합니다.</b></p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/github/license/LIRUILONGS/crawlagi" alt="라이선스"></a>
  <a href="backend/go.mod"><img src="https://img.shields.io/github/go-mod/go-version/LIRUILONGS/crawlagi?filename=backend/go.mod" alt="Go"></a>
  <a href="https://liruilongs.github.io/crawlagi/"><img src="https://img.shields.io/badge/website-liruilongs.github.io%2Fcrawlagi-b2aeff" alt="웹사이트"></a>
  <img src="https://img.shields.io/badge/%E7%95%8C%E9%9D%A2-5%20%E7%A7%8D%E8%AF%AD%E8%A8%80-5d4fb9" alt="5개 언어 인터페이스">
  <a href="https://github.com/LIRUILONGS/crawlagi/commits/main"><img src="https://img.shields.io/github/last-commit/LIRUILONGS/crawlagi" alt="최신 커밋"></a>
</p>

<p align="center"><b>언어:</b> <a href="README.md">简体中文</a> · <a href="README.en.md">English</a> · <a href="README.ja.md">日本語</a> · <a href="README.ko.md">한국어</a> · <a href="README.es.md">Español</a></p>

<p align="center"><b>내비게이션:</b> <a href="https://liruilongs.github.io/crawlagi/">웹사이트</a> · <a href="#crawlagi란-무엇인가--기존-크롤러와의-차이">CrawlAGI란 무엇인가</a> · <a href="#아키텍처">아키텍처</a> · <a href="#인터페이스-언어">인터페이스 언어</a> · <a href="#빠른-시작">빠른 시작</a> · <a href="docs/">문서</a></p>

---

CrawlAGI는 자율 웹 수집과 핫 키워드 분석을 수행하는 셀프 호스팅 멀티 에이전트 플랫폼입니다. 사람이 대상 사이트와 수집 목표를 제시하면 전문화된 AI 에이전트 팀이 캠페인을 계획하고, 격리된 Docker 샌드박스에서 대상을 크롤링하고, 읽은 페이지에서 키워드와 핫 시그널을 추출한 뒤 보고서를 작성합니다. 한 번의 수집——코드와 API에서는 `flow`——은 보안 평가와 마찬가지로 운영자의 명시적인 행동 한 번입니다. 시작하고, 지켜보고, 보고서를 읽습니다. CrawlAGI는 [PentAGI](https://github.com/vxcontrol/pentagi)(MIT 라이선스 멀티 에이전트 침투 테스트 플랫폼)의 포크로, 용도를 "악용"에서 "수집"으로 바꿨습니다.

## CrawlAGI란 무엇인가 / 기존 크롤러와의 차이

| 기존 크롤러 | CrawlAGI |
|---|---|
| 사이트나 머신이 포기할 때까지 링크를 따라 계속 간다 | 사이트를 최대한 훑고, 무엇을 수집했고 무엇을 건너뛰었으며 왜 그랬는지 보고한다 |
| 파이프라인이 곧 프로그램이다 | 에이전트가 캠페인을 계획하고, `refiner`가 각 하위 작업이 끝날 때마다 남은 부분을 다시 계획한다 |
| HTML 더미를 준다 | 정규 URL, 콘텐츠 해시, 발췌, 키워드, 가중치가 있는 핫 시그널을 갖춘 페이지를 준다 |
| 기본값으로 병렬 | 호스트당 한 번에 요청 하나, 하위 작업은 한 번에 하나, 캠페인은 한 번에 하나 |

차이는 가져오기가 아니라 판단이 어디에 있는지입니다. 어떤 소스를 고르고, 어떤 소스를 믿고, 표본이 결론을 내리기에 얼마나 커야 하고, 어떤 단어가 실제로 핫한지는 에이전트가 내리고 기록하는 결정이지 설정 파일의 옵션이 아닙니다. 엔진이 남기는 것은 폭주 상한뿐이며, 실제 수집을 제한하지 않을 만큼 높고, 망가진 루프가 영원히 돌 수 없게 합니다. 마무리 보고서의 모든 주장은 수집한 페이지——URL, 상태, 해시, 발췌, 캡처했다면 스크린샷 경로——로 추적됩니다.

의도적으로 하지 않는 것도 설계의 일부입니다: 스케줄러도, 주기적 재크롤링도, 캠페인 간 중복 제거도, 영구 랭킹 테이블도 없습니다. 캠페인은 운영자의 명시적인 행동 한 번이며, 리듬이 필요한 것은 플랫폼 밖에 두고 REST API로 구동해야 합니다.

## 아키텍처

CrawlAGI는 네 계층으로 구성됩니다. 모든 변경은 그중 정확히 한 계층에 속하고, 계층이 어디에 둘지를 결정합니다. 이 분할의 이유는 [docs/architecture.md](docs/architecture.md)에 있습니다.

| 계층 | 책임 | 코드 |
|---|---|---|
| **L0 — 모델** | 판단만: 제어 흐름 없음, 재시도 없음, 상태 없음. | `backend/pkg/providers/` —— 벤더당 도어 하나, 대부분은 `openaicompat`을 통과하는 OpenAI 형태 |
| **L1 — 하네스** | 한 목표를 도구 호출 라운드로 바꾸고 컨텍스트, 요약, 재시도, 타임아웃을 담당한다. | `backend/pkg/providers/performer.go`, `backend/pkg/tools/`, `backend/pkg/crawl/`, `backend/pkg/cast/`, `backend/pkg/csum/` |
| **L2 — 컨트롤 플레인** | 상태 머신은 PostgreSQL에 있고, 프로세스가 크래시하면 워커는 데이터베이스에서 재구성된다. | `backend/pkg/controller/`, `backend/pkg/database/`, `backend/migrations/sql/` |
| **L3 — 도메인** | 수집 SOP: 누가 무엇을 하는지, 결과는 어떻게 생겼는지, 캠페인은 언제 끝나는지. | `backend/pkg/templates/prompts/*.tmpl`, 그리고 `backend/pkg/tools/args.go`의 도구 및 barrier 스키마 |

이 경계는 구조를 떠받칩니다. L3 변경은 L1 수정을 필요로 하지 않고, L1 변경은 수집 정책을 인코딩하지 않습니다. 어떤 동작을 프롬프트로 표현할 수 있으면 L3에 속하고, *강제*해야 하면 L1에 속합니다. 역할과 각자의 출구 계약은 [docs/agents.md](docs/agents.md), 도구 표면은 [docs/tools.md](docs/tools.md)에 있습니다.

각 캠페인은 샌드박스 컨테이너 하나를 소유하며, [`docker/sandbox/Dockerfile`](docker/sandbox/Dockerfile)의 수집 도구 상자 이미지로 빌드됩니다. Python(`trafilatura`, `readability-lxml`, `jieba`, `pandas`)과 `curl`, `jq`, `ripgrep`, `sqlite3`, Node 런타임이 들어 있습니다. 에이전트의 셸 작업——그리고 `coder` 역할이 작성하는 파싱 스크립트——은 그곳에서 수행되며, 호스트에서는 절대 수행되지 않습니다.

캠페인은 매번 같은 경로를 갑니다:

1. `createFlow`(GraphQL) 또는 `POST /api/v1/flows`(REST)가 목표와 대상 사이트 집합을 저장한다.
2. `primary_agent`가 목표를 작업으로 분해하고, `generator`가 각 작업의 하위 작업을 만들며, `refiner`가 각 하위 작업이 끝날 때마다 남은 부분을 다시 계획한다.
3. 하위 작업은 한 번에 하나씩 실행되며, 각각 전문가에게 위임된다. 보통 `crawler`, 때로는 `searcher`, `coder`, `memorist`.
4. 전문가는 `crawl`로 사이트를 훑고, `browser`로 알려진 URL을 읽거나 스크린샷을 찍고, `web_search`로 소스를 찾고, `terminal` 또는 `file`로 가져온 내용을 파싱한다. 모두 샌드박스 안에서 일어난다.
5. 모든 결과와 도구 출력은 저장되며, `reporter`가 팀이 기록한 내용으로 캠페인 보고서를 조립한다.
6. 진행 상황은 `backend/pkg/graph/subscriptions`의 GraphQL 구독을 통해 브라우저에 전달된다.

열여섯 역할이 이 일을 맡습니다: `primary_agent`, 계획 쌍 `generator`/`refiner`, 전문가(`crawler`, `searcher`, `coder`, `installer`, `memorist`, `enricher`, `adviser`, `reflector`, `reporter`), 작업 후의 `dataset_curator`, 그리고 내부의 `summarizer`, `tool_call_fixer`, `assistant`. 각 전문가는 자기의 barrier 도구를 호출하며 끝나고, 그 호출의 검증된 payload가 *바로* 호출자와의 계약입니다.

## 빠른 시작

Docker(Compose v2), 최소 2 vCPU, 4 GB 메모리, 약 20 GB 디스크가 필요합니다. 이 스택은 웹 UI를 `https://localhost:8443`에 게시하고, 호스트 Docker socket을 마운트해 각 캠페인이 자체 샌드박스 컨테이너를 띄울 수 있게 합니다.

1. 환경 템플릿 복사: `cp .env.example .env`.
2. `.env`에서 데이터베이스 자격 증명과 최소 하나의 LLM 프로바이더 키를 설정하고, `COOKIE_SIGNING_SALT`를 예시 값에서 바꾼다. `CRAWLAGI_POSTGRES_USER`, `CRAWLAGI_POSTGRES_PASSWORD`, `CRAWLAGI_POSTGRES_DB`의 기본값은 `postgres`, `postgres`, `crawlagidb`이며 Compose가 이들로 `DATABASE_URL`을 조립한다. 모델은 `OPEN_AI_KEY`, `ANTHROPIC_API_KEY`, `GEMINI_API_KEY`, `DEEPSEEK_API_KEY` 중 하나면 충분하고, `LLM_SERVER_URL`과 `LLM_SERVER_KEY`로 플랫폼을 임의의 OpenAI 호환 엔드포인트로 돌릴 수 있다. 프로바이더에 임베딩 모델이 필요하면 `EMBEDDING_PROVIDER`와 `EMBEDDING_KEY`도 설정한다.
3. 캠페인별 샌드박스 이미지를 한 번 빌드: `bash scripts/build-sandbox.sh`. `DOCKER_DEFAULT_IMAGE_FOR_PENTEST`의 기본값인 `crawlagi/toolbox:latest`를 태그하며, Compose가 대신 받아오지 않는다.
4. 스택 시작: `docker compose up -d`. 서비스는 `crawlagi`, `pgvector`, `pgexporter`, `scraper`이며, 첫 시작 시 내장 migration이 실행된다.
5. [https://localhost:8443](https://localhost:8443)을 열고 자체 서명 인증서를 수락한다.

시드된 관리자는 `admin@crawlagi.com`, 초기 비밀번호는 `admin`이며, 첫 로그인 때 비밀번호를 변경해야 한다는 플래그가 붙어 있습니다. 로그인 폼은 같은 계정의 짧은 이름 `admin`도 받습니다. 이 레코드는 [`backend/migrations/sql/20241026_115120_initial_state.sql`](backend/migrations/sql/20241026_115120_initial_state.sql)이 삽입하며, 그 안에 저장된 bcrypt 해시는 `admin`의 해시입니다.

애플리케이션 이미지를 받아오지 않고 직접 빌드한다면——`./scripts/build-image.sh`는 `local/crawlagi:<revision-or-version>`을 태그한다——`.env`의 `CRAWLAGI_IMAGE`로 그것을 가리키세요. 기본 `liruilong/crawlagi:latest`는 레지스트리 참조이기 때문입니다.

## 인터페이스 언어

웹 인터페이스는 **English, 简体中文, 日本語, 한국어, Español** 다섯 언어로 제공됩니다. 영어가 원본 언어입니다. 모든 UI 문자열은 `frontend/src/locales/en/` 아래에 있고(영역별 JSON 조각 하나), 나머지 네 개 언어 팩은 그 키 집합을 그대로 비춥니다——`frontend/`에서 `pnpm run i18n:check`를 실행하면 키가 빠지거나 남으면 실패합니다. **기본 인터페이스 언어는 중국어(简体中文)입니다.** 첫 방문 시 브라우저 언어로 선택하며, 일치하는 것이 없으면 중국어로 떨어집니다, 선택은 `localStorage`에 저장되고 사이드바의 계정 메뉴나 **설정 → 계정**에서 언제든 바꿀 수 있습니다. `en`과 `zh-CN`은 엔트리 번들에 포함되고, `ja`, `ko`, `es`는 처음 선택할 때 내려받습니다.

## 설정

모든 설정은 환경 변수이며 [`backend/pkg/config/config.go`](backend/pkg/config/config.go)의 하나의 `Config` 구조체로 읽힙니다. 주석이 달린 전체 목록은 [`.env.example`](.env.example)과 [`backend/docs/config.md`](backend/docs/config.md)에 있습니다. 아래는 실제로 동작을 바꾸는 것들입니다.

**데이터베이스**

| 변수 | 기본값 | 역할 |
|---|---|---|
| `CRAWLAGI_POSTGRES_USER` / `_PASSWORD` / `_DB` | `postgres` / `postgres` / `crawlagidb` | Compose가 `DATABASE_URL`을 조립할 때만 쓰는 입력. 애플리케이션 자체는 읽지 않는다 |
| `DATABASE_URL` | `postgres://crawlagiuser:crawlagipass@pgvector:5432/crawlagidb?sslmode=disable` | 유일한 연결 문자열. API와 `sqlc`, `etester`가 필요로 한다 |
| `DATABASE_MAX_OPEN_CONNS` | `25` | 기본 데이터베이스 연결 풀 상한 |
| `DATABASE_VECTOR_MAX_CONNS` | `10` | pgvector 저장소의 연결 풀 상한 |

**LLM 프로바이더**

| 변수 | 기본값 | 역할 |
|---|---|---|
| `OPEN_AI_KEY` | *(비어 있음)* | OpenAI 키. `OPEN_AI_SERVER_URL`의 기본값은 `https://api.openai.com/v1` |
| `ANTHROPIC_API_KEY` | *(비어 있음)* | Anthropic 키. `ANTHROPIC_FEDERATION_*` 변수 묶음으로 Workload Identity Federation을 쓸 수도 있다 |
| `GEMINI_API_KEY` | *(비어 있음)* | Google Gemini 키 |
| `DEEPSEEK_API_KEY` | *(비어 있음)* | DeepSeek 키. `DEEPSEEK_PROVIDER`가 게이트웨이의 모델 접두사를 담는다 |
| `OLLAMA_SERVER_URL` | *(비어 있음)* | 로컬 또는 원격 Ollama 데몬. `OLLAMA_SERVER_MODEL`이 모델을 고정한다 |
| `LLM_SERVER_URL` / `_KEY` / `_MODEL` | *(비어 있음)* | 자체 게이트웨이를 포함한 임의의 OpenAI 호환 엔드포인트 |
| `EMBEDDING_PROVIDER` | `openai` | 캠페인 메모리용 embedder. `EMBEDDING_URL`과 `EMBEDDING_MODEL`이 엔드포인트와 모델을 덮어쓴다 |

다른 벤더 도어——GLM, Kimi, Qwen, MiniMax, Mistral, xAI, AWS Bedrock——도 같은 `<NAME>_API_KEY`, `<NAME>_SERVER_URL`, `<NAME>_PROVIDER` 형태를 따릅니다. 권위 있는 목록은 [`backend/pkg/providers/registry.go`](backend/pkg/providers/registry.go)의 `providerRegistry`입니다.

**스크래퍼(scraper)**

| 변수 | 기본값 | 역할 |
|---|---|---|
| `SCRAPER_PRIVATE_URL` | *(애플리케이션에서는 비어 있음. Compose 기본값은 `https://someuser:somepass@scraper/`이며 `.env.example`도 같음)* | 비공개 및 루프백 대상용 스크래퍼. 공개 대상의 폴백이기도 하다 |
| `SCRAPER_PUBLIC_URL` | *(비어 있음)* | 공개 대상용 스크래퍼. 비어 있으면 비공개 URL이 둘 다 담당한다 |

DuckDuckGo는 키가 필요 없고 기본으로 활성화됩니다. Google, Tavily, Firecrawl, Traversaal, Perplexity, SearXNG는 각자 키나 URL이 있어야 `web_search`가 쓸 수 있습니다.

**크롤 상한**

| 매개변수 | 기본값 | 폭주 상한 |
|---|---|---|
| `max_depth` | `3` | `10` |
| `max_pages` | `100` | `1000` |
| `delay_ms` | `1000` | 최소 `500` |

이들은 `crawl` 도구 호출의 인자이지 환경 변수가 아닙니다. 상한을 옮기는 `.env` 스위치는 없고, 클램프는 [`backend/pkg/crawl/budget.go`](backend/pkg/crawl/budget.go)에 있습니다. 이 상한은 폭주 루프를 막기 위한 것일 뿐 수집량을 제한하려는 것이 아닙니다. [수집은 어떻게 동작하는가](#수집은-어떻게-동작하는가)를 참고하세요.

**샌드박스 이미지와 에이전트 상한**

| 변수 | 기본값 | 역할 |
|---|---|---|
| `DOCKER_DEFAULT_IMAGE_FOR_PENTEST` | `crawlagi/toolbox:latest` | 각 캠페인 샌드박스가 빌드되는 수집 도구 상자 이미지. 이름은 업스트림에서 남은 것 |
| `DOCKER_DEFAULT_IMAGE` | `debian:latest` | 선택 모드가 고정일 때 쓰는 폴백 워커 이미지 |
| `DOCKER_IMAGE_SELECTION_MODE` | `llm` | `llm`은 모델이 워커 이미지를 고르게 하고, `fixed`는 항상 도구 상자를 쓴다 |
| `DOCKER_INSIDE` | `false` | 호스트 Docker socket을 각 샌드박스에 마운트해 에이전트가 자식 컨테이너를 띄울 수 있게 한다. 실제 권한 상승이며 [`examples/guides/worker_node.md`](examples/guides/worker_node.md)에 설명되어 있다 |
| `MAX_GENERAL_AGENT_TOOL_CALLS` | `100` | 제한 없는 에이전트의 도구 호출 상한 |
| `MAX_LIMITED_AGENT_TOOL_CALLS` | `20` | 제한된 에이전트의 도구 호출 상한 |
| `TERMINAL_TOOL_TIMEOUT` | `1200` | terminal 도구가 끊기 전에 셸 명령이 실행될 수 있는 최대 초(하드 상한 10800) |
| `ASK_USER` | `false` | `ask` 도구를 열어 에이전트가 멈추고 운영자에게 질문할 수 있게 한다 |

## 수집은 어떻게 동작하는가

크롤러는 두 도구와 샌드박스 하나로 수집합니다. `crawl`은 사이트를 훑고——시드, 깊이, 고른 페이지 수, 콘텐츠 해시 기준 중복 제거, robots 옵션, 호스트별 지연——스크린샷도 찍을 수 있습니다. `browser`는 알려진 URL 하나를 읽고, JavaScript가 많은 페이지를 포함하며, 텍스트, 링크 또는 스크린샷을 반환합니다. 둘 다 각 캠페인의 샌드박스 안에서 실행됩니다. `terminal`과 `file`도 그곳에 있고, 크롤러가 `curl`이나 `wget`을 쓸 수도 있지만 중복 제거하고 JavaScript를 렌더링하며 스크린샷을 기록하는 `crawl`/`browser`가 권장 경로입니다.

수집에는 할당량이 없습니다. `max_pages` 기본값은 100, `max_depth`는 3이고, 유일한 상한(1000페이지, 깊이 10)은 폭주 루프를 막기 위한 것이지 사이트를 얼마나 읽을 수 있는지 정하기 위한 것이 아닙니다. `clamped`가 반환된다면 그 폭주 차단기가 작동했다는 뜻입니다. 크롤러가 남기는 모든 페이지에는 정규 URL과 `content_hash`가 있으며, 스크린샷이 켜져 있으면 스크린샷 경로도 있습니다. 마무리 `collect_result` payload가 보고서의 원료입니다.

## 평가

`eval/run.sh`는 임계값이 있는 이름 붙은 케이스 묶음을 실행합니다. 페이지, 키워드, 보고서를 반드시 만들어야 하는 워크스루, `Disallow: /` 사이트에서는 **0** 페이지와 `robots` 스킵이 나와야 하고, 정적 fixture는 링크 발견을 끝까지 통과해야 합니다. 기본값은 결정적(mock LLM)이며, `LLM_SERVER_URL`/`LLM_SERVER_KEY`/`LLM_SERVER_MODEL`을 설정하면 실제 모델을 채점합니다. [`docs/testing.md`](docs/testing.md#5-the-evaluation-suite)를 참고하세요.

## 프로바이더 추가

프로바이더는 의도적으로 균일한 모양입니다. 벤더 도어는 디렉터리 하나와 생성자 하나이고, 하네스는 벤더 이름을 결코 알지 못합니다. [CLAUDE.md](CLAUDE.md)의 "Adding a New LLM Provider" 절을 따르고, 오래된 것이 아니라 최근에 추가된 프로바이더를 베끼세요.

- 타입을 먼저 선언합니다. 도어의 생성자가 이를 참조하기 때문입니다: `backend/pkg/providers/provider/provider.go`의 `Provider<Name>`과 `DefaultProviderName<Name>` 상수, `AllProviderTypes` 항목, `ReasoningProvider()` 분류.
- `backend/pkg/config/config.go`에 `<NAME>_API_KEY`, `<NAME>_SERVER_URL`, `<NAME>_PROVIDER`를 추가하고 `.env.example`, `docker-compose.yml`, `config_test.go`의 `clearConfigEnv` 목록에 반영한 뒤, 모든 자격 증명을 `GetSecretPatterns()`에 넣어 로그와 트랜스크립트에서 가린다.
- goose migration을 작성해 `PROVIDER_TYPE` enum을 다시 만들고 `providers.type`, `flows.model_provider_type`, `assistants.model_provider_type`을 다시 가리키게 합니다. PostgreSQL은 이 enum을 제자리에서 확장하지 못합니다. 그다음 `sqlc`를 실행해 `backend/pkg/database/`를 재생성합니다.
- `backend/pkg/providers/<name>/`을 만들고 `config.yml`, `models.yml`, `<name>.go`를 두어 `DefaultProviderConfig`, `BuildProviderConfig`, `DefaultModels`, `New`를 내보냅니다. OpenAI 형태의 벤더는 인터페이스를 손으로 구현하지 않습니다. `New`는 `openaicompat.New(openaicompat.Spec{…})`를 반환합니다.
- 반드시 일치해야 하는 세 테이블에 등록합니다: `registry.go`의 `providerRegistry`, `catalog.go`의 `bundledCatalogs`, `routing.go`의 `doorEndpoints`. 하나라도 빠지면 `backend/pkg/providers`의 가드 테스트가 실패합니다.
- `backend/cmd/installer/wizard/` 아래에 설치 프로그램 화면을 추가하고(건너뛰어도 망가지지는 않지만 마법사가 그 벤더를 절대 제시하지 않습니다), GraphQL의 `ProviderType` enum 값과 resolver 분기, 프런트엔드 `settings-providers.tsx`의 라벨과 아이콘을 추가한 뒤 `pnpm run graphql:generate`를 실행합니다.
- `backend/docs/config.md`와 `backend/docs/database.md`에 문서화합니다. 가드 테스트 `TestCatalog_ReadmeProviderSectionsMatchTheShippedConfig`([`backend/pkg/providers/catalog_test.go`](backend/pkg/providers/catalog_test.go))가 이 README에서도 벤더 절을 파싱하므로, 여기의 절은 설명 문장이 아니라 테스트 의존성입니다.

## 도구 추가

도구는 `backend/pkg/tools/registry.go`에서 선언되고 `executor.go`에서 디스패치되며, 인자 스키마는 `args.go`에 있고 API처럼 검토됩니다. 도구는 세 종류입니다: **agent**(전문가에게 위임하고 barrier 결과를 기다림), **barrier**(전문가 체인의 출구로, 검증된 뒤에 호출자에게 보임), **action**(프로세스 안이나 샌드박스에서 작업함). 아래는 [docs/tools.md](docs/tools.md)의 "Adding a tool"을 줄인 것이며, 이 변경이 만족해야 하는 규칙은 [CLAUDE.md](CLAUDE.md)에 있습니다.

- `registry.go`에서 도구의 이름과 종류를 정하고 `args.go`에 인자 구조체와 `jsonschema` 태그를 추가합니다. 태그는 모델이 보는 것이므로 공개 API와 같은 기준으로 검토합니다.
- handler를 해당하는 `*_tools.go`에 작성하고, 노출해야 하는 executor에 연결합니다: 수집 동작은 `GetCrawlerExecutor`, 다른 역할이 소유한 것은 각자의 `Get*Executor`입니다. 도구를 잘못된 역할에 노출하는 것은 연결 세부 사항이 아니라 정책 변경입니다. crawler executor에 연결된 도구는 크롤러의 첫 턴부터 사용할 수 있습니다.
- 거부 경로도 테스트합니다: 폭주 클램프, robots 거부, 호스트 밖 스킵, deny된 경로.
- 도구가 역할이 돌려줄 수 있는 것을 바꾼다면 그 역할의 프롬프트와 barrier 스키마를 함께 갱신합니다. barrier payload가 *계약 그 자체*이고, 호출자의 프롬프트가 기대 사항을 기술합니다.
- [docs/tools.md](docs/tools.md)에 행을 추가합니다. 이는 registry의 사람이 읽는 대응물입니다.

## 테스트

**백엔드**, `backend/`에서: `go test ./...`가 기본 단계이고 CI는 `-race`로도 실행합니다.

```bash
go test ./...
```

다른 한 단계는 build tag 뒤에 있어 태그 없이는 보이지 않습니다:

```bash
CRAWLAGI_TEST_DSN=postgres://… go test -p 1 -tags postgres ./pkg/database/... ./pkg/timezone/... ./migrations/
```

변수가 설정되어 있지 않으면 실패합니다. `-p 1`이 필요한 이유는 각 패키지가 하나의 데이터베이스 안 자기 스키마로 migration하는 반면 `pg_trgm`은 데이터베이스마다 한 번만 설치되기 때문입니다. 평범한 `go test ./...`에서는 라이브 의존성이 필요한 스위트가 스스로 건너뜁니다(statement 타임아웃 스위트는 `TEST_DATABASE_URL`, `pkg/docker`는 Docker 데몬 도달 가능성을 봅니다). 그리고 `-v` 없는 실행은 skip을 출력하지 않습니다——따라서 초록색 기본 실행이 그것들이 돌았다는 뜻은 아닙니다.

**프런트엔드**, `frontend/`에서:

```bash
pnpm test            # Vitest, 단위 테스트와 e2e/**/*.unit.test.ts 아래의 구조적 게이트
pnpm run typescript  # tsc -b; 루트 tsconfig는 files: []라서 tsc --noEmit은 아무것도 검사하지 않음
```

**엔드 투 엔드**, `E2E_TIER`로 세 단계:

```bash
pnpm e2e                                                    # mock(기본): 프로덕션 번들, cassette 응답
./e2e/tools/run-local-tier.sh                               # local: 격리된 스택 + mock LLM
E2E_TIER=stand E2E_BASE_URL=https://… pnpm e2e              # 배포된 stand, @stand 스모크만
pnpm e2e:visual                                             # 시각 스냅샷, 고정된 컨테이너에서만
```

mock 단계는 백엔드도 키도 네트워크도 필요 없고 PR의 관문입니다. local 단계는 mock LLM 상대로 실제 에이전트 루프를 돌립니다. stand 단계는 배포된 인스턴스의 URL과 자격 증명이 필요합니다. 시각 스냅샷은 고정된 Playwright 컨테이너 안에서만 생성합니다. 호스트의 픽셀은 CI가 절대 맞출 수 없는 기준선을 만들기 때문입니다. 수용 판정은 파이프된 명령의 종료 코드가 아니라 `e2e/test-results/.last-run.json`에서 읽고, 하네스와 cassette, 함정은 [frontend/docs/e2e.md](frontend/docs/e2e.md)를 참고하세요.

## 개발

**백엔드**, `backend/`에서:

```bash
go mod download
go generate ./cmd/installer/files/            # 새 clone마다 한 번, 그곳의 링크된 파일을 바꾼 뒤에도
go build -trimpath -o crawlagi ./cmd/crawlagi # 바이너리는 버전 "ce"를 보고
golangci-lint run --timeout=5m
```

버전 보고가 의미 있는 빌드에는 CI가 넘기는 ldflags가 필요합니다: `-ldflags "-X crawlagi/pkg/version.PackageVer=<ver> -X crawlagi/pkg/version.PackageRev=<short-sha>"`.

**프런트엔드**, `frontend/`에서:

```bash
nvm use            # Node 버전은 .nvmrc에서; corepack은 Node를 관리하지 않음
corepack enable    # Node 설치마다 한 번, package.json에 고정된 pnpm을 활성화
pnpm install
pnpm run dev       # http://localhost:8000; VITE_PORT, VITE_HOST, VITE_USE_HTTPS로 덮어쓸 수 있음
pnpm run build
```

**이미지**, 저장소 루트에서:

```bash
./scripts/build-image.sh     # 애플리케이션 이미지, 파이프라인이 버전을 찍는 방식대로
bash scripts/build-sandbox.sh # 캠페인별 샌드박스 이미지, 도구 스모크 테스트 포함
docker compose up -d          # 전체 스택
```

Migrations는 `backend/migrations/sql/*.sql`에 있고 바이너리에 내장되어 시작 시 goose가 실행합니다——새 migration은 재시작이 아니라 재빌드가 필요하며, 실패하면 부팅이 중단됩니다. 생성물은 커밋됩니다: `schema.graphqls`를 바꾸면 gqlgen을 실행한 뒤 `pnpm run graphql:generate`; `backend/sqlc/models/*.sql`을 바꾸면 라이브 PostgreSQL을 상대로 `sqlc generate`. 전체 명령 표와 테스트, 주석, 스키마 규칙은 [CLAUDE.md](CLAUDE.md)에 있습니다.

## 라이선스와 출처

CrawlAGI는 MIT 라이선스로 배포됩니다——[LICENSE](LICENSE)를 참고하세요. 이는 [PentAGI](https://github.com/vxcontrol/pentagi)의 포크이며, VXControl과 PentAGI 개발 팀이 만든 완전 자율 멀티 에이전트 침투 테스트 플랫폼입니다. 업스트림 저작권 고지는 `LICENSE`에 보존되고, 업스트림 조건은 코드와 함께 [EULA.md](EULA.md)에 있습니다. 에이전트 런타임, 프로바이더 계층, 샌드박스 배관, 웹 콘솔의 거의 전부는 업스트림 작업이며, 여기서는 다시 쓰는 대신 용도를 바꿨습니다.

[NOTICE](NOTICE)는 MIT가 아닌 유일한 의존성인 VXControl Cloud SDK를 기록합니다. 업스트림은 이를 AGPL-3.0과 공식 PentAGI 프로젝트 예외로 라이선스합니다. 이 트리를 기반으로 배포하려면 먼저 읽으세요.
