# TORQUEX

**TORQUEX 0.5.1** — a rebranded, **data-free** distribution based on
[ARTEX](https://github.com/RuoJi6/ARTEX) v0.3.30: an AI-assisted security
scanning console (Go backend + Next.js UI).

The scanning engine is unmodified. This package changes branding, theme,
localization, browser storage keys, and Docker packaging, and removes the
upstream self-update path. See [NOTICE](NOTICE) for the full list of changes
and attribution.

> Use only on systems you own or are explicitly authorized to test, and comply
> with applicable law and the in-app terms.

## Preview

![TORQUEX overview](screenshots/main.png)

![FINDINGS and CRITICAL styling](screenshots/findings-highlight.png)

Dashboard shown with demo data.

## What is (and is not) in the image

The image is built from a clean export of tracked upstream source. It contains:

- the `artex` backend binary with the UI embedded,
- the three upstream skills (`api-recon`, `playwright-cli`, `scopesentry`),
- the supervisor entrypoint, runtime tools, Playwright + Chromium,
- `LICENSE` and `NOTICE`.

It deliberately does **not** contain:

| Excluded | Why |
| --- | --- |
| `data/`, `transcripts/`, `*.db` | tasks, sessions, evidence, recordings |
| `.env`, `config.json`, `jwt.key` | credentials and signing keys |
| `artex.log`, `build.log` | local logs |
| custom/user skills | private skills added on this machine |
| host bind mounts | the stack only uses Docker named volumes |

No host path is mounted by `docker-compose.yml`. A fresh install starts with
empty named volumes, so it cannot read or overwrite an existing ARTEX install.

## Quick start

Build the local image first (or use an image you already built):

```sh
./build.sh
cp .env.example .env
# edit .env: set POSTGRES_PASSWORD (and optionally an LLM API key)
docker compose up -d
```

Open <http://127.0.0.1:8787>. On first launch the setup screen asks you to set
the login password. The account name is fixed: `TORQUEX`.

The UI defaults to English; Chinese is available from the language switch.

The supported deployment path is the `docker-compose.yml` in this package.
The upstream helper scripts under `src/` (`install.sh`, `update.sh`) are kept for
source completeness; the image here is local, so do not run `docker compose pull`
for it.

Ports bind to `127.0.0.1` only:

- `8787` — web UI / API
- `8788` — traffic recording proxy

Change them with `TORQUEX_UI_PORT` / `TORQUEX_PROXY_PORT` in `.env`.

If an existing ARTEX stack already listens on 8787/8788, either stop that stack
first or choose different ports in `.env`; the two stacks are independent and
the new one never reads the old one's data.

## Configuration

LLM settings can be entered in the UI (recommended) or supplied in `.env`:
`ANTHROPIC_API_KEY`, `OPENAI_API_KEY`, `ARTEX_LLM_PROVIDER`,
`ARTEX_LLM_MODEL`, `ARTEX_LLM_BASE_URL`, `ARTEX_LLM_PROXY`.

The application still reads its historical `ARTEX_*` environment variable
names; those are internal identifiers, not branding.

## Build from source

Prerequisites: Docker (BuildKit), Go 1.22+, Node.js 22+ and npm.

```sh
./build.sh                 # builds UI + Linux binaries + image
./build.sh --no-docker     # build artifacts only
```

`build.sh`:

1. verifies `src/` is a clean export (no `.env`, `config.json`, `jwt.key`,
   databases, logs or runtime data; only the three upstream skills),
2. builds the static UI and both Linux binaries (`arm64`, `amd64`),
3. stages a minimal Docker context (binary, entrypoint, upstream skills,
   license/notice) and asserts that no data, env, key, DB, log or custom skill
   files are present,
4. builds `torquex:<version>` and `torquex:latest`.

Override the version with `VERSION=0.5.1 ./build.sh`.

### Manual build

```sh
cd src/web && npm ci && npm run build:static && cd ../..
rm -rf src/server/webui/dist && cp -R src/web/out src/server/webui/dist

CGO_ENABLED=0 GOOS=linux GOARCH=arm64 \
  go build -tags embedui -trimpath \
  -ldflags "-s -w -buildid= -X main.version=0.5.1" \
  -o build-context/dist/arm64/artex ./cmd/artex

docker build --build-arg VERSION=0.5.1 -t torquex:0.5.1 build-context
```

## Data, backup and removal

State lives in three named volumes:

- `torquex_data` — tasks, sessions, evidence, transcripts
- `torquex_keys` — the JWT signing key (kept out of the data workspace)
- `torquex_pgdata` — PostgreSQL

```sh
docker volume ls | grep torquex
```

Back up the application state and signing key:

```sh
docker run --rm \
  -v torquex_data:/data \
  -v torquex_keys:/keys \
  -v "$PWD":/backup alpine \
  sh -c 'tar czf /backup/torquex-state.tgz -C /data . && tar czf /backup/torquex-keys.tgz -C /keys .'
```

Remove the app and its data:

```sh
docker compose down -v
```

`-v` deletes the named volumes. It does not touch any host directory.

### Carrying over an existing install (optional)

This stack starts empty by design, and the image itself contains no user data.
If you *choose* to reuse an existing ARTEX install, copy its state into the
named volumes yourself:

```sh
# application state
docker run --rm -v torquex_data:/dest \
  -v /path/to/ARTEX-src/data:/src:ro alpine \
  sh -c 'cp -a /src/. /dest/'

# JWT signing key (keeps existing sessions valid)
docker run --rm -v torquex_keys:/dest \
  -v /path/to/ARTEX-src:/src:ro alpine \
  sh -c 'cp -a /src/jwt.key /dest/'
```

PostgreSQL is separate: dump the old database and restore it into the new
`torquex_pgdata` volume (or point `ARTEX_PG_DSN` at a database you control).
Nothing is copied automatically.

## Source and license

This distribution is licensed under **AGPL-3.0**; the full text is in
[LICENSE](LICENSE). It is a modified version of ARTEX, so it must remain under
AGPL-3.0 — the rebrand does not relicense the upstream code.

Copyright (C) 2026 TORQUEX maintainers for the TORQUEX branding, theme and
packaging changes. Original ARTEX code remains copyright its authors.

- upstream: <https://github.com/RuoJi6/ARTEX>
- original: <https://github.com/Autumn-27/ARTEX>
- upstream version: v0.3.30 (commit `c23df86`)
- TORQUEX release: 0.5.1

The corresponding source for this build is this `src/` tree. If you distribute
the image or run it as a network service for others, AGPL-3.0 requires you to
offer them this source (including your modifications).

TORQUEX is an independent repackaging and is not affiliated with or
endorsed by the ARTEX project.

## Package layout

```
torquex/
├── build.sh              # reproducible clean build
├── docker-compose.yml    # data-isolated stack
├── .env.example
├── README.md
├── NOTICE / LICENSE
├── screenshots/          # current TORQUEX preview images
├── src/                  # clean branded source
├── build-context/        # minimal Docker context (generated by build.sh)
└── dist/                 # release bundle (generated by build.sh)
```
