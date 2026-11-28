#!/usr/bin/env bash
set -eu
cd "$(dirname "$0")/.."
bash scripts/setup.sh
docker compose up -d --build
bash scripts/verify.sh
