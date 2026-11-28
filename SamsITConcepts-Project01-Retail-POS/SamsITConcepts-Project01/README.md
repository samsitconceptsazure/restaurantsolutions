# SamsITConcepts | 01 — Convenience Retail POS
Independent educational simulation, not NCR Voyix software. Local-first, single terminal, synthetic INR amounts. No payment network, no card data, no cloud account.

## Quick start
Install Docker Engine/Desktop with Compose v2, Bash, curl, OpenSSL and Python 3. On Windows use WSL2. Allow 4 GB RAM for core services (8 GB recommended with monitoring), 10 GB disk, and initial internet access for images/npm. Docker Desktop licensing depends on organization size and use; check vendor terms. On ARM Macs check CouchDB/Redis image manifests; use an x86 Linux VM if unsupported.

```bash
bash scripts/deploy.sh
bash scripts/verify.sh
```
Open http://localhost:8080. Obtain the generated `LAB_KEY` from `.env` locally, enter it in the UI, add products and checkout. Never commit or share `.env`. Fauxton: http://localhost:5984/_utils/ (credentials in `.env`).

Optional monitoring: `docker compose --profile monitoring up -d`; Prometheus http://localhost:9090, Grafana http://localhost:3000 (admin and GRAFANA_PASSWORD). Stop with `bash scripts/cleanup.sh` (retains data).

See [student manual](docs/LAB.md), [architecture](docs/ARCHITECTURE.md), [research](docs/EVIDENCE.md), [assessment](docs/ASSESSMENT.md), [validation](docs/VALIDATION.md). All amounts are integer paise; 5% tax is fictional, not Indian GST advice. No cloud charges from this configuration. Internet is needed for the first build only. Local hosting consumes electricity and disk.
