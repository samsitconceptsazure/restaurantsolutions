#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
if [[ -f .env ]]; then echo 'Keeping existing credentials'; exit; fi
umask 077
for name in SA_PASSWORD APP_PASSWORD WAITER_KEY KITCHEN_KEY GRAFANA_PASSWORD; do printf '%s=Aa1_%s\n' "$name" "$(openssl rand -hex 20)"; done > .env
