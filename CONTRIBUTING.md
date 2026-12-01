# Contributing

This repository is a distribution. Two things can change:

- **packaging** — `build.sh`, `docker-compose.yml`, `Dockerfile`, the image context
- **the rebrand** — `src/web` strings, theme, locale defaults

Everything else belongs [upstream](https://github.com/RuoJi6/ARTEX). If you want to change
the engine, the faster path is a PR there; I take it back on the next upstream bump.

## Build

```sh
./build.sh --no-docker    # UI + both Linux binaries into build-context/
./build.sh                # the above, then the image
```

Needs Docker with BuildKit, Go 1.26+, Node 22 with npm. `build.sh` refuses to run if `src/`
contains runtime data — that is deliberate, do not work around it by deleting the check.

## Before you open a PR

- `(cd src && go build ./... && go vet ./internal/diagnostics)` passes
- `(cd src/web && npm run build:static)` passes
- the image still starts and serves `/api/health` on a clean volume
- no new file in the build context: `dist/`, `.env`, `config.json`, `jwt.key`, `*.db`,
  `*.log`, custom skills under `skills/`

Two commits for two ideas. A rebase, not a merge commit.

## Commit messages

`area: what changed`, where area is one of `docker`, `build`, `web`, `docs`, `fix`. Lower
case, imperative, no trailing period. If a commit closes an issue, say so in the body.

## Licensing

Contributions are AGPL-3.0, same as the project. By opening a PR you confirm you have the
right to submit the code under that licence.
