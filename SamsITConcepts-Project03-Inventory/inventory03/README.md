# SamsITConcepts Project 03 — Retail Inventory Management
Independent educational simulation, not NCR Voyix software. Go, React/TypeScript, PostgreSQL, Docker Compose. No previous lab required.

## Quick start
Install Docker Engine/Desktop with Compose v2, Bash, OpenSSL, curl and Python 3. Recommended 4 CPU, 8 GB RAM, 10 GB disk. Initial build requires internet. Use an isolated local machine.

```bash
bash scripts/setup.sh
bash scripts/deploy.sh
```
Open http://localhost:8080 and enter WRITE_KEY from `.env` to record movements. Never publish `.env`. Verification creates a receipt and reversal (audit entries remain). Read-only endpoints are intentionally unauthenticated on loopback.

Optional monitoring: `docker compose --profile monitoring up -d`; Grafana http://localhost:3000 (admin, GRAFANA_PASSWORD), Prometheus http://localhost:9090. PostgreSQL localhost:5433. See docs/LAB.md, ARCHITECTURE.md, EVIDENCE.md, ASSESSMENT.md, VALIDATION.md.

Stop with `bash scripts/cleanup.sh` (retains database). No cloud deployment or charges required; hardware, internet, Docker Desktop licensing and CI usage excluded.
