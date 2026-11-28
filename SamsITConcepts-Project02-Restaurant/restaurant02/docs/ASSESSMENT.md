# Assignments and interview preparation
1. Add a menu category and migration; preserve existing receipts. 2. Add a kitchen queue sorted oldest first and test >100 orders. 3. Implement cancellation with explicit authorization and audit. 4. Add individual identity using OIDC. 5. Add OTLP traces and correlate with logs. 6. Add durable client retry queue and test browser reload. 7. Build a Grafana dashboard and incident report. 8. Restore backup to separate database and measure RTO/RPO.

Questions / answers: Why use decimal? Exact currency arithmetic. Why server-side prices? Client values are untrusted. Why UUID? Retry identity. Why transaction? Header and lines commit together. Why expected status? Prevent concurrent stale writes. Why parameterized SQL? Prevent injection. Why restricted SQL login? Limit blast radius. Why polling? Simple baseline; trades latency and traffic. Why persistent volume? Data survives container recreation. Why not use Developer edition commercially? License restricts use to development/test.

Rubric (100): functional ordering 25, SQL and integrity 20, deployment 15, security 10, monitoring 10, failure recovery 10, documentation 10.
