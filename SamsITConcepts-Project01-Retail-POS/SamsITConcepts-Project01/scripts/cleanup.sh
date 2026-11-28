#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
read -r -p 'Stop lab containers (keep receipts)? Type YES: ' answer
[[ $answer == YES ]] && docker compose --profile monitoring down
