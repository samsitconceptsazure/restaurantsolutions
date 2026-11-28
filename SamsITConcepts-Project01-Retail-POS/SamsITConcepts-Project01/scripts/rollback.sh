#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
: "${1:?Provide a previously tested git tag or commit}"
git diff --quiet && git diff --cached --quiet || { echo 'Commit local changes first'; exit 1; }
read -r -p 'Checkout requested revision and rebuild? Type YES: ' answer
[[ $answer == YES ]] || exit 1
git switch --detach "$1"
bash scripts/deploy.sh
