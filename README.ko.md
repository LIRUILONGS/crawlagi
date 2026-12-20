<p align="center">
  <img src="assets/logo.svg" alt="CrawlAGI" width="112">
</p>

<h1 align="center">CrawlAGI</h1>

<p align="center"><b>셀프 호스팅 멀티 에이전트 자율 웹 수집 및 핫 키워드 분석 플랫폼: 에이전트가 수집 캠페인을 계획하고, 격리된 Docker 샌드박스 안에서 크롤링하고 페이지를 읽은 뒤, 구조화된 레코드, 가중치가 있는 핫 시그널, 보고서, 정리된 데이터셋을 제공합니다.</b></p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/github/license/LIRUILONGS/crawlagi" alt="라이선스"></a>
  <a href="backend/go.mod"><img src="https://img.shields.io/github/go-mod/go-version/LIRUILONGS/crawlagi?filename=backend/go.mod" alt="Go"></a>
  <a href="https://liruilongs.github.io/crawlagi/"><img src="https://img.shields.io/badge/website-liruilongs.github.io%2Fcrawlagi-b2aeff" alt="웹사이트"></a>
  <img src="https://img.shields.io/badge/%E7%95%8C%E9%9D%A2-5%20%E7%A7%8D%E8%AF%AD%E8%A8%80-5d4fb9" alt="5개 언어 인터페이스">
  <a href="https://github.com/LIRUILONGS/crawlagi/commits/main"><img src="https://img.shields.io/github/last-commit/LIRUILONGS/crawlagi" alt="최신 커밋"></a>
</p>

<p align="center"><b>언어:</b> <a href="README.md">简体中文</a> · <a href="README.en.md">English</a> · <a href="README.ja.md">日本語</a> · <a href="README.ko.md">한국어</a> · <a href="README.es.md">Español</a></p>

<p align="center"><a href="#기능">기능</a> · <a href="#아키텍처">아키텍처</a> · <a href="#빠른-시작">빠른 시작</a> · <a href="#인터페이스-언어">인터페이스 언어</a> · <a href="#문서와-개발">문서와 개발</a> · <a href="https://liruilongs.github.io/crawlagi/">웹사이트</a></p>

---

CrawlAGI는 자율 웹 수집과 핫 키워드 분석을 수행하는 셀프 호스팅 멀티 에이전트 플랫폼입니다. 사람이 대상 사이트와 수집 목표를 제시하면 전문화된 에이전트 팀이 이번 수집을 계획하고, 격리된 Docker 샌드박스에서 대상을 크롤링하고, 읽은 페이지에서 구조화된 레코드, 키워드, 핫 시그널을 추출하고, 보고서를 작성한 뒤, 레코드를 데이터셋으로 정리합니다. 한 번의 수집——코드와 API에서는 `flow`——은 보안 평가와 마찬가지로 운영자의 명시적인 행동 한 번입니다. 시작하고, 지켜보고, 결과를 읽습니다. CrawlAGI는 [PentAGI](https://github.com/vxcontrol/pentagi)(MIT 라이선스)의 포크로, 용도를 "악용"에서 "수집"으로 바꿨습니다.

## 기능

- **다중 역할 협업.** `primary_agent`는 작업을 나누고, `generator`는 하위 작업을 작성하며, `refiner`는 완료될 때마다 남은 계획을 다시 구성합니다. 모두 16개 역할(`crawler`, `searcher`, `coder`, `installer`, `memorist`, `enricher`, `adviser`, `reflector`, `reporter`, `dataset_curator` 등)이며, 각 역할은 자체 프롬프트, 모델 설정, 도구 허용 목록을 가지고 barrier 도구로 검증된 결과를 반환합니다.
- **수집 도구.** `crawl`은 사이트를 너비 우선으로 탐색합니다(기본으로 동일 호스트, robots 준수, 호스트별 지연, 콘텐츠 해시 기준 중복 제거, allow/deny 경로, 스크린샷 지원, 페이지 수/깊이는 폭주를 막는 상한만 적용). `browser`는 단일 URL(JS 렌더링 페이지 포함)을 읽고 텍스트, 링크 또는 스크린샷을 반환합니다. `web_search`는 DuckDuckGo, Google, Tavily, Firecrawl, Traversaal, Perplexity, SearXNG에 연결됩니다. `terminal`과 `file`은 샌드박스 안에서 수집한 페이지를 파싱합니다.
- **구조화된 레코드.** `collect_result.records`는 한 행에 한 엔티티를 담습니다. `record_type`과 `source_url`은 필수이고, `content_hash`는 페이지의 sha256이어야 하며, 한 번에 최대 200행 / 256 KiB를 담을 수 있습니다. 검증은 결함을 한 번에 모두 보고하며, 중복 행, 빈 행, 잘못된 URL, 지나치게 긴 필드는 거부됩니다.
- **키워드와 핫 시그널.** 각 페이지는 `keywords`와 0–1 가중치, 출처, 출현 위치를 가진 `hot_signals`를 반환합니다. 키워드 페이지는 하위 작업을 가로질러 표로 집계하며, 필터링과 CSV 복사를 지원합니다. 데이터 페이지는 ECharts로 키워드 가중치와 항목 그룹을 그립니다.
- **보고서.** `reporter`는 팀이 기록한 내용으로 수집 보고서를 작성하며, 커버리지(수집/건너뜀/건너뛴 이유), 키워드, 증거를 담습니다. 모든 결론은 URL, 상태, 해시, 스크린샷으로 추적할 수 있습니다. 복사, Markdown 및 PDF 다운로드를 지원합니다.
- **데이터셋 정리.** 작업이 끝나고 보고서가 작성된 뒤, `dataset_curator`는 레코드를 스키마가 있는 데이터셋으로 정규화합니다: `fields`, 식별자 기준으로 병합하여 중복을 제거한 `items`, `groups`, `stats`, `notes`. 데이터 페이지는 필드와 항목 표를 보여 주며, 필터링과 JSON / CSV 다운로드를 지원합니다.
- **인터페이스.** 캠페인 페이지에는 수집, 키워드, 데이터, 작업, 역할, 검색, 벡터 저장소, 파일, 스크린샷 등의 뷰가 있습니다. 플랫폼에는 템플릿, 리소스 라이브러리, 지식 기반, 벡터 저장소, 어시스턴트, API 토큰이 내장되어 있습니다. 웹 인터페이스는 5개 언어를 제공합니다(기본값은 중국어 간체).
- **모델.** OpenAI, Anthropic, Gemini, Bedrock, Ollama, DeepSeek, GLM, Kimi, Qwen, MiniMax, Mistral, xAI 및 모든 OpenAI 호환 엔드포인트를 지원합니다. 여러 게이트웨이를 설정할 수 있으며(`LLM_SERVER_URLS` / `LLM_SERVER_KEYS` / `LLM_SERVER_MODELS`), 우선순위에 따라 장애 조치하고 429와 타임아웃을 처리합니다.
- **셀프 호스팅과 보안.** Docker Compose가 `crawlagi`, `pgvector`, `pgexporter`, `scraper`를 기동합니다. 각 수집 캠페인은 전용 Docker 샌드박스를 가집니다. PostgreSQL + pgvector가 상태와 기억을 저장하며, goose migration은 바이너리에 내장되어 있습니다. 로컬 계정, OAuth(Google / GitHub), API 토큰, GraphQL + REST API를 제공하고, Langfuse, Graphiti, OpenTelemetry 관측성을 선택적으로 얹을 수 있습니다.
- **평가.** `eval/`은 결정적 실행과 실제 모델 실행을 위한 케이스 스위트입니다. `scripts/dev/scenarios-suite.json`은 20개 시나리오의 테스트 세트입니다(핫 키워드, 구조화 데이터, 포럼, PDF, 이미지, robots, 봇 차단, SPA 등).

## 아키텍처

CrawlAGI는 네 계층으로 나뉩니다. **L0 모델**은 판단만 수행하고(`backend/pkg/providers/`), **L1 하네스**는 목표를 도구 호출 라운드로 바꾸며 컨텍스트, 요약, 재시도, 타임아웃을 관리하고(`pkg/providers/performer.go`, `pkg/tools/`, `pkg/crawl/`, `pkg/cast/`, `pkg/csum/`), **L2 컨트롤 플레인**은 상태 머신을 PostgreSQL에 두어 크래시한 worker를 데이터베이스에서 재구성하고(`pkg/controller/`, `pkg/database/`, `migrations/`), **L3 도메인**은 수집 SOP——역할, 도구, barrier 스키마(`pkg/templates/prompts/*.tmpl`, `pkg/tools/args.go`)입니다. L3 변경은 L1을 건드리지 않고, L1 변경은 수집 정책을 인코딩하지 않습니다. 자세한 내용은 [docs/architecture.md](docs/architecture.md)를 참고하세요.

## 빠른 시작

Docker(Compose v2), 최소 2 vCPU, 4 GB 메모리, 약 20 GB 디스크가 필요합니다. 이 스택은 웹 UI를 `https://localhost:8443`에 게시하고, 호스트 Docker socket을 마운트해 각 수집 캠페인이 자체 샌드박스를 띄울 수 있게 합니다.

1. `cp .env.example .env`로 환경 템플릿을 복사한 뒤, `.env`에서 데이터베이스 자격 증명과 최소 하나의 모델 키를 설정하고 `COOKIE_SIGNING_SALT`를 변경합니다. `LLM_SERVER_URL` + `LLM_SERVER_KEY`로 임의의 OpenAI 호환 엔드포인트를 가리킬 수 있으며, `LLM_SERVER_URLS` / `_KEYS` / `_MODELS`로 여러 게이트웨이를 설정합니다.
2. 샌드박스 이미지를 한 번 빌드합니다: `bash scripts/build-sandbox.sh`(`crawlagi/toolbox:latest`를 태그하며, Compose가 대신 받아오지 않습니다).
3. `docker compose up -d`를 실행합니다. 첫 시작 시 내장 migration이 실행됩니다.
4. [https://localhost:8443](https://localhost:8443)을 열고 자체 서명 인증서를 수락합니다.
5. `admin@crawlagi.com` / `admin`으로 로그인합니다(로그인 폼은 짧은 이름 `admin`도 받습니다). 첫 로그인 시 비밀번호 변경을 요구합니다.

## 인터페이스 언어

CrawlAGI 웹 인터페이스는 **简体中文, English, 日本語, 한국어, Español** 다섯 언어로 제공되며 **기본값은 중국어 간체**입니다. 영어가 원본 언어이고 모든 문구는 `frontend/src/locales/en/` 아래(영역별 JSON)에 있으며, 나머지 네 언어 팩은 그 키 집합을 그대로 반영합니다. `pnpm run i18n:check`는 키가 빠지거나 남으면 막아 줍니다. 첫 방문 시 브라우저 언어로 선택하고 일치하는 것이 없으면 중국어로 떨어지며, 선택은 `localStorage`에 저장되어 사이드바 계정 메뉴 또는 **설정 → 계정**에서 바꿀 수 있습니다. `en`과 `zh-CN`은 엔트리 번들에 포함되고, `ja`, `ko`, `es`는 처음 선택할 때 내려받습니다.

## 문서와 개발

전체 설정은 [`.env.example`](.env.example)과 [`backend/docs/config.md`](backend/docs/config.md), 배포는 [docs/deployment.md](docs/deployment.md), 역할과 출구 계약은 [docs/agents.md](docs/agents.md), 도구 표면은 [docs/tools.md](docs/tools.md), 테스트와 평가는 [docs/testing.md](docs/testing.md)를 참고하세요. 명령 표(빌드, 테스트, 프로바이더/도구 추가, 코드 생성)와 코드, 주석, 스키마 규칙은 [CLAUDE.md](CLAUDE.md)에 있습니다.

```bash
cd backend && go test ./...                     # 백엔드 테스트
cd frontend && pnpm install && pnpm test       # 프런트엔드 단위 테스트
cd frontend && pnpm run typescript && pnpm run lint
```

## 라이선스와 출처

CrawlAGI는 MIT 라이선스로 배포되며([LICENSE](LICENSE) 참고), [PentAGI](https://github.com/vxcontrol/pentagi)의 포크입니다. 업스트림 저작권 고지는 `LICENSE`에, 업스트림 조건은 코드와 함께 [EULA.md](EULA.md)에 있습니다. MIT가 아닌 유일한 의존성은 VXControl Cloud SDK(AGPL-3.0 + 공식 PentAGI 예외)이며 [NOTICE](NOTICE)를 참고하세요.
