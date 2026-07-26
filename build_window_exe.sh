#!/usr/bin/env sh
set -eu

cd "$(dirname "$0")"

CGO_ENABLED=0 GOOS=windows GOARCH=amd64 \
  go build -trimpath -ldflags="-s -w" -o loki-mcp-server.exe ./cmd/server

printf 'Build successful: loki-mcp-server.exe (windows/amd64, static)\n'
printf 'Output directory: %s\n' "$(pwd)"
