#!/usr/bin/env bash
cd "$(dirname "$0")"
if [ -f .env ]; then set -a; . <(tr -d '\r' < .env); set +a; fi

COMPOSE="docker compose -f compose.test.yml"

$COMPOSE up --build --attach tests --exit-code-from tests
status=$?
$COMPOSE down -v

exit $status