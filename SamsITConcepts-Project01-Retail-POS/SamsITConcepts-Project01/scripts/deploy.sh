#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
bash scripts/setup.sh
docker compose up -d --build
for i in $(seq 1 90); do curl -fsS http://localhost:8080/health && exit 0; sleep 2; done
docker compose logs --tail=50
exit 1
