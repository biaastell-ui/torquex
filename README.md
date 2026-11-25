<div align="center">

# TORQUEX

**ARTEX, with the packaging fixed.**

Self-hosted, LLM-driven penetration testing. One Go binary with the Next.js UI embedded, a
PostgreSQL database, and a recording proxy. This distribution keeps the engine and rebuilds
everything around it: deterministic builds, nothing of yours baked in, nothing bound to
`0.0.0.0`, no updater moving the binary under you.

[![Release](https://img.shields.io/github/v/release/biaastell-ui/torquex?label=release&color=ef1d2d)](https://github.com/biaastell-ui/torquex/releases)
[![License](https://img.shields.io/github/license/biaastell-ui/torquex?color=ef1d2d)](LICENSE)
[![Go](https://img.shields.io/github/go-mod/go-version/biaastell-ui/torquex?filename=src/go.mod&color=ef1d2d)](src/go.mod)
[![ARTEX](https://img.shields.io/badge/upstream-v0.3.30-555?labelColor=333)](https://github.com/RuoJi6/ARTEX)

[Quick start](#quick-start) · [Why this fork](#why-this-fork) · [Toolchain](#toolchain) · [Configuration](#configuration) · [Data](#data) · [Security](SECURITY.md)

</div>

---

TORQUEX is a rebranded, data-free distribution of [ARTEX](https://github.com/RuoJi6/ARTEX). A
planner splits a goal into intents, workers run real tools, and every finding stays bound to the
assets and traffic that prove it. None of that changed. What changed is how it ships.

- **One line to install.** A prebuilt binary and a database, no Go, no Node, no build step. It
  picks free ports and generates the database password for you.
- **Nothing of yours in the image.** The build fails if a `.env`, a key, a database, a log or a
  custom skill reaches the Docker context. Verified, not asserted.
- **Loopback by default.** The shipped stack publishes to `127.0.0.1`. A console with no rate
  limit should not appear on the internet because nobody typed an IP.
- **A build you can hash.** Pinned toolchain, checksum-verified Node, `-trimpath -buildid=`, and
  three named volumes instead of bind mounts into your home directory.

<div align="center">
<img src="screenshots/main.png" width="880" alt="TORQUEX console" />
<sub>Demo data. Findings and CRITICAL styling: <a href="screenshots/findings-highlight.png">second screenshot</a>.</sub>
</div>

> Run it only against systems you own or are explicitly authorized to test.

---

## Quick start

One line. Prebuilt binary, database included, no build:

```bash
curl -fsSL https://raw.githubusercontent.com/biaastell-ui/torquex/v0.5.9/install.sh | sh
```

Open **http://127.0.0.1:8787**. First visit asks you to set the console password; the account name
is fixed to `TORQUEX`.

It needs Docker and Compose — nothing else. Installs to `~/.torquex`, generates the database
password into `~/.torquex/.env`, and picks the first free port from 8787. Stop with
`cd ~/.torquex && docker compose down` (add `-v` to delete the data).

<details>
<summary><b>Other ways to install</b> — full image, release binary, source build</summary>

<br>

**Full image** — the recon toolchain and a pinned Chromium, built from source:

```bash
git clone https://github.com/biaastell-ui/torquex
cd torquex
./build.sh                 # ~2 min: UI, both binaries, then the image
cp .env.example .env       # set POSTGRES_PASSWORD
docker compose up -d
```

There is no image on a registry yet, which is why `./build.sh` comes first: `docker compose` has
nothing to pull. Requires Docker with BuildKit, Go 1.26+ and Node 22 with npm.
`./build.sh --no-docker` stops after the binaries and the Docker context.

**Release binary** — no Docker, no build, needs an existing PostgreSQL:

```bash
curl -LO https://github.com/biaastell-ui/torquex/releases/download/v0.5.9/artex-0.5.9-linux-amd64.zip
unzip artex-0.5.9-linux-amd64.zip && cd artex-0.5.9-linux-amd64
cp config.example.json config.json    # set database host/port/user/password
./start.sh
```

Swap `amd64` for `arm64` on ARM hosts; `darwin` archives exist for macOS. `start.sh` is the
supervisor — run it rather than `./artex`, so the process is restarted if it exits.

</details>

## Why this fork

ARTEX is maintained and works. This distribution exists because its install path leaves several
things to chance that are cheap to pin down.

| | ARTEX v0.3.30 | TORQUEX |
|---|---|---|
| Toolchain | Node installed via `curl … \| bash` | official tarball, SHA-256 verified in the Dockerfile |
| Image contents | whatever is in the checkout | staged context; the build fails if `.env`, `config.json`, `jwt.key`, a database, a log or a custom skill reaches it |
| Bind address | `0.0.0.0` on a VPS | `127.0.0.1` in the shipped compose file |
| State | `./data` and `./skills` bind mounts | three named volumes, nothing from your home directory |
| JWT key | next to task data | separate volume (`torquex_keys`) |
| Updates | in-app updater swaps the binary | none; the image tag is the deploy unit |
| Default locale | Chinese | English |
| Browser tooling | downloaded on first use | pinned Playwright + Chromium, preinstalled |

If you want the updater and host bind mounts, use upstream. If you want a build you can hash, this
one.

## Toolchain

The quick image carries the app only. Skills that shell out to `nmap`, `whois`, `dig`, `curl` use
whatever the host has; the browser skills need Playwright MCP, which the quick image does not
install. Build the full image (`./build.sh`) when you want the pinned set: Chromium, Playwright,
nmap, ripgrep, dnsutils and the rest.

## Configuration

Ports and credentials live in `.env`:

| Variable | Default | Notes |
|---|---|---|
| `POSTGRES_PASSWORD` | required | no fallback value |
| `TORQUEX_UI_PORT` | `8787` | web UI and API |
| `TORQUEX_PROXY_PORT` | `8788` | traffic recording proxy |
| `ANTHROPIC_API_KEY`, `OPENAI_API_KEY` | empty | or set the model in the UI |
| `TORQUEX_TAG` | `0.5.9` | image tag |

The process still reads its historical `ARTEX_*` variable names; those are internal identifiers,
not branding, and changing them would fork the source for no gain.

## Build

Prerequisites: Docker with BuildKit, Go 1.26+, Node 22 with npm.

`build.sh` does four things, in order:

1. refuses to build if `src/` contains runtime data (`.env`, `config.json`, `jwt.key`, `*.db`,
   logs) or skills other than the three upstream ones;
2. builds the static UI and both Linux binaries with `-trimpath -ldflags "-s -w -buildid="`;
3. stages a minimal Docker context and asserts it is still clean;
4. builds `torquex:<version>` and `torquex:latest`.

`VERSION=0.5.9 IMAGE=torquex ./build.sh` overrides the defaults.

To build by hand:

```bash
(cd src/web && npm ci && npm run build:static)
rm -rf src/server/webui/dist && cp -R src/web/out src/server/webui/dist

CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -tags embedui -trimpath \
  -ldflags "-s -w -buildid= -X main.version=0.5.9" \
  -o build-context/dist/amd64/artex ./cmd/artex
```

## Data

Three named volumes, and nothing else:

| Volume | Holds |
|---|---|
| `torquex_data` | tasks, sessions, evidence, transcripts, traffic |
| `torquex_keys` | JWT signing key |
| `torquex_pgdata` | PostgreSQL |

Back up state and keys:

```bash
docker run --rm -v torquex_data:/d -v torquex_keys:/k -v "$PWD":/b alpine \
  sh -c 'tar czf /b/state.tgz -C /d . && tar czf /b/keys.tgz -C /k .'
```

`docker compose down -v` deletes them. No host directory is ever removed.

Migrating from an ARTEX checkout is manual and optional: copy its `data/` into `torquex_data`, its
`jwt.key` into `torquex_keys`, then dump and restore PostgreSQL into `torquex_pgdata`. Nothing is
picked up implicitly.

## Source and license

AGPL-3.0 ([LICENSE](LICENSE)). Because this is a modified ARTEX, it stays AGPL-3.0; the rebrand does
not relicense anything. The corresponding source is `src/`.

- upstream: <https://github.com/RuoJi6/ARTEX>, v0.3.30 (`c23df86`)
- original: <https://github.com/Autumn-27/ARTEX>
- changes: [NOTICE](NOTICE)

Not affiliated with, or endorsed by, the ARTEX project.

## Layout

```
install.sh                one-line installer, prebuilt binary
build.sh                  clean build, in four checked steps
docker-compose.yml        loopback-only stack, named volumes
docker-compose.quick.yml  stack for the installer, no toolchain
Dockerfile.binary         ten-line runtime image for the installer
.env.example
NOTICE  LICENSE
screenshots/
src/                      branded source (Go + Next)
build-context/            generated: minimal image context
dist/                     generated: release bundle
```
