# Distributor

Multi-tenant management software for distributors: orders, delivery settlement, stock, shop dues, cash, company accounts, claims, payroll and profit.

Status: early development. Nothing is released yet.

- `docs/plan.md`: product and build plan
- `api/`: Go backend
- `app/`: Flutter app (Android, iOS, web, desktop)

## Run it locally

```sh
scripts/dev.sh
```

Starts PostgreSQL in Podman or Docker, the API on port 8080 and the web app on http://localhost:5173.
The first run writes a test sign-in to `.env.dev`. `scripts/dev.sh reset` starts over.
