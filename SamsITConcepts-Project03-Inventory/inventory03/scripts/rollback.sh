#!/usr/bin/env bash
set -eu
cd "$(dirname "$0")/.."
export RELEASE="${1:?provide previously built release tag}"
docker image inspect "inventory03-api:$RELEASE" "inventory03-web:$RELEASE" >/dev/null
read -r -p 'Replace running app containers? Type YES: ' answer
[[ "$answer" == YES ]] || exit 1
docker compose up -d --no-build --no-deps api web
bash scripts/verify.sh
