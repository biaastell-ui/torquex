#!/usr/bin/env bash
# TORQUEX — clean, reproducible build.
#
# Builds the static UI, the Linux binaries (arm64 + amd64), stages a minimal
# Docker context, verifies that no personal/runtime data can leak into it, and
# builds the image.
#
# Usage:
#   ./build.sh                # everything, including docker build
#   ./build.sh --no-docker    # artifacts + image context only
#   VERSION=0.5.1 ./build.sh
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
export GOCACHE="${GOCACHE:-$ROOT/.gocache}"
SRC="${SRC:-$ROOT/src}"
CTX="$ROOT/build-context"
DIST="$ROOT/dist"
VERSION="${VERSION:-0.5.1}"
IMAGE="${IMAGE:-torquex}"
BUILD_DOCKER=1
[[ "${1:-}" == "--no-docker" ]] && BUILD_DOCKER=0

log() { printf '\n==> %s\n' "$*"; }
die() { printf 'ERROR: %s\n' "$*" >&2; exit 1; }

command -v go >/dev/null || die "go not found"
command -v node >/dev/null || die "node not found"
command -v npm >/dev/null || die "npm not found"

[[ -d "$SRC" ]] || die "source tree not found: $SRC"

# ---------------------------------------------------------------------------
# 0. Refuse to build from a tree that contains known personal artifacts.
# ---------------------------------------------------------------------------
log "checking source tree for personal data"
for p in .env config.json jwt.key data transcripts artex.log build.log artex_output; do
  if [[ -e "$SRC/$p" ]]; then
    die "refusing to build: $SRC/$p exists (personal/runtime data). Use a clean export."
  fi
done
if find "$SRC" -maxdepth 2 \( -name '*.db' -o -name '*.db-wal' -o -name '*.db-shm' \) | grep -q .; then
  die "refusing to build: database files found in source tree"
fi

# Only upstream skills may ship. Anything else is treated as user data.
expected_skills="api-recon playwright-cli scopesentry"
actual_skills="$(find "$SRC/skills" -mindepth 1 -maxdepth 1 -type d -exec basename {} \; | sort | tr '\n' ' ' | sed 's/ $//')"
if [[ "$actual_skills" != "$expected_skills" ]]; then
  die "unexpected skills in source tree: [$actual_skills] (expected: [$expected_skills])"
fi

# ---------------------------------------------------------------------------
# 1. Static UI
# ---------------------------------------------------------------------------
log "building static UI"
if [[ ! -d "$SRC/web/node_modules" ]]; then
  ( cd "$SRC/web" && npm ci )
fi
( cd "$SRC/web" && NEXT_TELEMETRY_DISABLED=1 npm run build:static )
mkdir -p "$SRC/server/webui"
rm -rf "$SRC/server/webui/dist"
cp -R "$SRC/web/out" "$SRC/server/webui/dist"

# ---------------------------------------------------------------------------
# 2. Linux binaries with embedded UI, staged straight into the context
# ---------------------------------------------------------------------------
log "building Linux binaries"
rm -rf "$CTX"
mkdir -p "$CTX"
LDFLAGS="-s -w -buildid= -X main.version=$VERSION"
for arch in arm64 amd64; do
  mkdir -p "$CTX/dist/$arch"
  ( cd "$SRC" && CGO_ENABLED=0 GOOS=linux GOARCH="$arch" \
      go build -tags embedui -trimpath -ldflags "$LDFLAGS" \
      -o "$CTX/dist/$arch/artex" ./cmd/artex )
  printf '    %-6s %s\n' "$arch" "$(du -h "$CTX/dist/$arch/artex" | cut -f1)"
done

# ---------------------------------------------------------------------------
# 3. Minimal Docker context (only files the image is allowed to contain)
# ---------------------------------------------------------------------------
log "staging Docker context"
cp "$SRC/Dockerfile" "$CTX/Dockerfile"
cp "$SRC/start.sh" "$CTX/start.sh"
cp "$SRC/LICENSE" "$CTX/LICENSE"
cp "$SRC/NOTICE" "$CTX/NOTICE"
cp -R "$SRC/skills" "$CTX/skills"

# The context must be boring: no secrets, no state, no custom skills.
for p in .env .env.local config.json jwt.key data transcripts artex_output artex.log build.log; do
  if [[ -e "$CTX/$p" ]]; then
    die "leak detected in Docker context: $p"
  fi
done
if find "$CTX" \( -name '*.db' -o -name '*.db-wal' -o -name '*.db-shm' -o -name '*.log' \) | grep -q .; then
  die "leak detected: database/log file in Docker context"
fi
ctx_skills="$(find "$CTX/skills" -mindepth 1 -maxdepth 1 -type d -exec basename {} \; | sort | tr '\n' ' ' | sed 's/ $//')"
[[ "$ctx_skills" == "$expected_skills" ]] || die "unexpected skills in Docker context: [$ctx_skills]"
[[ -s "$CTX/dist/arm64/artex" && -s "$CTX/dist/amd64/artex" ]] || die "missing binaries"
log "context clean: $(du -sh "$CTX" | cut -f1), skills: $ctx_skills"

# ---------------------------------------------------------------------------
# 4. Image
# ---------------------------------------------------------------------------
if [[ "$BUILD_DOCKER" == 1 ]]; then
  command -v docker >/dev/null || die "docker not found"
  log "building $IMAGE:$VERSION"
  DOCKER_BUILDKIT=1 docker build \
    --build-arg "VERSION=$VERSION" \
    -t "$IMAGE:$VERSION" \
    -t "$IMAGE:latest" \
    "$CTX"
  docker image inspect "$IMAGE:$VERSION" \
    --format 'image: {{.RepoTags}}  size: {{.Size}}' || true
fi

# ---------------------------------------------------------------------------
# 5. Distributable source + files
# ---------------------------------------------------------------------------
log "writing distribution files"
mkdir -p "$DIST"
cp "$ROOT/README.md" "$DIST/README.md"
cp "$ROOT/docker-compose.yml" "$DIST/docker-compose.yml"
cp "$ROOT/.env.example" "$DIST/.env.example"
cp "$SRC/LICENSE" "$SRC/NOTICE" "$DIST/"
tar czf "$DIST/torquex-$VERSION-source.tar.gz" \
  --exclude='node_modules' --exclude='.next' --exclude='src/web/out' \
  --exclude='src/server/webui/dist' --exclude='.DS_Store' \
  -C "$ROOT" src README.md docker-compose.yml .env.example NOTICE LICENSE

log "done"
printf '  image:  %s:%s (and :latest)\n' "$IMAGE" "$VERSION"
printf '  source: %s\n' "$DIST/torquex-$VERSION-source.tar.gz"
