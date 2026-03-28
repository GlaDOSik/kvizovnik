#!/usr/bin/env bash
set -euo pipefail

IMAGE="${1:-kvizovnik:latest}"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

echo "Building image: $IMAGE"
podman build -t "$IMAGE" "$SCRIPT_DIR/.."

echo "Pruning intermediate build images..."
podman image prune -f

echo "Done. Final image: $IMAGE"
