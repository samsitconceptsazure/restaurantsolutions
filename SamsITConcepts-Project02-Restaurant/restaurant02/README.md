# SamsITConcepts Project 02 — Restaurant Order & Kitchen Display
Independent educational simulation, not NCR Voyix software. Local Docker Compose lab. Requires Docker Compose v2, Bash, OpenSSL, Python 3, internet for initial builds, x86-64 Linux container support, 8 GB RAM (12 GB preferred with monitoring), 15 GB disk. SQL Server Developer is for development/testing only; review its license and Docker Desktop terms. Apple Silicon SQL Server amd64 emulation is unsupported by Microsoft and may fail; use an x86-64 Linux host instead. No cloud resources provisioned.

```bash
bash scripts/setup.sh
bash scripts/deploy.sh
```
Open http://localhost:8080 in two tabs. Read WAITER_KEY and KITCHEN_KEY privately from .env. Select waiter in one tab and kitchen in the other. Send an order, prepare it, mark ready, then mark served. Polling interval 3 seconds. Swagger: http://localhost:8080/swagger/index.html. API keys go in X-Lab-Key header (use curl; Swagger does not have an auth scheme configured). Health: /health. Smoke tests create a synthetic served order each run. See docs/LAB.md, docs/ARCHITECTURE.md, docs/ASSESSMENT.md, docs/EVIDENCE.md and docs/VALIDATION.md.

Stop with `bash scripts/cleanup.sh` (retains database). Keep .env with the database volume; changing passwords in .env does not rotate existing SQL logins. Never commit .env. All ports bind to loopback. Local HTTP and trusted self-signed SQL certificate are lab-only. Do not expose to LAN or internet. No real customer or payment data.
