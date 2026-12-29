# PLS Sync Manager (Standalone Go GUI + Sync Hub)

Lightweight, low-memory Go application (using Go `html/template` — **no Node.js or Next.js**) that runs **separately** from `pls-basic`.

It provides:
1. A **web GUI** (`/`) to onboard client organizations, generate/rotate API keys, activate/deactivate clients, and inspect synced records.
2. The **multi-tenant sync API** (`/api/v1/sync/push` and `/api/v1/sync/pull`) for hybrid `pls-basic` devices.

## Quick Start

```bash
export ADMIN_API_KEY="replace-with-a-strong-secret"
export SYNC_LISTEN=":2156"
go run .
```

Open `http://localhost:2156` in your browser and sign in with `ADMIN_API_KEY`.

## Environment Variables

| Variable | Default | Description |
| --- | --- | --- |
| `SYNC_LISTEN` | `:2156` | HTTP listen address |
| `ADMIN_API_KEY` | *(required)* | Admin password for the web GUI and `/api/v1/admin/*` |
| `DB_DRIVER` | `sqlite` | `sqlite` (default) or `mysql` |
| `DATABASE_URL` | `./data/pls-sync-manager.sqlite` | SQLite path or MySQL DSN |

## Online-Only vs Hybrid Mode in `pls-basic`

- **Online-only (Hybrid Mode OFF)**: `pls-basic` does **not** record anything into `sync_outbox` and does not show cloud sync badges.
- **Hybrid Mode (ON)**: Enter this server's URL, the client's `Facility ID`, and one-time `API Key` in `pls-basic → Platform → Cloud Sync`, then toggle Hybrid Mode **ON**.
