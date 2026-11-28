#!/usr/bin/env bash
set -eu
cd "$(dirname "$0")/.."
read -r -p 'Stop lab containers (retain database)? Type YES: ' answer
[[ "$answer" == YES ]] && docker compose --profile monitoring down
