#!/usr/bin/env bash
set -eu
cd "$(dirname "$0")/.."
for i in $(seq 1 60); do if curl -fsS http://localhost:8080/health; then break; fi; sleep 2; done
set -a; source .env; set +a
python3 tests/smoke.py
