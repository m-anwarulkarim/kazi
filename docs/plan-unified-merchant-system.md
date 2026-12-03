# Unified Merchant Registration & Dynamic Panel System — Implementation Plan

> তারিখ: 2026-12-03
> স্ট্যাটাস: Proposed — user approval needed before implementation
> Supersedes: Nothing — new plan. The `.claude/plans/` meeting plan covers different items (Flag, SOS, etc.)

---

## 1. মূলনীতি (Design Philosophy)

**ভবিষ্যৎ-প্রস্তুত (Future-Proof):** এখন ৩টি বিজনেস টাইপ (Restaurant, Pharmacy, Grocery Mart), কিন্তু আর্কিটেকচার এমনভাবে করা হবে যাতে পরে নতুন টাইপ (যেমন: Electronics, Fashion, Pet Store, Cloud Kitchen) **শুধু একটি config entry যোগ করলেই** কাজ করে — নতুন করে সাইডবার/রাউটার/ব্যাকএন্ড পরিবর্তন লাগবে না।

---

## 2. Business Type Registry (নতুন কনসেপ্ট)

একটি **central config** ফাইল থাকবে যেটা পুরো সিস্টেমের ভিত্তি:

```
frontend/src/lib/config/business-types.ts
```

### প্রতিটি Business Type-এর Config:

```typescript
interface BusinessTypeConfig {
  id: string;                      // 'restaurant' | 'pharmacy' | 'grocery_mart' | ভবিষ্যতে আরো
  labelEn: string;                 // "Restaurant & Cafe"
  labelBn: string;                 // "রেস্তোরাঁ ও ক্যাফে"
  icon: Component;                 // Lucide icon
  descEn: string;                  // "Dine-in, takeaway & delivery"
  descBn: string;                  // "খাবার ও ফাস্টফুড"

  // Registration: কোন অতিরিক্ত ফিল্ড চাইবে
  registrationFields: FieldDef[];

  // Sidebar: কোন মেনু লুকাবে
  hiddenMenuPaths: string[];

  // Sidebar: কোন অতিরিক্ত মেনু দেখাবে
  extraMenuItems: ExtraMenuItem[];

  // Sidebar: কোন মেনুর label/badge ওভাররাইড হবে
  menuOverrides: Record<string, { title?: string; titleBn?: string; badge?: string }>;
}
```

### ৩টি Initial Config:

#### Restaurant (`restaurant`)
- **Registration fields:** Cuisine selection (multi), Prep time (minutes), Service mode (delivery/pickup/dine-in), Trade license (optional)
- **Hidden menus:** None — এটাই default, সব মেনু দেখাবে
- **Extra menus:** None
- **Menu overrides:** None

#### Pharmacy (`pharmacy`)
- **Registration fields:** Drug License Number (required), Pharmacist name/reg no, 24/7 Express toggle
- **Hidden menus:** `/merchant/reservations`, `/merchant/floor-live`, `/merchant/floor-plan`, `/merchant/subscriptions`
- **Extra menus:** Prescription Vault (যেটা আগেই আছে)
- **Menu overrides:**
  - `/merchant` → "Live Orders" / "লাইভ অর্ডার"
  - `/merchant/kds` → "Order Board" / "অর্ডার বোর্ড", badge: "QUEUE"
  - `/merchant/menu` → "Medicines & Stock" / "ওষুধ ও স্টক"

#### Grocery Mart (`grocery_mart`)
- **Registration fields:** Store type (Superstore/Mini Mart/Fresh Produce/Dark Store), Express packing time, Primary categories (multi), Trade license
- **Hidden menus:** `/merchant/reservations`, `/merchant/floor-live`, `/merchant/floor-plan`, `/merchant/subscriptions`
- **Extra menus:** (পরবর্তীতে: Express Packing Queue, Bulk Stock Management)
- **Menu overrides:**
  - `/merchant` → "Live Orders" / "লাইভ অর্ডার"
  - `/merchant/kds` → "Packing Queue" / "প্যাকিং কিউ", badge: "EXPRESS"
  - `/merchant/menu` → "Products & Stock" / "পণ্য ও স্টক"

---

## 3. `business_type` Normalization (Cleanup)

### সমস্যা:
- রেজিস্ট্রেশনে `grocery` পাঠানো হচ্ছে, কিন্তু সিস্টেমে `grocery_mart` প্রত্যাশিত
- `/pharmacy/quick-register` আলাদা রুট — ডুপ্লিকেট

### সমাধান:

**অফিসিয়াল ৩টি টাইপ:**
1. `restaurant` (default)
2. `pharmacy`
3. `grocery_mart`

**ব্যাকএন্ড পরিবর্তন:**
- `backend/internal/modules/restaurant/handler.go` — `RegisterMerchant` এ normalize: `grocery` → `grocery_mart`
- মাইগ্রেশন: `UPDATE merchants SET business_type = 'grocery_mart' WHERE business_type = 'grocery'`

**ফ্রন্টএন্ড পরিবর্তন:**
- `register/+page.svelte` — CATEGORIES-এ `grocery` → `grocery_mart`
- `/pharmacy/quick-register` → `goto('/merchant/register?type=pharmacy')` redirect

---

## 4. Smart Registration Form (`/merchant/register`)

### বর্তমান অবস্থা:
- `register/+page.svelte`-এ `CATEGORIES` array আছে ৪টি (restaurant, grocery, cloud_kitchen, pharmacy)
- `businessType` state variable আছে
- Pharmacy-র জন্য শুধু `drugLicenseNumber` ফিল্ড আছে

### পরিবর্তন:

1. **CATEGORIES → `BUSINESS_TYPES` config থেকে import**
2. **Dynamic fields section:** `businessType` অনুযায়ী `registrationFields` রেন্ডার
3. **Query param support:** `/merchant/register?type=pharmacy` → auto-select
4. **Backend submit:** `business_type` normalize

### Registration Fields Schema:

```typescript
interface FieldDef {
  key: string;           // "drug_license_number"
  type: 'text' | 'number' | 'toggle' | 'multi-select' | 'select';
  labelEn: string;
  labelBn: string;
  placeholderEn?: string;
  placeholderBn?: string;
  required: boolean;
  options?: { id: string; labelEn: string; labelBn: string }[];
}
```

---

## 5. Dynamic Merchant Sidebar

### বর্তমান অবস্থা:
- `merchant-nav.ts` → `getMerchantMainNavItems()` — শুধু `isPharmacy` hardcode
- Pharmacy-র জন্য `hiddenForPharmacy` Set + কিছু label override

### নতুন আর্কিটেকচার:

```typescript
// merchant-nav.ts (refactored)
export function getMerchantMainNavItems(...): MerchantNavItem[] {
  const baseItems = buildBaseItems(merchantOrders, merchantWithdrawal);
  const config = getBusinessTypeConfig(businessType ?? 'restaurant');

  // 1. Filter: remove hidden paths
  let items = baseItems.filter(item => !config.hiddenMenuPaths.includes(item.href));

  // 2. Apply label/badge overrides
  items = items.map(item => {
    const override = config.menuOverrides[item.href];
    if (!override) return item;
    return { ...item, title: isBn ? (override.titleBn ?? item.title) : (override.title ?? item.title), badge: override.badge ?? item.badge };
  });

  // 3. Add extra items (e.g. Prescription Vault for pharmacy)
  items = [...config.extraMenuItems, ...items];

  return items;
}
```

**মূল পয়েন্ট:** hardcoded `isPharmacy` → config-driven। নতুন টাইপ যোগ = শুধু config entry।

---

## 6. Existing Pages: কোন টাইপে কী থাকবে

| বর্তমান পেজ | Restaurant | Pharmacy | Grocery Mart |
|---|:---:|:---:|:---:|
| Live KDS (`/merchant`) | ✅ "Live KDS" | ✅ "লাইভ অর্ডার" | ✅ "লাইভ অর্ডার" |
| Kanban KDS (`/merchant/kds`) | ✅ "Kanban KDS" | ✅ "Order Board" | ✅ "Packing Queue" |
| Order History | ✅ | ✅ | ✅ |
| Book Kazi Rider | ✅ | ✅ | ✅ |
| Menu & Stock (`/merchant/menu`) | ✅ "Menu & Stock" | ✅ "ওষুধ ও স্টক" | ✅ "পণ্য ও স্টক" |
| Dine-In & Table QR | ✅ | ❌ hidden | ❌ hidden |
| Live Floor | ✅ | ❌ hidden | ❌ hidden |
| Floor Plan & Tables | ✅ | ❌ hidden | ❌ hidden |
| Boxes & Allergens | ✅ | ❌ hidden | ❌ hidden |
| Prescription Vault | ❌ | ✅ **extra** | ❌ |
| Returns & Refunds | ✅ | ✅ | ✅ |
| Reels & Live, Ads, AI, Promotions, Analytics | ✅ | ✅ | ✅ |
| Payouts, Inventory, Reviews, Staff, Settings, Support | ✅ | ✅ | ✅ |

**নোট:** ✅ মানে পেজ ও ফাংশনালিটি একই, শুধু sidebar-এর label পরিবর্তন হবে config অনুযায়ী। URL একই থাকবে।

---

## 7. Per-Type Specific Pages (পরবর্তীতে আলাদা প্ল্যান)

### Pharmacy — নতুন পেজ যা পরে লাগতে পারে:
- Medicine-specific inventory (batch no, expiry, generic name)
- Express pharmacy queue

### Grocery Mart — নতুন পেজ যা পরে লাগতে পারে:
- Express packing queue
- Bulk CSV import, SKU, weight/unit (500g/1kg/1L)
- Expiry date tracking

**এগুলো Phase 1-এ করা হবে না — শুধু আর্কিটেকচার রেডি থাকবে।**

---

## 8. Admin Feature Control (অ্যাডমিন ফিচার নিয়ন্ত্রণ)

### ধারণা:
অ্যাডমিন প্যানেল থেকে নিয়ন্ত্রণ করা যাবে — কোন business type-এর জন্য কোন কোন মেনু/ফিচার **enabled** বা **disabled**। এমনকি নির্দিষ্ট কোনো merchant-এর জন্যও আলাদাভাবে ফিচার on/off করা যাবে।

### ২ স্তরের নিয়ন্ত্রণ:

#### স্তর ১: Business Type-Level (গ্লোবাল ডিফল্ট)
অ্যাডমিন সেট করবে: "সব Pharmacy merchant-এর জন্য Floor Plan বন্ধ, Prescription Vault চালু।"

```
DB Table: business_type_feature_flags
┌──────────────────┬──────────────────────┬─────────┐
│ business_type     │ feature_key          │ enabled │
├──────────────────┼──────────────────────┼─────────┤
│ pharmacy          │ floor_plan           │ false   │
│ pharmacy          │ prescription_vault   │ true    │
│ pharmacy          │ dine_in              │ false   │
│ grocery_mart      │ floor_plan           │ false   │
│ grocery_mart      │ packing_queue        │ true    │
│ restaurant        │ floor_plan           │ true    │
│ restaurant        │ dine_in              │ true    │
└──────────────────┴──────────────────────┴─────────┘
```

#### স্তর ২: Merchant-Level (নির্দিষ্ট দোকানের জন্য override)
অ্যাডমিন চাইলে কোনো **নির্দিষ্ট merchant**-এর জন্য আলাদাভাবে on/off করতে পারবে। এটা type-level default-কে override করবে।

```
DB Table: merchant_feature_overrides
┌──────────────────┬──────────────────────┬─────────┐
│ merchant_id       │ feature_key          │ enabled │
├──────────────────┼──────────────────────┼─────────┤
│ uuid-of-shop-X    │ floor_plan           │ true    │  ← এই pharmacy-টা exception, floor plan চালু
│ uuid-of-shop-Y    │ reels                │ false   │  ← এই restaurant-এর reels বন্ধ
└──────────────────┴──────────────────────┴─────────┘
```

### Resolution Order (কীভাবে সিদ্ধান্ত হবে):
```
1. Merchant-level override আছে?  → সেটা ফাইনাল
2. নেই → Business type-level flag আছে?  → সেটা ফাইনাল
3. নেই → Frontend config default (business-types.ts) → সেটা ফাইনাল
```

### Feature Keys (মেনু/ফিচারের নাম):
| Feature Key | Sidebar Menu |
|---|---|
| `live_kds` | Live KDS / লাইভ অর্ডার |
| `kanban_kds` | Kanban KDS / Order Board |
| `orders` | Order History |
| `book_rider` | Book Kazi Rider |
| `menu` | Menu & Stock / Medicines / Products |
| `dine_in` | Dine-In & Table QR |
| `floor_live` | Live Floor |
| `floor_plan` | Floor Plan & Tables |
| `returns` | Returns & Refunds |
| `subscriptions` | Boxes & Allergens |
| `prescription_vault` | Prescription Vault |
| `reels` | Reels & Live |
| `ads` | Sponsored Ads |
| `pricing_ai` | AI Pricing & Waste |
| `copilot` | AI Copilot |
| `promotions` | Promotions |
| `analytics` | Analytics |
| `tutorials` | Video Academy |
| `payouts` | Payouts |
| `inventory` | Inventory |
| `reviews` | Reviews |
| `staff` | Staff Management |
| `import_export` | Import/Export |
| `global_shipping` | Global Shipping |
| `settings` | Settings |
| `support` | Support |

### Backend API:

```
GET    /admin/feature-flags?business_type=pharmacy     → type-level flags
PUT    /admin/feature-flags                             → type-level flag update
GET    /admin/merchants/{id}/features                   → merchant-specific overrides
PUT    /admin/merchants/{id}/features                   → merchant-specific override set/remove

GET    /restaurants/my/features                          → মার্চেন্ট নিজে জানবে তার কোন ফিচার চালু
```

### মার্চেন্ট Profile-এ Feature Flags আসবে:

`GET /restaurants/my` রেসপন্সে নতুন ফিল্ড:
```json
{
  "id": "...",
  "business_name": "...",
  "business_type": "pharmacy",
  "enabled_features": ["live_kds", "kanban_kds", "orders", "menu", "prescription_vault", "payouts", ...],
  "disabled_features": ["dine_in", "floor_plan", "floor_live", "subscriptions"]
}
```

### Sidebar-এ কীভাবে কাজ করবে:

```typescript
// merchant-nav.ts (final version)
export function getMerchantMainNavItems(...): MerchantNavItem[] {
  const baseItems = buildBaseItems(merchantOrders, merchantWithdrawal);
  const config = getBusinessTypeConfig(businessType ?? 'restaurant');

  // 1. Config-driven filter (default hidden paths)
  let items = baseItems.filter(item => !config.hiddenMenuPaths.includes(item.href));

  // 2. Admin feature flag filter (from /restaurants/my response)
  //    If the backend sent disabled_features, those override config
  const disabledByAdmin = new Set(merchantStore.merchant?.disabled_features ?? []);
  items = items.filter(item => {
    const featureKey = pathToFeatureKey(item.href);
    return !featureKey || !disabledByAdmin.has(featureKey);
  });

  // 3. Add extra items enabled by admin or config
  // 4. Apply label/badge overrides
  // ...same as before
}
```

### Admin UI (অ্যাডমিন প্যানেল পেজ):

**পেজ: `/admin/feature-management`**

২টি ট্যাব:
1. **Business Type Defaults** — Restaurant / Pharmacy / Grocery Mart সিলেক্ট করে toggle grid দেখাবে, প্রতিটি ফিচারের পাশে on/off switch
2. **Per-Merchant Override** — মার্চেন্ট সার্চ করে, তার জন্য কোন ফিচার override করতে চান সেটা on/off

**UI Example (Type-level):**
```
┌─ Business Type: [Pharmacy ▼] ──────────────────────┐
│                                                      │
│  ✅ Live Orders        ✅ Order Board                │
│  ✅ Order History      ✅ Medicines & Stock           │
│  ❌ Dine-In & QR      ❌ Floor Plan                  │
│  ❌ Live Floor         ❌ Boxes & Allergens           │
│  ✅ Prescription Vault ✅ Returns                     │
│  ✅ Reels & Live       ✅ Ads                         │
│  ✅ AI Pricing         ✅ AI Copilot                  │
│  ✅ Promotions         ✅ Analytics                   │
│  ✅ Payouts            ✅ Inventory                   │
│  ✅ Reviews            ✅ Staff                       │
│  ✅ Import/Export      ✅ Global Shipping             │
│  ✅ Settings           ✅ Support                     │
│                                                      │
│  [💾 Save Changes]                                   │
└──────────────────────────────────────────────────────┘
```

---

## 9. Implementation Phases

### Phase 1: Foundation (এই কাজ)
| # | কাজ | ফাইল |
|---|------|------|
| 1 | `business-types.ts` config ফাইল তৈরি | `frontend/src/lib/config/business-types.ts` |
| 2 | `business_type` normalize (grocery→grocery_mart) | Backend handler + SQL migration |
| 3 | `merchant-nav.ts` config-driven refactor | `frontend/src/lib/components/merchant/merchant-nav.ts` |
| 4 | `register/+page.svelte` dynamic fields from config | Existing file edit |
| 5 | `/pharmacy/quick-register` → redirect | Existing file edit or new redirect page |
| 6 | Backend: validate business_type against allowed list | `backend/internal/modules/restaurant/handler.go` |
| 7 | DB tables: `business_type_feature_flags` + `merchant_feature_overrides` | SQL migration |
| 8 | Backend: Admin feature flag CRUD APIs | New handler + service |
| 9 | Backend: `/restaurants/my` → `enabled_features`/`disabled_features` include | Existing handler edit |
| 10 | Frontend: Sidebar reads admin flags from merchant profile | `merchant-nav.ts` + `merchant.svelte.ts` |
| 11 | Admin UI: `/admin/feature-management` পেজ | New admin page |

### Phase 2: Per-Type Features (পরবর্তীতে, আলাদা প্ল্যান)
- Pharmacy-specific pages
- Grocery-specific pages
- Cloud Kitchen as 4th type (if needed)

---

## 10. ভবিষ্যতে নতুন টাইপ যোগ করার ধাপ

ধরি পরবর্তীতে `electronics` টাইপ যোগ করতে চাই:

1. `business-types.ts`-এ নতুন entry:
```typescript
{
  id: 'electronics',
  labelEn: 'Electronics Store',
  labelBn: 'ইলেকট্রনিক্স স্টোর',
  icon: Monitor,
  registrationFields: [...],
  hiddenMenuPaths: ['/merchant/reservations', '/merchant/floor-live', ...],
  extraMenuItems: [],
  menuOverrides: { '/merchant/menu': { title: 'Products & Gadgets', titleBn: 'পণ্য ও গ্যাজেট' } }
}
```
2. Backend allowed list-এ `electronics` add
3. **ব্যস — আর কিছু লাগবে না!**

---

## সারসংক্ষেপ

| বিষয় | সিদ্ধান্ত |
|-------|----------|
| আর্কিটেকচার | Config-driven registry pattern |
| Existing pages | একই থাকবে, শুধু sidebar label/visibility পরিবর্তন |
| URL | Phase 1-এ একই (`/merchant/*`), Phase 2-এ নতুন পেজে namespaced |
| নতুন টাইপ যোগ | শুধু config entry — কোড পরিবর্তন লাগবে না |
| নতুন per-type পেজ | পরবর্তীতে আলাদা প্ল্যান |
| Registration | একটাই পথ: `/merchant/register` |
| `/pharmacy/quick-register` | Redirect to `/merchant/register?type=pharmacy` |
| Admin Feature Control | ২ স্তর: Type-level default + Per-merchant override |
| Feature Resolution | Merchant override → Type flag → Frontend config default |
| Admin UI | `/admin/feature-management` — toggle grid per type ও per merchant |
