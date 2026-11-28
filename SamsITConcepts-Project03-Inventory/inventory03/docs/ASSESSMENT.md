# Assessment (100 marks)
Deployment 15; stock operations 20; transaction integrity/idempotency 20; SQL queries 15; monitoring 10; failure recovery 10; documentation 10.

Assignments: add category filtering; implement CSV export; add supplier purchase order workflow; add per-store stock with composite key; add OpenTelemetry spans; implement outbox and offline synchronization in later labs.

Interview questions and answers:
1. Why transaction? Ledger and balance commit together or neither does.
2. Why conditional UPDATE? PostgreSQL locks and rechecks row conditions to prevent negative stock under concurrency.
3. Why idempotency key? Retry after ambiguous network failure without double applying a movement.
4. Why separate DB role? Limit impact of API compromise.
5. Why PostgreSQL volume? Container replacement must not erase data.
6. What is reorder threshold? Stock level that triggers advisory replenishment.
7. How detect outage? Readiness, error metrics and request logs.
8. How scale to multiple stores? Partition stock by store, define synchronization and conflict rules; avoid assuming shared local database.
