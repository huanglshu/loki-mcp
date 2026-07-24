#!/usr/bin/env bash

set -Eeuo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
VERSION=`cat "$SCRIPT_DIR/VERSION"`
IMAGE_NAME="harbor.gdalpha.com/alpha-ai-mcp/loki:$VERSION"

echo "VERSION: $VERSION, IMAGE_NAME: $IMAGE_NAME"

if [[ "$#" -gt 1 ]]; then
  printf 'Usage: %s [image[:tag]]\n' "$(basename -- "$0")" >&2
  exit 2
fi

if ! command -v docker >/dev/null 2>&1; then
  printf 'Error: docker is not installed or not available in PATH.\n' >&2
  exit 1
fi

if ! docker info >/dev/null 2>&1; then
  printf 'Error: Docker daemon is not running or is not accessible.\n' >&2
  exit 1
fi

printf 'Building Docker image %s...\n' "$IMAGE_NAME"
docker build \
  --file "$SCRIPT_DIR/Dockerfile" \
  --tag "$IMAGE_NAME" \
  "$SCRIPT_DIR"

printf 'Built Docker image: %s\n' "$IMAGE_NAME"

docker push $IMAGE_NAME