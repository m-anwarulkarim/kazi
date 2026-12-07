# KAZI SuperApp — Frontend Plan (সম্পূর্ণ ফ্রন্টেন্ড আর্কিটেকচার)

**SvelteKit 3 + Svelte 5 + Tailwind CSS 4 + shadcn-svelte**

> এই ডকুমেন্টে ৫১টি ব্লুপ্রিন্ট মডিউলের জন্য সম্পূর্ণ ফ্রন্টেন্ড আর্কিটেকচার, রুট স্ট্রাকচার, কম্পোনেন্ট ডিজাইন, স্টেট ম্যানেজমেন্ট এবং API ইন্টিগ্রেশন প্ল্যান সাজানো হয়েছে।

---

## সূচিপত্র

1. [টেক স্ট্যাক ও ভার্সন](#1-টেক-স্ট্যাক-ও-ভার্সন)
2. [প্রজেক্ট স্ট্রাকচার](#2-প্রজেক্ট-স্ট্রাকচার)
3. [লেআউট আর্কিটেকচার](#3-লেআউট-আর্কিটেকচার)
4. [রুট ম্যাপ — ৫১ মডিউল → SvelteKit রুট](#4-রুট-ম্যাপ)
5. [কম্পোনেন্ট আর্কিটেকচার](#5-কম্পোনেন্ট-আর্কিটেকচার)
6. [স্টেট ম্যানেজমেন্ট](#6-স্টেট-ম্যানেজমেন্ট)
7. [API ক্লায়েন্ট ও ডেটা ফেচিং](#7-api-ক্লায়েন্ট-ও-ডেটা-ফেচিং)
8. [রিয়েল-টাইম (WebSocket)](#8-রিয়েল-টাইম-websocket)
9. [ম্যাপ ইন্টিগ্রেশন (Leaflet)](#9-ম্যাপ-ইন্টিগ্রেশন)
10. [AI ইন্টিগ্রেশন (Gemini → Claude)](#10-ai-ইন্টিগ্রেশন)
11. [i18n ও লোকালাইজেশন](#11-i18n-ও-লোকালাইজেশন)
12. [থিমিং ও ডার্ক মোড](#12-থিমিং-ও-ডার্ক-মোড)
13. [রেসপন্সিভ ডিজাইন ও PWA](#13-রেসপন্সিভ-ডিজাইন-ও-pwa)
14. [পারফরম্যান্স অপটিমাইজেশন](#14-পারফরম্যান্স-অপটিমাইজেশন)
15. [অ্যাক্সেসিবিলিটি (a11y)](#15-অ্যাক্সেসিবিলিটি)
16. [সিকিউরিটি](#16-সিকিউরিটি)
17. [টেস্টিং স্ট্র্যাটেজি](#17-টেস্টিং)
18. [বিল্ড ও ডিপ্লয়মেন্ট](#18-বিল্ড-ও-ডিপ্লয়মেন্ট)
19. [ব্লুপ্রিন্ট মডিউল → ফ্রন্টেন্ড ম্যাপিং (সম্পূর্ণ ট্রেসিবিলিটি)](#19-ব্লুপ্রিন্ট-ম্যাপিং)

---

## 1. টেক স্ট্যাক ও ভার্সন

| টেকনোলজি | ভার্সন | কাজ |
|-----------|--------|-----|
| SvelteKit | 3.x | ফুল-স্ট্যাক ফ্রেমওয়ার্ক (SSR + CSR + API routes) |
| Svelte | 5.x | UI রিয়্যাক্টিভিটি (Runes: `$state`, `$derived`, `$effect`) |
| TypeScript | 5.x | টাইপ সেফটি |
| Tailwind CSS | 4.x | ইউটিলিটি-ফার্স্ট স্টাইলিং |
| shadcn-svelte (bits-ui) | 2.x | হেডলেস UI কম্পোনেন্ট লাইব্রেরি |
| Leaflet | 1.9.x | ম্যাপ ও লোকেশন |
| Lucide Svelte | latest | আইকন লাইব্রেরি |
| svelte-sonner | latest | টোস্ট নোটিফিকেশন |
| sveltekit-superforms | latest | ফর্ম ভ্যালিডেশন |
| formsnap | latest | ফর্ম UI বাইন্ডিং |
| embla-carousel-svelte | latest | ক্যারোসেল/স্লাইডার |
| layerchart | latest | চার্ট/গ্রাফ (অ্যানালিটিক্স) |
| paneforge | latest | রিসাইজেবল প্যানেল |
| vaul-svelte | latest | ড্রয়ার (মোবাইল বটম শিট) |
| mode-watcher | latest | ডার্ক/লাইট থিম |
| zod | latest | স্কিমা ভ্যালিডেশন |

---

## 2. প্রজেক্ট স্ট্রাকচার

```
frontend/src/
├── routes/                         # SvelteKit file-based routing
│   ├── +layout.svelte              # Root layout (Navbar + Footer for customer)
│   ├── +page.svelte                # Homepage — Module 01, 02, 07, 13
│   ├── (auth)/                     # Auth group — Module 02
│   │   ├── login/+page.svelte
│   │   ├── register/+page.svelte
│   │   ├── otp/+page.svelte
│   │   └── forgot-password/+page.svelte
│   ├── restaurants/[id]/           # Restaurant detail + menu — Module 02, 03
│   ├── category/[slug]/            # Category browse — Module 02
│   ├── search/+page.svelte         # Full search page — Module 02
│   ├── cart/+page.svelte           # Cart + checkout — Module 02, 08
│   ├── checkout/+page.svelte       # Full checkout — Module 08, 09, 10
│   ├── orders/                     # Order management — Module 02
│   │   ├── +page.svelte            # Order history
│   │   └── track/[id]/+page.svelte # Live tracking
│   ├── profile/+page.svelte        # User profile — Module 02
│   ├── account/+page.svelte        # Account settings — Module 02, 32
│   ├── addresses/+page.svelte      # Address management — Module 02
│   ├── wallet/+page.svelte         # Wallet & transactions — Module 09, 41
│   ├── prime/+page.svelte          # Premium subscription — Module 02, 43
│   ├── rewards/+page.svelte        # Loyalty & rewards — Module 11, 43
│   ├── referral/+page.svelte       # Referral program — Module 28
│   ├── support/                    # Support — Module 17, 18
│   │   ├── +page.svelte            # Support hub
│   │   ├── refund/+page.svelte     # Refund claims
│   │   └── chat/+page.svelte       # AI chatbot
│   ├── reviews/+page.svelte        # My reviews — Module 26
│   ├── favorites/+page.svelte      # Favorite stores — Module 02
│   ├── notifications/+page.svelte  # Notification center — Module 12
│   ├── family/+page.svelte         # Family account — Module 02
│   │
│   ├── turbo-mart/                 # Quick commerce — Module 07
│   │   ├── +page.svelte            # Turbo Mart homepage
│   │   └── [storeId]/+page.svelte  # Dark store detail
│   ├── grocery/                    # Grocery vertical — Module 01, 45
│   │   ├── +page.svelte
│   │   └── [storeId]/+page.svelte
│   ├── pharmacy/+page.svelte       # Pharmacy vertical — Module 01
│   ├── parcel/                     # Parcel & courier — Module 04, 40
│   │   ├── +page.svelte            # Send parcel
│   │   └── track/[id]/+page.svelte # Parcel tracking
│   │
│   │── services/                   # Super-App verticals
│   │   ├── +page.svelte            # Services hub
│   │   ├── home/+page.svelte       # Home services — Module 49
│   │   ├── beauty/+page.svelte     # Beauty & wellness — Module 49
│   │   ├── laundry/+page.svelte    # Laundry — Module 49
│   │   ├── telehealth/+page.svelte # Telehealth — Module 50
│   │   ├── travel/+page.svelte     # Travel & hotels — Module 48
│   │   ├── transport/+page.svelte  # Public transport — Module 44
│   │   ├── events/+page.svelte     # Cinema & events — Module 51
│   │   └── charity/+page.svelte    # Donations — Module 46
│   │
│   ├── games/+page.svelte          # Mini games — Module 47
│   ├── sustainability/+page.svelte # Carbon receipt — Module 29
│   ├── corporate/+page.svelte      # Corporate portal — Module 27
│   │
│   ├── ai/                         # AI features — Module 14, 37
│   │   ├── assistant/+page.svelte  # AI Shopping Assistant
│   │   └── meal-planner/+page.svelte # Recipe-to-cart
│   │
│   ├── (merchant)/                 # Merchant portal (standalone layout)
│   │   ├── +layout.svelte          # Merchant sidebar layout
│   │   └── merchant/
│   │       ├── +page.svelte        # Dashboard — Module 03
│   │       ├── menu/+page.svelte   # Menu management — Module 03
│   │       ├── orders/+page.svelte # Order management — Module 03
│   │       ├── kds/+page.svelte    # Kitchen Display System — Module 03
│   │       ├── analytics/+page.svelte # Sales analytics — Module 03
│   │       ├── finance/+page.svelte   # Finance & payouts — Module 03, 33
│   │       ├── promotions/+page.svelte # Merchant promotions — Module 10
│   │       ├── reviews/+page.svelte # Review management — Module 26
│   │       ├── support/+page.svelte # Merchant helpdesk — Module 18
│   │       ├── ads/+page.svelte     # Retail media / ads — Module 16
│   │       ├── ai-copilot/+page.svelte # Business Co-pilot — Module 37
│   │       └── settings/+page.svelte   # Merchant settings — Module 03
│   │
│   ├── (rider)/                    # Rider portal (standalone layout)
│   │   ├── +layout.svelte          # Rider layout
│   │   └── rider/
│   │       ├── +page.svelte        # Dashboard — Module 04
│   │       ├── earnings/+page.svelte  # Earnings & cashout — Module 04
│   │       ├── orders/+page.svelte    # Active deliveries — Module 04
│   │       ├── heatmap/+page.svelte   # Demand heatmap — Module 04, 05
│   │       ├── navigation/+page.svelte # Turn-by-turn nav — Module 05
│   │       ├── safety/+page.svelte    # SOS & safety — Module 04
│   │       ├── shifts/+page.svelte    # Shift management — Module 04
│   │       └── profile/+page.svelte   # Rider profile — Module 04
│   │
│   ├── (admin)/                    # Admin portal (standalone layout)
│   │   ├── +layout.svelte          # Admin sidebar layout
│   │   └── admin/
│   │       ├── +page.svelte        # Dashboard — Module 20, 24
│   │       ├── orders/             # Order management — Module 20
│   │       ├── customers/          # Customer management — Module 20
│   │       ├── stores/             # Store management — Module 20
│   │       ├── catalog/            # Catalog management — Module 20
│   │       ├── fleet/              # Fleet & logistics — Module 04, 05, 06
│   │       │   ├── live-map/       # Real-time fleet map
│   │       │   ├── riders/         # Rider management
│   │       │   ├── autonomous/     # Drone/robot dashboard — Module 06
│   │       │   └── ev/             # EV fleet — Module 42
│   │       ├── courier-hub/        # Courier hub — Module 40
│   │       ├── zones/              # Zone & geo management — Module 01
│   │       ├── promotions/         # Promotion engine — Module 10
│   │       ├── banners/            # Banner management — Module 16
│   │       ├── campaigns/          # Campaign management — Module 15
│   │       ├── loyalty/            # Loyalty program — Module 11
│   │       ├── pricing/            # Dynamic pricing — Module 23
│   │       ├── finance/            # Finance & ledger — Module 33
│   │       │   ├── +page.svelte    # Financial overview
│   │       │   ├── settlements/    # Merchant settlements
│   │       │   ├── reconciliation/ # Auto reconciliation
│   │       │   └── invoices/       # Tax invoices
│   │       ├── analytics/          # Analytics hub — Module 24, 25
│   │       │   ├── +page.svelte    # KPI dashboard
│   │       │   ├── funnel/         # Funnel analysis
│   │       │   ├── experiments/    # A/B testing — Module 25
│   │       │   └── ai-insights/    # NL BI queries — Module 24
│   │       ├── notifications/      # Notification management — Module 12
│   │       ├── support/            # Support tickets — Module 17, 18
│   │       ├── compliance/         # Regulatory & compliance — Module 31
│   │       ├── security/           # Security settings — Module 19, 32
│   │       │   ├── ip-block/       # IP blocking
│   │       │   ├── fraud/          # Fraud detection — Module 19
│   │       │   └── privacy/        # Privacy controls — Module 32
│   │       ├── ai-governance/      # AI governance — Module 38
│   │       ├── developers/         # Developer portal — Module 34
│   │       ├── mini-apps/          # Mini-app store — Module 35
│   │       ├── operations/         # Ops control tower — Module 22
│   │       ├── sustainability/     # Carbon & eco dashboard — Module 29
│   │       ├── super-admin/        # Super admin — Module 21
│   │       ├── b2b/                # B2B management — Module 27, 40
│   │       ├── gallery/            # Media gallery
│   │       ├── activity/           # Activity logs
│   │       ├── bot-activity/       # AI bot logs — Module 37
│   │       ├── visitors/           # Visitor analytics
│   │       └── settings/           # Platform settings
│   │
│   └── api/                        # SvelteKit server-side API proxy (optional)
│       └── ai/+server.ts           # Proxy for Gemini/Claude API calls
│
├── lib/
│   ├── api.ts                      # API client (existing)
│   ├── utils.ts                    # Utility helpers (existing)
│   ├── loader.ts                   # Lazy loading helpers (existing)
│   ├── highlighter.ts              # Code highlighter (existing)
│   │
│   ├── stores/                     # Svelte 5 Runes stores
│   │   ├── auth.svelte.ts          # Auth state (existing)
│   │   ├── cart.svelte.ts          # Cart state (existing)
│   │   ├── location.svelte.ts      # Location state (existing)
│   │   ├── websocket.svelte.ts     # WebSocket connection
│   │   ├── notifications.svelte.ts # Notification state
│   │   ├── wallet.svelte.ts        # Wallet balance
│   │   ├── theme.svelte.ts         # Theme preferences
│   │   ├── i18n.svelte.ts          # Language state
│   │   └── ai-chat.svelte.ts       # AI assistant state
│   │
│   ├── types/                      # TypeScript type definitions
│   │   ├── user.ts                 # User, AuthUser, Profile
│   │   ├── restaurant.ts           # Restaurant, MenuItem, Category
│   │   ├── order.ts                # Order, OrderItem, OrderStatus
│   │   ├── payment.ts              # Wallet, Transaction, PaymentMethod
│   │   ├── rider.ts                # Rider, RiderShift, Delivery
│   │   ├── merchant.ts             # MerchantProfile, Analytics
│   │   ├── logistics.ts            # Parcel, CourierConsignment
│   │   ├── admin.ts                # AdminDashboard, Zone, Banner
│   │   ├── ai.ts                   # ChatMessage, AIResponse
│   │   ├── promotion.ts            # Coupon, Campaign, PromoBanner
│   │   ├── review.ts               # Review, ReviewSummary
│   │   ├── notification.ts         # Notification, Channel
│   │   ├── service.ts              # HomeService, Telehealth, Travel
│   │   └── common.ts               # Pagination, ApiResponse, GeoPoint
│   │
│   ├── services/                   # Domain service modules
│   │   ├── auth.service.ts         # Auth API calls
│   │   ├── restaurant.service.ts   # Restaurant + Menu APIs
│   │   ├── order.service.ts        # Order CRUD + tracking
│   │   ├── payment.service.ts      # Payment + wallet APIs
│   │   ├── rider.service.ts        # Rider APIs
│   │   ├── merchant.service.ts     # Merchant APIs
│   │   ├── logistics.service.ts    # Parcel + courier APIs
│   │   ├── admin.service.ts        # Admin management APIs
│   │   ├── ai.service.ts           # AI assistant API (Gemini proxy)
│   │   ├── notification.service.ts # Notification APIs
│   │   ├── promotion.service.ts    # Promotion + coupon APIs
│   │   ├── review.service.ts       # Review APIs
│   │   ├── analytics.service.ts    # Analytics + KPI APIs
│   │   ├── support.service.ts      # Support ticket + refund APIs
│   │   ├── service-booking.service.ts # Home services, telehealth, travel
│   │   └── upload.service.ts       # File upload helpers
│   │
│   ├── components/
│   │   ├── ui/                     # shadcn-svelte primitives (auto-generated)
│   │   │   ├── button/
│   │   │   ├── card/
│   │   │   ├── badge/
│   │   │   ├── input/
│   │   │   ├── dialog/
│   │   │   ├── sheet/              # Side panels
│   │   │   ├── drawer/             # Mobile bottom sheets (vaul-svelte)
│   │   │   ├── tabs/
│   │   │   ├── select/
│   │   │   ├── table/
│   │   │   ├── chart/              # layerchart wrappers
│   │   │   ├── calendar/
│   │   │   ├── command/            # Command palette (Ctrl+K)
│   │   │   ├── sonner/             # Toast
│   │   │   └── ... (400+ components already installed)
│   │   │
│   │   ├── layout/                 # Layout components
│   │   │   ├── navbar.svelte       # Customer navbar (existing)
│   │   │   ├── footer.svelte       # Customer footer (existing)
│   │   │   ├── top-loader.svelte   # Page transition loader (existing)
│   │   │   ├── search-modal.svelte # Global search (existing)
│   │   │   ├── location-modal.svelte # Location picker (existing)
│   │   │   ├── admin-sidebar.svelte  # Admin sidebar nav
│   │   │   ├── merchant-sidebar.svelte # Merchant sidebar nav
│   │   │   ├── rider-nav.svelte    # Rider bottom nav
│   │   │   └── mobile-nav.svelte   # Customer mobile bottom nav
│   │   │
│   │   ├── home/                   # Homepage components
│   │   │   ├── offer-campaign-slider.svelte  # (existing)
│   │   │   ├── hero-banner.svelte
│   │   │   ├── cuisine-slider.svelte
│   │   │   ├── brand-slider.svelte
│   │   │   ├── trending-dishes.svelte
│   │   │   └── restaurant-grid.svelte
│   │   │
│   │   ├── restaurant/             # Restaurant detail components
│   │   │   ├── menu-section.svelte
│   │   │   ├── addon-modal.svelte
│   │   │   ├── restaurant-header.svelte
│   │   │   └── review-section.svelte
│   │   │
│   │   ├── order/                  # Order components
│   │   │   ├── order-card.svelte
│   │   │   ├── order-timeline.svelte
│   │   │   ├── live-tracker.svelte     # Map + driver GPS
│   │   │   ├── rating-modal.svelte
│   │   │   └── reorder-button.svelte
│   │   │
│   │   ├── cart/                   # Cart components
│   │   │   ├── cart-item.svelte
│   │   │   ├── coupon-input.svelte
│   │   │   ├── price-breakdown.svelte
│   │   │   └── checkout-form.svelte
│   │   │
│   │   ├── payment/                # Payment components
│   │   │   ├── payment-methods.svelte
│   │   │   ├── wallet-card.svelte
│   │   │   ├── transaction-list.svelte
│   │   │   └── p2p-transfer.svelte     # Module 41
│   │   │
│   │   ├── map/                    # Map components
│   │   │   ├── leaflet-map.svelte      # Reusable map wrapper
│   │   │   ├── driver-marker.svelte    # Animated driver icon
│   │   │   ├── zone-polygon.svelte     # Service area polygon
│   │   │   ├── heatmap-layer.svelte    # Demand heatmap
│   │   │   └── route-line.svelte       # Delivery route
│   │   │
│   │   ├── ai/                     # AI components — Module 14, 37
│   │   │   ├── chat-widget.svelte      # Floating AI chat
│   │   │   ├── chat-message.svelte     # Chat bubble
│   │   │   ├── meal-planner.svelte     # Recipe-to-cart
│   │   │   ├── smart-suggest.svelte    # AI suggestions
│   │   │   └── voice-input.svelte      # Voice search
│   │   │
│   │   ├── merchant/               # Merchant portal components
│   │   │   ├── kds-board.svelte        # Kitchen Display
│   │   │   ├── menu-editor.svelte      # Menu CRUD
│   │   │   ├── order-stream.svelte     # Live order feed
│   │   │   ├── sales-chart.svelte      # Revenue charts
│   │   │   └── ai-copilot-panel.svelte # Merchant AI helper
│   │   │
│   │   ├── rider/                  # Rider portal components
│   │   │   ├── delivery-card.svelte
│   │   │   ├── earnings-chart.svelte
│   │   │   ├── navigation-map.svelte
│   │   │   ├── sos-button.svelte
│   │   │   └── shift-calendar.svelte
│   │   │
│   │   ├── admin/                  # Admin portal components
│   │   │   ├── stat-card.svelte
│   │   │   ├── kpi-dashboard.svelte
│   │   │   ├── data-table.svelte       # Reusable data table
│   │   │   ├── fleet-map.svelte
│   │   │   ├── zone-editor.svelte
│   │   │   ├── promotion-builder.svelte
│   │   │   ├── analytics-chart.svelte
│   │   │   └── audit-log-viewer.svelte
│   │   │
│   │   ├── services/               # Super-app vertical components
│   │   │   ├── service-card.svelte
│   │   │   ├── booking-form.svelte
│   │   │   ├── provider-list.svelte
│   │   │   ├── telehealth-video.svelte # Module 50
│   │   │   ├── seat-picker.svelte      # Module 51 (cinema)
│   │   │   ├── hotel-card.svelte       # Module 48
│   │   │   ├── transport-planner.svelte # Module 44
│   │   │   └── charity-widget.svelte   # Module 46
│   │   │
│   │   └── shared/                 # Shared/reusable components
│   │       ├── empty-state.svelte
│   │       ├── loading-skeleton.svelte
│   │       ├── infinite-scroll.svelte
│   │       ├── image-upload.svelte
│   │       ├── star-rating.svelte
│   │       ├── price-tag.svelte
│   │       ├── countdown-timer.svelte
│   │       ├── status-badge.svelte
│   │       ├── confirm-dialog.svelte
│   │       ├── pagination.svelte
│   │       ├── date-range-picker.svelte
│   │       └── language-switcher.svelte
│   │
│   └── config/
│       ├── constants.ts            # App-wide constants
│       ├── navigation.ts           # Sidebar/nav menu configs
│       └── feature-flags.ts        # Feature flag management
│
├── app.d.ts                        # SvelteKit type declarations
├── app.html                        # HTML shell
└── hooks.server.ts                 # Server hooks (auth guard, locale)
```

---

## 3. লেআউট আর্কিটেকচার

### ৪টি স্বতন্ত্র লেআউট

```
┌──────────────────────────────────────────────┐
│ (default) — Customer Layout                  │
│ ┌──────────────────────────────────────────┐ │
│ │ Navbar (sticky top)                      │ │
│ │ ┌──────────────────────────────────────┐ │ │
│ │ │ Page Content                         │ │ │
│ │ └──────────────────────────────────────┘ │ │
│ │ Footer                                   │ │
│ │ Mobile Bottom Nav (md:hidden)            │ │
│ └──────────────────────────────────────────┘ │
└──────────────────────────────────────────────┘

┌──────────────────────────────────────────────┐
│ (admin) — Admin Layout                       │
│ ┌────────┬─────────────────────────────────┐ │
│ │Sidebar │ Top Bar + Page Content          │ │
│ │(240px) │                                 │ │
│ │        │                                 │ │
│ │Collapse│                                 │ │
│ │on md   │                                 │ │
│ └────────┴─────────────────────────────────┘ │
└──────────────────────────────────────────────┘

┌──────────────────────────────────────────────┐
│ (merchant) — Merchant Layout                 │
│ ┌────────┬─────────────────────────────────┐ │
│ │Sidebar │ Top Bar + KDS/Orders/Analytics  │ │
│ │(220px) │                                 │ │
│ └────────┴─────────────────────────────────┘ │
└──────────────────────────────────────────────┘

┌──────────────────────────────────────────────┐
│ (rider) — Rider Layout (mobile-first)        │
│ ┌──────────────────────────────────────────┐ │
│ │ Full-screen Map + Order Cards            │ │
│ │ Bottom Sheet (orders, earnings)          │ │
│ │ Bottom Nav Bar                           │ │
│ └──────────────────────────────────────────┘ │
└──────────────────────────────────────────────┘
```

### Layout Route Groups

| গ্রুপ | পাথ প্রিফিক্স | লেআউট | গার্ড |
|--------|---------------|--------|-------|
| (default) | `/` | Navbar + Footer | Public (কিছু পেজ auth required) |
| (auth) | `/login`, `/register` | Minimal (no navbar) | Guest only |
| (admin) | `/admin/*` | Admin sidebar | `ADMIN` role |
| (merchant) | `/merchant/*` | Merchant sidebar | `MERCHANT` role |
| (rider) | `/rider/*` | Rider mobile | `RIDER` role |

### Auth Guard — `hooks.server.ts`

```typescript
// hooks.server.ts — Server-side auth guard
const protectedRoutes = ['/orders', '/profile', '/wallet', '/account'];
const adminRoutes = ['/admin'];
const merchantRoutes = ['/merchant'];
const riderRoutes = ['/rider'];

// Cookie-based JWT validation for SSR
// Redirect to /login if unauthorized
// Inject user context via event.locals
```

---

## 4. রুট ম্যাপ — ৫১ মডিউল → SvelteKit রুট {#4-রুট-ম্যাপ}

### A. কাস্টমার রুটস (পাবলিক ও প্রোটেক্টেড)

| রুট | পেজ | ব্লুপ্রিন্ট মডিউল |
|------|------|---------------------|
| `/` | হোমপেজ — রেস্তোরাঁ, কুজিন, ব্র্যান্ড, ট্রেন্ডিং | M01, M02, M07, M13 |
| `/login` | OTP/পাসওয়ার্ড/Google লগইন | M02 |
| `/register` | রেজিস্ট্রেশন | M02 |
| `/otp` | OTP ভেরিফিকেশন | M02 |
| `/restaurants/[id]` | রেস্তোরাঁ মেনু ও ডিটেইল | M02, M03, M26 |
| `/category/[slug]` | ক্যাটাগরি ব্রাউজ | M02 |
| `/search` | ফুল সার্চ (NLP, ভয়েস) | M02, M14 |
| `/cart` | কার্ট ও কুপন | M02, M10 |
| `/checkout` | চেকআউট ও পেমেন্ট | M02, M08, M09 |
| `/orders` | অর্ডার হিস্ট্রি | M02 |
| `/orders/track/[id]` | লাইভ ট্র্যাকিং (WebSocket + Map) | M02, M05 |
| `/profile` | প্রোফাইল এডিট | M02 |
| `/account` | অ্যাকাউন্ট সেটিংস, প্রাইভেসি | M02, M32 |
| `/addresses` | ঠিকানা ম্যানেজমেন্ট | M02 |
| `/wallet` | ওয়ালেট ব্যালেন্স ও লেনদেন | M09 |
| `/wallet/transfer` | P2P মানি ট্রান্সফার | M41 |
| `/wallet/bills` | বিল পেমেন্ট | M09 |
| `/prime` | প্রিমিয়াম সাবস্ক্রিপশন | M02, M43 |
| `/rewards` | লয়্যালটি পয়েন্ট ও টায়ার | M11, M43 |
| `/rewards/games` | মিনি গেমস | M47 |
| `/referral` | রেফারেল ও ক্রিয়েটর লিংক | M28 |
| `/support` | সাপোর্ট হাব | M18 |
| `/support/refund` | রিফান্ড দাবি | M17 |
| `/support/chat` | AI চ্যাটবট | M18, M37 |
| `/reviews` | আমার রিভিউ সমূহ | M26 |
| `/favorites` | পছন্দের রেস্তোরাঁ | M02 |
| `/notifications` | নোটিফিকেশন সেন্টার | M12 |
| `/family` | ফ্যামিলি অ্যাকাউন্ট ও শেয়ার্ড কার্ট | M02 |

### B. কুইক কমার্স ও গ্রোসারি

| রুট | পেজ | মডিউল |
|------|------|--------|
| `/turbo-mart` | ১০-মিনিট এক্সপ্রেস মার্ট | M07 |
| `/turbo-mart/[storeId]` | ডার্ক স্টোর ডিটেইল | M07 |
| `/grocery` | গ্রোসারি ও কাঁচাবাজার | M01, M45 |
| `/grocery/[storeId]` | গ্রোসারি স্টোর ডিটেইল | M01, M45 |
| `/pharmacy` | ফার্মেসি | M01 |

### C. পার্সেল ও লজিস্টিক্স

| রুট | পেজ | মডিউল |
|------|------|--------|
| `/parcel` | পার্সেল পাঠান | M04, M40 |
| `/parcel/track/[id]` | পার্সেল ট্র্যাকিং | M04 |

### D. সুপার-অ্যাপ ভার্টিক্যালস

| রুট | পেজ | মডিউল |
|------|------|--------|
| `/services` | সার্ভিস হাব (সকল সেবা) | — |
| `/services/home` | ঘর পরিষ্কার, প্লাম্বিং, ইলেকট্রিশিয়ান | M49 |
| `/services/beauty` | বিউটি ও ওয়েলনেস | M49 |
| `/services/laundry` | লন্ড্রি সেবা | M49 |
| `/services/telehealth` | টেলিহেলথ — ডাক্তার কনসালটেশন | M50 |
| `/services/travel` | ট্রাভেল ও হোটেল বুকিং | M48 |
| `/services/transport` | পাবলিক ট্রান্সপোর্ট টিকিট | M44 |
| `/services/events` | সিনেমা ও ইভেন্ট টিকিট | M51 |
| `/services/charity` | দান ও সামাজিক কার্যক্রম | M46 |
| `/sustainability` | কার্বন রিসিট ও ইকো তথ্য | M29 |
| `/corporate` | কর্পোরেট অর্ডার ও B2B | M27 |

### E. AI ফিচারস

| রুট | পেজ | মডিউল |
|------|------|--------|
| `/ai/assistant` | AI শপিং অ্যাসিস্ট্যান্ট | M14, M37 |
| `/ai/meal-planner` | রেসিপি থেকে কার্ট | M14 |

### F. মার্চেন্ট পোর্টাল

| রুট | পেজ | মডিউল |
|------|------|--------|
| `/merchant` | মার্চেন্ট ড্যাশবোর্ড | M03 |
| `/merchant/menu` | মেনু ম্যানেজমেন্ট | M03 |
| `/merchant/orders` | অর্ডার ম্যানেজমেন্ট | M03 |
| `/merchant/kds` | কিচেন ডিসপ্লে সিস্টেম | M03 |
| `/merchant/analytics` | বিক্রয় বিশ্লেষণ | M03, M24 |
| `/merchant/finance` | ফাইন্যান্স ও পেআউট | M03, M33 |
| `/merchant/promotions` | প্রমোশন ম্যানেজমেন্ট | M10 |
| `/merchant/reviews` | রিভিউ ম্যানেজমেন্ট | M26 |
| `/merchant/support` | মার্চেন্ট হেল্পডেস্ক | M18 |
| `/merchant/ads` | অ্যাড ক্যাম্পেইন (রিটেইল মিডিয়া) | M16 |
| `/merchant/ai-copilot` | বিজনেস কো-পাইলট AI | M37 |
| `/merchant/settings` | সেটিংস | M03 |

### G. রাইডার পোর্টাল

| রুট | পেজ | মডিউল |
|------|------|--------|
| `/rider` | রাইডার ড্যাশবোর্ড (ম্যাপ + অর্ডার) | M04 |
| `/rider/earnings` | উপার্জন ও ক্যাশআউট | M04 |
| `/rider/orders` | চলমান ডেলিভারি | M04 |
| `/rider/heatmap` | ডিমান্ড হিটম্যাপ | M04, M05 |
| `/rider/navigation` | টার্ন-বাই-টার্ন নেভিগেশন | M05 |
| `/rider/safety` | SOS ও সেফটি | M04 |
| `/rider/shifts` | শিফট ম্যানেজমেন্ট | M04 |
| `/rider/profile` | রাইডার প্রোফাইল | M04 |

### H. অ্যাডমিন পোর্টাল

| রুট | পেজ | মডিউল |
|------|------|--------|
| `/admin` | অ্যাডমিন ড্যাশবোর্ড (KPI) | M20, M24 |
| `/admin/orders` | অর্ডার ম্যানেজমেন্ট | M20 |
| `/admin/orders/[id]` | অর্ডার ডিটেইল | M20 |
| `/admin/customers` | কাস্টমার ম্যানেজমেন্ট | M20 |
| `/admin/stores` | স্টোর ম্যানেজমেন্ট | M20 |
| `/admin/catalog/*` | ক্যাটালগ ম্যানেজমেন্ট | M20 |
| `/admin/fleet/live-map` | লাইভ ফ্লীট ম্যাপ | M04, M05, M22 |
| `/admin/fleet/riders` | রাইডার ম্যানেজমেন্ট | M04 |
| `/admin/fleet/autonomous` | ড্রোন/রোবট ড্যাশবোর্ড | M06 |
| `/admin/fleet/ev` | EV ফ্লীট ম্যানেজমেন্ট | M42 |
| `/admin/courier-hub` | কুরিয়ার হাব | M40 |
| `/admin/zones` | জোন ও জিওগ্রাফিক ম্যানেজমেন্ট | M01 |
| `/admin/promotions` | প্রমোশন ইঞ্জিন | M10 |
| `/admin/banners` | ব্যানার ম্যানেজমেন্ট | M16 |
| `/admin/campaigns` | ক্যাম্পেইন ম্যানেজমেন্ট | M15 |
| `/admin/loyalty` | লয়্যালটি প্রোগ্রাম | M11 |
| `/admin/pricing` | ডাইনামিক প্রাইসিং | M23 |
| `/admin/finance` | ফাইন্যান্সিয়াল ওভারভিউ | M33 |
| `/admin/finance/settlements` | মার্চেন্ট সেটেলমেন্ট | M33 |
| `/admin/finance/reconciliation` | অটো রিকনসিলিয়েশন | M33 |
| `/admin/finance/invoices` | ট্যাক্স ইনভয়েস | M31, M33 |
| `/admin/analytics` | KPI ড্যাশবোর্ড | M24 |
| `/admin/analytics/funnel` | ফানেল এনালিসিস | M24 |
| `/admin/analytics/experiments` | A/B টেস্টিং | M25 |
| `/admin/analytics/ai-insights` | NL BI কোয়েরি (AI) | M24, M37 |
| `/admin/notifications` | নোটিফিকেশন ম্যানেজমেন্ট | M12 |
| `/admin/support` | সাপোর্ট টিকেট | M17, M18 |
| `/admin/compliance` | রেগুলেটরি ও কমপ্লায়েন্স | M31 |
| `/admin/security/ip-block` | IP ব্লকিং | M19, M32 |
| `/admin/security/fraud` | ফ্রড ডিটেকশন | M19 |
| `/admin/security/privacy` | প্রাইভেসি কন্ট্রোলস | M32 |
| `/admin/ai-governance` | AI গভর্নেন্স ড্যাশবোর্ড | M38 |
| `/admin/developers` | ডেভেলপার পোর্টাল ও API ম্যানেজমেন্ট | M34 |
| `/admin/mini-apps` | মিনি-অ্যাপ স্টোর ম্যানেজমেন্ট | M35 |
| `/admin/operations` | অপারেশনস কন্ট্রোল টাওয়ার | M22 |
| `/admin/sustainability` | সাসটেইনেবিলিটি ড্যাশবোর্ড | M29, M42 |
| `/admin/super-admin` | সুপার অ্যাডমিন — মাল্টি-কান্ট্রি | M21 |
| `/admin/b2b` | B2B ম্যানেজমেন্ট | M27, M40 |
| `/admin/settings/*` | প্ল্যাটফর্ম সেটিংস (existing 25+ pages) | M20, M32 |
| `/admin/gallery` | মিডিয়া গ্যালারি | M20 |
| `/admin/activity` | অ্যাক্টিভিটি লগ | M20, M21 |
| `/admin/bot-activity` | AI বট লগ ও ট্রেইল | M37, M38 |
| `/admin/visitors` | ভিজিটর অ্যানালিটিক্স | M24 |

**মোট রুট: ~120+ পেজ → ৫১টি মডিউলের সম্পূর্ণ কভারেজ**

---

## 5. কম্পোনেন্ট আর্কিটেকচার

### কম্পোনেন্ট ক্যাটাগরি

```
┌─────────────────────────────────────────────────────┐
│                    Page Components                    │
│  (routes/+page.svelte — full page with data loading) │
├─────────────────────────────────────────────────────┤
│                  Feature Components                   │
│  (lib/components/order/, restaurant/, merchant/)     │
│  Domain-specific, compose from UI primitives         │
├─────────────────────────────────────────────────────┤
│                  Shared Components                    │
│  (lib/components/shared/)                            │
│  Reusable across portals: empty-state, pagination    │
├─────────────────────────────────────────────────────┤
│                  UI Primitives (shadcn)               │
│  (lib/components/ui/)                                │
│  Button, Card, Dialog, Sheet, Table, etc.            │
└─────────────────────────────────────────────────────┘
```

### কম্পোনেন্ট ডিজাইন প্রিন্সিপল

1. **Svelte 5 Runes** — সব কম্পোনেন্ট `$state`, `$derived`, `$effect`, `$props` ব্যবহার করবে
2. **Props + Events** — `$props()` দিয়ে ইনপুট, `createEventDispatcher` নয়, callback props
3. **Snippets** — Svelte 5 Snippets দিয়ে কম্পোনেন্ট স্লট রিপ্লেস
4. **Composition** — ছোট কম্পোনেন্ট compose করে বড় ফিচার তৈরি
5. **Lazy Loading** — `{#await import(...)}` দিয়ে ভারী কম্পোনেন্ট (ম্যাপ, চার্ট) lazy load

### রিইউজেবল প্যাটার্ন

```svelte
<!-- Example: Reusable data-table pattern -->
<DataTable
  data={merchants}
  columns={merchantColumns}
  searchable
  sortable
  pagination={{ page: 1, limit: 20, total: 500 }}
  onRowClick={(row) => goto(`/admin/stores/${row.id}`)}
/>
```

```svelte
<!-- Example: Service card pattern (Module 48, 49, 50, 51) -->
<ServiceCard
  title="ঘর পরিষ্কার"
  icon={Home}
  description="প্রফেশনাল ক্লিনিং সার্ভিস"
  price={500}
  rating={4.8}
  onBook={() => openBookingModal(service)}
/>
```

---

## 6. স্টেট ম্যানেজমেন্ট

### স্ট্র্যাটেজি: Svelte 5 Runes + Class Stores

```
┌──────────────────────────────────────────┐
│              State Layers                 │
├──────────────────────────────────────────┤
│ Server State (SvelteKit load functions)  │
│ → SSR data fetching, SEO, first paint    │
├──────────────────────────────────────────┤
│ Global Stores (lib/stores/*.svelte.ts)   │
│ → auth, cart, location, wallet, theme    │
├──────────────────────────────────────────┤
│ Page State ($state in +page.svelte)      │
│ → form data, filters, modals, pagination │
├──────────────────────────────────────────┤
│ Component State ($state in component)    │
│ → UI toggles, hover, animation          │
├──────────────────────────────────────────┤
│ URL State (searchParams)                 │
│ → search query, filters, sort, page      │
├──────────────────────────────────────────┤
│ WebSocket State (real-time updates)      │
│ → order tracking, GPS, notifications     │
└──────────────────────────────────────────┘
```

### গ্লোবাল স্টোর ডিজাইন

```typescript
// stores/auth.svelte.ts (existing — enhanced)
class AuthStore {
  user = $state<AuthUser | null>(null);
  isLoggedIn = $state(false);
  token = $state<string | null>(null);
  loading = $state(false);
  // Methods: login, logout, register, refreshToken, updateProfile
}

// stores/cart.svelte.ts (existing — enhanced)
class CartStore {
  items = $state<CartItem[]>([]);
  restaurantId = $state<number | null>(null);
  coupon = $state<Coupon | null>(null);
  // Derived: totalItems, subtotal, deliveryFee, discount, grandTotal
}

// stores/location.svelte.ts (existing — enhanced)
class LocationStore {
  lat = $state(23.7461);
  lng = $state(90.3742);
  areaName = $state('ধানমন্ডি');
  addresses = $state<Address[]>([]);
}

// stores/websocket.svelte.ts (NEW)
class WebSocketStore {
  connection = $state<WebSocket | null>(null);
  isConnected = $state(false);
  orderUpdates = $state<OrderUpdate[]>([]);
  driverLocation = $state<GeoPoint | null>(null);
  // Methods: connect, disconnect, subscribe(orderId), unsubscribe
}

// stores/wallet.svelte.ts (NEW)
class WalletStore {
  balance = $state(0);
  transactions = $state<Transaction[]>([]);
  // Methods: loadBalance, transfer, topUp
}

// stores/notifications.svelte.ts (NEW)
class NotificationStore {
  notifications = $state<Notification[]>([]);
  unreadCount = $state(0);
  // Methods: load, markRead, markAllRead
}

// stores/i18n.svelte.ts (NEW)
class I18nStore {
  locale = $state<'bn' | 'en'>('bn');
  translations = $state<Record<string, string>>({});
  // Methods: setLocale, t(key)
}

// stores/ai-chat.svelte.ts (NEW)
class AIChatStore {
  messages = $state<ChatMessage[]>([]);
  isOpen = $state(false);
  isTyping = $state(false);
  // Methods: sendMessage, clearChat, addToCart(items)
}
```

### SSR Data Loading Pattern

```typescript
// routes/restaurants/[id]/+page.ts
export async function load({ params, fetch }) {
  const [restaurant, menu, reviews] = await Promise.all([
    fetch(`/api/v1/restaurants/${params.id}`).then(r => r.json()),
    fetch(`/api/v1/restaurants/${params.id}/menu`).then(r => r.json()),
    fetch(`/api/v1/restaurants/${params.id}/reviews?limit=10`).then(r => r.json())
  ]);
  return { restaurant: restaurant.data, menu: menu.data, reviews: reviews.data };
}
```

---

## 7. API ক্লায়েন্ট ও ডেটা ফেচিং

### বর্তমান API Client (api.ts) — উন্নত আর্কিটেকচার

```typescript
// lib/api.ts — Enhanced API Client

class ApiClient {
  private baseUrl: string;

  // GET with pagination support
  async getList<T>(endpoint: string, params?: {
    page?: number;
    limit?: number;
    search?: string;
    sort?: string;
    filters?: Record<string, string>;
  }): Promise<PaginatedResponse<T>>;

  // Multipart upload
  async upload(endpoint: string, file: File, fields?: Record<string, string>): Promise<ApiResponse>;

  // Auto token refresh on 401
  private async handleUnauthorized(): Promise<void>;
}
```

### Service Layer Pattern

```typescript
// lib/services/order.service.ts
export const orderService = {
  getOrders: (page: number) => api.getList<Order>('/orders', { page, limit: 20 }),
  getOrder: (id: number) => api.get<Order>(`/orders/${id}`),
  createOrder: (data: CreateOrderDTO) => api.post<Order>('/orders', data),
  cancelOrder: (id: number) => api.put(`/orders/${id}/cancel`, {}),
  rateOrder: (id: number, rating: RatingDTO) => api.post(`/orders/${id}/review`, rating),
  reorder: (id: number) => api.post(`/orders/${id}/reorder`, {}),
};
```

### API ↔ Backend Route Mapping

| Service | API Endpoint | Backend Module |
|---------|-------------|----------------|
| auth | `/auth/*` | auth |
| restaurant | `/restaurants/*` | restaurant |
| order | `/orders/*` | order |
| payment | `/payments/*`, `/wallet/*` | payment |
| rider | `/rider/*` | logistics |
| merchant | `/merchant/*` | restaurant, order |
| logistics | `/parcels/*`, `/courier/*` | logistics |
| admin | `/admin/*` | admin |
| ai | `/ai/*` | ai (Gemini proxy) |
| promotion | `/promotions/*`, `/coupons/*` | promotion |
| notification | `/notifications/*` | notification |
| review | `/reviews/*` | review |
| analytics | `/analytics/*` | analytics |
| support | `/support/*`, `/refunds/*` | support |
| services | `/services/*` | service-booking |

---

## 8. রিয়েল-টাইম (WebSocket)

### WebSocket আর্কিটেকচার

```
┌──────────────┐     WebSocket      ┌───────────────┐
│   Browser     │◄──────────────────►│  Go Backend   │
│               │   wss://api/ws     │  (Hub Pattern) │
│ ┌───────────┐ │                    │ ┌───────────┐ │
│ │ WS Store  │ │  Events:           │ │ WS Hub    │ │
│ │           │ │  LOCATION_UPDATE   │ │           │ │
│ │ subscribe │ │  STATUS_CHANGE     │ │ Rooms:    │ │
│ │ (orderId) │ │  KITCHEN_ALERT     │ │ order:123 │ │
│ │           │ │  NEW_ORDER (rider) │ │ rider:456 │ │
│ │ onMessage │ │  NOTIFICATION      │ │           │ │
│ └───────────┘ │                    │ └───────────┘ │
└──────────────┘                    └───────────────┘
```

### WebSocket ব্যবহারের ক্ষেত্র

| ফিচার | ইভেন্ট টাইপ | পোর্টাল | মডিউল |
|--------|-------------|---------|--------|
| অর্ডার লাইভ ট্র্যাকিং | `LOCATION_UPDATE`, `STATUS_CHANGE` | Customer | M02 |
| কিচেন ডিসপ্লে সিস্টেম | `NEW_ORDER`, `ORDER_UPDATE` | Merchant | M03 |
| রাইডার নতুন অর্ডার | `NEW_DELIVERY`, `ROUTE_UPDATE` | Rider | M04 |
| অ্যাডমিন লাইভ ম্যাপ | `FLEET_LOCATION`, `ANOMALY_ALERT` | Admin | M20, M22 |
| নোটিফিকেশন | `NOTIFICATION` | All | M12 |
| AI চ্যাট স্ট্রিমিং | `AI_RESPONSE_CHUNK` | Customer | M14, M37 |

### WebSocket Store Implementation

```typescript
// stores/websocket.svelte.ts
class WebSocketStore {
  connection = $state<WebSocket | null>(null);
  isConnected = $state(false);

  connect(token: string) {
    const wsUrl = `${WS_BASE_URL}/ws?token=${token}`;
    this.connection = new WebSocket(wsUrl);
    this.connection.onopen = () => { this.isConnected = true; };
    this.connection.onmessage = (event) => this.handleMessage(JSON.parse(event.data));
    this.connection.onclose = () => { this.isConnected = false; this.reconnect(token); };
  }

  subscribe(room: string) {
    this.send({ type: 'SUBSCRIBE', room });
  }

  private handleMessage(msg: WSMessage) {
    switch (msg.type) {
      case 'LOCATION_UPDATE': // Update driver marker on map
      case 'STATUS_CHANGE':   // Update order status
      case 'NOTIFICATION':    // Push to notification store
      case 'NEW_ORDER':       // Alert merchant/rider
    }
  }

  private reconnect(token: string) {
    setTimeout(() => this.connect(token), 3000); // Exponential backoff
  }
}
```

---

## 9. ম্যাপ ইন্টিগ্রেশন (Leaflet)

### ম্যাপ ব্যবহারের ক্ষেত্র

| পেজ | ফিচার | মডিউল |
|------|--------|--------|
| `/orders/track/[id]` | লাইভ ড্রাইভার ট্র্যাকিং, রুট লাইন | M02, M05 |
| `/addresses` | পিন-ড্রপ ঠিকানা নির্বাচন | M02 |
| `/rider` | রাইডার ড্যাশবোর্ড ফুল-স্ক্রিন ম্যাপ | M04 |
| `/rider/heatmap` | ডিমান্ড হিটম্যাপ ওভারলে | M04, M05 |
| `/rider/navigation` | টার্ন-বাই-টার্ন নেভিগেশন | M05 |
| `/admin/fleet/live-map` | সকল ড্রাইভারের রিয়েল-টাইম পজিশন | M20, M22 |
| `/admin/zones` | সার্ভিস জোন পলিগন এডিটর | M01 |
| `/parcel` | পিকআপ ও ড্রপ পিন সিলেকশন | M04 |
| Homepage | লোকেশন মডালে ম্যাপ | M01 |

### Reusable Map Component

```svelte
<!-- lib/components/map/leaflet-map.svelte -->
<script lang="ts">
  import { onMount, onDestroy } from 'svelte';
  import L from 'leaflet';

  interface Props {
    center?: [number, number];
    zoom?: number;
    markers?: MapMarker[];
    route?: [number, number][];
    polygons?: GeoJSON[];
    heatmapData?: HeatPoint[];
    onMapClick?: (latlng: L.LatLng) => void;
    class?: string;
  }

  let { center = [23.7461, 90.3742], zoom = 13, ...props }: Props = $props();
  let mapContainer: HTMLDivElement;
  let map: L.Map;

  onMount(() => {
    map = L.map(mapContainer).setView(center, zoom);
    L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png').addTo(map);
  });
</script>

<div bind:this={mapContainer} class="w-full h-full rounded-xl {props.class}" />
```

---

## 10. AI ইন্টিগ্রেশন (Gemini → Claude)

### ফ্রন্টেন্ড AI আর্কিটেকচার

```
┌──────────────┐     POST /api/ai/*     ┌───────────────┐     Gemini API     ┌─────────┐
│   Browser     │──────────────────────►│  SvelteKit     │──────────────────►│ Gemini  │
│               │◄──────────────────────│  Server Route  │◄──────────────────│ 2.0     │
│ AI Chat Store │   SSE / JSON          │  (proxy)       │   JSON            │ Flash   │
└──────────────┘                        └───────────────┘                    └─────────┘
                                              │ Future swap
                                              ▼
                                        ┌─────────┐
                                        │ Claude  │
                                        │ API     │
                                        └─────────┘
```

### AI ব্যবহারের ক্ষেত্র (ফ্রন্টেন্ড)

| ফিচার | UI কম্পোনেন্ট | মডিউল |
|--------|---------------|--------|
| AI শপিং অ্যাসিস্ট্যান্ট | `chat-widget.svelte` (ফ্লোটিং) | M14, M37 |
| রেসিপি-টু-কার্ট | `meal-planner.svelte` | M14 |
| ভয়েস সার্চ | `voice-input.svelte` + Web Speech API | M02, M39 |
| মার্চেন্ট AI কো-পাইলট | `ai-copilot-panel.svelte` | M37 |
| অ্যাডমিন NL BI | `/admin/analytics/ai-insights` | M24 |
| AI চ্যাটবট সাপোর্ট | `/support/chat` | M18 |
| মেনু ডিসক্রিপশন জেনারেশন | মার্চেন্ট মেনু এডিটর | M03, M15 |
| রিভিউ সামারি | রেস্তোরাঁ ডিটেইল পেজ | M26 |

### SvelteKit Server Route (AI Proxy)

```typescript
// routes/api/ai/+server.ts
// Proxy to Gemini API — keeps API key server-side
// Provider pattern: swap GeminiProvider → ClaudeProvider via env var
export async function POST({ request }) {
  const { message, context } = await request.json();
  const provider = getAIProvider(); // GEMINI or CLAUDE based on env
  const response = await provider.chat(message, context);
  return json(response);
}
```

### Streaming Response (SSE)

```typescript
// routes/api/ai/stream/+server.ts
// Server-Sent Events for real-time AI response streaming
export async function POST({ request }) {
  const { message } = await request.json();
  const stream = new ReadableStream({
    async start(controller) {
      for await (const chunk of provider.streamChat(message)) {
        controller.enqueue(`data: ${JSON.stringify(chunk)}\n\n`);
      }
      controller.close();
    }
  });
  return new Response(stream, {
    headers: { 'Content-Type': 'text/event-stream' }
  });
}
```

---

## 11. i18n ও লোকালাইজেশন

### লোকালাইজেশন স্ট্র্যাটেজি

| আইটেম | পদ্ধতি |
|--------|--------|
| UI Labels | JSON translation files (`bn.json`, `en.json`) |
| Menu/Product Names | Backend থেকে `name_bn` ফিল্ড |
| AI Translation | Gemini API দিয়ে রিয়েল-টাইম অনুবাদ (M01) |
| RTL Support | Tailwind CSS `dir="rtl"` + `rtl:` variant |
| Currency | BDT (৳) default, multi-currency support |
| Date/Time | Bangladesh timezone (UTC+6), বাংলা তারিখ |
| Phone Format | +880 prefix, 11-digit validation |

### Translation File Structure

```json
// static/locales/bn.json
{
  "nav.home": "হোম",
  "nav.orders": "অর্ডারস",
  "nav.cart": "কার্ট",
  "nav.profile": "প্রোফাইল",
  "order.status.PLACED": "অর্ডার গৃহীত",
  "order.status.PREPARING": "প্রস্তুত হচ্ছে",
  "order.status.ON_THE_WAY": "পথে আসছে",
  "order.status.DELIVERED": "ডেলিভারি সম্পন্ন",
  "common.loading": "লোড হচ্ছে...",
  "common.error": "ত্রুটি হয়েছে",
  "common.retry": "পুনরায় চেষ্টা করুন"
}
```

### i18n Store

```typescript
// stores/i18n.svelte.ts
class I18nStore {
  locale = $state<'bn' | 'en'>('bn');
  private translations = $state<Record<string, string>>({});

  async setLocale(locale: 'bn' | 'en') {
    const mod = await import(`/static/locales/${locale}.json`);
    this.translations = mod.default;
    this.locale = locale;
    document.documentElement.lang = locale;
  }

  t(key: string, params?: Record<string, string>): string {
    let text = this.translations[key] || key;
    if (params) {
      Object.entries(params).forEach(([k, v]) => {
        text = text.replace(`{${k}}`, v);
      });
    }
    return text;
  }
}
export const i18n = new I18nStore();
```

---

## 12. থিমিং ও ডার্ক মোড

### Theme System (mode-watcher + Tailwind CSS 4)

```typescript
// Tailwind CSS 4 — CSS-first config
// @theme in app.css

:root {
  --color-primary: #5B4DFF;     /* KAZI brand violet */
  --color-primary-hover: #4A3DE6;
  --color-accent: #E21A70;      /* Pink accent */
  --color-success: #10B981;
  --color-warning: #F59E0B;
  --color-error: #EF4444;
  --color-surface: #FFFFFF;
  --color-surface-alt: #F8FAFC;
  --color-text: #0F172A;
  --color-text-muted: #64748B;
  --radius: 0.75rem;
}

.dark {
  --color-surface: #0F172A;
  --color-surface-alt: #1E293B;
  --color-text: #F1F5F9;
  --color-text-muted: #94A3B8;
}
```

### mode-watcher Integration

```svelte
<!-- +layout.svelte -->
<script>
  import { ModeWatcher } from 'mode-watcher';
</script>

<ModeWatcher defaultMode="light" />
```

---

## 13. রেসপন্সিভ ডিজাইন ও PWA

### Breakpoint Strategy

| Breakpoint | Width | টার্গেট |
|-----------|-------|---------|
| `sm` | ≥640px | Large phone |
| `md` | ≥768px | Tablet |
| `lg` | ≥1024px | Laptop |
| `xl` | ≥1280px | Desktop |
| `2xl` | ≥1536px | Large monitor |

### Mobile-First Rules

1. **Customer pages** — Phone-first, progressive enhancement to desktop
2. **Rider portal** — 100% mobile-optimized (full-screen map + bottom sheet)
3. **Merchant portal** — Tablet-first (KDS on tablet), responsive to desktop
4. **Admin portal** — Desktop-first (data tables, dashboards), sidebar collapse on tablet

### PWA Configuration

```json
// static/manifest.json
{
  "name": "KAZI SuperApp",
  "short_name": "KAZI",
  "start_url": "/",
  "display": "standalone",
  "theme_color": "#5B4DFF",
  "background_color": "#FFFFFF",
  "icons": [
    { "src": "/icon-192.png", "sizes": "192x192" },
    { "src": "/icon-512.png", "sizes": "512x512" }
  ]
}
```

### Service Worker — Offline Support (Module 39)

```typescript
// src/service-worker.ts
// Cache: static assets, API responses (stale-while-revalidate)
// Offline: show cached homepage, queued orders sync when online
```

---

## 14. পারফরম্যান্স অপটিমাইজেশন

### Strategy

| কৌশল | বাস্তবায়ন | টার্গেট |
|-------|-----------|---------|
| **Code Splitting** | SvelteKit auto route-based splitting | প্রতি পেজ < 50KB JS |
| **Lazy Loading** | `{#await import(...)}` for heavy components (Map, Chart) | First paint < 1.5s |
| **Image Optimization** | `loading="lazy"`, WebP, srcset, CDN | LCP < 2.5s |
| **SSR + Streaming** | SvelteKit SSR with streaming | TTFB < 200ms |
| **Prefetching** | `data-sveltekit-preload-data="hover"` | Navigation < 100ms |
| **API Caching** | SvelteKit `fetch` cache + Redis backend | Repeat loads instant |
| **Bundle Analysis** | `vite-plugin-visualizer` | Monitor bundle size |
| **Virtual Lists** | Virtual scrolling for long lists | Render 10K+ items smooth |
| **Debounced Search** | 300ms debounce on search input | Fewer API calls |
| **Compression** | Brotli (Nginx), gzip fallback | 70%+ size reduction |

### Performance Budget

| Metric | Target |
|--------|--------|
| First Contentful Paint (FCP) | < 1.2s |
| Largest Contentful Paint (LCP) | < 2.5s |
| Cumulative Layout Shift (CLS) | < 0.1 |
| First Input Delay (FID) | < 100ms |
| Time to Interactive (TTI) | < 3.5s |
| Total Bundle (initial) | < 150KB gzipped |

---

## 15. অ্যাক্সেসিবিলিটি (a11y) — Module 30

| ফিচার | বাস্তবায়ন |
|--------|-----------|
| Screen Reader | ARIA labels, landmarks, live regions |
| Keyboard Navigation | Focus management, skip links, tab order |
| Color Contrast | WCAG AA minimum (4.5:1 text, 3:1 large) |
| Senior-friendly UI | Large tap targets (48px), adjustable font size |
| Reduced Motion | `prefers-reduced-motion` media query |
| Focus Indicators | Visible focus rings on all interactive elements |
| Alt Text | All images have meaningful alt text |
| Form Validation | Inline errors, aria-describedby, aria-invalid |

---

## 16. সিকিউরিটি — Module 19, 32

| ঝুঁকি | প্রতিরক্ষা |
|--------|-----------|
| XSS | Svelte auto-escapes, CSP headers, `{@html}` avoided |
| CSRF | SvelteKit built-in CSRF protection |
| Token Storage | `localStorage` for access token, `httpOnly` cookie for refresh |
| API Security | All requests via `/api/v1` proxy (Kong), no direct backend |
| Input Validation | Zod schema on client, server re-validates |
| PII Masking | Phone/email masked in UI where needed (M32) |
| Rate Limiting | Kong rate-limit plugin, client-side debounce |
| Content Security | CSP headers via Nginx, no inline scripts in production |

---

## 17. টেস্টিং স্ট্র্যাটেজি

| লেভেল | টুল | কভারেজ |
|--------|------|--------|
| Unit | Vitest | Stores, services, utils |
| Component | Vitest + Testing Library | UI components |
| Integration | Playwright | Full page flows |
| E2E | Playwright | Critical paths (order, payment, login) |
| Visual | Playwright screenshots | Regression detection |
| a11y | axe-core (Playwright plugin) | WCAG compliance |

### Critical E2E Flows

1. রেজিস্ট্রেশন → লগইন → প্রোফাইল (M02)
2. রেস্তোরাঁ ব্রাউজ → কার্ট → চেকআউট → পেমেন্ট → অর্ডার ট্র্যাকিং (M02, M08)
3. মার্চেন্ট অর্ডার গ্রহণ → প্রিপারেশন → রেডি (M03)
4. রাইডার অর্ডার গ্রহণ → পিকআপ → ডেলিভারি (M04)
5. অ্যাডমিন ড্যাশবোর্ড → অর্ডার ম্যানেজ → রিফান্ড (M20)

---

## 18. বিল্ড ও ডিপ্লয়মেন্ট

### Docker Build (Multi-stage)

```dockerfile
# docker/Dockerfile.frontend
FROM node:22-alpine AS builder
WORKDIR /app
COPY frontend/package*.json ./
RUN npm install
COPY frontend/ .
RUN npm run build

FROM node:22-alpine
RUN addgroup -S kazi && adduser -S kazi -G kazi
WORKDIR /app
COPY --from=builder /app/build ./build
COPY --from=builder /app/package.json ./
COPY --from=builder /app/node_modules ./node_modules
USER kazi
EXPOSE 3000
CMD ["node", "build"]
```

### Environment Variables

```env
# frontend/.env
PUBLIC_API_URL=/api/v1          # Browser-side API base
PUBLIC_WS_URL=ws://localhost:8000/ws  # WebSocket URL
PUBLIC_MAP_TILE_URL=https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png
PUBLIC_AI_PROVIDER=gemini       # gemini | claude
PUBLIC_DEFAULT_LOCALE=bn        # bn | en
PUBLIC_ENABLE_PWA=true
```

### Kong → Nginx → Frontend Flow

```
Client → Kong (port 80) → Nginx (LB) → SvelteKit Node (port 3000)
                        → Backend Go (port 8000) for /api/v1/*
```

---

## 19. ব্লুপ্রিন্ট মডিউল → ফ্রন্টেন্ড ম্যাপিং (সম্পূর্ণ ট্রেসিবিলিটি) {#19-ব্লুপ্রিন্ট-ম্যাপিং}

### সম্পূর্ণ ৫১ মডিউল ট্রেসিবিলিটি

| # | ব্লুপ্রিন্ট মডিউল | ফ্রন্টেন্ড রুট/কম্পোনেন্ট | ক্যাটাগরি |
|---|---------------------|---------------------------|----------|
| M01 | Global Super-App ও Hyperlocal Marketplace | `/` (homepage), `/admin/zones`, location-modal, zone-polygon | Page + Component |
| M02 | কাস্টমার এক্সপেরিয়েন্স | `/login`, `/register`, `/profile`, `/account`, `/addresses`, `/orders`, `/cart`, `/search`, `/favorites`, `/family`, restaurants/[id], category/[slug] | Pages (15+) |
| M03 | মার্চেন্ট কমার্স OS | `/merchant/*` (dashboard, menu, orders, kds, analytics, finance, settings) | Portal (10+ pages) |
| M04 | ড্রাইভার/কুরিয়ার OS | `/rider/*` (dashboard, earnings, orders, heatmap, safety, shifts, profile) | Portal (8 pages) |
| M05 | AI প্রেডিক্টিভ লজিস্টিক্স | `/rider/heatmap`, `/rider/navigation`, `/orders/track/[id]` (ETA), `/admin/fleet/live-map` | Components |
| M06 | হাইব্রিড ও অটোনোমাস ডেলিভারি | `/admin/fleet/autonomous` | Admin page |
| M07 | কুইক কমার্স ও ইনস্ট্যান্ট ডেলিভারি | `/turbo-mart`, `/turbo-mart/[storeId]` | Pages (2) |
| M08 | পেমেন্টস | `/checkout` (payment-methods.svelte), checkout-form | Page + Component |
| M09 | ওয়ালেট ও ফাইন্যান্সিয়াল সার্ভিসেস | `/wallet`, `/wallet/transfer`, `/wallet/bills` | Pages (3) |
| M10 | প্রমোশনস ও ডিসকাউন্ট ইঞ্জিন | `/cart` (coupon-input), `/admin/promotions`, `/merchant/promotions` | Component + Pages |
| M11 | লয়্যালটি ও রিওয়ার্ডস | `/rewards`, `/admin/loyalty` | Pages (2) |
| M12 | নোটিফিকেশন ও কমিউনিকেশন | `/notifications`, `/admin/notifications`, notification-store | Page + Store |
| M13 | AI কাস্টমার ইন্টেলিজেন্স ও পার্সোনালাইজেশন | `/` (personalized home feed), smart-suggest.svelte | Component |
| M14 | AI শপিং ও এজেন্টিক কমার্স | `/ai/assistant`, `/ai/meal-planner`, chat-widget.svelte | Pages + Component |
| M15 | AI মার্কেটিং OS | `/admin/campaigns` | Admin page |
| M16 | রিটেইল মিডিয়া ও অ্যাড নেটওয়ার্ক | `/admin/banners`, `/merchant/ads` | Pages (2) |
| M17 | রিফান্ড ও রিজোলিউশন | `/support/refund`, `/admin/support` | Pages (2) |
| M18 | AI কাস্টমার সাপোর্ট | `/support`, `/support/chat`, `/merchant/support` | Pages (3) |
| M19 | ট্রাস্ট, সেফটি ও ফ্রড প্রিভেনশন | `/admin/security/fraud` | Admin page |
| M20 | অ্যাডমিন কন্ট্রোল প্যানেল | `/admin/*` (dashboard, orders, customers, stores, catalog, settings) | Portal (20+ pages) |
| M21 | সুপার অ্যাডমিন ও গভর্নেন্স | `/admin/super-admin`, `/admin/activity` | Admin pages (2) |
| M22 | অপারেশনস কন্ট্রোল টাওয়ার | `/admin/operations` | Admin page |
| M23 | প্রাইসিং ও মার্কেটপ্লেস ইকোনমিক্স | `/admin/pricing` | Admin page |
| M24 | অ্যানালিটিক্স ও ডিসিশন ইন্টেলিজেন্স | `/admin/analytics`, `/admin/analytics/funnel`, `/admin/analytics/ai-insights`, `/admin/visitors` | Admin pages (4) |
| M25 | এক্সপেরিমেন্টেশন ও অপটিমাইজেশন | `/admin/analytics/experiments` | Admin page |
| M26 | রিভিউ, রেপিউটেশন ও কমিউনিটি | `/reviews`, `/merchant/reviews`, review-section.svelte | Pages + Component |
| M27 | কর্পোরেট ও B2B কমার্স | `/corporate`, `/admin/b2b` | Pages (2) |
| M28 | রেফারেল, অ্যাফিলিয়েট ও ক্রিয়েটর গ্রোথ | `/referral` | Page |
| M29 | সাসটেইনেবিলিটি ও সার্কুলার কমার্স | `/sustainability`, `/admin/sustainability` | Pages (2) |
| M30 | অ্যাক্সেসিবিলিটি ও ইনক্লুসিভ কমার্স | Cross-cutting: ARIA, keyboard nav, large tap targets | Infra (a11y) |
| M31 | গ্লোবাল রেগুলেটরি ও কমপ্লায়েন্স | `/admin/compliance`, `/admin/finance/invoices` | Admin pages (2) |
| M32 | সিকিউরিটি ও প্রাইভেসি | `/account` (privacy), `/admin/security/*` | Pages + Infra |
| M33 | ফাইন্যান্স ও অ্যাকাউন্টিং | `/admin/finance/*`, `/merchant/finance` | Pages (4) |
| M34 | ডেভেলপার ও পার্টনার ইকোসিস্টেম | `/admin/developers` | Admin page |
| M35 | মিনি-অ্যাপ ও পার্টনার সুপার-অ্যাপ | `/admin/mini-apps` | Admin page |
| M36 | প্ল্যাটফর্ম রিলায়েবিলিটি | Service Worker, offline mode, error boundaries | Infra |
| M37 | প্ল্যাটফর্ম-ওয়াইড AI ব্রেইন | `/ai/*`, `/merchant/ai-copilot`, `/admin/bot-activity`, `/admin/analytics/ai-insights` | Pages + Component |
| M38 | AI গভর্নেন্স ও এজেন্ট গভর্নেন্স | `/admin/ai-governance` | Admin page |
| M39 | অ্যাডভান্সড ও ফিউচারিস্টিক | voice-input.svelte, offline-first (Service Worker) | Components + Infra |
| M40 | B2B লজিস্টিক্স ও ফ্লীট সলিউশনস | `/admin/courier-hub`, `/admin/b2b`, `/parcel` | Pages (3) |
| M41 | P2P মানি ট্রান্সফার ও সোশ্যাল পেমেন্টস | `/wallet/transfer`, p2p-transfer.svelte | Page + Component |
| M42 | EV ফ্লীট ও গ্রীন উদ্যোগ | `/admin/fleet/ev`, `/admin/sustainability` | Admin pages (2) |
| M43 | লয়্যালটি ও সাবস্ক্রিপশন গ্যামিফিকেশন | `/prime`, `/rewards` | Pages (2) |
| M44 | পাবলিক ট্রান্সপোর্ট ও জার্নি প্ল্যানার | `/services/transport` | Page |
| M45 | কাঁচাবাজার ডিজিটাইজেশন | `/grocery` | Page |
| M46 | দান ও সামাজিক কার্যক্রম | `/services/charity`, charity-widget.svelte | Page + Component |
| M47 | ইন-অ্যাপ মিনি গেমস ও রিওয়ার্ডস | `/rewards/games` | Page |
| M48 | ট্রাভেল ও হোটেল বুকিং | `/services/travel` | Page |
| M49 | গৃহস্থালি ও লাইফস্টাইল সেবা | `/services/home`, `/services/beauty`, `/services/laundry` | Pages (3) |
| M50 | টেলিহেলথ ও অনলাইন ডাক্তার | `/services/telehealth` | Page |
| M51 | সিনেমা ও ইভেন্ট টিকিটিং | `/services/events`, seat-picker.svelte | Page + Component |

### সারসংক্ষেপ

| ক্যাটাগরি | সংখ্যা |
|----------|--------|
| মোট পেজ/রুট | ~120+ |
| কাস্টমার পেজ | ~40 |
| মার্চেন্ট পেজ | ~12 |
| রাইডার পেজ | ~8 |
| অ্যাডমিন পেজ | ~60+ |
| গ্লোবাল স্টোর | 8 |
| সার্ভিস মডিউল | 15 |
| ফিচার কম্পোনেন্ট | ~80+ |
| শেয়ার্ড কম্পোনেন্ট | ~15 |
| UI প্রিমিটিভ (shadcn) | 400+ (installed) |

---

## ৪-ফেজ ফ্রন্টেন্ড রোলআউট প্ল্যান

### ফেজ ১ — কোর কাস্টমার এক্সপেরিয়েন্স (সপ্তাহ ১-৪)
- Auth (login, register, OTP) — M02
- Homepage, restaurant browse, menu, cart, checkout — M01, M02, M08
- Order tracking (WebSocket) — M02, M05
- Profile, addresses, wallet basic — M02, M09
- Turbo Mart basic — M07
- i18n (bn/en) — M01

### ফেজ ২ — মার্চেন্ট ও রাইডার পোর্টাল (সপ্তাহ ৫-৮)
- Merchant dashboard, menu CRUD, orders, KDS — M03
- Rider dashboard, earnings, navigation — M04
- Promotions, coupons — M10
- Notifications — M12
- Reviews — M26
- Parcel basic — M04

### ফেজ ৩ — অ্যাডমিন ও অ্যানালিটিক্স (সপ্তাহ ৯-১২)
- Admin dashboard, orders, customers, stores — M20
- Fleet live map, zone management — M01, M22
- Analytics, KPI — M24
- Finance, settlements — M33
- Security, fraud — M19, M32
- Loyalty, rewards — M11, M43

### ফেজ ৪ — সুপার-অ্যাপ ও AI (সপ্তাহ ১৩-১৬)
- AI chatbot, shopping assistant — M14, M18, M37
- Home services, telehealth, travel, events — M48-M51
- P2P transfer, corporate — M27, M41
- Gamification, mini games — M43, M47
- Sustainability, charity — M29, M46
- AR/VR, voice commerce (future) — M39

---

> **KAZI SuperApp Frontend Plan — ৫১ Module, ১২০+ Pages, ৪ Portals**
> SvelteKit 3 + Svelte 5 + Tailwind CSS 4 + shadcn-svelte
