<div align="center">

<img src="src/web/public/logo.svg" width="84" alt="TORQUEX logo" />

# TORQUEX

**Autonomous security testing that keeps the evidence.**

Self-hosted, LLM-driven penetration testing. A planner turns a goal into intents,
workers run real tools, and every finding stays tied to the assets and HTTP
traffic that support it.

![Version](https://img.shields.io/badge/version-0.5.1-red)
![License](https://img.shields.io/badge/license-AGPL--3.0-black)

</div>

---

TORQUEX is a rebranded, data-free distribution of
[ARTEX](https://github.com/RuoJi6/ARTEX) v0.3.30. The scanning engine is
unchanged; this build adds the TORQUEX name, red/dark-grey theme, new logo,
English default, and a cleaned-up deployment. It is not affiliated with or
endorsed by the ARTEX project.

- **It explores, not chats.** Goals become intents; workers execute them and
  write results back into linked exploration and asset graphs.
- **Findings with evidence.** A recording MITM proxy captures the request and
  response behind each finding.
- **Autonomy with brakes.** Scope rules, approval gates, budgets and
  human-in-the-loop controls.
- **Self-hosted and model-agnostic.** One Go binary with the Next.js UI
  embedded, PostgreSQL, and your own Anthropic/OpenAI-compatible endpoint.
- **Clean by default.** No personal data, API keys, databases, transcripts or
  custom skills are baked into the image.

## Preview

![TORQUEX overview](screenshots/main.png)

## Quick start

Requirements: Docker with BuildKit, Go 1.22+, Node.js 22+ and npm.

```bash
git clone <your-repo-url> TORQUEX
cd TORQUEX

./build.sh                 # builds UI + Linux binaries + torquex:0.5.1
cp .env.example .env       # set POSTGRES_PASSWORD
docker compose up -d
```

Open **http://127.0.0.1:8787**. The first visit asks you to set the login
password. The username is fixed: `TORQUEX`.

The image is built locally; it is not published to a registry. If it already
exists, skip `./build.sh`.

## Configuration

| Variable | Purpose |
| --- | --- |
| `POSTGRES_PASSWORD` | Required database password |
| `TORQUEX_UI_PORT` | Web UI / API port, default `8787` |
| `TORQUEX_PROXY_PORT` | Traffic recording proxy, default `8788` |
| `ANTHROPIC_API_KEY` / `OPENAI_API_KEY` | LLM credentials; can also be set in the UI |
| `ARTEX_LLM_PROVIDER` / `ARTEX_LLM_MODEL` | Optional LLM provider and model |
| `ARTEX_LLM_BASE_URL` / `ARTEX_LLM_PROXY` | Optional compatible endpoint and outbound proxy |
| `TZ` | Container timezone, default `Europe/Rome` |

`ARTEX_*` names are historical internal identifiers kept for compatibility.
Only the user-facing product name is TORQUEX.

## Data and isolation

The stack uses named Docker volumes only:

- `torquex_data` — tasks, sessions, evidence, transcripts
- `torquex_keys` — JWT signing key
- `torquex_pgdata` — PostgreSQL

No host directory is bind-mounted. The image itself contains only the backend,
entrypoint, upstream skills, license and notice.

To stop:

```bash
docker compose down          # keep data
docker compose down -v       # delete the three volumes
```

## Features

- **Dual graphs:** a shared asset graph and a per-task exploration graph, linked
  by anchors.
- **Evidence-backed findings:** captured HTTP traffic, request/response
  evidence, and retest results.
- **Approval gates:** string and regex interception rules.
- **Scope and budgets:** target scope, token and turn budgets.
- **LLM profiles:** multiple providers with failover and token accounting.
- **Assets and coverage:** company-scoped asset graph, coverage ledger and
  force-directed coverage graph.
- **Operations:** reports and exports, task archives, MCP servers, skills and a
  workspace.
- **Single binary:** the Next.js UI is embedded with `go:embed`; PostgreSQL is
  the only external service.

## Development

```bash
./build.sh --no-docker     # UI + binaries only
```

The full `go test ./...` suite needs a disposable PostgreSQL database via
`ARTEX_PG_DSN`; tests that do not need a database run without it.

## License and use

TORQUEX is licensed under **AGPL-3.0**; see [LICENSE](LICENSE). It is a
modified distribution of ARTEX, so it must remain under AGPL-3.0. Upstream
copyright and attribution are kept in [NOTICE](NOTICE).

Use TORQUEX only against systems you own or are explicitly authorized to test,
and comply with applicable law and the in-app terms.
