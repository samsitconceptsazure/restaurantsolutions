# Student lab manual
## 1 — Setup and explore
Run `docker version`, `docker compose version`, `docker compose config --quiet` after `bash scripts/setup.sh`. Run deploy and verify from repository root. Inspect `docker compose ps` and `docker compose logs api`. Go tests: `cd backend && go test ./...`. UI: search Tea, add twice, choose 10% discount, cash. Expected subtotal ₹30, discount ₹3, tax ₹1.35, total ₹28.35. Print confirmed receipt. Mock card is merely a label and always accepts valid orders.
## 2 — CouchDB GUI and CLI
Fauxton: sign in with generated admin credentials. Open pos database, All Documents. Product IDs match SKU; receipt IDs begin receipt-. View JSON and revision. CLI (avoid recording secret-bearing commands):
```bash
source .env
curl -u "$COUCH_USER:$COUCH_PASSWORD" http://localhost:5984/pos/_all_docs?include_docs=true
curl -u "$COUCH_USER:$COUCH_PASSWORD" -H 'Content-Type: application/json' -d '{"index":{"fields":["kind"]},"name":"kind-index","type":"json"}' http://localhost:5984/pos/_index
curl -u "$COUCH_USER:$COUCH_PASSWORD" -H 'Content-Type: application/json' -d '{"selector":{"kind":"receipt"}}' http://localhost:5984/pos/_find
```
Catalog source is compiled seed data, mirrored into CouchDB on startup for inspection; editing product documents does not change prices. Assignment: implement authoritative product reads from CouchDB with cache invalidation. CouchDB is the receipt system of record; Redis is disposable. Never edit confirmed receipts. CouchDB JSON is schema-on-read, Go validates order input.
## 3 — Redis
`docker compose exec redis redis-cli GET catalog`; `TTL catalog`; `INFO memory`. Refresh UI within 60 seconds and inspect cache hits. No host port. Redis does not contain payment data.
## 4 — Failure and recovery
Only run against your own disposable lab. Get approval before stopping a shared service.
| Failure | Action | Expected | Recovery |
|---|---|---|---|
| Cache down | docker compose stop redis | catalog still available | docker compose start redis |
| Database down | docker compose stop couchdb | checkout fails with 503; no confirmed receipt | docker compose start couchdb; retry pending sale |
| API restart | docker compose restart api | temporary failure; receipts retained | wait for health |
| Duplicate sale | bash scripts/verify.sh | same ID returns identical receipt | no action |
| Internet down | disconnect WAN after images built, keep localhost | local checkout continues | reconnect |
| Invalid discount | send 11 via API | HTTP 400 | fix input |
If wrong key, correct it and retry. Pending sale stored in browser localStorage without key. For invalid payload, inspect and clear pending-pos in browser developer tools only after verifying no receipt exists; never clear an uncertain successful transaction without checking CouchDB.
## 5 — Backup and recovery
Stop API to quiesce writes. Use CouchDB replication to a separate authenticated lab instance or export `_all_docs?include_docs=true` to restricted local file for inspection. JSON export is not a full database backup; do not import revisions blindly. For a physical backup stop CouchDB before copying its named volume; see https://docs.couchdb.org/en/stable/maintenance/backups.html. Restore into a separate empty test volume using same CouchDB version and verify receipt IDs and totals before switching. Normal compose down preserves volume. Do not use down -v except for explicitly approved disposable data destruction.
## 6 — Monitoring and performance
Enable monitoring profile. Prometheus query `rate(pos_requests_total[1m])`, `pos_failures_total`, `pos_cache_hits_total`. In Grafana create panels using preconfigured Prometheus datasource. Counters are process-local and reset on restart. Install k6 separately and run `k6 run tests/load.js`; catalog p95 target <500ms is a lab goal, not measured performance. JSON logs include method/path/duration but no secret or body. Trace extension: instrument Go HTTP requests with OpenTelemetry SDK and export to Jaeger; no exporter included in baseline.
## 7 — CI and rollback
Initialize git, commit without .env, tag a known-good revision after successful smoke test. Push to your own GitHub repository to trigger workflow. Inspect Actions logs and smoke test. `bash scripts/rollback.sh <tested-tag>` after approval rebuilds code, retains data; incompatible schema changes require separate recovery.
## 8 — Security and troubleshooting
Local loopback only; shared checkout key is not enterprise identity or RBAC. API uses database admin for beginner bootstrap; production extension: separate initializer and restricted application DB member, TLS, Redis ACL, OIDC, audited roles, secret manager, immutable images and SBOM. Do not expose this stack publicly. Port conflict: change host mapping and corresponding verify URL. Database unavailable: inspect credentials, health and volume ownership; do not delete volume. On credential change reconcile CouchDB config and restart. If browser returns 502 inspect API startup logs and wait or restart web. For checkout ambiguity verify receipt ID before retry with same key. No hardware or real payment provider.
