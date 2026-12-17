#!/usr/bin/env bash
cd "$(dirname "$0")"
if [ -f .env ]; then set -a; . <(tr -d '\r' < .env); set +a; fi

docker compose -f compose.yml up --build
docker compose -f compose.yml down