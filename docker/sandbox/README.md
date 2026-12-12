# Sandbox toolbox image

CrawlAGI gives every collection campaign its own container, and every agent shell action — `terminal`, `file`, `code` and the whole `coder` agent — runs inside it. This directory builds that container. It is a fetching and parsing toolbox, not a penetration-testing distribution: it carries what a campaign needs to read the web and turn what it read into data, and nothing that turns a crawler into an attack platform.

The image is built and tagged `crawlagi/toolbox:latest` by `scripts/build-sandbox.sh`, and the application creates one container from it per flow.

## What is in the image

| Area | Contents | Why it is there |
|---|---|---|
| Base | `python:3.12-slim-bookworm` (Debian bookworm, linux/amd64) | Python is the campaign's working language; the official image carries the 3.12 headers needed to build C extensions. |
| Fetch and trust | `curl`, `wget`, `ca-certificates` | Fetch a page, an artefact or an API response; verify TLS against the system trust store. |
| Text and JSON | `jq`, `ripgrep`, `less`, `file` | Filter JSON, search extracted text, page through output, identify an unknown download. |
| Repository and data | `git`, `sqlite3`, `unzip`, `xz-utils`, `gnupg` | Clone a source, keep campaign data in SQLite, unpack archives, verify a signature. |
| HTML and XML | `libxml2-utils` (`xmllint`), `tidy`, `pup` | XPath and CSS selection from the shell, and repair of malformed markup. `pup` is an optional GitHub release binary; if the release cannot be fetched the build continues and the smoke test skips it. |
| Python | 3.12 with `requests`, `httpx`, `beautifulsoup4`, `lxml`, `trafilatura`, `readability-lxml`, `jieba`, `pandas`, `openpyxl`, `pyyaml`, `tldextract`, `urllib3`, `charset-normalizer`, `html5lib` | The extraction path the crawler and coder actually use: fetch, parse, strip boilerplate, segment Chinese text, tabulate and export. `jieba` is what makes Chinese keyword extraction possible without a model. |
| Build tooling | `python3-dev`, `build-essential` | The `installer` and `coder` agents can compile a C extension or a native dependency during a campaign. |
| Node | `nodejs` and `npm` from Debian bookworm (Node 18, npm 9) | Many sites ship data in JavaScript, and a campaign script may need a Node library; the runtime is on the image so `npm` does not have to be installed per campaign. |
| Fonts | `fonts-dejavu-core` | A sane default for any rendering the sandbox itself does. Chinese and emoji rendering for screenshots belongs to the scraper service; no further font work is needed here. |

The Python packages are installed without pinned versions, so a rebuild takes the latest compatible release; the smoke test is what guards the combination.

Bytecode is not written for the installed packages and their bundled test suites are removed. Neither is reachable from an agent command, and together they trim about 85 MB from the image.

## Runtime contract

The container runs as the unprivileged user `crawler` (uid 1000, gid 1000), with `HOME=/home/crawler` and `/workspace` as the working directory. `/workspace` and the home directory are writable, which is where the `file` tool and campaign scripts put their artefacts.

`CMD ["tail", "-f", "/dev/null"]` keeps the container alive; there is no ENTRYPOINT that could exit on its own. The application also starts workers with its own keep-alive entrypoint, so either path leaves a container that an agent can `exec` into.

`~/.local/bin` is on `PATH`, so console scripts installed by a campaign are immediately runnable.

## Build

```bash
docker build -t crawlagi/toolbox:latest docker/sandbox
bash scripts/build-sandbox.sh
```

`scripts/build-sandbox.sh` builds the same tag (override it with `SANDBOX_IMAGE`), prints the image size, runs the smoke test described below, and exits non-zero if any check fails. It is the supported way to verify a change.

Layers are ordered apt, `pup`, pip, user creation. The expensive steps are the two package installs, so editing the Python list rebuilds only the pip layer and editing the system list rebuilds only the apt layer; changing the user or the `CMD` costs a layer of a few kilobytes. The build is dominated by downloading the Python wheels on a cold cache.

The image is expected to stay under 900 MB; the build prints the exact figure from `docker images`. If it grows, check whether a new dependency pulled in test data or a second interpreter.

## Test

```bash
bash scripts/build-sandbox.sh
```

The script runs a throwaway container and checks, among other things:

- the user is `crawler` (uid 1000), `HOME` is `/home/crawler`, `pwd` is `/workspace`, and both `/workspace` and the home directory accept a write;
- `python3 -c "import requests, httpx, bs4, lxml, trafilatura, readability, jieba, pandas, openpyxl, yaml, tldextract"` succeeds, and the extra imports `urllib3`, `charset_normalizer`, `html5lib`, `lxml.etree` resolve;
- `curl --version`, `wget --version`, `jq --version`, `git --version`, `rg --version`, `sqlite3 --version` and `tidy -v` all run, along with `file`, `less`, `unzip`, `xz`, `gpg` and `xmllint`;
- `node --version && npm --version` reports a working runtime;
- a small inline HTML document goes through `trafilatura` and the extracted text contains the expected sentence — a real extraction, not just an import;
- `jq`, `sqlite3`, `xmllint`, `ripgrep`, `git`, `node` and (when present) `pup` perform one functional operation each;
- a detached container is still running after two seconds, which is what proves the default command keeps it alive.

A single failing check fails the script. To inspect the image by hand:

```bash
docker run --rm -it crawlagi/toolbox:latest bash
docker run --rm crawlagi/toolbox:latest python3 -c "import trafilatura; print(trafilatura.__version__)"
```

## Deliberately absent

- **Chromium and Playwright.** The scraper service renders JavaScript and takes screenshots, and the `browser` tool talks to it. Bundling a browser here would add several hundred megabytes, a second browser version to keep patched, and a duplicate rendering path that the crawler does not need.
- **nmap, Metasploit, sqlmap, password lists and other offensive tooling.** CrawlAGI collects and analyses public web content. Offensive tooling has no role in that workflow, inflates the image, and would make the sandbox's purpose ambiguous. The upstream project's Kali image is not the model for this one.
- **A Docker socket or Docker CLI.** A campaign container is a leaf: it must not be able to reach the host daemon, start sibling containers, or escape its own lifecycle. The platform owns container creation.
- **Privileged mode, systemd, SSH.** The container is a single process kept alive by `tail`, and the application execs into it; none of these belong in a sandbox.
- **Extra font families.** The scraper renders screenshots, and a desktop font stack would only add weight.

## Adding tools during a campaign

The `installer` agent runs as `crawler`, so `apt-get` will fail and must not be the plan. Additions are user-scoped:

```bash
pip install --user <package>            # Python, importable immediately
npm install --prefix "$HOME/.local" <package>   # Node, binary in ~/.local/bin
```

Anything that genuinely belongs in every campaign should be added to this Dockerfile instead; the image is the floor, and a package that keeps being installed at run time is a missing line here.
