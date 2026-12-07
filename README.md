# KAZI SuperApp — On-Demand Delivery, Mobility & Services Platform

KAZI SuperApp is a full-stack multi-vertical platform combining **Food & Grocery Delivery**, **Turbo Mart**, **Pharmacy**, **Ride-Hailing & Parcel Courier**, **Group & Scheduled Orders**, **SuperApp Service Verticals** (Home, Beauty, Laundry, Telehealth, Travel, Transport, Events, Charity), **KAZI Pay Wallet & Loyalty**, and dedicated **Admin**, **Merchant**, and **Rider** portals.

---

## Tech Stack

| Layer | Technologies |
| :--- | :--- |
| **Backend** | Go (Chi router, GORM), PostgreSQL + PostGIS, Redis, Kafka, NATS, Meilisearch, SeaweedFS / S3, LiveKit |
| **Frontend** | SvelteKit 5 (Runes), TypeScript, Tailwind CSS v4, shadcn-svelte, Capacitor (Android APK) |
| **Infrastructure** | Docker Compose, Nginx, Kong API Gateway, GitHub Actions CI/CD |

---

## Repository Structure

```text
Kazi/
├── backend/                     # Go API server, background worker, modules & migrations
│   ├── cmd/                     # Entrypoints (api, worker, convert-images)
│   ├── internal/
│   │   ├── models/              # GORM database models
│   │   ├── modules/             # Domain modules (admin, auth, calling, finance, logistics, order, payment, platform, restaurant, ...)
│   │   ├── events/              # Async event handlers & dispatch watchers
│   │   └── shared/              # Shared utilities (validator, security, response, storageurl, catalogcfg)
│   └── migrations/              # SQL up/down schema migrations
├── frontend/                    # SvelteKit 5 web & Capacitor mobile app
│   ├── src/routes/
│   │   ├── (admin)/admin/       # Admin control center (orders, bookings, dispatch, finance, verticals, ...)
│   │   ├── (merchant)/merchant/ # Merchant KDS, menu, inventory, payouts & settings
│   │   ├── (rider)/rider/       # Rider radar, deliveries, rides, earnings & profile
│   │   └── ...                  # Public customer storefront (/food, /rides, /parcel, /turbo-mart, /services, ...)
│   └── src/lib/                 # Reusable components, stores, API client, i18n locales
├── docker/                      # Nginx, Kong & monitoring container configs
├── docs/
│   ├── architecture/            # System, backend, frontend, database, DevOps & AI plans
│   ├── guides/                  # VPS access, deployment, QA playbook, onboarding & import/export guides
│   └── archive/                 # Historical audits and completed planning notes
├── scripts/
│   ├── local/                   # One-click Windows local dev scripts (start-all.bat, stop-all.bat, ...)
│   ├── ops/                     # Production deploy, DB backup/restore, APK build & Docker maintenance
│   └── seed/                    # Optional SQL seed datasets
├── mobile_apps/                 # Latest compiled Customer & Rider APKs
├── docker-compose.yml           # Full stack compose configuration
├── docker-compose.local.yml     # Local infrastructure-only compose configuration
└── docker-compose.prod.yml      # Production compose overrides
```

---

## Quick Start (Local Development)

### 1. Environment Configuration
Copy the example environment files and fill in your local credentials:

```bash
cp .env.example .env
cp backend/.env.example backend/.env
cp frontend/.env.example frontend/.env
```

### 2. Run Locally (Windows One-Click)
Run the local infrastructure in Docker and start Backend API, Worker, and Frontend with hot reload:

```powershell
.\scripts\local\start-all.bat
```

Stop all local services:

```powershell
.\scripts\local\stop-all.bat
```

### 3. Run Manually
```bash
# Start infrastructure (PostgreSQL, Redis, Kafka, NATS, Meilisearch, SeaweedFS, Nginx, Kong)
docker compose -f docker-compose.local.yml up -d

# Backend API (http://localhost:8000)
cd backend && go run ./cmd/api

# Frontend Dev Server (http://localhost:3000)
cd frontend && npm install && npm run dev
```

---

## Verification & Testing

```bash
# Backend build, static analysis, and unit tests
cd backend
go build ./...
go vet ./...
go test ./...

# Frontend typecheck and production build
cd frontend
npm run check
npm run build
```

---

## Production Deployment

Production deployments run automatically via GitHub Actions ([`.github/workflows/deploy.yml`](.github/workflows/deploy.yml)) calling [`scripts/ops/deploy.sh`](scripts/ops/deploy.sh), which:
1. Rebuilds only changed services (`backend`, `frontend`, `nginx`).
2. Verifies `/api/v1/health` before completing.
3. Automatically prunes dangling Docker images and caps Docker build cache at 5 GB.

---

## Documentation Index

### Architecture (`docs/architecture/`)
- [`BACKEND_PLAN.md`](docs/architecture/BACKEND_PLAN.md) — Go backend modules, API design & background workers
- [`FRONTEND_PLAN.md`](docs/architecture/FRONTEND_PLAN.md) — SvelteKit 5 architecture, portals & state management
- [`DATABASE_PLAN.md`](docs/architecture/DATABASE_PLAN.md) — PostgreSQL + PostGIS schema & indexing strategy
- [`DEVOPS_PLAN.md`](docs/architecture/DEVOPS_PLAN.md) — Docker, Kong, Nginx & production operations
- [`AI_INTEGRATION_PLAN.md`](docs/architecture/AI_INTEGRATION_PLAN.md) — AI assistant, smart search & voice ordering
- [`FEATURE_BLUEPRINT.md`](docs/architecture/FEATURE_BLUEPRINT.md) — End-to-end SuperApp feature blueprint

### Operational Guides (`docs/guides/`)
- [`VPS_ACCESS_GUIDE.md`](docs/guides/VPS_ACCESS_GUIDE.md) — Production VPS access & maintenance
- [`manual-vps-update-steps.md`](docs/guides/manual-vps-update-steps.md) — Manual VPS update steps
- [`MANUAL_QA_PLAYBOOK.md`](docs/guides/MANUAL_QA_PLAYBOOK.md) — End-to-end manual QA checklist
- [`PARTNER_ONBOARDING.md`](docs/guides/PARTNER_ONBOARDING.md) — Merchant & Rider onboarding workflows
- [`IMPORT_EXPORT.md`](docs/guides/IMPORT_EXPORT.md) — Catalog CSV/Excel import & export guide
- [`TECHNICAL_MANUAL.md`](docs/TECHNICAL_MANUAL.md) & [`USER_MANUAL.md`](docs/USER_MANUAL.md) — Technical & user manuals
