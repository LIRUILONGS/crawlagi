#!/usr/bin/env bash
# Build the application image without touching npm or the Go module proxy inside the
# image: the frontend bundle and the four Go binaries are produced on the build host,
# then packaged by docker/Dockerfile.offline.
#
# Use this when the build host cannot reach the registries fast enough for
# `docker build .` — the runtime layer is identical, so the image behaves the same.
#
#   bash scripts/build-offline-image.sh
#
# Requires: go (the module pins `toolchain go1.26.5`), node with corepack, docker.

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
IMAGE="${IMAGE:-liruilong/crawlagi:latest}"
VERSION="${PACKAGE_VER:-ce}"
REVISION="${PACKAGE_REV:-}"

cd "$ROOT"

echo "==> frontend bundle"
(cd frontend && pnpm install --frozen-lockfile && pnpm run build)

echo "==> go binaries (linux/amd64)"
BUILD_DIR="$ROOT/build"
rm -rf "$BUILD_DIR"
mkdir -p "$BUILD_DIR/licenses/backend" "$BUILD_DIR/licenses/frontend"
printf 'component,licenses\n' >"$BUILD_DIR/licenses/backend/licenses.csv"
printf 'component,licenses\n' >"$BUILD_DIR/licenses/frontend/licenses.csv"

LDFLAGS="-s -w -X crawlagi/pkg/version.PackageVer=${VERSION}"
if [[ -n "$REVISION" ]]; then
    LDFLAGS="$LDFLAGS -X crawlagi/pkg/version.PackageRev=${REVISION}"
fi

for cmd in crawlagi ctester ftester etester; do
    (cd backend && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
        go build -trimpath -ldflags "$LDFLAGS" -o "$BUILD_DIR/$cmd" "./cmd/$cmd")
done

echo "==> staging the frontend bundle for the docker context"
cp -R frontend/dist "$BUILD_DIR/frontend-dist"

echo "==> image $IMAGE"
docker build -f docker/Dockerfile.offline -t "$IMAGE" .
docker images "$IMAGE" --format '{{.Repository}}:{{.Tag}} {{.Size}}'
