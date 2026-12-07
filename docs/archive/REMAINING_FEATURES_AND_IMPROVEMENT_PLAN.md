# KAZI SuperApp — বাকি ফিচার ও ইম্প্রুভমেন্ট প্ল্যান
*Remaining Features, Gaps & Full Improvement Roadmap*

> **তৈরি:** 2026-11-22
> **প্রজেক্ট:** Kazi SuperApp (Go + SvelteKit + PostgreSQL)
> **মোট ব্লুপ্রিন্ট মডিউল:** 51 | **বর্তমানে বাস্তবায়িত:** ~25-28 মডিউল (বিভিন্ন মাত্রায়)

---

## ১. বর্তমান অবস্থার সারসংক্ষেপ (Current State)

### ✅ যা তৈরি আছে (Backend + Frontend কাজ করছে)

| # | মডিউল | Backend | Frontend | Test | মন্তব্য |
|---|--------|---------|----------|------|---------|
| 01 | **Auth & Identity** (OTP, Login, Register, Profile) | ✅ Full | ✅ Full | ✅ 3 tests | Handler + Service + Repository + Migration সব আছে |
| 02 | **Order System** (Place, Track, Cancel, Invoice) | ✅ Full | ✅ Full | ✅ 7 tests | Lifecycle, pricing, geo-enrich, payment limits, quote সব tested |
| 03 | **Restaurant/Merchant OS** (Menu, KDS, Orders, Settings) | ✅ Full | ✅ Full | ✅ 4 tests | Onboarding, approval, menu CRUD, KDS, merchant rider booking |
| 04 | **Logistics / Rider OS** (Dispatch, Shifts, Heatmap, Cashout, Earnings) | ✅ Full | ✅ Full | ✅ 5 tests | Heatmap, ETA, ride guards, cash settlement, approval |
| 05 | **Payment** (SSLCommerz, COD, Online) | ✅ Full | ✅ Full | ✅ 2 tests | Security + SSL callback tested |
| 06 | **Wallet** (Topup, Transfer, Bills, Balance) | ✅ Full | ✅ Full | ✅ 1 test | Topup tested, wallet_payment for orders wired |
| 07 | **Finance** (Split, Payouts, Journal, Reconciliation, P&L, Backfill) | ✅ Full | ✅ Full | ✅ 5 tests | Split, payouts, reconcile, parcel, integration tested |
| 08 | **Admin Panel** (Dashboard, Orders, Stores, Riders, Merchants, Roles, Archive, Dispatch) | ✅ Full | ✅ Full | ✅ 3 tests | Dispatch core, booking, dispatch status tested |
| 09 | **Notification** (Push, WebSocket, Real-time, Badge) | ✅ Full | ✅ Full | - | Hub + handler + badge service + realtime bridge |
| 10 | **AI** (Assistant, Meal Planner, Merchant Copilot, Rider AI, NLP Support) | ✅ Full | ✅ Full | ✅ 1 test | Service tested, multiple AI endpoints |
| 11 | **Review** (Customer reviews, Merchant reviews) | ✅ Full | ✅ Full | - | Handler + Service + Repository |
| 12 | **Promotion** (Coupons, Discounts, Offers, Settings) | ✅ Full | ✅ Full | - | Handler + Service + Repository + DTO |
| 13 | **Loyalty** (Points, Rewards, Games) | ✅ Full | ✅ Full | - | Handler + Service + Repository + DTO |
| 14 | **Referral** (Refer friends, Affiliate) | ✅ Full | ✅ Full | - | Full CRUD |
| 15 | **Blog** (Posts, Categories) | ✅ Full | ✅ Full | - | Full CRUD |
| 16 | **Parcel** (P2P booking, Track, 3PL Hub) | ✅ Full | ✅ Full | - | Parcel notify, tracking, courier hub |
| 17 | **Support** (Tickets, Chat, Refund) | ✅ Full | ✅ Full | - | Handler wired |
| 18 | **Scheduled Orders** | ✅ Full | ✅ Full | - | Handler + Service + Repository |
| 19 | **Group Ordering** | ✅ Full | ✅ Full | - | Handler + Service + Repository |
| 20 | **Smart Triggers / Surge Pricing** | ✅ Full | ✅ Full | - | Weather trigger + surge engine |
| 21 | **Smart Notifications** (Tone, Weather-aware) | ✅ Full | - | - | Engine + tone + weather modules |
| 22 | **Upload / Media** | ✅ Full | ✅ Full | - | Image upload handler |
| 23 | **Import/Export** (CSV/Excel) | ✅ Full | ✅ Full | ✅ 1 test | Tested |
| 24 | **Tracking** (Live order/ride tracking) | ✅ Full | ✅ Full | - | WebSocket hub |
| 25 | **Platform Settings** (Zones, Fraud, Finance, Dispatch, AI, Personalization) | ✅ Full | ✅ Full | ✅ 2 tests | Multiple admin platform files |

### Frontend Pages Count

| প্যানেল | Pages |
|---------|-------|
| **Admin** | 82 pages |
| **Merchant** | 25 pages |
| **Rider** | 16 pages |
| **Customer** | 57 pages |
| **মোট** | **180 pages** |

### Database Migrations: **50+ migration files** (extensions → stability/partitions)

---

## ২. যা বাকি আছে / অসম্পূর্ণ (Remaining / Incomplete Features)

### 🔴 ক্রিটিক্যাল — এখনই দরকার (Phase 1: MVP Gaps)

| # | ফিচার | বর্তমান অবস্থা | কী বাকি | অগ্রাধিকার |
|---|--------|---------------|---------|-----------|
| 1 | **Payment Gateway Integration (SSLCommerz/bKash Live)** | Backend structure আছে, কিন্তু sandbox mode | Live credentials, webhook verification, production testing | 🔴 P0 |
| 2 | **Email/SMS Sending (Real)** | Settings UI আছে, কিন্তু actual sending নেই | SMTP integration (SendGrid/Mailgun), SMS provider (Twilio/Infobip) | 🔴 P0 |
| 3 | **Push Notification (Firebase FCM)** | Frontend PushPermissionPrompt আছে, backend badge আছে | FCM server integration, device token storage, actual sending | 🔴 P0 |
| 4 | **Image Upload to Cloud Storage** | Upload handler আছে | S3/R2/Cloudflare Images integration, CDN URL serving | 🔴 P0 |
| 5 | **Production Database Setup** | Local PostgreSQL | Managed PostgreSQL (Supabase/RDS), connection pooling (PgBouncer) | 🔴 P0 |
| 6 | **Deployment / CI/CD** | Docker files থাকতে পারে | Full Docker Compose, CI/CD pipeline, staging/production server | 🔴 P0 |
| 7 | **SSL/HTTPS** | Development mode | Let's Encrypt, reverse proxy (Caddy/Nginx) | 🔴 P0 |

### 🟠 গুরুত্বপূর্ণ — লঞ্চের আগে দরকার (Phase 2: Pre-Launch)

| # | ফিচার | বর্তমান অবস্থা | কী বাকি | মডিউল |
|---|--------|---------------|---------|-------|
| 8 | **Real-time Map (Leaflet/Mapbox)** | Frontend pages আছে (heatmap, live-map, navigation) | Actual map integration, GPS tracking, driver location broadcast | M04, M22 |
| 9 | **3PL Courier API Integration** | Parcel UI আছে, courier-hub admin আছে | Steadfast/Pathao/RedX API integration, tracking sync | M06 (Parcel) |
| 10 | **AI Model Integration** | AI service structure আছে | OpenAI/Claude API key wiring, prompt engineering, response caching | M14, M15, M37 |
| 11 | **Search (Full-text / Elasticsearch)** | Basic search page আছে | PostgreSQL FTS বা Meilisearch integration, autocomplete | M02 |
| 12 | **WhatsApp Business Integration** | নেই | WhatsApp Cloud API for order updates, OTP | M12 |
| 13 | **Invoice PDF Generation** | Invoice page আছে | Server-side PDF generation (go-pdf/wkhtmltopdf) | M03 |
| 14 | **Merchant Payout Automation** | Payout structure আছে | Actual bank transfer integration (bKash API/bank API) | M09 |
| 15 | **Rate Limiting & API Security** | Basic middleware | Redis-based rate limiting, API key management, request throttling | M32 |

### 🟡 মাঝারি অগ্রাধিকার — লঞ্চের পরে (Phase 3: Post-Launch)

| # | ফিচার | FEATURE_BLUEPRINT মডিউল | কী বাকি |
|---|--------|----------------------|---------|
| 16 | **B2B/Corporate Commerce** | M27 | Corporate account management, bulk ordering, invoice billing |
| 17 | **Developer API & Partner Ecosystem** | M34 | Public API docs, API key management, webhook system |
| 18 | **A/B Experimentation** | M25 | Feature flag system, experiment tracking, statistical analysis |
| 19 | **Advanced Analytics Dashboard** | M24 | Real-time charts, funnel analysis, cohort reporting |
| 20 | **Subscription / Prime Membership** | M23 (Subscription) | Recurring billing, subscription management, benefit engine |
| 21 | **Sustainability / Green Commerce** | M29 | Carbon footprint tracking, eco-friendly delivery options |
| 22 | **Multi-language (Beyond BN/EN)** | M01 | Arabic RTL, Hindi, additional languages |

### 🔵 ভবিষ্যৎ — রোডম্যাপ (Phase 4: Future)

| # | ফিচার | FEATURE_BLUEPRINT মডিউল | বিবরণ |
|---|--------|----------------------|-------|
| 23 | Voice Commerce (বাংলায়) | M14 | বাংলায় কথা বলে অর্ডার |
| 24 | AR/VR Shopping | M39 | পণ্য AR দিয়ে দেখা |
| 25 | Drone/Robot Delivery | M06 | অটোনোমাস ডেলিভারি |
| 26 | Blockchain Supply Chain | M41 | পণ্যের ট্রেসেবিলিটি |
| 27 | Mini-App Platform | M35 | WeChat-style partner apps |
| 28 | Metaverse Commerce | M51 | ভার্চুয়াল শপিং |
| 29 | Telehealth / Digital Health | M44 | ডাক্তার কনসাল্টেশন |
| 30 | P2P Money Transfer / Social Pay | M45 | বন্ধুদের কাছে টাকা পাঠানো |
| 31 | EV Fleet Management | M46 | ইলেকট্রিক ভেহিকেল ফ্লিট |
| 32 | Cross-border Logistics | M48 | আন্তর্জাতিক শিপিং |

---

## ৩. ইম্প্রুভমেন্ট যা দরকার (Improvements Needed)

### ৩.১ Backend Improvements

| # | ক্ষেত্র | বর্তমান | যা করতে হবে |
|---|--------|--------|------------|
| 1 | **Test Coverage** | ~34 test files, কিছু module এ নেই | সব handler এ unit test, integration test coverage 80%+ |
| 2 | **Error Handling** | Basic | Structured error codes, Bengali error messages, error tracking (Sentry) |
| 3 | **Logging** | Basic Go log | Structured logging (zerolog/zap), log aggregation (Loki/ELK) |
| 4 | **Caching** | কিছু profile cache | Redis caching layer — menu, catalog, zone data, session |
| 5 | **Database Query Optimization** | Basic queries | Query profiling, N+1 detection, connection pooling tuning |
| 6 | **Background Jobs** | নেই | Job queue (Asynq/River) — email, SMS, notification, report generation |
| 7 | **API Versioning** | /api/v1 আছে | Deprecation policy, v2 planning, backward compatibility |
| 8 | **Graceful Shutdown** | Basic | Signal handling, in-flight request completion, WebSocket cleanup |

### ৩.২ Frontend Improvements

| # | ক্ষেত্র | বর্তমান | যা করতে হবে |
|---|--------|--------|------------|
| 1 | **Loading States** | কিছু আছে | Skeleton screens সব পেজে, optimistic UI updates |
| 2 | **Offline Support** | নেই | Service Worker, offline-first cart, queue actions |
| 3 | **Performance** | Basic | Lazy loading, image optimization, code splitting per route |
| 4 | **PWA** | নেই | manifest.json, service worker, install prompt |
| 5 | **Accessibility (a11y)** | Partial | WCAG 2.2 AA compliance, screen reader support, keyboard navigation |
| 6 | **Error Boundaries** | নেই | Global error boundary, per-page error handling, friendly error pages |
| 7 | **Form Validation** | Mixed | Consistent Zod/SuperForms validation, inline error messages |
| 8 | **SEO** | Basic | Meta tags, OG images, sitemap.xml, structured data (JSON-LD) |
| 9 | **Mobile Responsiveness** | Mostly done | Fine-tune tablet breakpoints, test all 180 pages on mobile |
| 10 | **Dark Mode** | নেই | Full dark mode support across all panels |

### ৩.৩ Security Improvements

| # | ক্ষেত্র | যা করতে হবে |
|---|--------|------------|
| 1 | **CSRF Protection** | CSRF token on all state-changing forms |
| 2 | **Input Sanitization** | XSS prevention on all user inputs |
| 3 | **SQL Injection** | Audit all raw queries (GORM parameterized) |
| 4 | **Rate Limiting** | Per-IP, per-user, per-endpoint rate limits |
| 5 | **Helmet/Security Headers** | X-Frame-Options, CSP, HSTS headers |
| 6 | **Secret Rotation** | Environment-based secrets, vault integration |
| 7 | **RBAC Hardening** | Verify all admin endpoints check roles properly |

### ৩.৪ DevOps Improvements

| # | ক্ষেত্র | যা করতে হবে |
|---|--------|------------|
| 1 | **Docker Production** | Multi-stage builds, security scanning, slim images |
| 2 | **CI/CD Pipeline** | GitHub Actions: lint → test → build → deploy |
| 3 | **Monitoring** | Prometheus + Grafana for API metrics, response times |
| 4 | **Health Checks** | /health endpoint with DB, Redis, external service checks |
| 5 | **Database Backup** | Automated daily backups, point-in-time recovery |
| 6 | **CDN** | Cloudflare/BunnyCDN for static assets, images |
| 7 | **Staging Environment** | Separate staging server for testing |

---

## ৪. সম্পূর্ণ ইম্প্লিমেন্টেশন প্ল্যান (Full Implementation Plan)

### ফেজ ১: MVP Launch Ready (৪-৬ সপ্তাহ)

```
সপ্তাহ ১-২: Infrastructure & Integration
├── Payment Gateway Live (SSLCommerz production)
├── Image Upload → Cloudflare R2/S3
├── Email Integration (SendGrid)
├── SMS Integration (Twilio/local provider)
├── Firebase FCM Push Notifications
└── Redis Setup (caching + rate limiting)

সপ্তাহ ৩-৪: Production Hardening
├── CSRF + Security Headers
├── Rate Limiting (all endpoints)
├── Error Tracking (Sentry)
├── Structured Logging (zerolog)
├── Health Check Endpoints
└── Graceful Shutdown

সপ্তাহ ৫-৬: Deployment & Testing
├── Docker Production Build
├── CI/CD Pipeline (GitHub Actions)
├── Staging Deployment
├── Manual QA (all 180 pages)
├── Load Testing (k6/Artillery)
└── DNS + SSL + CDN Setup
```

### ফেজ ২: Pre-Launch Polish (৩-৪ সপ্তাহ)

```
সপ্তাহ ৭-৮: Maps & Real-time
├── Leaflet/Mapbox Integration (rider tracking)
├── GPS Tracking (rider location broadcast)
├── Live Map (admin fleet view)
├── Heatmap (real data)
└── Navigation (rider turn-by-turn)

সপ্তাহ ৯-১০: 3PL & AI
├── Steadfast API Integration
├── Pathao Courier API
├── AI Chat (Claude/OpenAI wiring)
├── Search (Meilisearch/PostgreSQL FTS)
├── Invoice PDF Generation
└── WhatsApp Business API
```

### ফেজ ৩: Growth Features (৪-৬ সপ্তাহ)

```
সপ্তাহ ১১-১২: Analytics & Optimization
├── Real-time Dashboard Charts
├── Funnel Analytics
├── A/B Testing Framework
├── Performance Optimization (Lighthouse 90+)
└── PWA Setup

সপ্তাহ ১৩-১৪: Business Growth
├── Corporate/B2B Module
├── Subscription/Prime Membership
├── Advanced Promotions Engine
├── SEO (sitemap, structured data)
└── Dark Mode

সপ্তাহ ১৫-১৬: Scale & Polish
├── Test Coverage → 80%+
├── Background Job Queue (Asynq)
├── Database Optimization (indexes, partitions audit)
├── CDN + Image Optimization
└── Full Accessibility Audit
```

### ফেজ ৪: Future Roadmap (৬+ মাস)

```
Quarter 1: Advanced AI & Voice
├── Voice Commerce (Bengali NLP)
├── AI Menu Optimization (Merchant)
├── Churn Prediction
├── Personalized Recommendations
└── AI Customer Support Bot

Quarter 2: Platform Expansion
├── Developer API Portal
├── Mini-App Platform
├── Multi-city Expansion
├── Cross-border Parcel
└── EV Fleet Management

Quarter 3: Next-Gen
├── AR Product Preview
├── Blockchain Traceability
├── Telehealth Module
├── P2P Money Transfer
└── Metaverse Storefront (R&D)
```

---

## ৫. প্রযুক্তিগত ঋণ (Technical Debt)

| # | বিষয় | ঝুঁকি | সমাধান |
|---|-------|------|--------|
| 1 | কিছু frontend page placeholder UI | Low | Backend API wire-up needed per page |
| 2 | কিছু backend handler এ কম validation | Medium | Input validation layer (middleware) |
| 3 | Test coverage inconsistent | Medium | পর্যায়ক্রমে coverage বাড়ানো |
| 4 | Environment config scattered | Low | Centralized config with Viper |
| 5 | কিছু migration file বড় | Low | ভবিষ্যতে ছোট, focused migrations |
| 6 | WebSocket reconnection logic | Medium | Exponential backoff + heartbeat |
| 7 | Bengali translation gaps | Low | i18n audit, missing keys fill |

---

## ৬. সামগ্রিক স্ট্যাটাস

```
╔═══════════════════════════════════════════════════════╗
║          KAZI SuperApp — Overall Progress             ║
╠═══════════════════════════════════════════════════════╣
║                                                       ║
║  Frontend Pages:        180 / ~220 target  (82%)      ║
║  Backend Modules:        23 / ~30 target   (77%)      ║
║  Database Migrations:    50+ files         (90%)      ║
║  Test Files:             34 files          (45%)      ║
║  3rd Party Integrations:  2 / 12 target    (17%)      ║
║  DevOps/Infrastructure:   1 / 8 target     (12%)      ║
║                                                       ║
║  ▰▰▰▰▰▰▰▰▰▰▰▰▰▱▱▱▱▱▱▱  65% Overall               ║
║                                                       ║
║  MVP Ready:     ❌ (Infrastructure gaps)              ║
║  Code Quality:  ⚠️  (Good structure, needs tests)     ║
║  UI/UX:         ✅ (180 pages, well-designed)         ║
║  Architecture:  ✅ (Clean module structure)            ║
║                                                       ║
╚═══════════════════════════════════════════════════════╝
```

---

**সংক্ষেপে:** অ্যাপের মূল ফিচার ও UI ~65% তৈরি। সবচেয়ে বড় gap হলো **3rd-party integration** (payment live, SMS, email, FCM, map, 3PL) এবং **DevOps/infrastructure** (deployment, CI/CD, monitoring)। এই দুটো area সমাধান হলেই MVP লঞ্চ করা সম্ভব।
