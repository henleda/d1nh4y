#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
COMPOSE_FILE="${ROOT_DIR}/infra/docker-compose.yml"

if ! command -v docker >/dev/null 2>&1; then
  echo "Docker is required to run the demo stack." >&2
  exit 1
fi

trap 'docker compose -f "${COMPOSE_FILE}" down' EXIT

echo "Building and starting the d1nh4y demo stack..."
docker compose -f "${COMPOSE_FILE}" up --build

