#!/usr/bin/env bash
set -euo pipefail

CONTAINER_NAME="kvizovnik-db"
VOLUME_NAME="kvizovnik-db-data"
IMAGE="docker.io/library/postgres:latest"
DB_USER="kvizovnik"
DB_PASSWORD="kvizovnik"
DB_NAME="kvizovnik"
PORT=5432

if ! podman volume exists "$VOLUME_NAME"; then
  echo "Creating volume $VOLUME_NAME..."
  podman volume create "$VOLUME_NAME"
fi

if podman container exists "$CONTAINER_NAME"; then
  echo "Container $CONTAINER_NAME already exists, starting if stopped..."
  podman start "$CONTAINER_NAME"
else
  echo "Creating and starting container $CONTAINER_NAME..."
  podman run -d \
    --name "$CONTAINER_NAME" \
    -e POSTGRES_USER="$DB_USER" \
    -e POSTGRES_PASSWORD="$DB_PASSWORD" \
    -e POSTGRES_DB="$DB_NAME" \
    -p "$PORT:5432" \
    -v "$VOLUME_NAME:/var/lib/postgresql/data" \
    "$IMAGE"
fi

echo "PostgreSQL is running on port $PORT"
echo "  host:     localhost"
echo "  port:     $PORT"
echo "  user:     $DB_USER"
echo "  password: $DB_PASSWORD"
echo "  database: $DB_NAME"
