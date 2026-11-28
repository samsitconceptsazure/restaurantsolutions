#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
: "${1:?Provide previously built APP_TAG}"
read -r -p 'Switch API/web to existing tagged images? type YES: ' answer
[[ $answer == YES ]] || exit 1
export APP_TAG="$1"
docker image inspect "samsitconcepts/restaurant-api:$APP_TAG" "samsitconcepts/restaurant-web:$APP_TAG" >/dev/null
docker compose up -d --no-build --no-deps api web
bash scripts/verify.sh
