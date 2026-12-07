# KAZI SuperApp — Technical Handover Manual

**Audience:** Incoming Backend, Frontend, Mobile, and DevOps Engineers  
**Goal:** Enable any engineer to set up, understand, debug, and ship safely on Day 1.

---

## 1. System Architecture

| Layer | Technology | Purpose |
|---|---|---|
| Backend API | Go 1.27, `chi/v5`, GORM | Modular monolith (`backend/cmd/api/main.go`) |
| Primary Database | PostgreSQL 16 + PostGIS (`kazi_postgres`) | Relational + geospatial zone/rider queries |
| Connection Pool | PgBouncer (`kazi_pgbouncer`) | Production DB connection pooling |
| Cache & Geo | Redis (`kazi_redis`) | Sessions, rate limits, live rider geo, FX cache |
| Messaging | NATS + Kafka | Real-time events, notifications, order pipeline |
| Search | PostgreSQL ILIKE/Prefix + Meilisearch | Instant 3-char prefix search & catalog indexing |
| Object Storage | SeaweedFS S3 (`kazi-media`) | Product images, KYC, store banners |
| Calling | LiveKit (`kazi_livekit`) | Free in-app customer/merchant/rider/admin voice calls |
| Frontend Web | SvelteKit 5 (Runes), TypeScript, Tailwind CSS v4 | Customer, Merchant, Rider, and Admin portals |
| Reverse Proxy | Nginx (`kazi_nginx`) + Docker Compose | TLS termination & routing on VPS (`/opt/kazi`) |

---

## 2. Repository Layout

```text
Kazi/
├── backend/
│   ├── cmd/api/main.go              # Single API entrypoint & chi route registration
│   ├── internal/models/             # GORM models (merchant.go, order.go, etc.)
│   ├── internal/modules/            # Feature modules:
│   │   ├── admin/                   # Admin catalog, orders, merchants, settings
│   │   ├── ai/                      # AI assistant, smart suggestions, review summaries
│   │   ├── auth/                    # JWT, OTP, RBAC, Admin test-impersonation
│   │   ├── calls/                   # LiveKit calling & Caller 360 lookup
│   │   ├── grouporder/              # Shared group cart & split-pay
│   │   ├── logistics/               # Dispatch, fleet, zones, rides
│   │   ├── order/                   # Cart quote, checkout, order lifecycle
│   │   ├── platform/                # Catalog filters, unit groups, zone roads, dine-in
│   │   └── restaurant/              # Public menus, nearby stores, product search
│   └── migrations/                  # Numbered SQL migrations (000001 .. 000133)
├── frontend/
│   ├── src/lib/
│   │   ├── api.ts                   # Typed HTTP client with auth headers
│   │   ├── i18n/index.svelte.ts     # Bilingual (EN/BN) + Global FX currency engine
│   │   ├── stores/                  # auth, cart, call, country, location, group-order
│   │   └── components/              # Shared UI, LeafletMap, KOT print, SpiceLevelBadge
│   └── src/routes/
│       ├── food/                    # Food discovery, Global, Collection, Nearby
│       ├── restaurants/[id]/        # Food-first restaurant page & /book visual floor map
│       ├── search/                  # Instant search + Live Camera / Browse visual search
│       ├── (admin)/admin/           # Admin portal (catalog, zones, fleet live-map, orders)
│       ├── (merchant)/merchant/     # Merchant portal (menu, POS KOT, floor plan)
│       └── (rider)/rider/           # Rider portal (duty, deliveries, earnings)
└── docs/
    ├── TECHNICAL_MANUAL.md          # This engineering handbook
    └── USER_MANUAL.md               # Role-by-role operational user guide
```

---

## 3. Local Development Setup

### Prerequisites
- Go `1.24+` (Production uses `golang:1.27-alpine`)
- Node.js `20+` and npm
- PostgreSQL `16+` with `postgis` extension enabled
- Redis `7+`

### Running the Backend
```bash
cd backend
cp .env.example .env   # Configure DB_DSN, REDIS_ADDR, JWT_SECRET
go run ./cmd/api
```
Build verification:
```bash
cd backend
go build ./cmd/api
```

### Running the Frontend
```bash
cd frontend
npm install
npm run dev
```
Typecheck and production build (always allocate 4 GB heap for SvelteKit):
```bash
cd frontend
NODE_OPTIONS="--max-old-space-size=4096" npx svelte-check --threshold error
NODE_OPTIONS="--max-old-space-size=4096" npx vite build
```

---

## 4. Database Migrations

All schema changes live in `backend/migrations/` as paired `NNNNNN_name.up.sql` and `NNNNNN_name.down.sql` files.

### Applying a Migration on VPS
```bash
cd /opt/kazi
git pull origin main
docker exec -i kazi_postgres sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB"' < backend/migrations/000133_zone_roads.up.sql
docker exec -i kazi_postgres sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB"' -c "UPDATE schema_migrations SET version = 133, dirty = false;"
```
Always confirm `SELECT version, dirty FROM schema_migrations;` reports `dirty = f`.

---

## 5. Critical Engineering Rules & Invariants

1. **Global Multi-Currency Pricing (`Base Currency + Commission -> Live FX -> Viewer Currency`):**
   - Every product stores its price in minor units (paisa/pence/cents) and its own `products.currency` derived from the merchant's country (`countries.currency`).
   - All backend search/menu endpoints MUST return `COALESCE(NULLIF(p.currency, ''), NULLIF(c.currency, ''), 'BDT') AS currency`.
   - All frontend price displays MUST call `i18n.formatPrice(major, sourceCurrency)` or `i18n.formatMinorPrice(minor, sourceCurrency)` — never hardcode currency symbols or omit `sourceCurrency`.
2. **Prefix-First Instant Search:**
   - Queries of 1–4 characters match strictly on product/store names (not descriptions) and sort prefix matches (`ILIKE 'q%'`) ahead of substring matches.
3. **No Hardcoded Store Filters or Units:**
   - Dietary/sort filters (`catalog_filters`) and grouped units (`product_unit_groups`, `product_units`) are database-driven and managed via `/admin/catalog/filters-units`.
4. **Kitchen Order Tickets (KOT):**
   - `kot-template.ts` prints `item.short_name || item.item_name` so compact kitchen abbreviations fit 58mm/80mm thermal paper.
5. **No Duplicate `chi` Route Mounts:**
   - Mounting the same route prefix twice on a `chi.Router` causes a startup panic. Always run `go build ./cmd/api` and verify startup logs after editing `cmd/api/main.go`.
6. **Clean Vector UI:**
   - Use `lucide-svelte` or inline SVG icons across the entire UI (no Unicode emojis).

---

## 6. Production Deployment (VPS)

Production runs on Docker Compose at `/opt/kazi`. Pushing to `origin/main` triggers GitHub Actions CI (`Backend Build`, `Backend Lint`, `Backend Test`, `Frontend Typecheck`, `Frontend Build`) and production deploy.

Manual hot-rebuild on VPS if needed:
```bash
cd /opt/kazi
git pull origin main
docker compose up -d --build backend frontend
docker ps --format 'table {{.Names}}\t{{.Status}}'
```
