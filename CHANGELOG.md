# Changelog

All notable changes to CrawlAGI are recorded here. The format is [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project aims to follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

CrawlAGI is a fork of [PentAGI](https://github.com/vxcontrol/pentagi). Its history begins with `402305d` (initial fork, 2026-12-12). The first release line below is the retarget; the follow-up fixes committed on 2026-12-12 and 2026-12-14 are folded into it because no version was tagged between them.

## [Unreleased]

## [0.1.0] - 2026-12-12

The retarget from a penetration-testing platform to a multi-agent web-collection platform. The three upper layers keep their shape; the domain layer is new.

### Added

- A crawl engine in `backend/pkg/crawl/`: a breadth-first frontier over canonical URLs, `robots.txt` refusal, a registrable-domain scope, a per-host delay floor and a hard page and depth ceiling. Refusals are reported, never silently dropped (`94f86eb`, `33898c1`).
- The `crawl` action tool in `backend/pkg/tools/crawl.go`, offered only to the crawler executor, with the two safety flags phrased as the unsafe option so an omitted field keeps the safe default (`33898c1`).
- `CollectResult` as the crawler's barrier, replacing `HackResult`: keywords with hot weights, excerpt, content hash, honest page counts and evidence (`33898c1`).
- A redirect-scope probe that records an off-site landing as `off-host` and drops its body and links; a same-site landing renames the page so the frontier holds one entry per URL (`94f86eb`).
- A phase gate on the crawler executor: until its first successful `crawl`, only `crawl` is offered and every other call, `collect_result` included, is answered with a fixed message (`831adca`).
- A terminal guard for the crawler that refuses `curl`, `wget`, `httpie`, `aria2c`, `lynx`, `w3m`, `links`, fetch-style `nc`/`socat`, `openssl s_client`, `/dev/tcp` redirects, SCM clones from non-code hosts and HTTP one-liners in `python`/`perl`/`php`/`ruby`/`node` (`414b62e`, `94f86eb`, `f67e47e`).
- All 39 prompt templates rewritten for collection semantics, with every placeholder set byte-identical (`33898c1`).
- The documentation set: architecture (L0–L3), agents (roles and exit schemas), tools (the crawl contract), deployment, testing and the provider catalogue the guard test reads (`33898c1`).
- The `crawlagi/toolbox` sandbox image: Python 3.12 with the parsing and extraction stack plus `curl`/`jq`/`rg`/`sqlite3`/`node` (`docker/sandbox/Dockerfile`, `33898c1`), and an offline build path (`docker/Dockerfile.offline`, `scripts/build-offline-image.sh`, `33898c1`).
- `scripts/dev/e2e-crawl.sh`, one command that runs a real campaign against DVWA and OWASP Juice Shop through a deterministic mock LLM and asserts the database (`33898c1`).
- An evaluation suite under `eval/` with named cases and thresholds (`juice-crawl`, `dvwa-robots`, `fixture-discovery`), plus `cmd/crawlprobe` to isolate and A/B the crawler prompt (`94f86eb`, `f67e47e`).
- Overridable container names in `docker-compose.yml` so a second instance can run beside an existing stack (`aeb62cf`).

### Changed

- Module, binary, agent role, barrier and sandbox image renamed for collection: `pentagi` → `crawlagi`, `pentester` → `crawler` (the `MSGCHAIN_TYPE` enum is rebuilt by a migration), `hack_result` → `collect_result`, `kali-linux` sandbox → `crawlagi/toolbox` (`33898c1`).
- Knowledge guide and answer types renamed off the security domain: `pentest` → `collection`, `vulnerability` → `finding`, across the GraphQL schema, generated models, validators, tests and frontend types (`a7dcf21`).
- Deployment defaults that had silently disabled collection: `DOCKER_NETWORK` now defaults to `crawlagi-network`, and `SCRAPER_PRIVATE_URL` now defaults to the bundled scraper with the same credentials the scraper container starts with (`414b62e`).
- The crawler prompt was reduced from 31,481 to 11,075 bytes with the placeholder set unchanged, replacing repetition and tool-agnostic CLI text with a first-action rule, a required-field table and a worked JSON example (`94f86eb`, `831adca`, `f67e47e`).
- Crawler accounting now counts unique content hashes rather than fetches, and a stop rule forbids repeating an unchanged call (`831adca`).
- `CollectResult.Validate()` now also refuses an empty `url`, an empty keyword list or an out-of-range hot weight once `pages_collected > 0`, so the barrier cannot acknowledge prose (`831adca`).
- `docs/` corrected against the code: the crawler's `browser` removal, the five-vs-four guardrails, the redirect rule, the `CollectResult` validate scope, the provider mount defaults and the `DOCKER_NETWORK` default (`f67e47e`).

### Removed

- `browser` is no longer offered to the `crawler`; a page the campaign collects goes through `crawl` (`94f86eb`).
- A shell HTTP client is no longer a fetch path for the crawler's terminal; parsing tools stay, and the `coder` role keeps its full terminal (`94f86eb`, `f67e47e`).
- The `pentester` role and the `hack_result` barrier are gone, replaced by `crawler` and `collect_result` (`33898c1`).
- The exploit intent and the Sploitus backend remain in the code from upstream but are outside every collection workflow; no prompt in this repository uses them (`33898c1`, [`docs/tools.md`](docs/tools.md)).

### Fixed

- Collection was silently disabled by two compose defaults (empty `DOCKER_NETWORK` and empty `SCRAPER_PRIVATE_URL`); both now work out of the box (`414b62e`).
- The crawler opened with discovery instead of the target and could exit with a complete-looking payload that carried no data; the prompt and the phase gate now force a crawl-first, complete result (`831adca`).
- The installer generator resolved symlink links only on Windows, so on Linux it embedded the link text and produced an incomplete tree; `resolveSymlink` now reads either a real symlink or the one-line target file (`26fdbb0`).
- Test-suite repairs: `pkg/server/update` used a symbol the vendored cloud module does not define; `pkg/server/auth` key literals still pinned the old salts; the provider image-allowlist fixture and performer expectation were updated; the `MSGCHAIN_TYPE` rename is idempotent in both directions so replaying it on a renamed schema is a no-op (`f67e47e`).
- Local verification logs are kept out of the repository (`445160d`).
