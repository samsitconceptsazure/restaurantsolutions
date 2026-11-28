#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
read -r -p 'Stop lab containers (retain SQL data)? type YES: ' answer
[[ $answer == YES ]] && docker compose --profile monitoring down
