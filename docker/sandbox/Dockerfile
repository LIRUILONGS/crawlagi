# syntax=docker/dockerfile:1
#
# Collection toolbox for one CrawlAGI campaign. Every agent shell action (terminal, file,
# coder) runs here, so this is a fetch-and-parse floor: no scanners, no browser, no socket.
#
# Layer order is deliberate: apt, then the optional pup binary, then pip, then the
# unprivileged user. Editing the Python list rebuilds only the pip layer.

FROM python:3.12-slim-bookworm

ENV DEBIAN_FRONTEND=noninteractive \
    LANG=C.UTF-8 \
    LC_ALL=C.UTF-8 \
    PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1

RUN apt-get update \
    && apt-get install -y --no-install-recommends \
        ca-certificates \
        curl \
        wget \
        jq \
        git \
        ripgrep \
        less \
        file \
        unzip \
        xz-utils \
        gnupg \
        sqlite3 \
        tidy \
        libxml2-utils \
        python3-dev \
        build-essential \
        nodejs \
        npm \
        fonts-dejavu-core \
    && rm -rf /var/lib/apt/lists/*

# pup is not packaged for Debian and ships only as a GitHub release binary. A release that
# cannot be fetched must not fail the build; the smoke test skips the optional check.
RUN set -eux; \
    url="https://github.com/ericchiang/pup/releases/download/v0.4.0/pup_v0.4.0_linux_amd64.zip"; \
    if wget -q -O /tmp/pup.zip "$url" && unzip -oq /tmp/pup.zip -d /usr/local/bin pup; then \
        chmod 0755 /usr/local/bin/pup; \
    else \
        echo "pup binary unavailable; continuing without it"; \
    fi; \
    rm -f /tmp/pup.zip

# --no-compile and the removal of the bundled test suites keep the image inside its size
# budget; bytecode is recompiled in memory at import time and no agent command runs a
# package's own tests. Together they trim about 85 MB.
RUN python3 -m pip install --no-cache-dir --no-compile --disable-pip-version-check \
        requests \
        httpx \
        beautifulsoup4 \
        lxml \
        trafilatura \
        readability-lxml \
        jieba \
        pandas \
        openpyxl \
        pyyaml \
        tldextract \
        urllib3 \
        charset-normalizer \
        html5lib \
    && find /usr/local/lib/python3.12/site-packages -type d -name tests -prune -exec rm -rf {} +

RUN groupadd --gid 1000 crawler \
    && useradd --uid 1000 --gid 1000 --create-home --home-dir /home/crawler --shell /bin/bash crawler \
    && install -d -o crawler -g crawler /workspace

# Package additions made by a campaign land in the user site, whose console scripts
# have to be reachable without a shell profile.
ENV HOME=/home/crawler \
    PATH=/home/crawler/.local/bin:$PATH
WORKDIR /workspace
USER crawler

# The application owns the container lifecycle, so the image must not exit on its own.
CMD ["tail", "-f", "/dev/null"]
