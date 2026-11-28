#!/usr/bin/env bash
set -eu
cd "$(dirname "$0")/.."
if [[ -e .env ]]; then echo 'Keeping existing credentials'; exit 0; fi
umask 077
for key in DB_PASSWORD APP_PASSWORD WRITE_KEY GRAFANA_PASSWORD; do printf '%s=%s\n' "$key" "$(openssl rand -hex 24)"; done > .env
