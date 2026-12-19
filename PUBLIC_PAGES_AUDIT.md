# Public Pages End-to-End Audit — Senior Engineer Review
> Generated: 2026-12-14

---

## সংক্ষেপ (Summary)

পাবলিক পেজের DB → Backend → Frontend পুরো data flow audit করা হয়েছে। মোট **22টি finding** পাওয়া গেছে, যার মধ্যে **5টি CRITICAL** (সরাসরি স্পিডে impact করছে), **9টি HIGH**, এবং **8টি MEDIUM**।

---

## CRITICAL (Speed Killers)

### C1. `FindBySlug` — Cascading ILIKE Full-Table Scans
**File:** `backend/internal/modules/restaurant/repository.go:346-375`

Restaurant detail page (প্রতিটি store visit) এ slug lookup করে। যখন exact match হয় না:
1. প্রথমে `slug ILIKE '%term%' OR business_name ILIKE '%term%'` — **full table scan**
2. তারপর slug split করে প্রতিটি word দিয়ে আবার ILIKE — **N বার full scan**

**Impact:** মার্চেন্ট বাড়লে প্রতিটি slug miss O(N*rows) query হবে। pg_trgm index থাকলেও GORM `Where()` clause তে সেটা use হচ্ছে না।

**Fix:**
- Exact slug match না পেলে `similarity()` function ব্যবহার করো (pg_trgm GIN index ব্যবহার হবে)
- অথবা slug → merchant_id Redis lookup cache রাখো (TTL 5min)
- Cascading word-by-word ILIKE loop সম্পূর্ণ বাদ দাও

---

### C2. Brand Page — N+1 Menu Fetch Explosion
**File:** `frontend/src/routes/brand/[slug]/+page.svelte:131-148`

Brand page প্রতিটি matched outlet এর জন্য `/restaurants/{id}/menu` call করে `Promise.all()` দিয়ে:
```
outlets.map(r => api.get(`/restaurants/${r.id}/menu`))
```

যদি 15টি outlet match করে তাহলে **15টি আলাদা DB query** (প্রতিটিতে 6+ Preload)। এটা DB-কে crush করবে high traffic এ।

**Fix:**
- Backend এ batch menu endpoint বানাও: `POST /restaurants/menus/batch` — একটা query তে সব menu আনো
- অথবা brand page শুধু top products দেখাক (search endpoint already দিচ্ছে), individual menu fetch দরকার নেই

---

### C3. SearchMerchants — Per-Request `system_settings` Query
**File:** `backend/internal/modules/restaurant/service_search.go:96-103`

প্রতিটি search request এ `SELECT value FROM system_settings WHERE key = 'delivery-charge.max_delivery_radius_km'` query চলছে। এই value কখনো change হয় না runtime এ।

**একই সমস্যা আরো 3 জায়গায়:**
- `handler.go:322-329` (GetNearby)
- `service_search.go:250-257` (searchProductsTerm)
- `collection_products.go:65` (CollectionProducts)

**Impact:** প্রতিটি public page load এ 1-4 বার extra DB round-trip।

**Fix:**
- App startup এ একবার load করে in-memory cache রাখো (অথবা Redis, TTL 5min)
- `sync.Once` + periodic refresh pattern ব্যবহার করো

---

### C4. SearchMerchants SQL — 12x ILIKE on Products Sub-queries
**File:** `backend/internal/modules/restaurant/service_search.go:114-155`

একটি search query তে merchants table scan করার সময়:
- `matched_product_name` subquery: 4x ILIKE (`p.name`, `p.name_bn`, `p.brand` — query + order)
- `matched_product_name_bn` subquery: আবার 4x ILIKE (same columns)
- WHERE clause EXISTS: 3x ILIKE
- Plus `business_name ILIKE`, `REPLACE(...) ILIKE`, `description ILIKE`

মোট ~14টি ILIKE per search query. pg_trgm GIN index তৈরি করা হয়েছে (migration 000218) কিন্তু GORM prepared statement cache এই dynamic `%query%` pattern গুলোতে ভালো কাজ করে না।

**Fix:**
- `matched_product_name` ও `matched_product_name_bn` দুটো identical subquery — একটা CTE দিয়ে merge করো
- Products ILIKE search আলাদা query তে করো, pagination সহ
- Long term: PostgreSQL FTS (`to_tsvector` / `to_tsquery`) বা Meilisearch/Typesense

---

### C5. Homepage & Public API — No HTTP Cache Headers
**Files:**
- `platform/home_sections.go:197-219` — HomePublicSections: **কোনো Cache-Control নেই**
- `restaurant/handler.go` — GetRestaurants, GetMenu, GetRestaurant, SearchMerchants: **কোনো Cache-Control নেই**
- `platform/admin_services.go:108-200` — ListPublicServices: **কোনো Cache-Control নেই**

**Impact:** প্রতিটি page visit এ CDN/browser cache miss। Homepage alone 2 API call, food page 6 API call, restaurant detail 2-3 API call।

**Fix:**
- `home/sections`: `Cache-Control: public, max-age=60, stale-while-revalidate=120`
- `services/items`: `Cache-Control: public, max-age=60, stale-while-revalidate=120`
- `restaurants/nearby`: `Cache-Control: public, max-age=30, stale-while-revalidate=60`
- `restaurants/{id}/menu`: `Cache-Control: public, max-age=30, stale-while-revalidate=60`
- GetRestaurants listing: `Cache-Control: public, max-age=30`

---

## HIGH

### H1. `FindAll` — EXISTS Subquery on Every Row
**File:** `repository.go:187`
```sql
EXISTS (SELECT 1 FROM products p WHERE p.merchant_id = merchants.id AND ...)
```
প্রতিটি merchant এর জন্য products table scan। Index `idx_products_merchant_active` (migration 000218) আছে, কিন্তু `is_available` column দিয়ে filter হচ্ছে যেটা index এ নেই।

**Fix:** Migration 000218 এর `idx_products_merchant_active` index এ `is_available` column add করো।

---

### H2. GetMenu — 6 Nested Preloads (N+1 Risk)
**File:** `repository.go:377-401`

Menu load করতে GORM 6 level Preload করে:
- Products -> Variants -> Options
- Products -> SKUVariants
- Products -> Addons
- Products -> ModifierGroups -> Options

প্রতিটি Preload আলাদা SQL query। Large menu (50+ items) = **10+ separate queries**।

**Fix:**
- Minimum: Redis cache menu response (TTL 2 min, invalidate on product update)
- Better: Raw SQL দিয়ে JOIN based single query

---

### H3. Restaurant Detail Page — Unnecessary `/nearby` Call
**File:** `frontend/src/routes/restaurants/[id]/+page.svelte:318-348`

Restaurant detail page `/restaurants/nearby` ও `/restaurants/{id}/menu` দুটোই call করে। `/nearby` শুধু restaurant info বের করার জন্য — কিন্তু পুরো nearby list (20 merchants + PostGIS distance calculation) fetch করে।

**Fix:** শুধু `/restaurants/{restId}` call করো restaurant info এর জন্য, `/nearby` বাদ দাও। Fallback already আছে line 350-354 তে।

---

### H4. Food Page — 6 Parallel API Calls on Mount
**File:** `frontend/src/routes/food/+page.svelte:581-597`

Food page mount এ 6টা API call simultaneously:
1. `/restaurants/nearby`
2. `/restaurants/product-categories?business_type=food&tree=1`
3. `/restaurants/cuisines?vertical=food`
4. `/orders/campaigns`
5. `/ads/active?...`
6. `/restaurants/product-categories?business_type=GROCERY_MART&tree=1` (mart mode)

**Impact:** Backend এ 6টা concurrent DB query per user। Scale এ multiplier effect।

**Fix:**
- Backend combined endpoint: `GET /food/landing?lat=&lng=` — একটা query তে nearby + categories + cuisines return করো
- Categories ও cuisines rarely change — Redis cache (TTL 5 min)

---

### H5. Hardcoded Demo IDs in Production Code
**Files:**
- `handler.go:409-421` (GetMenu)
- `handler.go:366-379` (GetRestaurant)

```go
case "1", "kacchi-ghor":
    id = uuid.MustParse("b0000000-0000-0000-0000-000000000001")
```

Production code এ 7টা hardcoded demo UUID mapping। এটা dead code weight এবং maintenance burden।

**Fix:** Demo slug গুলো DB তে proper slug হিসেবে store করো, hardcoded switch বাদ দাও।

---

### H6. `GetRestaurant` — Fallback Returns Wrong Store
**File:** `handler.go:394-399`

Slug match না পেলে **first active restaurant** return করে:
```go
all, aErr := h.service.GetRestaurants(r.Context(), nil, nil, 1, 0)
```

**Impact:** ভুল URL তেও একটা random restaurant দেখায় — SEO penalty, user confusion, cache pollution।

**Fix:** 404 return করো। Frontend handle করুক।

---

### H7. GetCuisineDetail — 5 Separate Heavy Queries
**File:** `cuisine_features.go:377-560`

একটা cuisine detail page load করতে:
1. Main cuisine query (LEFT JOIN subquery count)
2. Recursive ancestor breadcrumb (WITH RECURSIVE)
3. Children sub-cuisines (LEFT JOIN subquery)
4. GetMerchantsByCategory (another query)
5. Products WITH RECURSIVE + ST_Distance

5টা sequential DB query, সব heavy।

**Fix:** #1, #2, #3 কে একটা CTE based query তে merge করো। Products query তে LIMIT 60 আছে — ভালো, কিন্তু cache করো (Redis, TTL 2 min)।

---

### H8. ListPublicServices — No Redis Cache, Runs 2 Queries
**File:** `platform/admin_services.go:108-200`

Homepage load এ:
1. `SELECT * FROM service_items WHERE is_active = true` (all services)
2. Country-specific `SELECT ... FROM country_services cs JOIN services s JOIN countries c` (cross-check)

Admin rarely changes services — কিন্তু প্রতি visitor এ 2 query চলছে।

**Fix:** Redis cache (key: `pub:services:{country}`, TTL 5 min), invalidate on admin update।

---

### H9. HomePublicSections — No Redis Cache
**File:** `platform/home_sections.go:197-219`

Homepage sections query + Go filtering প্রতি request এ চলছে। Home sections admin manage করে, change rare।

**Fix:** Redis cache (TTL 2-5 min), invalidate on admin section update।

---

## MEDIUM

### M1. Search Page — AI Mode as Default Doubles Latency
**File:** `frontend/src/routes/search/+page.svelte:243-266`

`isAIMode = true` by default. প্রতি search:
1. প্রথমে NLP API call (AI processing time)
2. AI result empty হলে traditional search (2 more API calls)

Worst case: **3 sequential API calls** per search.

**Fix:** AI search parallel করো traditional search এর সাথে, অথবা AI mode opt-in করো।

---

### M2. Frontend — No SSR / Streaming for Public Pages
All public pages `onMount()` এ data fetch করে (CSR only)। কোনো SSR/streaming নেই।

**Impact:** First Contentful Paint (FCP) slow — user blank page দেখে API response আসা পর্যন্ত।

**Fix:** SvelteKit `+page.server.ts` এ load function দিয়ে SSR করো critical pages (home, food, restaurant detail)।

---

### M3. No `Vary` Header on Geo-dependent Responses
Backend responses country/city অনুযায়ী vary করে, কিন্তু `Vary` header নেই।

**Fix:** Geo-dependent endpoints এ `Vary` header add করো যাতে CDN সঠিকভাবে cache করে।

---

### M4. `FindAll` — No Maximum Limit Cap
**File:** `repository.go:199-200`
```go
if limit <= 0 { limit = 20 }
```
কিন্তু user `?limit=10000` দিতে পারে — কোনো max cap নেই।

**Fix:** `if limit > 100 { limit = 100 }` add করো।

---

### M5. Search — No Debounce on Frontend
**File:** `search/+page.svelte:226`

`performSearch()` directly call হচ্ছে quick suggestion click এ — কোনো debounce নেই keyboard input এ।

**Fix:** 300ms debounce add করো keyboard input এ।

---

### M6. Category Page — 3 Sequential Fetches on Recovery
**File:** `category/[slug]/+page.svelte:142-233`

Category page initial load fail হলে recovery path এ 3টা sequential API call করে।

**Fix:** `Promise.all()` দিয়ে parallel করো।

---

### M7. Cuisine Detail — DISTINCT ON Without Proper Index
**File:** `cuisine_features.go:510`
```sql
SELECT DISTINCT ON (p.id) ... ORDER BY p.id, p.is_featured DESC
```
`DISTINCT ON` + `ORDER BY` combo without matching composite index = slow sort for large product tables.

**Fix:** `products(id, is_featured, sort_order)` composite index add করো।

---

### M8. No Rate Limiting on Public Search Endpoints
Search endpoints (`/restaurants/search`, `/restaurants/search/products`) এ কোনো rate limit নেই।

**Fix:** Public search endpoints এ IP-based rate limit add করো (e.g., 60 req/min)।

---

## Priority Execution Order

| # | Finding | Effort | Impact |
|---|---------|--------|--------|
| 1 | C5 — Cache headers | 30 min | Immediate 50-70% fewer origin hits |
| 2 | C3 — system_settings cache | 30 min | 1-4 fewer DB queries per request |
| 3 | H3 — Remove /nearby from detail page | 10 min | 1 heavy PostGIS query eliminated |
| 4 | H8+H9 — Redis cache services and sections | 1 hr | Homepage DB queries eliminated |
| 5 | C1 — FindBySlug cache/fix | 1 hr | Store page load speed |
| 6 | H2 — Menu Redis cache | 1 hr | Most-hit endpoint cached |
| 7 | C4 — Search SQL optimize | 2 hr | Search speed dramatically improved |
| 8 | C2 — Brand page batch endpoint | 2 hr | Brand page from N+1 to 1 query |
| 9 | H4 — Food page combined endpoint | 2 hr | 6 API calls to 1 |
| 10 | M2 — SSR for critical pages | 4 hr | FCP improvement |

---

## Best Practices Check

| Area | Status | Notes |
|------|--------|-------|
| SQL Injection | PASS | Parameterized queries everywhere |
| Input Validation | PASS | UUID parsing, limit defaults |
| Error Handling | PASS | Graceful fallbacks, no panic |
| XSS Prevention | PASS | No dangerouslySetInnerHTML |
| Pagination | WARN | Present but no max cap (M4) |
| Caching (Redis) | FAIL | Only nearby has cache; search/menu/home missing |
| HTTP Cache Headers | FAIL | Almost none on public endpoints (C5) |
| SSR | FAIL | All public pages CSR only (M2) |
| Rate Limiting | WARN | Only on AI search, not on regular search |
| N+1 Queries | FAIL | Brand page (C2), Menu Preloads (H2) |
| Index Usage | WARN | pg_trgm indexes exist but ILIKE pattern not optimal (C4) |
