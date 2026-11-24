# syntax=docker/dockerfile:1
#
# TORQUEX runtime image.
#
# This is a rebranded, data-free distribution of ARTEX (AGPL-3.0). See NOTICE.
# The image contains only the application binary, its upstream skills, the
# entrypoint, and the license/notice files. It never contains a user's
# data/ directory, .env, config.json, jwt.key, logs, or custom skills.
#
# Build (from the staged, data-free context created by build.sh):
#   docker build --build-arg VERSION=0.5.1 -t torquex:0.5.1 .
FROM python:3.12-slim-bookworm

ARG TARGETARCH
ARG VERSION=0.5.1
ARG NODE_VERSION=22.23.4
ARG PLAYWRIGHT_MCP_VERSION=0.0.83
ARG PLAYWRIGHT_CLI_VERSION=0.1.22
ARG PLAYWRIGHT_VERSION=1.64.1

LABEL org.opencontainers.image.title="TORQUEX" \
      org.opencontainers.image.description="TORQUEX — rebranded, data-free distribution of ARTEX, an AI-assisted security scanning console" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.licenses="AGPL-3.0-only" \
      org.opencontainers.image.source="https://github.com/RuoJi6/ARTEX" \
      org.opencontainers.image.base.name="docker.io/library/python:3.12-slim-bookworm" \
      org.opencontainers.image.ref.name="torquex"

# Recon tooling commonly used by the application's skills.
RUN apt-get update && apt-get install -y --no-install-recommends \
      ca-certificates ripgrep curl wget vim git jq unzip xz-utils \
      tzdata \
      dnsutils iputils-ping netcat-openbsd inetutils-telnet whois nmap \
    && rm -rf /var/lib/apt/lists/*

# Node 22 from the official tarball, checksum-verified (no NodeSource script).
RUN set -eux; \
    case "${TARGETARCH:-amd64}" in \
      amd64) NODE_ARCH=x64 ;; \
      arm64) NODE_ARCH=arm64 ;; \
      *) echo "unsupported architecture: ${TARGETARCH}" >&2; exit 1 ;; \
    esac; \
    base="https://nodejs.org/dist/v${NODE_VERSION}"; \
    asset="node-v${NODE_VERSION}-linux-${NODE_ARCH}.tar.xz"; \
    curl -fsSL "$base/$asset" -o "/tmp/$asset"; \
    curl -fsSL "$base/SHASUMS256.txt" -o /tmp/SHASUMS256.txt; \
    want="$(awk -v a="$asset" '$2 == a { print $1 }' /tmp/SHASUMS256.txt)"; \
    if [ -z "$want" ]; then echo "no checksum entry for $asset" >&2; exit 1; fi; \
    got="$(sha256sum "/tmp/$asset" | cut -d' ' -f1)"; \
    if [ "$want" != "$got" ]; then echo "checksum mismatch for $asset: want $want got $got" >&2; exit 1; fi; \
    tar -xJf "/tmp/$asset" -C /usr/local --strip-components=1 --no-same-owner; \
    rm -f "/tmp/$asset" /tmp/SHASUMS256.txt; \
    node --version; npm --version

# Pre-install the browser MCP/CLI and Chromium so the container never has to
# download a browser at runtime.
RUN npm install -g \
      "@playwright/mcp@${PLAYWRIGHT_MCP_VERSION}" \
      "@playwright/cli@${PLAYWRIGHT_CLI_VERSION}" \
      "playwright@${PLAYWRIGHT_VERSION}" \
    && playwright-cli --help \
    && playwright install --with-deps chromium \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app
ENV TZ=Europe/Rome
ENV ARTEX_KEY_DIR=/app/keys

# Pre-built Linux binary (dist/<arch>/artex) with the static UI embedded.
COPY dist/${TARGETARCH}/artex /app/artex

# Supervisor: forwards SIGTERM and restarts the backend after a crash.
COPY start.sh /app/start.sh
RUN chmod +x /app/artex /app/start.sh

# Upstream skills only. Custom/user skills are deliberately not part of the
# build context and must never be baked into this image.
COPY skills/ /app/skills/

# AGPL-3.0 obligations: keep the license and attribution with the binaries.
COPY LICENSE NOTICE /app/

# Runtime data (SQLite/Postgres state, JWT signing key, transcripts) lives here.
# It is a volume, never part of an image layer.
RUN mkdir -p /app/data /app/keys
VOLUME ["/app/data", "/app/keys"]

EXPOSE 8787 8788

ENTRYPOINT ["/app/start.sh"]
CMD ["-addr", ":8787", "-proxy", ":8788"]
