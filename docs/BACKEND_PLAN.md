# KAZI SuperApp — Complete Backend Plan

**Go 1.27 | Chi Router | GORM | PostgreSQL 16 + PostGIS | Redis 7**
**Based on: FEATURE_BLUEPRINT.md (51 Modules) + DATABASE_PLAN.md (~80 Tables)**

> সেকেন্ডে লাখ লাখ রিকোয়েস্ট হ্যান্ডেল — বিশ্বের ১ নম্বর প্ল্যাটফর্ম।

---

## 1. Tech Stack

| Layer | Technology | Version |
|-------|-----------|---------|
| **Language** | Go | 1.27 |
| **HTTP Router** | go-chi/chi | v5.5 |
| **ORM** | GORM | v1.31 |
| **Database** | PostgreSQL + PostGIS | 16 |
| **Cache / Pub-Sub** | Redis | 7 |
| **Structured Logging** | Uber Zap | v1.28 |
| **Config** | Viper | v1.21 |
| **Validation** | go-playground/validator | v10 |
| **Auth** | golang-jwt/jwt | v5 |
| **WebSocket** | nhooyr.io/websocket | v1.8 |
| **Background Jobs** | hibiken/asynq | v0.26 |
| **API Gateway** | Kong (DB-less) | 3.6 |
| **Rate Limiting** | golang.org/x/time/rate + Redis | - |
| **UUID** | google/uuid | v1.6 |
| **Crypto** | golang.org/x/crypto (bcrypt, argon2) | - |
| **Container** | Docker multi-stage (Alpine) | - |

---

## 2. Project Structure

```
backend/
├── cmd/
│   └── api/
│       └── main.go                    # Server bootstrap, DI, graceful shutdown
│
├── internal/
│   ├── config/
│   │   └── config.go                  # Viper env loading
│   │
│   ├── database/
│   │   ├── postgres.go                # PG connection + pool tuning
│   │   ├── redis.go                   # Redis client + geo/cache helpers
│   │   ├── migration.go               # AutoMigrate + indexes + constraints
│   │   └── seed.go                    # Dev seed data
│   │
│   ├── middleware/
│   │   ├── auth.go                    # JWT validation + context injection
│   │   ├── rbac.go                    # Role + permission checks
│   │   ├── ratelimit.go               # Per-user/IP sliding window
│   │   ├── cors.go                    # CORS configuration
│   │   ├── security.go                # Security headers (CSP, HSTS, etc)
│   │   ├── logger.go                  # Zap request logger
│   │   ├── recovery.go                # Panic recovery + alerting
│   │   └── requestid.go               # X-Request-ID propagation
│   │
│   ├── modules/
│   │   ├── auth/                      # Module 01, 02, 32
│   │   ├── geo/                       # Module 01
│   │   ├── merchant/                  # Module 03
│   │   ├── product/                   # Module 03
│   │   ├── order/                     # Module 02, 07
│   │   ├── driver/                    # Module 04
│   │   ├── dispatch/                  # Module 05, 06
│   │   ├── tracking/                  # Module 02 (WebSocket)
│   │   ├── payment/                   # Module 08
│   │   ├── wallet/                    # Module 09
│   │   ├── coupon/                    # Module 10
│   │   ├── loyalty/                   # Module 11, 43
│   │   ├── notification/              # Module 12
│   │   ├── review/                    # Module 26
│   │   ├── support/                   # Module 17, 18
│   │   ├── chat/                      # Module 02, 18
│   │   ├── fraud/                     # Module 19
│   │   ├── admin/                     # Module 20, 21
│   │   ├── audit/                     # Module 20, 31, 32
│   │   ├── ads/                       # Module 16
│   │   ├── pricing/                   # Module 23
│   │   ├── finance/                   # Module 33
│   │   ├── corporate/                 # Module 27
│   │   ├── referral/                  # Module 28
│   │   ├── sustainability/            # Module 29
│   │   ├── developer/                 # Module 34, 35
│   │   ├── experiment/                # Module 25
│   │   ├── subscription/              # Module 02, 43
│   │   ├── p2p/                       # Module 41
│   │   ├── transport/                 # Module 44
│   │   ├── freshmarket/               # Module 45
│   │   ├── charity/                   # Module 46
│   │   ├── minigame/                  # Module 47
│   │   ├── travel/                    # Module 48
│   │   ├── homeservice/               # Module 49
│   │   ├── telehealth/                # Module 50
│   │   └── event/                     # Module 51
│   │
│   ├── shared/
│   │   ├── response/
│   │   │   └── response.go            # Unified JSON responses
│   │   ├── validator/
│   │   │   └── validator.go           # Decode + validate
│   │   ├── security/
│   │   │   └── security.go            # Crypto helpers (OTP, PIN, hashing)
│   │   ├── pagination/
│   │   │   └── pagination.go          # Cursor + offset pagination
│   │   ├── cache/
│   │   │   └── cache.go               # Generic cache-aside pattern
│   │   ├── errors/
│   │   │   └── errors.go              # Domain error types
│   │   └── uuid/
│   │       └── uuid.go                # UUID v7 generation
│   │
│   └── worker/
│       ├── worker.go                  # Asynq worker bootstrap
│       ├── tasks.go                   # Task type constants
│       ├── order_tasks.go             # Order lifecycle jobs
│       ├── payment_tasks.go           # Settlement, payout jobs
│       ├── notification_tasks.go      # Push, SMS, email dispatch
│       └── analytics_tasks.go         # Aggregation, cleanup jobs
│
├── .env
├── .env.example
└── go.mod
```

### Module File Pattern

প্রতিটি module এর ভেতরে একই ৫টি ফাইল থাকবে:

```
internal/modules/{name}/
├── model.go          # GORM models + domain types
├── dto.go            # Request/Response structs + validation tags
├── repository.go     # Database queries (interface + implementation)
├── service.go        # Business logic (interface + implementation)
└── handler.go        # HTTP handlers + route registration
```

---

## 3. Module → Blueprint Mapping (34 Backend Modules)

| Backend Module | Blueprint Modules | Key Responsibility |
|---------------|------------------|-------------------|
| `auth` | 01, 02, 32 | Registration, OTP, passkey, JWT, sessions, profiles, addresses, family accounts |
| `geo` | 01 | Countries, cities, zones, service areas, serviceability check |
| `merchant` | 03 | Merchant onboarding, verification, store management, operating hours |
| `product` | 03 | Product catalog, categories, variants, addons, search |
| `order` | 02, 07 | Order creation, status machine, scheduling, multi-merchant cart |
| `driver` | 04 | Driver onboarding, shifts, earnings, payouts, vehicle management |
| `dispatch` | 05, 06 | AI driver matching, route optimization, batching, auto-dispatch |
| `tracking` | 02 | WebSocket hub, live GPS streaming, ETA updates |
| `payment` | 08 | Payment processing, gateway integration (bKash, Nagad, SSLCommerz, Stripe) |
| `wallet` | 09 | Digital wallet, top-up, P2P (internal), balance, limits |
| `coupon` | 10 | Coupons, flash sales, promo campaigns, validation engine |
| `loyalty` | 11, 43 | Tiers, points, gamification challenges, rewards |
| `notification` | 12 | Push, SMS, email, WhatsApp, templates, preferences |
| `review` | 26 | Ratings, reviews, sentiment tags, merchant replies |
| `support` | 17, 18 | Tickets, refund claims, AI chatbot handoff |
| `chat` | 02, 18 | Real-time messaging, conversations, translation |
| `fraud` | 19 | Fraud detection events, user reports, KYC verification |
| `admin` | 20, 21 | RBAC, roles, permissions, system settings, dashboard data |
| `audit` | 20, 31, 32 | Immutable audit logs, compliance records |
| `ads` | 16 | Ad campaigns, impressions, bidding, ROAS tracking |
| `pricing` | 23 | Dynamic pricing rules, surge zones, delivery fee calc |
| `finance` | 33 | Ledger entries, merchant settlements, invoices, reconciliation |
| `corporate` | 27 | Corporate accounts, employee management, allowances |
| `referral` | 28 | Referral codes, rewards, creator storefronts |
| `sustainability` | 29 | Carbon tracking, surplus food listings |
| `developer` | 34, 35 | API keys, webhooks, mini-app management |
| `experiment` | 25 | A/B tests, feature flags, variant assignment |
| `subscription` | 02, 43 | Membership plans, billing cycles, benefits |
| `p2p` | 41 | Peer-to-peer money transfers |
| `transport` | 44 | Bus/train/metro ticket booking |
| `freshmarket` | 45 | Personal shopper, fresh market orders |
| `charity` | 46 | Micro-donations, round-up charity |
| `minigame` | 47 | Game scores, reward points |
| `travel` | 48 | Hotel/flight/tour booking (OTA integration) |
| `homeservice` | 49 | Home service bookings (cleaning, plumbing, beauty) |
| `telehealth` | 50 | Doctor consultations, prescriptions, video sessions |
| `event` | 51 | Movie/concert/event ticket booking |

### কোন Blueprint Module এ আলাদা Backend Module লাগবে না:

| Blueprint Module | কারণ |
|-----------------|------|
| 06 — Autonomous Delivery | `dispatch` module handles drone/robot via vehicle_type |
| 13 — AI Personalization | API layer over existing data; part of `product` + Redis |
| 14 — AI Shopping | Conversational wrapper over `product` + `order` |
| 15 — AI Marketing | `coupon` + `ads` + `notification` combined |
| 22 — Ops Control Tower | `admin` + `pricing` + Redis monitoring |
| 24 — Analytics | Read replica queries; part of `admin` dashboard endpoints |
| 30 — Accessibility | Frontend-only concern |
| 36 — Platform Reliability | Infrastructure (Docker, K8s health probes) |
| 37 — AI Brain | Orchestration layer over existing modules |
| 38 — AI Governance | `audit` + `experiment` modules |
| 39 — Futuristic | Extended via JSONB metadata on existing tables |
| 40 — B2B Logistics | `order` + `driver` with order_type='b2b' |
| 42 — EV Fleet | `driver` module with vehicle_type='ev_*' |

---

## 4. API Routes

### Base URL: `/api/v1`

### 4.1 Auth (`/auth`) — Module 01, 02, 32

```
POST   /auth/register                  # Email/phone registration
POST   /auth/login                     # Email/phone + password login
POST   /auth/google                    # Google OAuth auto-register
POST   /auth/otp/send                  # Send OTP to phone
POST   /auth/otp/verify                # Verify OTP → auto-register
POST   /auth/passkey/register          # Register WebAuthn passkey
POST   /auth/passkey/authenticate      # Authenticate with passkey
POST   /auth/refresh                   # Refresh access token
POST   /auth/logout                    # Revoke session

GET    /auth/me                        # Get profile [Auth]
PUT    /auth/me                        # Update profile [Auth]
DELETE /auth/me                        # Delete account (GDPR) [Auth]
GET    /auth/me/addresses              # List addresses [Auth]
POST   /auth/me/addresses              # Add address [Auth]
PUT    /auth/me/addresses/{id}         # Update address [Auth]
DELETE /auth/me/addresses/{id}         # Delete address [Auth]

POST   /auth/family                    # Create family account [Auth]
GET    /auth/family                    # Get family details [Auth]
POST   /auth/family/members            # Add family member [Auth]
DELETE /auth/family/members/{id}       # Remove family member [Auth]
```

### 4.2 Geo (`/geo`) — Module 01

```
GET    /geo/countries                  # List active countries
GET    /geo/countries/{code}/cities    # Cities in country
GET    /geo/cities/{id}/zones          # Zones in city
GET    /geo/serviceability             # Check if location is serviceable (?lat=&lng=&service=)
GET    /geo/zones/nearby               # Zones near a point (?lat=&lng=&radius=)
```

### 4.3 Merchants (`/merchants`) — Module 03

```
GET    /merchants                      # List/search merchants (?q=&type=&lat=&lng=&radius=&sort=)
GET    /merchants/{slug}               # Merchant detail page
GET    /merchants/{id}/products        # Merchant's product catalog
GET    /merchants/{id}/reviews         # Merchant's reviews
GET    /merchants/categories           # Browse merchant categories
GET    /merchants/featured             # Featured/promoted merchants
GET    /merchants/nearby               # Nearby merchants (?lat=&lng=)

# Merchant Dashboard [Auth, Role: merchant]
POST   /merchants/register             # Apply to become merchant
GET    /merchants/me                   # My merchant profile
PUT    /merchants/me                   # Update merchant profile
PUT    /merchants/me/hours             # Update operating hours
GET    /merchants/me/orders            # Incoming orders (KDS view)
PUT    /merchants/me/orders/{id}/accept    # Accept order
PUT    /merchants/me/orders/{id}/ready     # Mark ready for pickup
GET    /merchants/me/analytics         # Sales/revenue analytics
GET    /merchants/me/settlements       # Settlement history
```

### 4.4 Products (`/products`) — Module 03

```
GET    /products/{id}                  # Product detail
GET    /products/search                # Full-text search (?q=&dietary=&min_price=&max_price=)

# Merchant product management [Auth, Role: merchant]
POST   /merchants/me/products          # Create product
PUT    /merchants/me/products/{id}     # Update product
DELETE /merchants/me/products/{id}     # Archive product
POST   /merchants/me/products/{id}/variants       # Add variant group
POST   /merchants/me/products/{id}/addons         # Add addon
PUT    /merchants/me/products/{id}/availability    # Toggle availability
POST   /merchants/me/categories        # Create category
PUT    /merchants/me/categories/{id}   # Update category
```

### 4.5 Orders (`/orders`) — Module 02, 07

```
POST   /orders                         # Place order [Auth]
GET    /orders                         # My order history [Auth] (?status=&page=&limit=)
GET    /orders/{id}                    # Order detail [Auth]
PUT    /orders/{id}/cancel             # Cancel order [Auth]
POST   /orders/{id}/reorder            # Reorder from past order [Auth]
POST   /orders/{id}/tip                # Add/update tip [Auth]
GET    /orders/{id}/tracking           # Get tracking data [Auth]
POST   /orders/{id}/rate               # Rate order (merchant + driver) [Auth]

# Driver order operations [Auth, Role: driver]
PUT    /orders/{id}/pickup             # Confirm pickup (with handover PIN)
PUT    /orders/{id}/deliver            # Confirm delivery (with OTP)
POST   /orders/{id}/photo              # Upload delivery proof photo
```

### 4.6 Drivers (`/drivers`) — Module 04

```
# Driver registration & profile [Auth, Role: driver]
POST   /drivers/register               # Apply to be driver
GET    /drivers/me                     # My driver profile
PUT    /drivers/me                     # Update profile
PUT    /drivers/me/status              # Go online/offline
PUT    /drivers/me/location            # Update GPS location
GET    /drivers/me/earnings            # Earnings summary (?period=daily|weekly|monthly)
GET    /drivers/me/earnings/history    # Detailed earnings history
POST   /drivers/me/payout              # Request payout
GET    /drivers/me/shifts              # Shift history
POST   /drivers/me/sos                 # Trigger SOS emergency
GET    /drivers/me/heatmap             # Demand heatmap for current city

# Admin driver management [Auth, Role: admin]
GET    /admin/drivers                  # List all drivers
PUT    /admin/drivers/{id}/verify      # Approve/reject driver
PUT    /admin/drivers/{id}/suspend     # Suspend driver
```

### 4.7 Dispatch (`/dispatch`) — Module 05, 06

```
# Internal service — called by order module, not directly by clients
POST   /dispatch/assign                # Find & assign best driver for order [Internal]
POST   /dispatch/batch                 # Create batched/stacked delivery [Internal]
GET    /dispatch/nearby-drivers        # Available drivers near point [Auth, Role: admin]
POST   /dispatch/rebalance             # Trigger supply repositioning [Auth, Role: admin]
```

### 4.8 Tracking (`/ws`) — Module 02

```
WS     /ws?order_id={id}&role={role}   # WebSocket for live order tracking
```

**Events:**
- `LOCATION_UPDATE` — Driver GPS coordinates
- `STATUS_CHANGE` — Order status transition
- `ETA_UPDATE` — Revised delivery time
- `CHAT_MESSAGE` — In-order messaging

### 4.9 Payments (`/payments`) — Module 08

```
POST   /payments/initiate              # Start payment for order [Auth]
POST   /payments/callback/{gateway}    # Gateway webhook (bKash, Nagad, SSLCommerz)
GET    /payments/{id}                  # Payment status [Auth]
POST   /payments/{id}/refund           # Request refund [Auth]
GET    /payments/methods               # Available payment methods for user
```

### 4.10 Wallet (`/wallet`) — Module 09

```
GET    /wallet                         # My wallet balance [Auth]
GET    /wallet/transactions            # Transaction history [Auth] (?type=&page=)
POST   /wallet/topup                   # Top-up wallet [Auth]
POST   /wallet/transfer                # P2P transfer to another user [Auth]
PUT    /wallet/pin                     # Set/change wallet PIN [Auth]
GET    /wallet/limits                  # Daily/monthly limits [Auth]
```

### 4.11 Coupons (`/coupons`) — Module 10

```
GET    /coupons/validate               # Validate coupon code (?code=&order_total=&merchant_id=) [Auth]
GET    /coupons/available              # Available coupons for user [Auth]

# Admin coupon management [Auth, Role: admin]
POST   /admin/coupons                  # Create coupon
GET    /admin/coupons                  # List all coupons
PUT    /admin/coupons/{id}             # Update coupon
DELETE /admin/coupons/{id}             # Deactivate coupon
POST   /admin/flash-sales              # Create flash sale
GET    /admin/flash-sales              # List flash sales
```

### 4.12 Loyalty (`/loyalty`) — Module 11, 43

```
GET    /loyalty                        # My loyalty account + tier [Auth]
GET    /loyalty/transactions           # Points history [Auth]
GET    /loyalty/tiers                  # All tier info
GET    /loyalty/challenges             # Active challenges [Auth]
POST   /loyalty/challenges/{id}/claim  # Claim reward [Auth]
POST   /loyalty/redeem                 # Redeem points [Auth]
```

### 4.13 Notifications (`/notifications`) — Module 12

```
GET    /notifications                  # My notifications [Auth] (?unread=true&page=)
PUT    /notifications/{id}/read        # Mark as read [Auth]
PUT    /notifications/read-all         # Mark all read [Auth]
GET    /notifications/preferences      # Notification preferences [Auth]
PUT    /notifications/preferences      # Update preferences [Auth]
POST   /notifications/push-token       # Register push token [Auth]
```

### 4.14 Reviews (`/reviews`) — Module 26

```
POST   /reviews                        # Submit review [Auth]
GET    /reviews/merchant/{id}          # Reviews for merchant
GET    /reviews/me                     # My reviews [Auth]

# Merchant review operations [Auth, Role: merchant]
POST   /merchants/me/reviews/{id}/reply  # Reply to review
```

### 4.15 Support (`/support`) — Module 17, 18

```
POST   /support/tickets                # Create support ticket [Auth]
GET    /support/tickets                # My tickets [Auth]
GET    /support/tickets/{id}           # Ticket detail [Auth]
POST   /support/tickets/{id}/messages  # Add message to ticket [Auth]
POST   /support/tickets/{id}/refund    # Request refund for ticket [Auth]

# Admin support management [Auth, Role: admin]
GET    /admin/support/tickets          # All tickets
PUT    /admin/support/tickets/{id}/assign  # Assign to agent
PUT    /admin/support/tickets/{id}/resolve # Resolve ticket
PUT    /admin/support/refunds/{id}/approve # Approve refund
```

### 4.16 Chat (`/chat`) — Module 02, 18

```
GET    /chat/conversations             # My conversations [Auth]
GET    /chat/conversations/{id}        # Messages in conversation [Auth]
POST   /chat/conversations/{id}/send   # Send message [Auth]
```
**Note:** Real-time delivery via WebSocket + Redis pub/sub

### 4.17 Fraud (`/fraud`) — Module 19

```
# Admin fraud management [Auth, Role: admin]
GET    /admin/fraud/events             # Fraud event feed
PUT    /admin/fraud/events/{id}/action # Take action (warn/suspend/ban)
GET    /admin/reports                  # User reports
PUT    /admin/reports/{id}/resolve     # Resolve report
GET    /admin/kyc                      # KYC verification queue
PUT    /admin/kyc/{id}/verify          # Approve/reject KYC
```

### 4.18 Admin (`/admin`) — Module 20, 21

```
GET    /admin/dashboard                # Dashboard KPIs (orders, revenue, drivers, etc.)
GET    /admin/users                    # List users (?role=&status=&search=)
GET    /admin/users/{id}               # User detail
PUT    /admin/users/{id}/status        # Suspend/ban/activate user
GET    /admin/roles                    # List roles
POST   /admin/roles                    # Create role
PUT    /admin/roles/{id}               # Update role permissions
POST   /admin/users/{id}/roles         # Assign role to user
GET    /admin/audit-logs               # Audit trail (?user=&action=&from=&to=)
GET    /admin/system-settings          # System configuration
PUT    /admin/system-settings/{key}    # Update system setting

# Super Admin [Auth, Role: super_admin]
POST   /admin/countries                # Add country
PUT    /admin/countries/{id}           # Update country config
POST   /admin/cities                   # Launch city
PUT    /admin/cities/{id}              # Update city config
POST   /admin/zones                    # Create zone
PUT    /admin/zones/{id}               # Update zone boundaries
```

### 4.19 Ads (`/ads`) — Module 16

```
# Merchant ad management [Auth, Role: merchant]
POST   /merchants/me/ads               # Create ad campaign
GET    /merchants/me/ads               # My campaigns
PUT    /merchants/me/ads/{id}          # Update campaign
GET    /merchants/me/ads/{id}/stats    # Campaign performance

# Ad serving (internal, called by frontend)
GET    /ads/serve                      # Get ads for placement (?placement=&zone_id=&user_id=)
POST   /ads/impression                 # Record impression
POST   /ads/click                      # Record click
```

### 4.20 Pricing (`/pricing`) — Module 23

```
GET    /pricing/delivery-fee           # Calculate delivery fee (?from_lat=&from_lng=&to_lat=&to_lng=&type=)
GET    /pricing/surge                  # Current surge for zone (?zone_id=)

# Admin pricing management [Auth, Role: admin]
GET    /admin/pricing/rules            # List pricing rules
POST   /admin/pricing/rules            # Create pricing rule
PUT    /admin/pricing/rules/{id}       # Update pricing rule
POST   /admin/pricing/surge            # Set surge zone
```

### 4.21 Finance (`/finance`) — Module 33

```
# Admin finance management [Auth, Role: admin]
GET    /admin/finance/ledger           # Ledger entries (?entity_type=&from=&to=)
GET    /admin/finance/settlements      # Merchant settlements
POST   /admin/finance/settlements/process  # Process pending settlements
GET    /admin/finance/invoices         # All invoices
POST   /admin/finance/invoices/{id}/issue  # Issue invoice
GET    /admin/finance/reconciliation   # Reconciliation report
```

### 4.22 Corporate (`/corporate`) — Module 27

```
POST   /corporate/register             # Register corporate account [Auth]
GET    /corporate/me                   # Corporate dashboard [Auth]
POST   /corporate/employees            # Add employee [Auth]
GET    /corporate/employees            # List employees [Auth]
PUT    /corporate/employees/{id}       # Update allowance/limits [Auth]
GET    /corporate/invoices             # Corporate invoices [Auth]
```

### 4.23 Referral (`/referral`) — Module 28

```
GET    /referral/code                  # My referral code [Auth]
GET    /referral/stats                 # Referral stats [Auth]
POST   /referral/apply                 # Apply referral code [Auth]

# Creator storefronts
POST   /referral/storefront            # Create storefront [Auth]
GET    /referral/storefront/{slug}     # View storefront
GET    /referral/storefront/me         # My storefront [Auth]
```

### 4.24 Sustainability (`/sustainability`) — Module 29

```
GET    /sustainability/carbon/{order_id}   # Carbon footprint for order [Auth]
GET    /sustainability/surplus         # Available surplus food listings
POST   /merchants/me/surplus           # List surplus food [Auth, Role: merchant]
```

### 4.25 Developer (`/developer`) — Module 34, 35

```
POST   /developer/api-keys             # Generate API key [Auth]
GET    /developer/api-keys             # List my API keys [Auth]
DELETE /developer/api-keys/{id}        # Revoke API key [Auth]
POST   /developer/webhooks             # Register webhook [Auth]
GET    /developer/webhooks             # List webhooks [Auth]
PUT    /developer/webhooks/{id}        # Update webhook [Auth]
DELETE /developer/webhooks/{id}        # Delete webhook [Auth]

# Mini-apps
POST   /developer/mini-apps            # Submit mini-app [Auth]
GET    /mini-apps                      # Browse mini-app store
GET    /mini-apps/{slug}               # Mini-app detail

# Admin mini-app management [Auth, Role: admin]
PUT    /admin/mini-apps/{id}/approve   # Approve/reject mini-app
```

### 4.26 Experiment (`/experiments`) — Module 25

```
# Admin experiment management [Auth, Role: admin]
POST   /admin/experiments              # Create experiment
GET    /admin/experiments              # List experiments
PUT    /admin/experiments/{id}         # Update experiment (start/stop)
GET    /admin/experiments/{id}/results # Experiment results

# Internal
GET    /experiments/assignment          # Get user's variant (?experiment=) [Auth]
```

### 4.27 Subscription (`/subscriptions`) — Module 02, 43

```
GET    /subscriptions/plans            # Available plans
POST   /subscriptions/subscribe        # Subscribe to plan [Auth]
GET    /subscriptions/me               # My subscription [Auth]
PUT    /subscriptions/me/cancel        # Cancel subscription [Auth]
PUT    /subscriptions/me/pause         # Pause subscription [Auth]
```

### 4.28 P2P Transfer (`/p2p`) — Module 41

```
POST   /p2p/transfer                   # Send money [Auth]
GET    /p2p/transfers                  # Transfer history [Auth]
```

### 4.29 Transport (`/transport`) — Module 44

```
GET    /transport/routes               # Search routes (?from=&to=&type=)
GET    /transport/routes/{id}/schedule # Route schedule
POST   /transport/book                 # Book ticket [Auth]
GET    /transport/tickets              # My tickets [Auth]
PUT    /transport/tickets/{id}/cancel  # Cancel ticket [Auth]
```

### 4.30 Fresh Market (`/fresh-market`) — Module 45

```
POST   /fresh-market/orders            # Create fresh market order [Auth]
GET    /fresh-market/orders            # My orders [Auth]
GET    /fresh-market/orders/{id}       # Order detail [Auth]
PUT    /fresh-market/orders/{id}/confirm  # Confirm substitutions [Auth]
```

### 4.31 Charity (`/charity`) — Module 46

```
POST   /charity/donate                 # Make donation [Auth]
GET    /charity/donations              # My donation history [Auth]
PUT    /charity/settings               # Update round-up preference [Auth]
```

### 4.32 Mini Games (`/games`) — Module 47

```
GET    /games                          # Available games
POST   /games/{slug}/score             # Submit score [Auth]
GET    /games/{slug}/leaderboard       # Leaderboard
GET    /games/me                       # My game history [Auth]
```

### 4.33 Travel (`/travel`) — Module 48

```
GET    /travel/search                  # Search hotels/flights (?type=&dest=&dates=)
POST   /travel/book                    # Book hotel/flight/package [Auth]
GET    /travel/bookings                # My bookings [Auth]
PUT    /travel/bookings/{id}/cancel    # Cancel booking [Auth]
```

### 4.34 Home Services (`/home-services`) — Module 49

```
GET    /home-services/categories       # Service categories (cleaning, plumbing, etc)
GET    /home-services/providers        # Available providers (?type=&lat=&lng=)
POST   /home-services/book             # Book service [Auth]
GET    /home-services/bookings         # My bookings [Auth]
PUT    /home-services/bookings/{id}/cancel    # Cancel booking [Auth]
POST   /home-services/bookings/{id}/rate     # Rate service [Auth]
```

### 4.35 Telehealth (`/telehealth`) — Module 50

```
GET    /telehealth/doctors             # Search doctors (?specialty=)
POST   /telehealth/book                # Book consultation [Auth]
GET    /telehealth/sessions            # My sessions [Auth]
GET    /telehealth/sessions/{id}       # Session detail + prescription [Auth]
POST   /telehealth/sessions/{id}/prescription  # Doctor writes prescription [Auth, Role: doctor]
```

### 4.36 Events (`/events`) — Module 51

```
GET    /events                         # Browse events (?type=&city=&date=)
GET    /events/{id}                    # Event detail + seat map
POST   /events/book                    # Book ticket [Auth]
GET    /events/tickets                 # My tickets [Auth]
PUT    /events/tickets/{id}/cancel     # Cancel ticket [Auth]
```

---

## 5. Middleware Stack

```
Request
  │
  ├── RequestID (X-Request-ID generation/propagation)
  ├── RealIP (trust proxy headers)
  ├── SecurityHeaders (HSTS, CSP, X-Frame-Options, etc)
  ├── IPBlock (Redis-backed blocked IP check)
  ├── RateLimit (sliding window per IP + per user)
  ├── CORS (configurable origins)
  ├── Recovery (panic → 500 + Zap alert)
  ├── ZapLogger (structured request/response logging)
  ├── Timeout (60s default)
  │
  ├── [Protected routes only]:
  │   ├── RequireAuth (JWT validation + Redis blacklist check)
  │   ├── RequireRole (RBAC: customer, merchant, driver, admin, super_admin)
  │   └── RequirePermission (granular: orders.read, merchants.manage, etc)
  │
  └── Handler
```

### Execution Order (main.go):

```go
r.Use(chimiddleware.RequestID)
r.Use(chimiddleware.RealIP)
r.Use(middleware.SecurityHeaders)
r.Use(middleware.IPBlock(db, rdb))
r.Use(middleware.RateLimit(rdb))
r.Use(middleware.CORS(cfg.ClientURL))
r.Use(chimiddleware.Recoverer)
r.Use(chimiddleware.Timeout(60 * time.Second))
r.Use(middleware.ZapLogger(zapLog))
```

---

## 6. Authentication & Authorization

### JWT Token Strategy

| Token | Secret | TTL | Storage |
|-------|--------|-----|---------|
| Access Token | `JWT_ACCESS_SECRET` | 15 min | Client memory |
| Refresh Token | `JWT_REFRESH_SECRET` | 7 days | DB (sessions table) + client |

### Token Claims

```go
type TokenClaims struct {
    UserID uint   `json:"user_id"`
    Phone  string `json:"phone"`
    Role   string `json:"role"`
    jwt.RegisteredClaims
}
```

### Auth Methods

| Method | Flow |
|--------|------|
| **Phone OTP** | Phone → Redis OTP (2min TTL) → Verify → Auto-register if new → JWT pair |
| **Email + Password** | Login → bcrypt verify → JWT pair |
| **Google OAuth** | Google token → Verify → Find/create user → JWT pair |
| **Passkeys (WebAuthn)** | Register credential → Authenticate → JWT pair |
| **Token Refresh** | Refresh token → Validate → New JWT pair |
| **Logout** | Access token → Redis blacklist (15min) + Revoke refresh session |

### RBAC Permission Model

```
Roles:    customer, merchant, driver, admin, super_admin
Scoping:  Optional city_id scoping for admin roles
Granular: Permission strings like 'orders.read', 'merchants.manage', 'finance.write'
```

```go
// Role-based middleware
api.Group(func(r chi.Router) {
    r.Use(authMiddleware)
    r.Use(middleware.RequireRole("ADMIN", "SUPER_ADMIN"))
    // admin-only routes
})

// Permission-based middleware
api.Group(func(r chi.Router) {
    r.Use(authMiddleware)
    r.Use(middleware.RequirePermission("finance.write"))
    // finance-only routes
})
```

---

## 7. Background Jobs (Asynq)

### Worker Architecture

```
Redis Queue → Asynq Server → Task Handlers
```

### Task Types

| Task | Trigger | Action |
|------|---------|--------|
| `order:auto_cancel` | 5 min after placed, no merchant accept | Cancel order + refund |
| `order:driver_timeout` | 3 min after assigned, driver no pickup | Re-dispatch to next driver |
| `order:completion_check` | 30 min after delivery | Close order + process settlement |
| `payment:settlement` | Daily cron (2 AM) | Process pending merchant settlements |
| `payment:driver_payout` | Daily cron (6 AM) | Process driver payouts |
| `notification:push` | On event | Send push notification via FCM/APNs |
| `notification:sms` | On event | Send SMS via provider |
| `notification:email` | On event | Send email via SMTP/SES |
| `notification:whatsapp` | On event | Send WhatsApp via API |
| `loyalty:expire_points` | Daily cron | Expire old loyalty points |
| `subscription:renewal` | Daily cron | Process subscription renewals |
| `subscription:expiry` | Daily cron | Mark expired subscriptions |
| `analytics:aggregate` | Hourly cron | Aggregate dashboard metrics |
| `cleanup:expired_otps` | Every 10 min | Clear expired Redis OTP keys |
| `cleanup:old_tracking` | Daily cron | Archive old tracking records |
| `webhook:dispatch` | On event | Fire merchant webhooks |
| `fraud:check` | On order/payment | Run fraud detection rules |
| `surge:recalculate` | Every 5 min | Recalculate zone surge multipliers |

### Asynq Setup

```go
// cmd/api/main.go — Start worker alongside API
asynqSrv := asynq.NewServer(
    asynq.RedisClientOpt{Addr: cfg.RedisHost},
    asynq.Config{
        Concurrency: 20,
        Queues: map[string]int{
            "critical": 6,  // payments, order cancellation
            "default":  3,  // notifications, webhooks
            "low":      1,  // analytics, cleanup
        },
    },
)

mux := asynq.NewServeMux()
mux.HandleFunc("order:auto_cancel", worker.HandleOrderAutoCancel)
mux.HandleFunc("payment:settlement", worker.HandleSettlement)
mux.HandleFunc("notification:push", worker.HandlePushNotification)
// ... register all handlers

go asynqSrv.Run(mux)
```

---

## 8. Caching Strategy

### Cache-Aside Pattern

```go
func (s *merchantService) GetBySlug(ctx context.Context, slug string) (*Merchant, error) {
    key := "merchant:" + slug

    // 1. Try Redis cache
    var cached Merchant
    if err := s.cache.GetJSON(ctx, key, &cached); err == nil {
        return &cached, nil
    }

    // 2. DB query
    merchant, err := s.repo.FindBySlug(ctx, slug)
    if err != nil {
        return nil, err
    }

    // 3. Cache result
    _ = s.cache.SetJSON(ctx, key, merchant, 15*time.Minute)
    return merchant, nil
}
```

### Cache Keys & TTL

| Data | Key | TTL | Invalidation |
|------|-----|-----|-------------|
| User profile | `user:{id}` | 30 min | On update |
| Merchant detail | `merchant:{slug}` | 15 min | On update |
| Product catalog | `menu:{merchant_id}` | 15 min | On product change |
| Active session | `session:{token_hash}` | 24 h | On logout |
| OTP code | `otp:{phone}` | 2 min | On verify |
| JWT blacklist | `jwt:blacklist:{token}` | 15 min | Auto-expire |
| Cart | `cart:{user_id}` | 24 h | On checkout |
| Driver location | `driver:loc:{id}` (GEO) | - | Continuous update |
| Driver status | `driver:status:{id}` | - | On status change |
| Surge multiplier | `surge:{zone_id}` | 5 min | On recalculate |
| Rate limit | `rate:{ip}:{endpoint}` | 1 min | Auto-expire |
| Popular search | `search:popular:{city}` | 1 h | On recalculate |
| Unseen count | `notification:unseen:{user_id}` | - | On new/read |
| Experiment variant | `experiment:{user_id}` | 24 h | On assignment |
| Product stock | `product:stock:{id}` | - | On order/restock |

### Cache Invalidation Rules

1. **On Write**: Delete cache key immediately after DB update
2. **On Read**: If miss, fetch from DB and populate cache
3. **Background**: Asynq jobs for periodic cache warming
4. **Pub/Sub**: Redis pub/sub for multi-instance cache invalidation

---

## 9. WebSocket Architecture

### Hub Design

```
Client (Browser/App)
    │
    └── WebSocket Connect: /api/v1/ws?order_id=123&token=jwt_token
            │
            ├── Hub.Register(client)
            │       └── Add to orderRooms[123]
            │
            ├── Read Loop (Driver sends GPS)
            │       └── Parse lat/lng → Redis GEO update → Broadcast to room
            │
            └── Hub.Broadcast(orderID, event)
                    └── Fan out to all clients in room
```

### Event Types

```go
const (
    EventLocationUpdate = "LOCATION_UPDATE"   // {lat, lng, speed, heading}
    EventStatusChange   = "STATUS_CHANGE"     // {old_status, new_status, timestamp}
    EventETAUpdate      = "ETA_UPDATE"        // {eta_minutes, distance_km}
    EventChatMessage    = "CHAT_MESSAGE"      // {sender_id, content, content_type}
    EventKitchenAlert   = "KITCHEN_ALERT"     // {order_id, alert_type}
)
```

### Scaling WebSocket

- Single instance: In-memory hub (current)
- Multi-instance: Redis pub/sub bridge between hub instances
- Each server subscribes to `ws:events:{order_id}` Redis channel
- On publish, all servers fan out to their local WebSocket clients

---

## 10. Error Handling

### Domain Error Types

```go
package errors

type AppError struct {
    Code    int    `json:"code"`
    Message string `json:"message"`
    Detail  string `json:"detail,omitempty"`
}

var (
    ErrNotFound        = &AppError{Code: 404, Message: "Resource not found"}
    ErrUnauthorized    = &AppError{Code: 401, Message: "Authentication required"}
    ErrForbidden       = &AppError{Code: 403, Message: "Insufficient permissions"}
    ErrBadRequest      = &AppError{Code: 400, Message: "Invalid request"}
    ErrConflict        = &AppError{Code: 409, Message: "Resource conflict"}
    ErrTooManyRequests = &AppError{Code: 429, Message: "Rate limit exceeded"}
    ErrInternal        = &AppError{Code: 500, Message: "Internal server error"}
)
```

### Unified Response Format

```json
// Success
{
    "success": true,
    "message": "Order placed successfully",
    "data": { ... }
}

// Error
{
    "success": false,
    "message": "Validation error",
    "error": "field 'phone' failed validation on 'required'"
}

// Paginated
{
    "success": true,
    "message": "Orders retrieved",
    "data": [ ... ],
    "meta": {
        "page": 1,
        "limit": 20,
        "total": 156,
        "total_pages": 8
    }
}
```

---

## 11. Pagination

### Two Strategies

| Strategy | Use Case | Query Params |
|----------|----------|-------------|
| **Offset** | Admin panels, dashboards | `?page=1&limit=20` |
| **Cursor** | Infinite scroll feeds, high-volume tables | `?cursor=uuid_v7&limit=20` |

```go
type PageRequest struct {
    Page   int    `json:"page"`
    Limit  int    `json:"limit"`
    Cursor string `json:"cursor,omitempty"`
    Sort   string `json:"sort,omitempty"` // "created_at:desc"
}

type PageResponse struct {
    Items      interface{} `json:"items"`
    Page       int         `json:"page,omitempty"`
    Limit      int         `json:"limit"`
    Total      int64       `json:"total,omitempty"`
    TotalPages int         `json:"total_pages,omitempty"`
    NextCursor string      `json:"next_cursor,omitempty"`
    HasMore    bool        `json:"has_more"`
}
```

---

## 12. Security Measures

| Measure | Implementation |
|---------|---------------|
| **Input Validation** | go-playground/validator on every request DTO |
| **SQL Injection** | GORM parameterized queries only |
| **XSS** | JSON-only responses, no HTML rendering |
| **CSRF** | JWT (not cookies) → CSRF not applicable |
| **Rate Limiting** | Redis sliding window: 300/min general, 10/min auth, 20/min payment |
| **IP Blocking** | Persistent blocklist in DB + Redis cache |
| **JWT Blacklist** | Redis blacklist on logout |
| **Password Hashing** | bcrypt (cost 12) |
| **Wallet PIN** | Argon2id hashing |
| **PII Masking** | Phone/email masked in logs |
| **Sensitive Data** | Bank accounts encrypted in JSONB |
| **Security Headers** | HSTS, CSP, X-Frame-Options, X-Content-Type via middleware |
| **Audit Trail** | All admin actions logged with old/new values |
| **Distributed Lock** | Redis SETNX for order placement + wallet operations |
| **Idempotency** | Client sends `Idempotency-Key` header for payment/order creation |

---

## 13. Testing Strategy

| Level | Tool | Coverage |
|-------|------|----------|
| **Unit** | Go `testing` + `testify` | Service layer business logic |
| **Integration** | `testcontainers-go` (Postgres + Redis) | Repository layer |
| **API** | `httptest` + Chi test server | Handler layer |
| **Load** | `k6` | Performance benchmarks |

### Test File Convention

```
internal/modules/order/
├── service.go
└── service_test.go
```

---

## 14. Deployment Architecture

```
                    ┌─────────────┐
                    │  Cloudflare  │
                    │   (CDN/WAF)  │
                    └──────┬──────┘
                           │
                    ┌──────▼──────┐
                    │    Kong      │
                    │  (Gateway)   │
                    │  Port 80/443 │
                    └──────┬──────┘
                           │
                    ┌──────▼──────┐
                    │   Nginx      │
                    │ (LB + Static)│
                    └──────┬──────┘
                           │
              ┌────────────┼────────────┐
              │            │            │
        ┌─────▼────┐ ┌────▼────┐ ┌────▼─────┐
        │ Backend  │ │ Backend │ │ Frontend │
        │ :8000    │ │ :8001   │ │ :3000    │
        └─────┬────┘ └────┬───┘ └──────────┘
              │            │
        ┌─────▼────────────▼────┐
        │                       │
   ┌────▼────┐          ┌──────▼──────┐
   │ Postgres │          │    Redis    │
   │ :5432    │          │   :6379     │
   │ + PostGIS│          │ (Cache/PubSub/GEO) │
   └──────────┘          └─────────────┘
```

### Docker Services

| Service | Image | Port |
|---------|-------|------|
| postgres | postgis/postgis:16-3.4 | 5432 |
| redis | redis:7-alpine | 6379 |
| backend | kazi-backend (multi-stage Go) | 8000 |
| frontend | kazi-frontend (SvelteKit) | 3000 |
| nginx | nginx:1.27-alpine | Internal LB |
| kong | kong:3.6 | 80, 443 |

---

## 15. Module Implementation Priority

### Phase 1 — Core Platform (Week 1-4)
1. `auth` — Registration, login, OTP, JWT, profiles, addresses
2. `geo` — Countries, cities, zones, serviceability
3. `merchant` — Onboarding, store management
4. `product` — Catalog, categories, search
5. `order` — Order placement, status machine
6. `driver` — Registration, shift, location
7. `dispatch` — Basic driver matching
8. `tracking` — WebSocket live tracking
9. `payment` — Payment initiation + COD
10. `wallet` — Basic wallet operations

### Phase 2 — Growth & Engagement (Week 5-8)
11. `coupon` — Promo engine, flash sales
12. `loyalty` — Tiers, points
13. `notification` — Push, SMS, email
14. `review` — Ratings, reviews
15. `support` — Tickets, refunds
16. `chat` — In-order messaging
17. `pricing` — Dynamic pricing, surge
18. `subscription` — Membership plans

### Phase 3 — Operations & Finance (Week 9-12)
19. `admin` — Dashboard, RBAC, audit
20. `finance` — Ledger, settlements, invoices
21. `fraud` — Detection, KYC
22. `ads` — Campaigns, impressions
23. `corporate` — B2B accounts
24. `referral` — Referral program
25. `experiment` — A/B testing
26. `developer` — API keys, webhooks

### Phase 4 — Super-App Verticals (Week 13-16)
27. `p2p` — Money transfer
28. `transport` — Ticket booking
29. `freshmarket` — Personal shopper
30. `homeservice` — Home services
31. `telehealth` — Doctor consultations
32. `travel` — Hotel/flight booking
33. `event` — Event ticketing
34. `charity` — Donations
35. `minigame` — Mini games
36. `sustainability` — Carbon tracking

---

## Module → Blueprint → Database Complete Traceability

| Backend Module | Blueprint | DB Tables |
|---------------|-----------|-----------|
| auth | 01,02,32 | users, user_profiles, user_addresses, user_sessions, user_passkeys, family_accounts, family_members |
| geo | 01 | countries, cities, zones, service_areas |
| merchant | 03 | merchants, merchant_categories, merchant_category_map |
| product | 03 | products, product_categories, product_variants, product_variant_options, product_addons |
| order | 02,07 | orders, order_items, order_status_history, order_tracking |
| driver | 04 | drivers, driver_earnings, driver_payouts, driver_shifts |
| dispatch | 05,06 | (uses drivers + orders + Redis) |
| tracking | 02 | (WebSocket + Redis `driver:loc:*`) |
| payment | 08 | payments, refunds |
| wallet | 09 | wallets, wallet_transactions |
| coupon | 10 | coupons, coupon_usages, flash_sales |
| loyalty | 11,43 | loyalty_tiers, loyalty_accounts, loyalty_transactions, gamification_challenges, user_challenge_progress |
| notification | 12 | notifications, notification_templates, notification_preferences, push_tokens |
| review | 26 | reviews |
| support | 17,18 | support_tickets, support_messages |
| chat | 02,18 | conversations, messages |
| fraud | 19 | fraud_events, user_reports, kyc_verifications |
| admin | 20,21 | roles, user_roles |
| audit | 20,31,32 | audit_logs |
| ads | 16 | ad_campaigns, ad_impressions |
| pricing | 23 | pricing_rules, surge_zones |
| finance | 33 | ledger_entries, merchant_settlements, invoices |
| corporate | 27 | corporate_accounts, corporate_employees |
| referral | 28 | referral_codes, referrals, creator_storefronts |
| sustainability | 29 | carbon_tracking, surplus_food_listings |
| developer | 34,35 | api_keys, webhooks, mini_apps |
| experiment | 25 | experiments, experiment_assignments |
| subscription | 02,43 | subscription_plans, subscriptions |
| p2p | 41 | p2p_transfers |
| transport | 44 | transport_tickets |
| freshmarket | 45 | fresh_market_orders |
| charity | 46 | charity_donations |
| minigame | 47 | mini_game_scores |
| travel | 48 | travel_bookings |
| homeservice | 49 | home_service_bookings |
| telehealth | 50 | telehealth_sessions |
| event | 51 | event_tickets |

---

> **সম্পূর্ণ Backend Plan — ৫১ মডিউল, ~80 টেবিল, 36 Backend Module, 200+ API Endpoint**
> Go 1.27 | Chi | GORM | PostgreSQL 16 + PostGIS | Redis 7 | Asynq | WebSocket
