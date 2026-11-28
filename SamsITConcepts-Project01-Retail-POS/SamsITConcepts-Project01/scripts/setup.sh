#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
if [ ! -f .env ]; then
 umask 077
 printf 'COUCH_USER=posadmin\nCOUCH_PASSWORD=%s\nLAB_KEY=%s\nGRAFANA_PASSWORD=%s\n' "$(openssl rand -hex 20)" "$(openssl rand -hex 20)" "$(openssl rand -hex 20)" > .env
fi
