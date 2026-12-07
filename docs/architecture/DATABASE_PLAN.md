# KAZI SuperApp — Complete Database Plan

**PostgreSQL 16 + PostGIS + Redis 7**
**Based on: FEATURE_BLUEPRINT.md (51 Modules, 200+ Features)**

> সেকেন্ডে লাখ লাখ রিকোয়েস্ট হ্যান্ডেল করার জন্য ডিজাইন করা হয়েছে।

---

## Architecture Overview

```
PostgreSQL 16 + PostGIS    →  Primary persistent store (ACID, relational, geo-queries)
Redis 7                    →  Cache, sessions, OTP, rate-limit counters, real-time locations, pub/sub
```

### Scaling Strategy

| Strategy | Usage |
|----------|-------|
| **Table Partitioning** | orders, payments, audit_logs, notifications — RANGE by created_at (monthly) |
| **Read Replicas** | Analytics queries, dashboard reads, search |
| **Connection Pooling** | PgBouncer (transaction mode) |
| **Redis Caching** | Hot data: sessions, user profiles, merchant menus, product catalogs |
| **Indexing** | B-tree (primary), GiST (geo), GIN (full-text/JSONB), BRIN (time-series) |
| **Soft Deletes** | All major tables use `deleted_at` — no hard deletes |

### Naming Conventions

- Tables: `snake_case`, plural (`users`, `orders`, `merchants`)
- Primary key: `id` (UUID v7 — time-sortable)
- Foreign key: `{table_singular}_id` (`user_id`, `order_id`)
- Timestamps: `created_at`, `updated_at`, `deleted_at`
- Enums: stored as VARCHAR with CHECK constraints (not PG enum — easier migration)
- Money: `BIGINT` in smallest currency unit (paisa/cent), NOT DECIMAL

---

## Schema by Domain

---

## 1. IDENTITY & USERS (Module 1, 2)

### `users`
```sql
id              UUID PRIMARY KEY DEFAULT gen_random_uuid()
phone           VARCHAR(20) UNIQUE NOT NULL
email           VARCHAR(255) UNIQUE
password_hash   VARCHAR(255)
full_name       VARCHAR(100) NOT NULL
avatar_url      VARCHAR(500)
locale          VARCHAR(10) DEFAULT 'bn'
currency        VARCHAR(3) DEFAULT 'BDT'
timezone        VARCHAR(50) DEFAULT 'Asia/Dhaka'
role            VARCHAR(20) NOT NULL CHECK (role IN ('customer','merchant','driver','admin','super_admin'))
status          VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active','suspended','banned','deleted'))
email_verified  BOOLEAN DEFAULT false
phone_verified  BOOLEAN DEFAULT true
last_login_at   TIMESTAMPTZ
created_at      TIMESTAMPTZ DEFAULT now()
updated_at      TIMESTAMPTZ DEFAULT now()
deleted_at      TIMESTAMPTZ
```
**Index:** `phone`, `email`, `role`, `status`, `created_at (BRIN)`

### `user_profiles`
```sql
id              UUID PRIMARY KEY
user_id         UUID NOT NULL REFERENCES users(id)
profile_type    VARCHAR(20) CHECK (profile_type IN ('personal','business','household','family','corporate'))
date_of_birth   DATE
gender          VARCHAR(10)
dietary_prefs   VARCHAR[] -- {'halal','vegan','kosher','vegetarian'}
language_pref   VARCHAR(10) DEFAULT 'bn'
notification_prefs JSONB DEFAULT '{}'
privacy_settings   JSONB DEFAULT '{}'
created_at      TIMESTAMPTZ DEFAULT now()
updated_at      TIMESTAMPTZ DEFAULT now()
```

### `user_addresses`
```sql
id              UUID PRIMARY KEY
user_id         UUID NOT NULL REFERENCES users(id)
label           VARCHAR(50) -- 'Home', 'Office', 'Mom's House'
full_address    TEXT NOT NULL
street          VARCHAR(255)
area            VARCHAR(100)
city            VARCHAR(100)
state           VARCHAR(100)
country         VARCHAR(3) DEFAULT 'BD'
postal_code     VARCHAR(20)
floor_unit      VARCHAR(50)
building_name   VARCHAR(100)
landmark        VARCHAR(255)
safe_place_note TEXT
location        GEOGRAPHY(Point, 4326) NOT NULL
what3words      VARCHAR(100)
is_default      BOOLEAN DEFAULT false
created_at      TIMESTAMPTZ DEFAULT now()
updated_at      TIMESTAMPTZ DEFAULT now()
deleted_at      TIMESTAMPTZ
```
**Index:** `user_id`, `location (GiST)`, `city`

### `user_sessions`
```sql
id              UUID PRIMARY KEY
user_id         UUID NOT NULL REFERENCES users(id)
token_hash      VARCHAR(255) NOT NULL
device_info     JSONB
ip_address      INET
refresh_token_hash VARCHAR(255)
expires_at      TIMESTAMPTZ NOT NULL
created_at      TIMESTAMPTZ DEFAULT now()
```
**Note:** Active sessions also cached in Redis (`session:{token}`)

### `family_accounts`
```sql
id              UUID PRIMARY KEY
owner_id        UUID NOT NULL REFERENCES users(id)
name            VARCHAR(100)
monthly_budget  BIGINT -- in smallest currency unit
created_at      TIMESTAMPTZ DEFAULT now()
```

### `family_members`
```sql
id              UUID PRIMARY KEY
family_id       UUID NOT NULL REFERENCES family_accounts(id)
user_id         UUID NOT NULL REFERENCES users(id)
role            VARCHAR(20) CHECK (role IN ('owner','adult','teen','child'))
spending_limit  BIGINT
is_approved     BOOLEAN DEFAULT false
created_at      TIMESTAMPTZ DEFAULT now()
```

### `user_passkeys`
```sql
id              UUID PRIMARY KEY
user_id         UUID NOT NULL REFERENCES users(id)
credential_id   BYTEA NOT NULL UNIQUE
public_key      BYTEA NOT NULL
sign_count      INTEGER DEFAULT 0
device_name     VARCHAR(100)
created_at      TIMESTAMPTZ DEFAULT now()
last_used_at    TIMESTAMPTZ
```

---

## 2. GEO & SERVICE ZONES (Module 1)

### `countries`
```sql
id              UUID PRIMARY KEY
code            VARCHAR(3) UNIQUE NOT NULL -- ISO 3166
name            VARCHAR(100) NOT NULL
currency        VARCHAR(3) NOT NULL
default_locale  VARCHAR(10)
timezone        VARCHAR(50)
is_active       BOOLEAN DEFAULT false
config          JSONB -- tax rules, legal entity info, regulations
created_at      TIMESTAMPTZ DEFAULT now()
```

### `cities`
```sql
id              UUID PRIMARY KEY
country_id      UUID NOT NULL REFERENCES countries(id)
name            VARCHAR(100) NOT NULL
slug            VARCHAR(100) UNIQUE NOT NULL
boundary        GEOGRAPHY(Polygon, 4326)
timezone        VARCHAR(50)
is_active       BOOLEAN DEFAULT false
launch_date     DATE
config          JSONB -- commission rates, delivery fees, surge rules
created_at      TIMESTAMPTZ DEFAULT now()
```
**Index:** `country_id`, `boundary (GiST)`, `is_active`

### `zones`
```sql
id              UUID PRIMARY KEY
city_id         UUID NOT NULL REFERENCES cities(id)
name            VARCHAR(100) NOT NULL
type            VARCHAR(20) CHECK (type IN ('district','area','micro_zone','delivery_hex'))
boundary        GEOGRAPHY(Polygon, 4326) NOT NULL
parent_zone_id  UUID REFERENCES zones(id)
is_active       BOOLEAN DEFAULT true
config          JSONB
created_at      TIMESTAMPTZ DEFAULT now()
updated_at      TIMESTAMPTZ DEFAULT now()
```
**Index:** `city_id`, `boundary (GiST)`, `type`, `parent_zone_id`

### `service_areas`
```sql
id              UUID PRIMARY KEY
zone_id         UUID NOT NULL REFERENCES zones(id)
service_type    VARCHAR(30) CHECK (service_type IN ('food','grocery','pharmacy','fashion','electronics','ride','parcel','home_service'))
is_active       BOOLEAN DEFAULT true
max_delivery_radius_km NUMERIC(5,2)
min_order_amount BIGINT
delivery_fee_config JSONB
created_at      TIMESTAMPTZ DEFAULT now()
```

---

## 3. MERCHANTS & CATALOG (Module 3)

### `merchants`
```sql
id              UUID PRIMARY KEY
user_id         UUID NOT NULL REFERENCES users(id)
business_name   VARCHAR(200) NOT NULL
slug            VARCHAR(200) UNIQUE NOT NULL
business_type   VARCHAR(30) CHECK (business_type IN ('restaurant','grocery','pharmacy','fashion','electronics','retail','cloud_kitchen','dark_store'))
description     TEXT
logo_url        VARCHAR(500)
cover_image_url VARCHAR(500)
phone           VARCHAR(20)
email           VARCHAR(255)
location        GEOGRAPHY(Point, 4326) NOT NULL
full_address    TEXT
city_id         UUID REFERENCES cities(id)
zone_id         UUID REFERENCES zones(id)
tax_id          VARCHAR(100)
bank_account    JSONB -- encrypted
commission_rate NUMERIC(5,2) DEFAULT 20.00
is_verified     BOOLEAN DEFAULT false
is_featured     BOOLEAN DEFAULT false
status          VARCHAR(20) DEFAULT 'pending' CHECK (status IN ('pending','active','suspended','closed'))
rating_avg      NUMERIC(3,2) DEFAULT 0
rating_count    INTEGER DEFAULT 0
prep_time_avg   INTEGER -- minutes
operating_hours JSONB -- [{"day":0,"open":"09:00","close":"22:00"}]
config          JSONB -- delivery radius, min order, etc
created_at      TIMESTAMPTZ DEFAULT now()
updated_at      TIMESTAMPTZ DEFAULT now()
deleted_at      TIMESTAMPTZ
```
**Index:** `user_id`, `location (GiST)`, `city_id`, `zone_id`, `business_type`, `status`, `rating_avg`, `slug`

### `merchant_categories`
```sql
id              UUID PRIMARY KEY
name            VARCHAR(100) NOT NULL
name_bn         VARCHAR(100)
slug            VARCHAR(100) UNIQUE NOT NULL
parent_id       UUID REFERENCES merchant_categories(id)
icon_url        VARCHAR(500)
sort_order      INTEGER DEFAULT 0
is_active       BOOLEAN DEFAULT true
```

### `merchant_category_map`
```sql
merchant_id     UUID NOT NULL REFERENCES merchants(id)
category_id     UUID NOT NULL REFERENCES merchant_categories(id)
PRIMARY KEY (merchant_id, category_id)
```

### `products`
```sql
id              UUID PRIMARY KEY
merchant_id     UUID NOT NULL REFERENCES merchants(id)
category_id     UUID REFERENCES product_categories(id)
name            VARCHAR(200) NOT NULL
name_bn         VARCHAR(200)
description     TEXT
description_bn  TEXT
sku             VARCHAR(100)
price           BIGINT NOT NULL -- smallest currency unit
compare_at_price BIGINT -- for showing discounts
cost_price      BIGINT
currency        VARCHAR(3) DEFAULT 'BDT'
image_urls      VARCHAR(500)[]
unit            VARCHAR(20) -- 'piece','kg','liter','pack'
unit_value      NUMERIC(10,3) -- 0.5 for 500g
stock_quantity  INTEGER
track_stock     BOOLEAN DEFAULT false
is_available    BOOLEAN DEFAULT true
is_featured     BOOLEAN DEFAULT false
dietary_tags    VARCHAR[] -- {'halal','vegan','gluten_free','organic'}
nutritional_info JSONB -- {calories, protein, carbs, fat}
allergens       VARCHAR[]
prep_time_min   INTEGER
sort_order      INTEGER DEFAULT 0
status          VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active','draft','archived'))
created_at      TIMESTAMPTZ DEFAULT now()
updated_at      TIMESTAMPTZ DEFAULT now()
deleted_at      TIMESTAMPTZ
```
**Index:** `merchant_id`, `category_id`, `status`, `is_available`, `price`, `dietary_tags (GIN)`, `name (GIN trgm)`

### `product_categories`
```sql
id              UUID PRIMARY KEY
merchant_id     UUID NOT NULL REFERENCES merchants(id)
name            VARCHAR(100) NOT NULL
name_bn         VARCHAR(100)
sort_order      INTEGER DEFAULT 0
is_active       BOOLEAN DEFAULT true
schedule        JSONB -- time-based availability
```

### `product_variants`
```sql
id              UUID PRIMARY KEY
product_id      UUID NOT NULL REFERENCES products(id)
name            VARCHAR(100) NOT NULL -- 'Size', 'Color'
name_bn         VARCHAR(100)
is_required     BOOLEAN DEFAULT false
min_select      INTEGER DEFAULT 0
max_select      INTEGER DEFAULT 1
sort_order      INTEGER DEFAULT 0
```

### `product_variant_options`
```sql
id              UUID PRIMARY KEY
variant_id      UUID NOT NULL REFERENCES product_variants(id)
name            VARCHAR(100) NOT NULL -- 'Large', 'Red'
name_bn         VARCHAR(100)
price_modifier  BIGINT DEFAULT 0 -- + or - from base price
is_default      BOOLEAN DEFAULT false
is_available    BOOLEAN DEFAULT true
sort_order      INTEGER DEFAULT 0
```

### `product_addons`
```sql
id              UUID PRIMARY KEY
product_id      UUID NOT NULL REFERENCES products(id)
name            VARCHAR(100) NOT NULL
name_bn         VARCHAR(100)
price           BIGINT NOT NULL
is_available    BOOLEAN DEFAULT true
sort_order      INTEGER DEFAULT 0
```

---

## 4. ORDERS (Module 2, 3, 7)

### `orders`
```sql
id              UUID PRIMARY KEY
order_number    VARCHAR(20) UNIQUE NOT NULL -- human-readable: KZ-240101-XXXX
user_id         UUID NOT NULL REFERENCES users(id)
merchant_id     UUID NOT NULL REFERENCES merchants(id)
driver_id       UUID REFERENCES drivers(id)
address_id      UUID REFERENCES user_addresses(id)

status          VARCHAR(30) NOT NULL DEFAULT 'pending'
                CHECK (status IN ('pending','confirmed','preparing','ready','picked_up','on_the_way','delivered','cancelled','refunded'))
order_type      VARCHAR(20) DEFAULT 'delivery'
                CHECK (order_type IN ('delivery','pickup','dine_in','scheduled'))
payment_status  VARCHAR(20) DEFAULT 'pending'
                CHECK (payment_status IN ('pending','paid','failed','refunded','partially_refunded'))
payment_method  VARCHAR(20)
                CHECK (payment_method IN ('card','wallet','bkash','nagad','cod','bnpl'))

delivery_location   GEOGRAPHY(Point, 4326)
delivery_address    TEXT
delivery_note       TEXT
delivery_photo_url  VARCHAR(500)

subtotal        BIGINT NOT NULL
delivery_fee    BIGINT DEFAULT 0
service_fee     BIGINT DEFAULT 0
tax_amount      BIGINT DEFAULT 0
discount_amount BIGINT DEFAULT 0
tip_amount      BIGINT DEFAULT 0
total_amount    BIGINT NOT NULL

coupon_id       UUID REFERENCES coupons(id)
promo_code      VARCHAR(50)

estimated_prep_time  INTEGER -- minutes
estimated_delivery_time INTEGER -- minutes
actual_delivery_time INTEGER -- minutes

scheduled_at    TIMESTAMPTZ -- for scheduled orders
confirmed_at    TIMESTAMPTZ
preparing_at    TIMESTAMPTZ
ready_at        TIMESTAMPTZ
picked_up_at    TIMESTAMPTZ
delivered_at    TIMESTAMPTZ
cancelled_at    TIMESTAMPTZ
cancel_reason   TEXT
cancelled_by    VARCHAR(20) -- 'customer','merchant','driver','system'

rating_customer NUMERIC(2,1)
rating_driver   NUMERIC(2,1)
rating_merchant NUMERIC(2,1)

metadata        JSONB -- extra fields per vertical

created_at      TIMESTAMPTZ DEFAULT now()
updated_at      TIMESTAMPTZ DEFAULT now()
```
**Partition:** RANGE by `created_at` (monthly)
**Index:** `user_id`, `merchant_id`, `driver_id`, `status`, `order_number`, `created_at (BRIN)`, `delivery_location (GiST)`

### `order_items`
```sql
id              UUID PRIMARY KEY
order_id        UUID NOT NULL REFERENCES orders(id)
product_id      UUID NOT NULL REFERENCES products(id)
product_name    VARCHAR(200) NOT NULL -- snapshot
quantity        INTEGER NOT NULL DEFAULT 1
unit_price      BIGINT NOT NULL -- snapshot at order time
total_price     BIGINT NOT NULL
special_instructions TEXT
selected_variants   JSONB -- [{variant_id, option_id, name, price}]
selected_addons     JSONB -- [{addon_id, name, price}]
status          VARCHAR(20) DEFAULT 'pending'
                CHECK (status IN ('pending','preparing','ready','unavailable','substituted'))
substitution_note TEXT
created_at      TIMESTAMPTZ DEFAULT now()
```
**Index:** `order_id`, `product_id`

### `order_status_history`
```sql
id              UUID PRIMARY KEY
order_id        UUID NOT NULL REFERENCES orders(id)
status          VARCHAR(30) NOT NULL
changed_by      UUID -- user who changed
changed_by_role VARCHAR(20)
note            TEXT
created_at      TIMESTAMPTZ DEFAULT now()
```
**Index:** `order_id`, `created_at`

### `order_tracking`
```sql
id              UUID PRIMARY KEY
order_id        UUID NOT NULL REFERENCES orders(id)
driver_id       UUID REFERENCES drivers(id)
location        GEOGRAPHY(Point, 4326) NOT NULL
speed_kmh       NUMERIC(5,1)
heading         NUMERIC(5,1)
recorded_at     TIMESTAMPTZ DEFAULT now()
```
**Note:** Real-time locations stored in Redis (`driver:loc:{driver_id}`). This table is for historical tracking.
**Partition:** RANGE by `recorded_at` (daily) — high volume
**Index:** `order_id`, `driver_id`, `recorded_at (BRIN)`

---

## 5. DRIVERS / COURIERS (Module 4)

### `drivers`
```sql
id              UUID PRIMARY KEY
user_id         UUID UNIQUE NOT NULL REFERENCES users(id)
vehicle_type    VARCHAR(20) CHECK (vehicle_type IN ('bicycle','motorcycle','car','van','truck','ev_bike','ev_car'))
vehicle_number  VARCHAR(50)
license_number  VARCHAR(100)
license_expiry  DATE
nid_number      VARCHAR(50) -- National ID
nid_verified    BOOLEAN DEFAULT false
documents       JSONB -- [{type, url, status, verified_at}]
city_id         UUID REFERENCES cities(id)
zone_id         UUID REFERENCES zones(id)
status          VARCHAR(20) DEFAULT 'offline'
                CHECK (status IN ('online','offline','busy','suspended'))
is_verified     BOOLEAN DEFAULT false
rating_avg      NUMERIC(3,2) DEFAULT 0
rating_count    INTEGER DEFAULT 0
total_deliveries INTEGER DEFAULT 0
total_earnings  BIGINT DEFAULT 0
current_location GEOGRAPHY(Point, 4326)
last_location_update TIMESTAMPTZ
sos_contact_name VARCHAR(100)
sos_contact_phone VARCHAR(20)
bank_account    JSONB -- encrypted
created_at      TIMESTAMPTZ DEFAULT now()
updated_at      TIMESTAMPTZ DEFAULT now()
deleted_at      TIMESTAMPTZ
```
**Index:** `user_id`, `city_id`, `status`, `current_location (GiST)`, `vehicle_type`
**Redis:** `driver:loc:{id}` (live location), `driver:status:{id}` (availability)

### `driver_earnings`
```sql
id              UUID PRIMARY KEY
driver_id       UUID NOT NULL REFERENCES drivers(id)
order_id        UUID REFERENCES orders(id)
type            VARCHAR(20) CHECK (type IN ('delivery','tip','surge_bonus','peak_bonus','referral','incentive','adjustment'))
amount          BIGINT NOT NULL
currency        VARCHAR(3) DEFAULT 'BDT'
description     TEXT
period_date     DATE NOT NULL
created_at      TIMESTAMPTZ DEFAULT now()
```
**Partition:** RANGE by `period_date` (monthly)
**Index:** `driver_id`, `period_date`, `type`

### `driver_payouts`
```sql
id              UUID PRIMARY KEY
driver_id       UUID NOT NULL REFERENCES drivers(id)
amount          BIGINT NOT NULL
method          VARCHAR(20) CHECK (method IN ('bank','bkash','nagad','wallet'))
status          VARCHAR(20) CHECK (status IN ('pending','processing','completed','failed'))
reference_id    VARCHAR(100) -- payment gateway ref
period_start    DATE
period_end      DATE
processed_at    TIMESTAMPTZ
created_at      TIMESTAMPTZ DEFAULT now()
```

### `driver_shifts`
```sql
id              UUID PRIMARY KEY
driver_id       UUID NOT NULL REFERENCES drivers(id)
zone_id         UUID REFERENCES zones(id)
started_at      TIMESTAMPTZ NOT NULL
ended_at        TIMESTAMPTZ
total_online_mins INTEGER
total_deliveries  INTEGER DEFAULT 0
total_earned    BIGINT DEFAULT 0
```

---

## 6. PAYMENTS & WALLET (Module 8, 9)

### `payments`
```sql
id              UUID PRIMARY KEY
order_id        UUID REFERENCES orders(id)
user_id         UUID NOT NULL REFERENCES users(id)
amount          BIGINT NOT NULL
currency        VARCHAR(3) DEFAULT 'BDT'
method          VARCHAR(20) NOT NULL
                CHECK (method IN ('card','wallet','bkash','nagad','cod','bnpl','bank_transfer'))
gateway         VARCHAR(30) -- 'stripe','sslcommerz','bkash_pg'
gateway_txn_id  VARCHAR(200)
gateway_response JSONB
status          VARCHAR(20) DEFAULT 'pending'
                CHECK (status IN ('pending','processing','completed','failed','refunded','partially_refunded'))
paid_at         TIMESTAMPTZ
failed_at       TIMESTAMPTZ
failure_reason  TEXT
metadata        JSONB
created_at      TIMESTAMPTZ DEFAULT now()
updated_at      TIMESTAMPTZ DEFAULT now()
```
**Partition:** RANGE by `created_at` (monthly)
**Index:** `order_id`, `user_id`, `status`, `gateway_txn_id`, `created_at (BRIN)`

### `refunds`
```sql
id              UUID PRIMARY KEY
payment_id      UUID NOT NULL REFERENCES payments(id)
order_id        UUID REFERENCES orders(id)
user_id         UUID NOT NULL REFERENCES users(id)
amount          BIGINT NOT NULL
reason          TEXT
status          VARCHAR(20) DEFAULT 'pending'
                CHECK (status IN ('pending','approved','processing','completed','rejected'))
approved_by     UUID REFERENCES users(id)
gateway_refund_id VARCHAR(200)
refund_to       VARCHAR(20) CHECK (refund_to IN ('original','wallet'))
processed_at    TIMESTAMPTZ
created_at      TIMESTAMPTZ DEFAULT now()
```

### `wallets`
```sql
id              UUID PRIMARY KEY
user_id         UUID UNIQUE NOT NULL REFERENCES users(id)
balance         BIGINT DEFAULT 0 NOT NULL CHECK (balance >= 0)
currency        VARCHAR(3) DEFAULT 'BDT'
is_active       BOOLEAN DEFAULT true
pin_hash        VARCHAR(255)
daily_limit     BIGINT DEFAULT 50000000 -- 500,000 BDT in paisa
monthly_limit   BIGINT
created_at      TIMESTAMPTZ DEFAULT now()
updated_at      TIMESTAMPTZ DEFAULT now()
```
**Index:** `user_id`

### `wallet_transactions`
```sql
id              UUID PRIMARY KEY
wallet_id       UUID NOT NULL REFERENCES wallets(id)
type            VARCHAR(20) NOT NULL
                CHECK (type IN ('credit','debit','refund','cashback','bonus','p2p_in','p2p_out','payout','topup'))
amount          BIGINT NOT NULL
balance_after   BIGINT NOT NULL
reference_type  VARCHAR(30) -- 'order','refund','promo','p2p','payout'
reference_id    UUID
description     TEXT
created_at      TIMESTAMPTZ DEFAULT now()
```
**Partition:** RANGE by `created_at` (monthly)
**Index:** `wallet_id`, `type`, `reference_id`, `created_at (BRIN)`

---

## 7. PROMOTIONS & COUPONS (Module 10)

### `coupons`
```sql
id              UUID PRIMARY KEY
code            VARCHAR(50) UNIQUE NOT NULL
title           VARCHAR(200) NOT NULL
title_bn        VARCHAR(200)
description     TEXT
type            VARCHAR(20) CHECK (type IN ('percentage','fixed','free_delivery','bogo','cashback'))
value           BIGINT NOT NULL -- percentage * 100 or fixed amount
max_discount    BIGINT -- cap for percentage
min_order_amount BIGINT
max_uses_total  INTEGER
max_uses_per_user INTEGER DEFAULT 1
used_count      INTEGER DEFAULT 0
applicable_to   VARCHAR(20) CHECK (applicable_to IN ('all','food','grocery','pharmacy','specific_merchants'))
merchant_ids    UUID[]
city_ids        UUID[]
zone_ids        UUID[]
user_segment    VARCHAR(30) -- 'new','returning','premium','all'
starts_at       TIMESTAMPTZ NOT NULL
expires_at      TIMESTAMPTZ NOT NULL
is_active       BOOLEAN DEFAULT true
created_by      UUID REFERENCES users(id)
created_at      TIMESTAMPTZ DEFAULT now()
updated_at      TIMESTAMPTZ DEFAULT now()
```
**Index:** `code`, `is_active`, `starts_at`, `expires_at`, `applicable_to`

### `coupon_usages`
```sql
id              UUID PRIMARY KEY
coupon_id       UUID NOT NULL REFERENCES coupons(id)
user_id         UUID NOT NULL REFERENCES users(id)
order_id        UUID NOT NULL REFERENCES orders(id)
discount_amount BIGINT NOT NULL
created_at      TIMESTAMPTZ DEFAULT now()
```
**Index:** `coupon_id`, `user_id`, `(coupon_id, user_id)` for usage limit checks

### `flash_sales`
```sql
id              UUID PRIMARY KEY
title           VARCHAR(200) NOT NULL
title_bn        VARCHAR(200)
merchant_id     UUID REFERENCES merchants(id)
product_ids     UUID[]
discount_type   VARCHAR(20) CHECK (discount_type IN ('percentage','fixed'))
discount_value  BIGINT
starts_at       TIMESTAMPTZ NOT NULL
ends_at         TIMESTAMPTZ NOT NULL
max_orders      INTEGER
used_count      INTEGER DEFAULT 0
is_active       BOOLEAN DEFAULT true
created_at      TIMESTAMPTZ DEFAULT now()
```

---

## 8. LOYALTY & REWARDS (Module 11, 43)

### `loyalty_tiers`
```sql
id              UUID PRIMARY KEY
name            VARCHAR(50) NOT NULL -- 'Bronze','Silver','Gold','Platinum','Diamond'
name_bn         VARCHAR(50)
min_points      INTEGER NOT NULL
multiplier      NUMERIC(3,1) DEFAULT 1.0 -- point earning multiplier
benefits        JSONB -- {free_delivery, priority_support, exclusive_offers}
icon_url        VARCHAR(500)
sort_order      INTEGER
```

### `loyalty_accounts`
```sql
id              UUID PRIMARY KEY
user_id         UUID UNIQUE NOT NULL REFERENCES users(id)
tier_id         UUID REFERENCES loyalty_tiers(id)
total_points    INTEGER DEFAULT 0
available_points INTEGER DEFAULT 0
lifetime_points INTEGER DEFAULT 0
tier_expires_at TIMESTAMPTZ
created_at      TIMESTAMPTZ DEFAULT now()
updated_at      TIMESTAMPTZ DEFAULT now()
```

### `loyalty_transactions`
```sql
id              UUID PRIMARY KEY
account_id      UUID NOT NULL REFERENCES loyalty_accounts(id)
type            VARCHAR(20) CHECK (type IN ('earn','redeem','expire','bonus','referral','game'))
points          INTEGER NOT NULL
balance_after   INTEGER NOT NULL
reference_type  VARCHAR(30)
reference_id    UUID
description     TEXT
created_at      TIMESTAMPTZ DEFAULT now()
```
**Partition:** RANGE by `created_at` (monthly)

### `gamification_challenges`
```sql
id              UUID PRIMARY KEY
title           VARCHAR(200)
title_bn        VARCHAR(200)
description     TEXT
type            VARCHAR(20) CHECK (type IN ('daily','weekly','monthly','milestone','streak'))
target_action   VARCHAR(30) -- 'order_count','spend_amount','review','referral'
target_value    INTEGER
reward_points   INTEGER
reward_type     VARCHAR(20) -- 'points','coupon','badge','cashback'
starts_at       TIMESTAMPTZ
ends_at         TIMESTAMPTZ
is_active       BOOLEAN DEFAULT true
created_at      TIMESTAMPTZ DEFAULT now()
```

### `user_challenge_progress`
```sql
id              UUID PRIMARY KEY
user_id         UUID NOT NULL REFERENCES users(id)
challenge_id    UUID NOT NULL REFERENCES gamification_challenges(id)
current_value   INTEGER DEFAULT 0
is_completed    BOOLEAN DEFAULT false
completed_at    TIMESTAMPTZ
reward_claimed  BOOLEAN DEFAULT false
created_at      TIMESTAMPTZ DEFAULT now()
updated_at      TIMESTAMPTZ DEFAULT now()
```

---

## 9. NOTIFICATIONS (Module 12)

### `notifications`
```sql
id              UUID PRIMARY KEY
user_id         UUID NOT NULL REFERENCES users(id)
type            VARCHAR(30) NOT NULL -- 'order_update','promo','system','chat','payment'
title           VARCHAR(200) NOT NULL
body            TEXT NOT NULL
data            JSONB -- {order_id, action_url, image_url}
channel         VARCHAR(20) CHECK (channel IN ('push','sms','email','whatsapp','in_app'))
is_read         BOOLEAN DEFAULT false
read_at         TIMESTAMPTZ
sent_at         TIMESTAMPTZ
created_at      TIMESTAMPTZ DEFAULT now()
```
**Partition:** RANGE by `created_at` (monthly)
**Index:** `user_id`, `is_read`, `type`, `created_at (BRIN)`

### `notification_templates`
```sql
id              UUID PRIMARY KEY
slug            VARCHAR(100) UNIQUE NOT NULL
title_template  TEXT NOT NULL
body_template   TEXT NOT NULL
channels        VARCHAR(20)[] -- {'push','sms','email'}
is_active       BOOLEAN DEFAULT true
created_at      TIMESTAMPTZ DEFAULT now()
```

### `notification_preferences`
```sql
id              UUID PRIMARY KEY
user_id         UUID UNIQUE NOT NULL REFERENCES users(id)
push_enabled    BOOLEAN DEFAULT true
sms_enabled     BOOLEAN DEFAULT true
email_enabled   BOOLEAN DEFAULT true
whatsapp_enabled BOOLEAN DEFAULT false
quiet_hours     JSONB -- {"start":"23:00","end":"07:00"}
disabled_types  VARCHAR[] -- types user opted out of
updated_at      TIMESTAMPTZ DEFAULT now()
```

### `push_tokens`
```sql
id              UUID PRIMARY KEY
user_id         UUID NOT NULL REFERENCES users(id)
token           TEXT NOT NULL
platform        VARCHAR(10) CHECK (platform IN ('ios','android','web'))
is_active       BOOLEAN DEFAULT true
created_at      TIMESTAMPTZ DEFAULT now()
updated_at      TIMESTAMPTZ DEFAULT now()
```

---

## 10. REVIEWS & RATINGS (Module 26)

### `reviews`
```sql
id              UUID PRIMARY KEY
user_id         UUID NOT NULL REFERENCES users(id)
order_id        UUID NOT NULL REFERENCES orders(id)
merchant_id     UUID REFERENCES merchants(id)
driver_id       UUID REFERENCES drivers(id)
target_type     VARCHAR(20) CHECK (target_type IN ('merchant','driver','product'))
target_id       UUID NOT NULL
rating          NUMERIC(2,1) NOT NULL CHECK (rating >= 1 AND rating <= 5)
comment         TEXT
image_urls      VARCHAR(500)[]
sentiment       VARCHAR(10) -- 'positive','negative','neutral' (AI-generated)
is_verified     BOOLEAN DEFAULT true
is_flagged      BOOLEAN DEFAULT false
reply           TEXT
replied_at      TIMESTAMPTZ
created_at      TIMESTAMPTZ DEFAULT now()
updated_at      TIMESTAMPTZ DEFAULT now()
deleted_at      TIMESTAMPTZ
```
**Index:** `merchant_id`, `driver_id`, `target_type + target_id`, `rating`, `created_at`

---

## 11. SUPPORT & TICKETS (Module 17, 18)

### `support_tickets`
```sql
id              UUID PRIMARY KEY
ticket_number   VARCHAR(20) UNIQUE NOT NULL
user_id         UUID NOT NULL REFERENCES users(id)
order_id        UUID REFERENCES orders(id)
category        VARCHAR(30) CHECK (category IN ('order_issue','payment','refund','account','driver','merchant','other'))
subject         VARCHAR(200)
description     TEXT
priority        VARCHAR(10) DEFAULT 'normal' CHECK (priority IN ('low','normal','high','urgent'))
status          VARCHAR(20) DEFAULT 'open' CHECK (status IN ('open','in_progress','waiting','resolved','closed'))
assigned_to     UUID REFERENCES users(id)
resolution      TEXT
resolved_at     TIMESTAMPTZ
created_at      TIMESTAMPTZ DEFAULT now()
updated_at      TIMESTAMPTZ DEFAULT now()
```

### `support_messages`
```sql
id              UUID PRIMARY KEY
ticket_id       UUID NOT NULL REFERENCES support_tickets(id)
sender_id       UUID NOT NULL REFERENCES users(id)
sender_role     VARCHAR(20) -- 'customer','agent','bot'
message         TEXT NOT NULL
attachments     VARCHAR(500)[]
is_ai_generated BOOLEAN DEFAULT false
created_at      TIMESTAMPTZ DEFAULT now()
```

---

## 12. CHAT & MESSAGING (Module 2, 18)

### `conversations`
```sql
id              UUID PRIMARY KEY
order_id        UUID REFERENCES orders(id)
type            VARCHAR(20) CHECK (type IN ('customer_driver','customer_merchant','customer_support'))
participant_ids UUID[] NOT NULL
status          VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active','closed'))
created_at      TIMESTAMPTZ DEFAULT now()
closed_at       TIMESTAMPTZ
```

### `messages`
```sql
id              UUID PRIMARY KEY
conversation_id UUID NOT NULL REFERENCES conversations(id)
sender_id       UUID NOT NULL REFERENCES users(id)
content         TEXT NOT NULL
content_type    VARCHAR(20) DEFAULT 'text' CHECK (content_type IN ('text','image','location','audio','system'))
media_url       VARCHAR(500)
is_translated   BOOLEAN DEFAULT false
original_lang   VARCHAR(10)
translated_text TEXT
is_read         BOOLEAN DEFAULT false
read_at         TIMESTAMPTZ
created_at      TIMESTAMPTZ DEFAULT now()
```
**Index:** `conversation_id`, `created_at`
**Redis:** Real-time message delivery via pub/sub

---

## 13. TRUST, SAFETY & FRAUD (Module 19)

### `fraud_events`
```sql
id              UUID PRIMARY KEY
user_id         UUID REFERENCES users(id)
event_type      VARCHAR(30) CHECK (event_type IN ('fake_account','payment_fraud','promo_abuse','fake_review','gps_spoofing','account_takeover','bot_activity'))
severity        VARCHAR(10) CHECK (severity IN ('low','medium','high','critical'))
details         JSONB
action_taken    VARCHAR(20) CHECK (action_taken IN ('flagged','warned','suspended','banned','none'))
reviewed_by     UUID REFERENCES users(id)
reviewed_at     TIMESTAMPTZ
created_at      TIMESTAMPTZ DEFAULT now()
```

### `user_reports`
```sql
id              UUID PRIMARY KEY
reporter_id     UUID NOT NULL REFERENCES users(id)
reported_user_id UUID REFERENCES users(id)
reported_order_id UUID REFERENCES orders(id)
reason          VARCHAR(50)
description     TEXT
evidence_urls   VARCHAR(500)[]
status          VARCHAR(20) DEFAULT 'pending' CHECK (status IN ('pending','investigating','resolved','dismissed'))
created_at      TIMESTAMPTZ DEFAULT now()
```

### `kyc_verifications`
```sql
id              UUID PRIMARY KEY
user_id         UUID NOT NULL REFERENCES users(id)
document_type   VARCHAR(30) CHECK (document_type IN ('nid','passport','driving_license','trade_license','tin'))
document_number VARCHAR(100)
document_url    VARCHAR(500)
selfie_url      VARCHAR(500)
status          VARCHAR(20) DEFAULT 'pending' CHECK (status IN ('pending','verified','rejected','expired'))
verified_by     UUID REFERENCES users(id)
rejection_reason TEXT
verified_at     TIMESTAMPTZ
expires_at      TIMESTAMPTZ
created_at      TIMESTAMPTZ DEFAULT now()
```

---

## 14. ADMIN & RBAC (Module 20, 21)

### `roles`
```sql
id              UUID PRIMARY KEY
name            VARCHAR(50) UNIQUE NOT NULL
description     TEXT
permissions     VARCHAR[] NOT NULL -- ['orders.read','orders.write','merchants.manage']
is_system       BOOLEAN DEFAULT false
created_at      TIMESTAMPTZ DEFAULT now()
```

### `user_roles`
```sql
user_id         UUID NOT NULL REFERENCES users(id)
role_id         UUID NOT NULL REFERENCES roles(id)
city_id         UUID REFERENCES cities(id) -- scope to city if needed
granted_by      UUID REFERENCES users(id)
granted_at      TIMESTAMPTZ DEFAULT now()
PRIMARY KEY (user_id, role_id)
```

### `audit_logs`
```sql
id              UUID PRIMARY KEY
user_id         UUID NOT NULL REFERENCES users(id)
action          VARCHAR(50) NOT NULL -- 'order.cancel','merchant.suspend','config.change'
resource_type   VARCHAR(30)
resource_id     UUID
old_value       JSONB
new_value       JSONB
ip_address      INET
user_agent      TEXT
created_at      TIMESTAMPTZ DEFAULT now()
```
**Partition:** RANGE by `created_at` (monthly)
**Index:** `user_id`, `action`, `resource_type + resource_id`, `created_at (BRIN)`

---

## 15. ADS & RETAIL MEDIA (Module 16)

### `ad_campaigns`
```sql
id              UUID PRIMARY KEY
merchant_id     UUID NOT NULL REFERENCES merchants(id)
name            VARCHAR(200)
type            VARCHAR(20) CHECK (type IN ('sponsored_search','banner','checkout','featured'))
budget_total    BIGINT
budget_daily    BIGINT
spent_total     BIGINT DEFAULT 0
bid_amount      BIGINT -- per click/impression
targeting       JSONB -- {zones, user_segments, keywords, time_slots}
status          VARCHAR(20) DEFAULT 'draft' CHECK (status IN ('draft','active','paused','completed','exhausted'))
starts_at       TIMESTAMPTZ
ends_at         TIMESTAMPTZ
created_at      TIMESTAMPTZ DEFAULT now()
updated_at      TIMESTAMPTZ DEFAULT now()
```

### `ad_impressions`
```sql
id              UUID PRIMARY KEY
campaign_id     UUID NOT NULL REFERENCES ad_campaigns(id)
user_id         UUID REFERENCES users(id)
placement       VARCHAR(30)
clicked         BOOLEAN DEFAULT false
converted       BOOLEAN DEFAULT false
cost            BIGINT DEFAULT 0
created_at      TIMESTAMPTZ DEFAULT now()
```
**Partition:** RANGE by `created_at` (daily) — very high volume
**Index:** `campaign_id`, `created_at (BRIN)`

---

## 16. PRICING & SURGE (Module 23)

### `pricing_rules`
```sql
id              UUID PRIMARY KEY
city_id         UUID REFERENCES cities(id)
service_type    VARCHAR(30)
base_fee        BIGINT
per_km_fee      BIGINT
per_min_fee     BIGINT
min_fee         BIGINT
max_fee         BIGINT
surge_multiplier NUMERIC(3,1) DEFAULT 1.0
rain_surge      NUMERIC(3,1) DEFAULT 1.0
peak_surge      NUMERIC(3,1) DEFAULT 1.0
is_active       BOOLEAN DEFAULT true
created_at      TIMESTAMPTZ DEFAULT now()
updated_at      TIMESTAMPTZ DEFAULT now()
```

### `surge_zones`
```sql
id              UUID PRIMARY KEY
zone_id         UUID NOT NULL REFERENCES zones(id)
multiplier      NUMERIC(3,1) NOT NULL
reason          VARCHAR(30) -- 'high_demand','low_supply','weather','event'
starts_at       TIMESTAMPTZ NOT NULL
ends_at         TIMESTAMPTZ
created_at      TIMESTAMPTZ DEFAULT now()
```
**Redis:** `surge:{zone_id}` for real-time surge multiplier lookups

---

## 17. FINANCE & LEDGER (Module 33)

### `ledger_entries`
```sql
id              UUID PRIMARY KEY
entity_type     VARCHAR(20) NOT NULL CHECK (entity_type IN ('platform','merchant','driver','customer'))
entity_id       UUID NOT NULL
type            VARCHAR(30) NOT NULL -- 'order_revenue','commission','delivery_fee','refund','payout','adjustment'
debit           BIGINT DEFAULT 0
credit          BIGINT DEFAULT 0
balance_after   BIGINT NOT NULL
currency        VARCHAR(3) DEFAULT 'BDT'
reference_type  VARCHAR(30)
reference_id    UUID
description     TEXT
period_date     DATE NOT NULL
created_at      TIMESTAMPTZ DEFAULT now()
```
**Partition:** RANGE by `period_date` (monthly)
**Index:** `entity_type + entity_id`, `type`, `reference_id`, `period_date`

### `merchant_settlements`
```sql
id              UUID PRIMARY KEY
merchant_id     UUID NOT NULL REFERENCES merchants(id)
amount          BIGINT NOT NULL
commission_amount BIGINT
tax_amount      BIGINT
net_amount      BIGINT NOT NULL
order_count     INTEGER
period_start    DATE
period_end      DATE
status          VARCHAR(20) CHECK (status IN ('pending','processing','completed','failed'))
bank_reference  VARCHAR(100)
processed_at    TIMESTAMPTZ
created_at      TIMESTAMPTZ DEFAULT now()
```

### `invoices`
```sql
id              UUID PRIMARY KEY
invoice_number  VARCHAR(30) UNIQUE NOT NULL
entity_type     VARCHAR(20) CHECK (entity_type IN ('merchant','driver','corporate'))
entity_id       UUID NOT NULL
type            VARCHAR(20) CHECK (type IN ('commission','service','subscription','settlement'))
subtotal        BIGINT
tax_amount      BIGINT
total_amount    BIGINT
currency        VARCHAR(3) DEFAULT 'BDT'
status          VARCHAR(20) DEFAULT 'draft' CHECK (status IN ('draft','issued','paid','overdue','void'))
issued_at       TIMESTAMPTZ
due_at          TIMESTAMPTZ
paid_at         TIMESTAMPTZ
pdf_url         VARCHAR(500)
created_at      TIMESTAMPTZ DEFAULT now()
```

---

## 18. CORPORATE & B2B (Module 27)

### `corporate_accounts`
```sql
id              UUID PRIMARY KEY
company_name    VARCHAR(200) NOT NULL
contact_user_id UUID REFERENCES users(id)
tax_id          VARCHAR(100)
billing_email   VARCHAR(255)
monthly_budget  BIGINT
payment_terms   INTEGER DEFAULT 30 -- days
status          VARCHAR(20) DEFAULT 'active'
config          JSONB -- allowed categories, meal limits, etc
created_at      TIMESTAMPTZ DEFAULT now()
```

### `corporate_employees`
```sql
id              UUID PRIMARY KEY
corporate_id    UUID NOT NULL REFERENCES corporate_accounts(id)
user_id         UUID NOT NULL REFERENCES users(id)
department      VARCHAR(100)
cost_center     VARCHAR(50)
daily_allowance BIGINT
monthly_allowance BIGINT
spent_this_month BIGINT DEFAULT 0
is_active       BOOLEAN DEFAULT true
created_at      TIMESTAMPTZ DEFAULT now()
```

---

## 19. REFERRALS & AFFILIATES (Module 28)

### `referral_codes`
```sql
id              UUID PRIMARY KEY
user_id         UUID UNIQUE NOT NULL REFERENCES users(id)
code            VARCHAR(20) UNIQUE NOT NULL
total_referrals INTEGER DEFAULT 0
total_earned    BIGINT DEFAULT 0
created_at      TIMESTAMPTZ DEFAULT now()
```

### `referrals`
```sql
id              UUID PRIMARY KEY
referrer_id     UUID NOT NULL REFERENCES users(id)
referred_id     UUID NOT NULL REFERENCES users(id)
code            VARCHAR(20) NOT NULL
referrer_reward BIGINT
referred_reward BIGINT
status          VARCHAR(20) DEFAULT 'pending' CHECK (status IN ('pending','qualified','rewarded','expired'))
qualified_at    TIMESTAMPTZ
created_at      TIMESTAMPTZ DEFAULT now()
```

### `creator_storefronts`
```sql
id              UUID PRIMARY KEY
user_id         UUID NOT NULL REFERENCES users(id)
name            VARCHAR(100)
slug            VARCHAR(100) UNIQUE
bio             TEXT
avatar_url      VARCHAR(500)
follower_count  INTEGER DEFAULT 0
commission_rate NUMERIC(5,2)
total_earned    BIGINT DEFAULT 0
is_active       BOOLEAN DEFAULT true
created_at      TIMESTAMPTZ DEFAULT now()
```

---

## 20. SUSTAINABILITY (Module 29)

### `carbon_tracking`
```sql
id              UUID PRIMARY KEY
order_id        UUID NOT NULL REFERENCES orders(id)
distance_km     NUMERIC(8,2)
vehicle_type    VARCHAR(20)
carbon_grams    INTEGER
offset_amount   BIGINT -- donation to offset
created_at      TIMESTAMPTZ DEFAULT now()
```

### `surplus_food_listings`
```sql
id              UUID PRIMARY KEY
merchant_id     UUID NOT NULL REFERENCES merchants(id)
product_id      UUID REFERENCES products(id)
original_price  BIGINT
discounted_price BIGINT
quantity        INTEGER
available_until TIMESTAMPTZ
status          VARCHAR(20) DEFAULT 'available' CHECK (status IN ('available','claimed','expired'))
created_at      TIMESTAMPTZ DEFAULT now()
```

---

## 21. DEVELOPER & API (Module 34, 35)

### `api_keys`
```sql
id              UUID PRIMARY KEY
merchant_id     UUID REFERENCES merchants(id)
name            VARCHAR(100)
key_hash        VARCHAR(255) NOT NULL
key_prefix      VARCHAR(10) NOT NULL -- for identification
permissions     VARCHAR[]
rate_limit      INTEGER DEFAULT 1000 -- per minute
is_active       BOOLEAN DEFAULT true
last_used_at    TIMESTAMPTZ
expires_at      TIMESTAMPTZ
created_at      TIMESTAMPTZ DEFAULT now()
```

### `webhooks`
```sql
id              UUID PRIMARY KEY
merchant_id     UUID NOT NULL REFERENCES merchants(id)
url             VARCHAR(500) NOT NULL
events          VARCHAR[] NOT NULL -- ['order.created','order.delivered']
secret_hash     VARCHAR(255)
is_active       BOOLEAN DEFAULT true
last_triggered  TIMESTAMPTZ
failure_count   INTEGER DEFAULT 0
created_at      TIMESTAMPTZ DEFAULT now()
```

### `mini_apps`
```sql
id              UUID PRIMARY KEY
developer_id    UUID NOT NULL REFERENCES users(id)
name            VARCHAR(100) NOT NULL
slug            VARCHAR(100) UNIQUE
description     TEXT
icon_url        VARCHAR(500)
app_url         VARCHAR(500)
permissions     VARCHAR[] -- ['user.profile','wallet.read']
status          VARCHAR(20) DEFAULT 'review' CHECK (status IN ('review','approved','rejected','suspended'))
install_count   INTEGER DEFAULT 0
created_at      TIMESTAMPTZ DEFAULT now()
```

---

## 22. SUPER-APP VERTICALS (Module 40-51)

### `p2p_transfers` (Module 41)
```sql
id              UUID PRIMARY KEY
sender_id       UUID NOT NULL REFERENCES users(id)
receiver_id     UUID NOT NULL REFERENCES users(id)
amount          BIGINT NOT NULL
currency        VARCHAR(3) DEFAULT 'BDT'
note            TEXT
status          VARCHAR(20) CHECK (status IN ('pending','completed','failed','reversed'))
created_at      TIMESTAMPTZ DEFAULT now()
```

### `charity_donations` (Module 46)
```sql
id              UUID PRIMARY KEY
user_id         UUID NOT NULL REFERENCES users(id)
order_id        UUID REFERENCES orders(id)
charity_name    VARCHAR(200)
amount          BIGINT NOT NULL
type            VARCHAR(20) CHECK (type IN ('roundup','fixed','voluntary'))
created_at      TIMESTAMPTZ DEFAULT now()
```

### `travel_bookings` (Module 48)
```sql
id              UUID PRIMARY KEY
user_id         UUID NOT NULL REFERENCES users(id)
booking_type    VARCHAR(20) CHECK (booking_type IN ('hotel','flight','tour_package'))
provider        VARCHAR(100)
provider_ref    VARCHAR(200)
details         JSONB -- check_in, check_out, passengers, etc
amount          BIGINT
status          VARCHAR(20) CHECK (status IN ('pending','confirmed','cancelled','completed'))
booked_at       TIMESTAMPTZ
created_at      TIMESTAMPTZ DEFAULT now()
```

### `home_service_bookings` (Module 49)
```sql
id              UUID PRIMARY KEY
user_id         UUID NOT NULL REFERENCES users(id)
service_type    VARCHAR(30) CHECK (service_type IN ('cleaning','plumbing','electrical','ac_repair','beauty','massage','laundry'))
provider_id     UUID REFERENCES users(id)
address_id      UUID REFERENCES user_addresses(id)
scheduled_at    TIMESTAMPTZ NOT NULL
duration_mins   INTEGER
amount          BIGINT
status          VARCHAR(20) CHECK (status IN ('pending','confirmed','in_progress','completed','cancelled'))
rating          NUMERIC(2,1)
created_at      TIMESTAMPTZ DEFAULT now()
```

### `telehealth_sessions` (Module 50)
```sql
id              UUID PRIMARY KEY
patient_id      UUID NOT NULL REFERENCES users(id)
doctor_id       UUID NOT NULL REFERENCES users(id)
type            VARCHAR(20) CHECK (type IN ('video','chat','audio'))
symptoms        TEXT
diagnosis       TEXT
prescription    JSONB
prescription_pdf_url VARCHAR(500)
scheduled_at    TIMESTAMPTZ
started_at      TIMESTAMPTZ
ended_at        TIMESTAMPTZ
duration_mins   INTEGER
amount          BIGINT
status          VARCHAR(20) CHECK (status IN ('scheduled','in_progress','completed','cancelled','no_show'))
created_at      TIMESTAMPTZ DEFAULT now()
```

### `event_tickets` (Module 51)
```sql
id              UUID PRIMARY KEY
user_id         UUID NOT NULL REFERENCES users(id)
event_name      VARCHAR(200)
event_type      VARCHAR(20) CHECK (event_type IN ('movie','concert','theatre','sports','conference'))
venue           VARCHAR(200)
event_date      TIMESTAMPTZ
seat_info       JSONB -- {section, row, seat}
quantity        INTEGER DEFAULT 1
amount          BIGINT
ticket_code     VARCHAR(50) UNIQUE
status          VARCHAR(20) CHECK (status IN ('booked','confirmed','used','cancelled','expired'))
provider        VARCHAR(100)
provider_ref    VARCHAR(200)
created_at      TIMESTAMPTZ DEFAULT now()
```

### `transport_tickets` (Module 44)
```sql
id              UUID PRIMARY KEY
user_id         UUID NOT NULL REFERENCES users(id)
type            VARCHAR(20) CHECK (type IN ('bus','train','metro','ferry'))
route           VARCHAR(200)
from_station    VARCHAR(100)
to_station      VARCHAR(100)
departure_at    TIMESTAMPTZ
seat_info       VARCHAR(50)
amount          BIGINT
ticket_code     VARCHAR(50) UNIQUE
status          VARCHAR(20) CHECK (status IN ('booked','confirmed','used','cancelled','expired'))
created_at      TIMESTAMPTZ DEFAULT now()
```

### `fresh_market_orders` (Module 45)
```sql
id              UUID PRIMARY KEY
user_id         UUID NOT NULL REFERENCES users(id)
shopper_id      UUID REFERENCES users(id) -- personal shopper
market_name     VARCHAR(200)
items           JSONB -- [{name, quantity, unit, estimated_price, actual_price, photo_url}]
estimated_total BIGINT
actual_total    BIGINT
status          VARCHAR(20) CHECK (status IN ('pending','shopping','review','confirmed','delivering','delivered','cancelled'))
delivery_address_id UUID REFERENCES user_addresses(id)
created_at      TIMESTAMPTZ DEFAULT now()
```

### `mini_game_scores` (Module 47)
```sql
id              UUID PRIMARY KEY
user_id         UUID NOT NULL REFERENCES users(id)
game_slug       VARCHAR(50) NOT NULL
score           INTEGER NOT NULL
reward_points   INTEGER DEFAULT 0
played_at       TIMESTAMPTZ DEFAULT now()
```

---

## 23. SUBSCRIPTIONS & MEMBERSHIP (Module 2, 43)

### `subscription_plans`
```sql
id              UUID PRIMARY KEY
name            VARCHAR(100) NOT NULL -- 'KAZI Plus','KAZI Pro'
name_bn         VARCHAR(100)
price_monthly   BIGINT
price_yearly    BIGINT
currency        VARCHAR(3) DEFAULT 'BDT'
benefits        JSONB -- {free_delivery, priority_support, cashback_rate, exclusive_deals}
is_active       BOOLEAN DEFAULT true
sort_order      INTEGER
created_at      TIMESTAMPTZ DEFAULT now()
```

### `subscriptions`
```sql
id              UUID PRIMARY KEY
user_id         UUID NOT NULL REFERENCES users(id)
plan_id         UUID NOT NULL REFERENCES subscription_plans(id)
status          VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active','paused','cancelled','expired'))
billing_cycle   VARCHAR(10) CHECK (billing_cycle IN ('monthly','yearly'))
current_period_start TIMESTAMPTZ
current_period_end   TIMESTAMPTZ
cancelled_at    TIMESTAMPTZ
cancel_reason   TEXT
created_at      TIMESTAMPTZ DEFAULT now()
updated_at      TIMESTAMPTZ DEFAULT now()
```

---

## 24. EXPERIMENTS & A/B TESTING (Module 25)

### `experiments`
```sql
id              UUID PRIMARY KEY
name            VARCHAR(200) NOT NULL
description     TEXT
type            VARCHAR(20) CHECK (type IN ('ab_test','feature_flag','geo_test'))
variants        JSONB -- [{name, weight, config}]
targeting       JSONB -- {cities, segments, percentage}
status          VARCHAR(20) DEFAULT 'draft' CHECK (status IN ('draft','running','paused','completed'))
started_at      TIMESTAMPTZ
ended_at        TIMESTAMPTZ
created_by      UUID REFERENCES users(id)
created_at      TIMESTAMPTZ DEFAULT now()
```

### `experiment_assignments`
```sql
id              UUID PRIMARY KEY
experiment_id   UUID NOT NULL REFERENCES experiments(id)
user_id         UUID NOT NULL REFERENCES users(id)
variant         VARCHAR(50) NOT NULL
created_at      TIMESTAMPTZ DEFAULT now()
UNIQUE(experiment_id, user_id)
```

---

## Redis Data Structures

| Key Pattern | Type | TTL | Usage |
|------------|------|-----|-------|
| `session:{token}` | Hash | 24h | User session data |
| `otp:{phone}` | String | 5min | OTP verification |
| `driver:loc:{id}` | Geo | - | Real-time driver locations |
| `driver:status:{id}` | String | - | Driver online/offline/busy |
| `surge:{zone_id}` | String | 5min | Current surge multiplier |
| `menu:{merchant_id}` | String(JSON) | 15min | Cached merchant menu |
| `cart:{user_id}` | Hash | 24h | Shopping cart |
| `rate:{ip}:{endpoint}` | String | 1min | Rate limiting counters |
| `search:popular:{city}` | Sorted Set | 1h | Popular search terms |
| `order:track:{id}` | Hash | 2h | Live order tracking data |
| `user:profile:{id}` | String(JSON) | 30min | Cached user profile |
| `product:stock:{id}` | String | - | Real-time stock count |
| `ws:room:{order_id}` | Set | 2h | WebSocket room members |
| `notification:unseen:{user_id}` | String | - | Unseen notification count |
| `experiment:{user_id}` | Hash | 24h | User's experiment variants |

---

## Table Count Summary

| Domain | Tables | Partitioned |
|--------|--------|-------------|
| Users & Identity | 7 | - |
| Geo & Zones | 4 | - |
| Merchants & Catalog | 7 | - |
| Orders | 4 | orders, order_tracking |
| Drivers | 4 | driver_earnings |
| Payments & Wallet | 4 | payments, wallet_transactions |
| Promotions | 3 | - |
| Loyalty & Gamification | 5 | loyalty_transactions |
| Notifications | 4 | notifications |
| Reviews | 1 | - |
| Support & Chat | 4 | - |
| Trust & Safety | 3 | - |
| Admin & RBAC | 3 | audit_logs |
| Ads | 2 | ad_impressions |
| Pricing | 2 | - |
| Finance & Ledger | 3 | ledger_entries |
| Corporate & B2B | 2 | - |
| Referrals | 3 | - |
| Sustainability | 2 | - |
| Developer & API | 3 | - |
| Super-App Verticals | 8 | - |
| Subscriptions | 2 | - |
| Experiments | 2 | - |
| **Total** | **~80 tables** | **8 partitioned** |

---

## Module → Table Mapping

| Module | Tables |
|--------|--------|
| 01 — Global Super-App | countries, cities, zones, service_areas |
| 02 — Customer Experience | users, user_profiles, user_addresses, user_sessions, user_passkeys, family_accounts, family_members |
| 03 — Merchant Commerce | merchants, merchant_categories, products, product_categories, product_variants, product_variant_options, product_addons |
| 04 — Driver/Courier | drivers, driver_earnings, driver_payouts, driver_shifts |
| 05 — AI Logistics | order_tracking, surge_zones (+ Redis for real-time) |
| 06 — Autonomous Delivery | drivers (vehicle_type: drone/robot), order_tracking |
| 07 — Quick Commerce | orders (order_type), products (prep_time_min) |
| 08 — Payments | payments, refunds |
| 09 — Wallet & Finance | wallets, wallet_transactions |
| 10 — Promotions | coupons, coupon_usages, flash_sales |
| 11 — Loyalty | loyalty_tiers, loyalty_accounts, loyalty_transactions |
| 12 — Notifications | notifications, notification_templates, notification_preferences, push_tokens |
| 13 — AI Personalization | (Redis caching + experiment_assignments) |
| 14 — AI Shopping | (API layer — no new tables) |
| 15 — AI Marketing | ad_campaigns, coupons |
| 16 — Retail Media | ad_campaigns, ad_impressions |
| 17 — Refund | refunds, support_tickets |
| 18 — Customer Support | support_tickets, support_messages, conversations, messages |
| 19 — Trust & Safety | fraud_events, user_reports, kyc_verifications |
| 20 — Admin Panel | roles, user_roles, audit_logs |
| 21 — Super Admin | roles (is_system), audit_logs |
| 22 — Ops Control Tower | surge_zones, audit_logs (+ Redis monitoring) |
| 23 — Pricing | pricing_rules, surge_zones |
| 24 — Analytics | (Read replicas + external analytics DB) |
| 25 — Experiments | experiments, experiment_assignments |
| 26 — Reviews | reviews |
| 27 — Corporate B2B | corporate_accounts, corporate_employees |
| 28 — Referrals | referral_codes, referrals, creator_storefronts |
| 29 — Sustainability | carbon_tracking, surplus_food_listings |
| 30 — Accessibility | (Frontend concern — no DB tables) |
| 31 — Compliance | kyc_verifications, audit_logs |
| 32 — Security | user_sessions, fraud_events, audit_logs |
| 33 — Finance | ledger_entries, merchant_settlements, invoices |
| 34 — Developer | api_keys, webhooks |
| 35 — Mini-Apps | mini_apps |
| 36 — Platform Reliability | (Infrastructure concern — monitoring tools) |
| 37 — AI Brain | (API/ML layer — uses existing tables) |
| 38 — AI Governance | audit_logs, experiments |
| 39 — Futuristic | (Extends existing tables via JSONB metadata) |
| 40 — B2B Logistics | orders (order_type: b2b), drivers |
| 41 — P2P Transfers | p2p_transfers |
| 42 — EV Fleet | drivers (vehicle_type: ev_*) |
| 43 — Gamification | gamification_challenges, user_challenge_progress, mini_game_scores |
| 44 — Transport | transport_tickets |
| 45 — Fresh Market | fresh_market_orders |
| 46 — Charity | charity_donations |
| 47 — Mini Games | mini_game_scores |
| 48 — Travel | travel_bookings |
| 49 — Home Services | home_service_bookings |
| 50 — Telehealth | telehealth_sessions |
| 51 — Event Tickets | event_tickets |

---

> **সম্পূর্ণ ডাটাবেস প্ল্যান — ৫১ মডিউল কভার করা হয়েছে।**
> PostgreSQL 16 + PostGIS + Redis 7 | ~80 Tables | 8 Partitioned | UUID v7
