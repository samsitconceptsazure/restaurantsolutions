# Student lab manual
## 1. Deploy and inspect
Follow README. Run `docker compose ps`, `docker compose logs api`, `bash scripts/verify.sh`. Docker Desktop Containers view shows db, api and web; inspect logs there. If ports conflict, change host ports and update verification URLs. Keep bindings on loopback.
## 2. Stock operations
Search Milk, note stock 12 and reorder 15. Enter WRITE_KEY from .env, select SKU002, quantity 20, reason Supplier delivery. Submit and verify 32 units and cleared alert. Issue -5 with reason Sale; expect 27. Attempt -1000; expect conflict and unchanged balance. Refresh report and inspect ledger. Replenishment suggestions target twice the reorder threshold; no automatic purchase order.
## 3. PostgreSQL GUI and CLI
Install pgAdmin or DBeaver locally. Register PostgreSQL host localhost, port 5433, database inventory, user inventory_admin, password DB_PASSWORD from .env. Use inventory_app and APP_PASSWORD for restricted access. Local connection is unencrypted; never expose to LAN. In Query Tool execute:
```sql
SELECT * FROM products ORDER BY sku;
SELECT * FROM products WHERE stock<=reorder;
SELECT sku,sum(delta) AS net_movement FROM movements GROUP BY sku;
SELECT sku, sum(delta) FILTER (WHERE delta>0) AS receipts FROM movements GROUP BY sku;
SELECT * FROM movements ORDER BY created_at DESC;
EXPLAIN SELECT * FROM movements WHERE sku='SKU001';
```
CLI: `docker compose exec db psql -U inventory_admin -d inventory`. Schema and grants in db/init.sh; initialization runs only on empty volume. The initial stock is a baseline, not a ledger entry.
## 4. API
GET /health, /api/products, /api/movements; POST /api/movements with X-Lab-Key and JSON {"id":"unique-id-at-least-16-chars","sku":"SKU001","delta":5,"reason":"delivery"}. Repeat identical ID to test idempotency; different payload with same ID returns 409. Unknown SKU may return 503 due to FK constraint. IDs are client generated. Pending retries survive only while browser tab stays open. Never retry an uncertain commit with a new ID.
## 5. Monitoring
Enable monitoring profile. In Grafana Explore select Prometheus and run `rate(inventory_requests_total[1m])` and `rate(inventory_errors_total[1m])`. Inspect Prometheus Targets. Logs contain request ID, method, path and duration; correlate with response X-Request-ID. No distributed trace exporter; add OpenTelemetry as extension. Run `k6 run tests/load.js` after installing k6.
## 6. Failure drills (isolated lab only; approve downtime before running)
Stop db with `docker compose stop db`; refresh UI, attempt movement; expect failure, not success. Start db with `docker compose start db`, wait for health, retry same pending movement. Restart api and confirm data remains. Disconnect WAN after images built; local service should continue. Run two concurrent issues against limited stock; only valid total can commit. Test unauthorized POST and conflicting ID with verify script. Capture evidence and restore services.
## 7. Backup and recovery
`docker compose exec -T db pg_dump -U inventory_admin -d inventory -Fc > inventory.dump` then `docker compose exec -T db pg_restore -l < inventory.dump`. For a non-destructive restore drill create a separate database inventory_restore and restore using `pg_restore --no-owner -U inventory_admin -d inventory_restore` through docker compose exec -T db with input redirection. Compare counts. Do not overwrite live database. Backup excludes cluster roles; recreate separately for new clusters.
## 8. Release and rollback
Build a tagged release with `RELEASE=v1 docker compose build api web`; deploy with `RELEASE=v1 docker compose up -d`. Repeat for v2 after code changes. `bash scripts/rollback.sh v1` prompts before replacing app containers. Schema changes require separate compatible migrations; rollback does not revert data. CI builds and verifies on GitHub-hosted Linux.
## 9. Troubleshooting / runbook
Health 503: check db logs, readiness and credentials. Existing volume retains original credentials; do not regenerate .env. Build failures: check registry/network and CPU architecture. 401: check key. 409: inspect stock and movement ID. Nginx 502: inspect api logs and restart web if backend IP changed. Record incident start, impact, request ID, metrics, suspected cause, recovery, verification and preventive action. Escalate persistent DB errors; do not delete volume as first response.
## 10. Cleanup and cost
Run cleanup script to stop containers with approval. Volumes retained. No cloud quotas needed. Optional future cloud regions: GCP asia-south1, Azure centralindia, AWS us-east-1; check service availability, quota and pricing before deployment; no cloud IaC included. Local PostgreSQL avoids managed database fees. Never use real customer data.
