#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
source .env
url=http://localhost:8080
curl -fsS "$url/health"
curl -fsS "$url/api/products"
id="test-$(openssl rand -hex 12)"
body='{"items":[{"id":"tea","qty":2}],"discount":10,"payment":"cash"}'
a=$(curl -fsS -H "X-Lab-Key: $LAB_KEY" -H "Idempotency-Key: $id" -H 'Content-Type: application/json' -d "$body" "$url/api/checkout")
b=$(curl -fsS -H "X-Lab-Key: $LAB_KEY" -H "Idempotency-Key: $id" -H 'Content-Type: application/json' -d "$body" "$url/api/checkout")
python3 -c 'import json,sys;a,b=map(json.loads,sys.argv[1:]);assert a==b and a["total"]==2835; print("Checkout and replay passed")' "$a" "$b"
