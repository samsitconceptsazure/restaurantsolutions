# Assessment and interview preparation
| Task | Marks |
|---|---:|
| Deploy and complete checkout | 25 |
| Inspect persisted receipt and cache | 20 |
| Verify replay and billing tests | 20 |
| Recover from database/cache outage and write RCA | 20 |
| Monitoring and CI demonstration | 15 |

Questions and answers:
1. Why integer currency? Avoid binary floating point rounding; define rounding policy explicitly.
2. Why CouchDB? JSON documents and revision-based updates; useful for later replication exercises.
3. Why Redis? Fast disposable catalog cache, never authoritative receipt storage.
4. Why deterministic receipt ID? Atomic create conflict enables retry without duplicate persisted sale.
5. What if database fails after commit? Retry same key and compare stored order.
6. Why local edge? Checkout need not depend on WAN.
7. What is missing for production? Identity, RBAC, payment certification, stronger secrets, HA, backup validation, audit and inventory concurrency.
Assignments: implement CouchDB-backed catalog, add barcode UI, add OTel tracing, separate DB roles, test restore and report measured RTO/RPO. Write RCA with symptom, evidence, root cause, mitigation, prevention and owner. Present architecture and live outage recovery in 10 minutes.
