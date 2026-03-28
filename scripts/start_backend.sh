#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BACKEND_DIR="$SCRIPT_DIR/../backend"

cd "$BACKEND_DIR"
echo "Generating swagger docs..."
cd cmd/server && "$(go env GOPATH)/bin/swag" init --parseDependency -d ./,../../internal/handlers,../../internal/models -o ../../docs && cd "$BACKEND_DIR"

echo "Building backend..."
go build -o server ./cmd/server

echo "Starting backend..."
exec ./server -config config.json
