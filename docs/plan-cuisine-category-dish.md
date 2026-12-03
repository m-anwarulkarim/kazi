# Cuisine → Category → Dish: সম্পূর্ণ আর্কিটেকচার ও UI/UX ইমপ্লিমেন্টেশন প্ল্যান

**Version:** 2.0 — Senior Engineer + Professional Designer Perspective  
**Date:** 2026-12-03  
**Status:** Plan (Pending Approval)

> **Supersedes:** User-এর initial plan draft (pasted content)। এটি refined ও enhanced version — codebase research-এর পর existing tables ও patterns-কে account করে।

---

## ভিশন ও ফিলোসফি

এই সিস্টেম একটি **3-tier taxonomy** তৈরি করে: **Cuisine → Category → Dish**

**ইউজারের জার্নি এভাবে হবে:**
> কাস্টমার "বাংলাদেশী" কুইজিন ট্যাপ করলো → "বিরিয়ানি" ক্যাটাগরি দেখলো → "কাচ্চি বিরিয়ানি (হাফ)" অর্ডার করলো

**ডিজাইন প্রিন্সিপল:**
1. **Progressive Disclosure** — একসাথে সব দেখানো নয়, ধাপে ধাপে drill-down
2. **Multi-Select Everywhere** — কুইজিন, ক্যাটাগরি সবখানে একাধিক সিলেক্ট
3. **Visual-First** — আইকন/ইমেজ দিয়ে ব্রাউজিং, টেক্সট সেকেন্ডারি
4. **Zero Dead-End** — সব ফিল্টার কম্বিনেশনে কিছু না পেলে "Clear Filters" + AI suggestion

---

## Existing Infrastructure (রিসার্চ ফাইন্ডিংস)

| Component | Status | Table/File |
|-----------|--------|------------|
| Global cuisine master list | ✅ EXISTS | `merchant_categories` table |
| Merchant ↔ cuisine M2M | ✅ EXISTS | `merchant_category_map` (merchant_id, category_id) |
| `/restaurants/cuisines` API | ✅ EXISTS | Alias → `GetMerchantCategories` in handler.go |
| CuisineRail on `/food` | ✅ EXISTS | Single-select pills (CuisineRail.svelte) |
| Admin CRUD for cuisines | ✅ EXISTS | Global Categories in admin/catalog/categories |
| Product category tree | ✅ EXISTS | `product_categories` with parent_id (migration 000115) |
| Merchant cuisine self-service | ❌ MISSING | No endpoint, no UI |
| Product ↔ cuisine M2M | ❌ MISSING | No `product_cuisines` table |
| Product multi-category | ❌ MISSING | Single `category_id` FK on `products` |
| Multi-select chips component | ❌ MISSING | No reusable component |
| Customer multi-cuisine filter | ❌ MISSING | CuisineRail is single-select |
| Category drill-down after cuisine | ❌ MISSING | No implementation |
| Dish form cuisine tag selector | ❌ MISSING | ProductForm has single category dropdown |

**Key Decision:** `merchant_categories` টেবিলই হলো আমাদের "cuisines" table — নতুন `cuisines` table বানানোর দরকার নেই। এতে `cover_url`, `color_hex`, `description`, `is_featured` ফিল্ড যোগ করে enhance করা হবে।

---

## পার্ট ১: ডাটাবেস আর্কিটেকচার

### ১.১ Enhance `merchant_categories` (Existing Cuisine Table)

```sql
-- Migration 000116_cuisine_enhancements.up.sql
ALTER TABLE merchant_categories
    ADD COLUMN IF NOT EXISTS cover_url    VARCHAR(500),
    ADD COLUMN IF NOT EXISTS description  TEXT,
    ADD COLUMN IF NOT EXISTS description_bn TEXT,
    ADD COLUMN IF NOT EXISTS color_hex    VARCHAR(7),
    ADD COLUMN IF NOT EXISTS is_featured  BOOLEAN NOT NULL DEFAULT false;

CREATE INDEX IF NOT EXISTS idx_mc_featured ON merchant_categories (is_featured) WHERE is_featured = true;
```

**কেন নতুন table নয়?**
- `merchant_categories` ইতোমধ্যে নাম, বাংলা নাম, slug, icon, sort_order, parent_id সব আছে
- `merchant_category_map` M2M ইতোমধ্যে আছে
- `/restaurants/cuisines` API ইতোমধ্যে কাজ করে
- শুধু কিছু ফিল্ড যোগ করলেই হবে — breaking change নেই

### ১.২ নতুন: `product_cuisines` (Dish ↔ Cuisine M2M)

```sql
CREATE TABLE product_cuisines (
    product_id  UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    cuisine_id  UUID NOT NULL REFERENCES merchant_categories(id) ON DELETE CASCADE,
    PRIMARY KEY (product_id, cuisine_id)
);

CREATE INDEX idx_product_cuisines_cuisine ON product_cuisines (cuisine_id);
CREATE INDEX idx_product_cuisines_product ON product_cuisines (product_id);
```

**কেন:** একটি ডিশ একাধিক কুইজিনে পড়তে পারে (যেমন: "চিকেন ফ্রাইড রাইস" → Chinese + Indo-Chinese)।

### ১.৩ নতুন: `product_category_links` (Dish ↔ Multiple Categories)

```sql
CREATE TABLE product_category_links (
    product_id  UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    category_id UUID NOT NULL REFERENCES product_categories(id) ON DELETE CASCADE,
    is_primary  BOOLEAN NOT NULL DEFAULT false,
    PRIMARY KEY (product_id, category_id)
);

CREATE INDEX idx_pcl_category ON product_category_links (category_id);
CREATE INDEX idx_pcl_product ON product_category_links (product_id);

-- Backfill: existing category_id → product_category_links
INSERT INTO product_category_links (product_id, category_id, is_primary)
SELECT id, category_id, true
FROM products
WHERE category_id IS NOT NULL
ON CONFLICT DO NOTHING;
```

**Migration Strategy:**
- `products.category_id` রাখা হবে (backward compat, `is_primary = true` fallback)
- Read path: `product_category_links` থেকে পড়া হবে
- Write path: উভয়েই লেখা হবে

### ১.৪ Optional: `cuisine_category_suggestions`

```sql
CREATE TABLE cuisine_category_suggestions (
    cuisine_id     UUID NOT NULL REFERENCES merchant_categories(id) ON DELETE CASCADE,
    category_name  VARCHAR(100) NOT NULL,
    category_name_bn VARCHAR(100),
    sort_order     INT NOT NULL DEFAULT 0,
    PRIMARY KEY (cuisine_id, category_name)
);
```

**কেন:** Admin "Bangladeshi" কুইজিনের সাথে suggested ক্যাটাগরি সেট করতে পারে। মার্চেন্ট কুইজিন সিলেক্ট করলে auto-suggest হিসেবে ক্যাটাগরি তৈরির অপশন দেখাবে।

---

## পার্ট ২: ব্যাকএন্ড API ডিজাইন (Go + Chi + GORM)

### ২.১ Admin — Enhanced Cuisine Management

Existing admin catalog_stores.go-তে নতুন/enhanced endpoints:

| Method | Route | Description |
|--------|-------|-------------|
| `GET` | `/admin/cuisines` | সব কুইজিন (enhanced fields সহ) |
| `POST` | `/admin/cuisines` | নতুন কুইজিন (cover, color, description সহ) |
| `PUT` | `/admin/cuisines/{id}` | কুইজিন আপডেট |
| `PATCH` | `/admin/cuisines/{id}/featured` | Featured toggle |
| `PUT` | `/admin/cuisines/reorder` | Bulk sort order update |

### ২.২ Merchant — Cuisine Self-Service (নতুন!)

| Method | Route | Description |
|--------|-------|-------------|
| `GET` | `/restaurants/my/cuisines` | আমার রেস্টুরেন্টের সিলেক্টেড কুইজিন |
| `PUT` | `/restaurants/my/cuisines` | কুইজিন সিলেক্ট/আপডেট `{cuisine_ids: [uuid]}` |

Implementation: `merchant_category_map` টেবিলে UPSERT।

### ২.৩ Product — Multi-Cuisine & Multi-Category

| Method | Route | Description |
|--------|-------|-------------|
| `PUT` | `/restaurants/my/products/{id}/cuisines` | ডিশের কুইজিন ট্যাগ সেট `{cuisine_ids: [uuid]}` |
| `PUT` | `/restaurants/my/products/{id}/categories` | ডিশের multiple ক্যাটাগরি সেট `{category_ids: [uuid], primary_id: uuid}` |

### ২.৪ Public — Enhanced Filtering

| Method | Route | Description |
|--------|-------|-------------|
| `GET` | `/restaurants/cuisines` | ✅ Already exists, enhance response with new fields |
| `GET` | `/restaurants?cuisines=id1,id2&categories=id3` | Multi-cuisine + category filter |
| `GET` | `/restaurants/{id}/menu?cuisine=id1` | রেস্টুরেন্টের মেনু, কুইজিন ফিল্টার সহ |

---

## পার্ট ৩: অ্যাডমিন প্যানেল UI/UX — Enhanced Cuisine Management

### ৩.১ `/admin/catalog/cuisines` — Dedicated Page

বর্তমানে cuisines "Global Categories" পেজের অংশ। একটি dedicated tab বা আলাদা পেজ বানানো হবে।

```
┌─────────────────────────────────────────────────────────────────┐
│  🍴 Cuisine Management                            [+ নতুন কুইজিন]│
│  মাস্টার কুইজিন তালিকা পরিচালনা করুন                              │
├─────────────────────────────────────────────────────────────────┤
│  📊 KPI Cards (3 col)                                           │
│  ┌────────────────┐  ┌────────────────┐  ┌────────────────┐    │
│  │ 🍴 মোট: 20    │  │ ✅ সক্রিয়: 18  │  │ ⭐ ফিচার্ড: 8  │    │
│  │ কুইজিন         │  │                │  │                │    │
│  └────────────────┘  └────────────────┘  └────────────────┘    │
├─────────────────────────────────────────────────────────────────┤
│  🔍 সার্চ...            [All ▼] [Active ▼] [Featured ▼]       │
├─────────────────────────────────────────────────────────────────┤
│  DRAG | PREVIEW | NAME | COLOR | MERCHANTS | STATUS | ACTIONS  │
│  ═════════════════════════════════════════════════════════════  │
│  ⠿ │ [🇧🇩 icon] │ Bangladeshi / বাংলাদেশী │ ██ #2E7D32 │ 45 │ ✅ │ ⚡☆✏️ │
│  ⠿ │ [🍜 icon] │ Chinese / চাইনিজ         │ ██ #E53935 │ 32 │ ✅ │ ⚡☆✏️ │
│  ⠿ │ [🍕 icon] │ Italian / ইতালিয়ান       │ ██ #FF6F00 │  8 │ ⚫ │ ⚡☆✏️ │
└─────────────────────────────────────────────────────────────────┘
```

### ৩.২ Cuisine Create/Edit Modal — Enhanced

```
┌──────────────────────────────────────────────────────────────┐
│  ✨ কুইজিন তৈরি / এডিট করুন                                  │
├──────────────────────────────────────────────────────────────┤
│                                                              │
│  ┌─────────────────────┐  ┌───────────────────────────────┐  │
│  │  Icon Upload         │  │  Cover Upload                 │  │
│  │  (200×200 WebP)      │  │  (800×400 WebP)               │  │
│  │  গোল আইকন — মোবাইলে │  │  ব্যানার — Discovery পেজে    │  │
│  │  সোয়াইপ রেইলে ব্যবহার│  │  হিরো সেকশনে ব্যবহার হবে    │  │
│  └─────────────────────┘  └───────────────────────────────┘  │
│                                                              │
│  ┌────────────────────┐  ┌────────────────────┐              │
│  │ Name (English) *   │  │ Name (বাংলা)       │              │
│  │ Bangladeshi        │  │ বাংলাদেশী          │              │
│  └────────────────────┘  └────────────────────┘              │
│                                                              │
│  ┌────────────────────┐  ┌────────────────────┐              │
│  │ Description        │  │ Description (বাংলা) │              │
│  │ Traditional...     │  │ ঐতিহ্যবাহী...      │              │
│  └────────────────────┘  └────────────────────┘              │
│                                                              │
│  ┌──────────┐  ┌──────────┐  ┌──────────────────────┐       │
│  │ Color Hex│  │Sort Order│  │ ☑ Featured on Home   │       │
│  │ #2E7D32 🎨│  │ 1       │  │                      │       │
│  └──────────┘  └──────────┘  └──────────────────────┘       │
│                                                              │
│  Live Preview:                                               │
│  ┌──────────────────────────────────────────┐                │
│  │  ┌────┐                                  │                │
│  │  │icon│ বাংলাদেশী    ← এভাবে দেখাবে     │                │
│  │  └────┘ 45টি রেস্টুরেন্ট                 │                │
│  └──────────────────────────────────────────┘                │
│                                                              │
│  ─── Suggested Categories (Optional) ──────────────────      │
│  মার্চেন্ট এই কুইজিন সিলেক্ট করলে নিচের ক্যাটাগরিগুলো       │
│  auto-suggest হবে:                                           │
│  ┌──────────────────────────────────────────────┐            │
│  │ বিরিয়ানি × │ কারি × │ ভর্তা × │ মিষ্টি ×   │ + Add      │
│  └──────────────────────────────────────────────┘            │
│                                                              │
│                 [বাতিল]  [💾 সংরক্ষণ করুন]                   │
└──────────────────────────────────────────────────────────────┘
```

**ডিজাইন ডিটেইলস:**
- **Drag & Drop Reorder**: টেবিলে ক্রম পরিবর্তন
- **Color Preview**: `color_hex` → লাইভ chip preview (ওই কালারে দেখাবে)
- **Icon/Cover Upload**: WebP, drag-drop zone, aspect ratio enforcement
- **Inline Toggle**: Active/Featured এ instant API call + optimistic UI
- **Merchant Count**: প্রতিটি কুইজিনে কতটি রেস্টুরেন্ট — query from `merchant_category_map`
- **Suggested Categories**: comma-separated input + chips

---

## পার্ট ৪: মার্চেন্ট প্যানেল UI/UX

### ৪.১ স্টোর Settings-এ Cuisine Selector Section

**লোকেশন:** `/merchant/settings` পেজে নতুন সেকশন যোগ

```
┌───────────────────────────────────────────────────────────────┐
│  🍴 আপনার রেস্টুরেন্টের কুইজিন                                │
│  কাস্টমাররা এই কুইজিন দেখে আপনাকে খুঁজে পাবে                  │
├───────────────────────────────────────────────────────────────┤
│                                                               │
│  🔍 কুইজিন খুঁজুন...                                          │
│                                                               │
│  Searchable Grid (3-col mobile, 4-col desktop):               │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐     │
│  │  🇧🇩      │  │  🍜      │  │  🍕      │  │  🌯      │     │
│  │বাংলাদেশী │  │ চাইনিজ   │  │ইতালিয়ান │  │ মুঘলাই   │     │
│  │  ✅       │  │  ✅       │  │  ☐       │  │  ☐       │     │
│  └──────────┘  └──────────┘  └──────────┘  └──────────┘     │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐     │
│  │  🍔      │  │  🍣      │  │  🥘      │  │  🌮      │     │
│  │ফাস্ট ফুড│  │জাপানিজ  │  │ ইন্ডিয়ান │  │মেক্সিকান│     │
│  │  ✅       │  │  ☐       │  │  ☐       │  │  ☐       │     │
│  └──────────┘  └──────────┘  └──────────┘  └──────────┘     │
│                                                               │
│  Selected (3/5):                                              │
│  ┌────────────────────────────────────────────────┐           │
│  │ 🇧🇩 বাংলাদেশী × │ 🍜 চাইনিজ × │ 🍔 ফাস্ট ফুড × │           │
│  └────────────────────────────────────────────────┘           │
│                                                               │
│  💡 কমপক্ষে ১টি ও সর্বোচ্চ ৫টি কুইজিন সিলেক্ট করুন            │
│                                                               │
│                              [💾 সংরক্ষণ করুন]                │
└───────────────────────────────────────────────────────────────┘
```

**UX বৈশিষ্ট্য:**
- **Aspect-square cards**: আইকন বড়, টেক্সট নিচে, সিলেক্ট = colored border + ✓
- **Search filter**: টাইপ করলে গ্রিড ফিল্টার
- **Selected chips**: removable, max 5 validation
- **Auto-save indicator**: সেভ → ✅ toast

### ৪.২ ডিশ ফর্ম — 3-Step Wizard (সুন্দরতম পার্ট!)

**লোকেশন:** `/merchant/menu/new` ও `/merchant/menu/{id}/edit`

বর্তমান ProductForm.svelte single-page form। এটিকে **3-Step Wizard** বানানো হবে:

```
  Step Indicator (Horizontal Progress):

  ● ━━━━━━ Cuisine ━━━━ ○ ━━━━ Category ━━━━ ○ ━━━━ Details
  ✅ কুইজিন              ② ক্যাটাগরি            ③ ডিশের তথ্য
```

#### Step 1: Cuisine Selection

```
┌──────────────────────────────────────────────────────────────┐
│  🍴 ধাপ ১: কোন কুইজিনে এই ডিশটি পড়ে?                       │
│  আপনার রেস্টুরেন্টের কুইজিন থেকে বেছে নিন                    │
├──────────────────────────────────────────────────────────────┤
│                                                              │
│  আপনার রেস্টুরেন্টের কুইজিন:                                  │
│                                                              │
│  ┌────────────┐  ┌────────────┐  ┌────────────┐             │
│  │    🇧🇩      │  │    🍜      │  │    🍔      │             │
│  │ বাংলাদেশী  │  │  চাইনিজ   │  │ ফাস্ট ফুড  │             │
│  │ ✅ Selected │  │  ☐ Tap    │  │  ☐ Tap    │             │
│  └────────────┘  └────────────┘  └────────────┘             │
│                                                              │
│  ⬆️ ট্যাপ করলে: border-2 border-violet-500 + scale(1.03)    │
│  + checkmark fade-in animation                               │
│                                                              │
│  💡 একাধিক কুইজিন সিলেক্ট করতে পারবেন                       │
│  (যেমন: "ফ্রাইড রাইস" → Chinese + Indo-Chinese)             │
│                                                              │
│  ⚡ মাত্র ১টি কুইজিন থাকলে auto-select → Jump to Step 2    │
│                                                              │
│                                   [পরবর্তী ধাপ →]           │
└──────────────────────────────────────────────────────────────┘
```

#### Step 2: Category Selection (Multi-Select Tree)

```
┌──────────────────────────────────────────────────────────────┐
│  📂 ধাপ ২: কোন ক্যাটাগরিতে এই ডিশ দেখাবে?                   │
│  একাধিক ক্যাটাগরি সিলেক্ট করতে পারবেন                        │
├──────────────────────────────────────────────────────────────┤
│                                                              │
│  🔍 ক্যাটাগরি খুঁজুন...                                       │
│                                                              │
│  ☑️ Main Dish / মূল খাবার                                    │
│    └ ☐ বিরিয়ানি                                              │
│    └ ☐ কারি                                                  │
│    └ ☐ ভাত পদ                                                │
│  ☐ Chef's Special / শেফ স্পেশাল                              │
│  ☐ Combo Meals / কম্বো                                       │
│  ☑️ Appetizer / অ্যাপেটাইজার                                 │
│  ☐ Dessert / মিষ্টি                                          │
│                                                              │
│  Selected:                                                   │
│  ┌────────────────────────────────────────────┐              │
│  │ 🏷 Main Dish ⭐ (Primary) │ 🏷 Appetizer × │              │
│  └────────────────────────────────────────────┘              │
│                                                              │
│  ⭐ = Primary Category (মেনুতে প্রধান অবস্থান)                │
│  First selected = auto primary, ⭐ ক্লিকে change             │
│                                                              │
│  ┌────────────────────────────────────┐                      │
│  │ + নতুন ক্যাটাগরি তৈরি করুন (Quick) │                      │
│  └────────────────────────────────────┘                      │
│                                                              │
│  [← আগের ধাপ]                     [পরবর্তী ধাপ →]           │
└──────────────────────────────────────────────────────────────┘
```

#### Step 3: Dish Details

```
┌──────────────────────────────────────────────────────────────┐
│  📝 ধাপ ৩: ডিশের বিবরণ                                      │
├──────────────────────────────────────────────────────────────┤
│                                                              │
│  📸 ডিশের ছবি (drag-to-reorder, first = primary)            │
│  ┌─────┐ ┌─────┐ ┌─────┐ ┌─────┐                           │
│  │ img │ │ img │ │ img │ │  +  │                           │
│  └─────┘ └─────┘ └─────┘ └─────┘                           │
│                                                              │
│  Name (English) *              Name (বাংলা)                  │
│  ┌────────────────────┐       ┌────────────────────┐         │
│  │ Kacchi Biryani     │       │ কাচ্চি বিরিয়ানি    │         │
│  └────────────────────┘       └────────────────────┘         │
│                                                              │
│  Description                   Description (বাংলা)           │
│  ┌────────────────────┐       ┌────────────────────┐         │
│  │ Authentic Basmati  │       │ আসল বাসমতি...      │         │
│  └────────────────────┘       └────────────────────┘         │
│                                                              │
│  Price (৳) *    Compare Price   Prep Time (মিনিট)           │
│  ┌─────────┐    ┌─────────┐    ┌─────────┐                  │
│  │ 350     │    │ 450     │    │ 25      │                  │
│  └─────────┘    └─────────┘    └─────────┘                  │
│                                                              │
│  Dietary Tags:                                               │
│  ☐ Halal  ☐ Vegan  ☐ Spicy  ☐ Gluten-Free  ☐ Nut-Free     │
│                                                              │
│  Variants & Addons (Expandable accordion, existing pattern)  │
│                                                              │
│  ─── Summary Preview ──────────────────────────              │
│  কুইজিন: 🇧🇩 বাংলাদেশী, 🍜 মুঘলাই                          │
│  ক্যাটাগরি: Main Dish ⭐, Chef's Special                    │
│  ──────────────────────────────────────────                  │
│                                                              │
│  [← আগের ধাপ]              [💾 ডিশ সংরক্ষণ করুন]           │
└──────────────────────────────────────────────────────────────┘
```

### ৪.৩ Merchant Menu List — Cuisine Filter Bar

**লোকেশন:** `/merchant/menu`

```
  Filter Bar:
  [All Cuisines ▼] [All Categories ▼] [🔍 Search...]

  Quick Tabs:
  ● সব │ 🇧🇩 বাংলাদেশী │ 🍜 চাইনিজ │ 🍔 ফাস্ট ফুড
```

---

## পার্ট ৫: কাস্টমার ফ্রন্টেন্ড UI/UX (সবচেয়ে গুরুত্বপূর্ণ!)

### ৫.১ ফুড হোমপেজ (`/food`) — Enhanced Cuisine Discovery

বর্তমান CuisineRail single-select। নতুন ডিজাইন:

#### Mobile — Circular Icon Swipe Rail

```
  🍴 জনপ্রিয় কুইজিন

  ◄ ┌───┐ ┌───┐ ┌───┐ ┌───┐ ┌───┐ ┌───┐ ┌───┐ ►
    │🇧🇩 │ │🍜│ │🍕│ │🌯│ │🍔│ │🍣│ │🥘│
    │   │ │   │ │   │ │   │ │   │ │   │ │   │
    │বাং│ │চাই│ │ইতা│ │মুঘ│ │ফাস│ │জাপ│ │ইন্ড│
    │45 │ │32 │ │18 │ │28 │ │56 │ │12 │ │38 │
    └───┘ └───┘ └───┘ └───┘ └───┘ └───┘ └───┘
      ✅                                  → scroll
```

#### Desktop — 2-Row Grid with Counts

```
  🍴 জনপ্রিয় কুইজিন                             সব দেখুন →

  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐
  │  [icon]  │ │  [icon]  │ │  [icon]  │ │  [icon]  │ │  [icon]  │
  │বাংলাদেশী│ │ চাইনিজ   │ │ইতালিয়ান │ │ মুঘলাই   │ │ ফাস্ট ফুড│
  │ 45টি ★   │ │ 32টি     │ │ 18টি     │ │ 28টি     │ │ 56টি     │
  └──────────┘ └──────────┘ └──────────┘ └──────────┘ └──────────┘
```

**ডিজাইন স্পেসিফিকেশন:**
- **Circle Icon**: 72×72 mobile, 88×88 desktop, `ring-2 ring-offset-2` on select
- **Gradient BG**: cuisine `color_hex` → subtle gradient `from-{color}/10`
- **Count Badge**: "45টি" ছোট টেক্সট
- **Multi-Select**: ট্যাপ = toggle, একাধিক সিলেক্ট
- **Active Indicator**: selected = gradient dot below + name bold + ring
- **Shimmer**: 8 circle skeletons while loading

### ৫.২ Cuisine → Category Drill-Down

কুইজিন সিলেক্ট করলে নিচে slide-in:

```
  Active Filters:
  ┌─────────────────┐ ┌──────────┐
  │ 🇧🇩 বাংলাদেশী × │ │ 🍜 মুঘলাই ×│  [সব মুছুন]
  └─────────────────┘ └──────────┘

  📂 ক্যাটাগরি ফিল্টার:
  Pill Bar (horizontal scroll):
  [সব] [🍚 বিরিয়ানি ✓] [🍛 কারি] [🫕 ভর্তা] [🍮 মিষ্টি] ...

  Sub-categories (Collapsible under parent):
    বিরিয়ানি ▼
    ├ কাচ্চি বিরিয়ানি (12)
    ├ তেহারি (8)
    └ পোলাও (5)
```

**Key UX:**
- শুধু সিলেক্টেড কুইজিনের সাথে মিলে এমন ক্যাটাগরি দেখাবে (API-driven intersection)
- Multi-select pills: একাধিক ক্যাটাগরি ট্যাপ
- Parent pill → expand children inline
- Result count per category: "(12)" suffix

### ৫.৩ Matching Results — Restaurant & Dish Cards

```
  📊 ১২টি রেস্টুরেন্ট পাওয়া গেছে
  Sort: [জনপ্রিয় ▼] [নিকটতম] [রেটিং] [ডেলিভারি টাইম]

  ┌──────────────────────────────────────────────────┐
  │ 📸 Cover Image                    ❤️              │
  │                                                  │
  │ Kacchi Bhai - Dhanmondi       ⭐ 4.8 (2.3k)     │
  │ 🇧🇩 বাংলাদেশী • 🍜 মুঘলাই     🕐 25-35 min      │
  │ ─────────────────────────────────────────────    │
  │ Matching Dishes (mini horizontal scroll):        │
  │ ┌──────┐ ┌──────┐ ┌──────┐                      │
  │ │🍛 img │ │🍛 img │ │🍛 img │                      │
  │ │কাচ্চি │ │তেহারি │ │মুঘলাই │                      │
  │ │৳350  │ │৳280  │ │৳420  │                      │
  │ └──────┘ └──────┘ └──────┘                      │
  └──────────────────────────────────────────────────┘
```

**UX ইনোভেশন:**
- **Matching Dishes Preview**: ফিল্টার ম্যাচ করা ডিশগুলো restaurant card-এ mini horizontal scroll — কাস্টমার কার্ডেই ডিশ দেখতে পাবে!
- **Cuisine Badges**: restaurant card-এ ছোট কুইজিন ট্যাগ
- **Dynamic Sort**: relevance by filter match count
- **Infinite Scroll**: intersection observer

### ৫.৪ রেস্টুরেন্ট মেনু পেজ (`/restaurants/[id]`) — Enhanced

```
  Cuisine Quick Filter (যদি ২+ কুইজিন):
  [সব] [🇧🇩 বাংলাদেশী ✓] [🍜 চাইনিজ]

  Category Tabs (existing, enhanced):
  [সব] [Main Dish] [↳ বিরিয়ানি] [↳ কারি] [Appetizer] [Dessert]

  ════════════════════════════════════════════
  বিরিয়ানি (4 items)
  ┌──────┐ ┌──────┐ ┌──────┐ ┌──────┐
  │ dish │ │ dish │ │ dish │ │ dish │
  └──────┘ └──────┘ └──────┘ └──────┘
```

### ৫.৫ মোবাইল Bottom Sheet ফিল্টার

```
  ═══ (drag handle)

  🔎 ফিল্টার

  ── কুইজিন ──
  Grid of cuisine icons (3-col, multi-select)

  ── ক্যাটাগরি ──
  Collapsible tree checkboxes

  ── সর্টিং ──
  ◉ জনপ্রিয় ○ রেটিং ○ দাম

  ── দামের সীমা ──
  ৳০ ════╤════╤════ ৳2000
         ▲    ▲
        min  max

  [ফিল্টার মুছুন]  [১২টি দেখুন]
```

---

## পার্ট ৬: Advanced UX Features

### ৬.১ Smart Cuisine Auto-Tag (AI-Assisted)

ডিশের নাম থেকে কুইজিন suggest:
- "Pad Thai" → suggest: Thai
- "কাচ্চি বিরিয়ানি" → suggest: Bangladeshi, Mughlai
- "Chicken Manchurian" → suggest: Chinese, Indo-Chinese

Existing AI module (`ai/nlp_support.go`) extend।

### ৬.২ Cuisine Discovery Page (`/cuisines/[slug]`)

```
  Hero Banner (cover_url + gradient overlay from color_hex)
  "বাংলাদেশী কুইজিন" — ঐতিহ্যবাহী বাংলার স্বাদ

  📂 ক্যাটাগরি: [বিরিয়ানি] [কারি] [ভর্তা] [মিষ্টি]...
  🏪 টপ রেস্টুরেন্ট: Kacchi Bhai, Star Kabab...
  🔥 ট্রেন্ডিং ডিশ: কাচ্চি, তেহারি, ইলিশ ভাজি...
```

### ৬.৩ Zero-Result Smart Fallback

```
  😕 "মুঘলাই + মিষ্টি" তে কোনো ডিশ পাওয়া যায়নি

  💡 আপনি চেষ্টা করতে পারেন:
  • শুধু "মুঘলাই" দিয়ে খুঁজুন (45টি রেজাল্ট)
  • "বাংলাদেশী + মিষ্টি" (12টি রেজাল্ট)
  • [সব ফিল্টার মুছুন]

  🤖 AI সাজেশন: ফিরনি, জর্দা, লাচ্ছা সেমাই
```

### ৬.৪ URL-as-State (Shareable Filters)

```
/food?cuisines=bangladeshi,mughlai&categories=biryani&sort=rating
```
- শেয়ারযোগ্য লিংক
- Back button = filter restore
- SEO-friendly

### ৬.৫ Skeleton & Micro-Interactions

| Element | Animation |
|---------|-----------|
| Cuisine Icon hover | `scale(1.08)` + subtle shadow lift |
| Cuisine select | Checkmark fade-in + ring pulse |
| Category pill select | Background fill slide from left |
| Filter clear | Chips shrink + fade out |
| Results update | Stagger fade-in (50ms delay per card) |
| Zero results | Bounce-in emoji + suggestion slide-up |
| Loading | Shimmer skeleton matching card layout |

---

## পার্ট ৭: Implementation Phases

### Phase 1: Foundation (Migration + Admin Enhancement)
1. Migration 000116: enhance `merchant_categories` + create `product_cuisines`, `product_category_links`, `cuisine_category_suggestions`
2. Backend: Cuisine model update, enhanced admin handlers
3. Admin UI: Dedicated cuisines management (enhanced modal with cover, color, description, suggested categories)
4. Seed: 20টি ডিফল্ট কুইজিন (cover_url, color_hex সহ)

### Phase 2: Merchant Integration
5. Backend: `PUT /restaurants/my/cuisines` endpoint
6. Merchant Settings: Cuisine selector section (searchable grid + chips)
7. Backend: `PUT /restaurants/my/products/{id}/cuisines` ও `/categories` endpoints
8. Merchant Dish Form: 3-step wizard (cuisine → category → details)

### Phase 3: Customer Experience
9. Food Homepage: Enhanced CuisineRail (multi-select, icons, counts, from real API data)
10. Category Drill-Down & Filter System
11. Restaurant Detail: Cuisine filter in menu tabs
12. Mobile Bottom Sheet ফিল্টার

### Phase 4: Polish & Discovery
13. Cuisine Discovery Page (`/cuisines/[slug]`)
14. AI auto-tag suggestion (from dish name → cuisine)
15. Zero-result smart suggestions
16. URL-as-state filter sharing
17. Performance: lazy load, intersection observer, Redis caching
18. Matching dishes preview in restaurant cards

---

## পার্ট ৮: Default Cuisine Seed Data

| # | English | বাংলা | Color | Priority |
|---|---------|-------|-------|----------|
| 1 | Bangladeshi | বাংলাদেশী | #2E7D32 | 1 |
| 2 | Mughlai | মুঘলাই | #6A1B9A | 2 |
| 3 | Chinese | চাইনিজ | #E53935 | 3 |
| 4 | Indian | ইন্ডিয়ান | #FF6F00 | 4 |
| 5 | Fast Food | ফাস্ট ফুড | #FDD835 | 5 |
| 6 | Thai | থাই | #00897B | 6 |
| 7 | Italian | ইতালিয়ান | #43A047 | 7 |
| 8 | Japanese | জাপানিজ | #EC407A | 8 |
| 9 | Korean | কোরিয়ান | #5C6BC0 | 9 |
| 10 | Turkish | তুর্কিশ | #8D6E63 | 10 |
| 11 | Arabic | আরবিক | #FFB300 | 11 |
| 12 | Mexican | মেক্সিকান | #EF6C00 | 12 |
| 13 | Indo-Chinese | ইন্দো-চাইনিজ | #D84315 | 13 |
| 14 | Continental | কন্টিনেন্টাল | #1565C0 | 14 |
| 15 | BBQ & Grill | বিবিকিউ ও গ্রিল | #BF360C | 15 |
| 16 | Seafood | সি ফুড | #0097A7 | 16 |
| 17 | Dessert & Bakery | মিষ্টি ও বেকারি | #F48FB1 | 17 |
| 18 | Healthy & Diet | হেলদি ও ডায়েট | #66BB6A | 18 |
| 19 | Beverages | পানীয় | #42A5F5 | 19 |
| 20 | Street Food | স্ট্রিট ফুড | #FF7043 | 20 |

---

## পার্ট ৯: Performance ও Security

### Performance
- **Cuisine list**: Redis 5-min TTL (admin change → invalidate)
- **Restaurant filter**: Composite index on `merchant_category_map` + `merchants.status`
- **Lazy images**: `loading="lazy"` + WebP + srcset for icon/cover
- **Virtualized lists**: intersection observer for infinite scroll
- **Bundle**: cuisine components lazy-loaded after hero paint

### Security
- **Admin only**: Cuisine CRUD শুধু admin role
- **Merchant**: শুধু নিজের restaurant-এর cuisine set করতে পারবে
- **Input validation**: cuisine_id UUID verify, max 10 cuisines per merchant, max 5 cuisines per product
- **Rate limiting**: cuisine update max 10 req/min per merchant
- **Image upload**: WebP only, max 2MB, sanitize filename

---

## সারসংক্ষেপ

এই প্ল্যান বাস্তবায়ন করলে:
1. ✅ কাস্টমাররা কুইজিন → ক্যাটাগরি → ডিশ ধাপে ধাপে ব্রাউজ করতে পারবে
2. ✅ মার্চেন্টরা সহজেই তাদের কুইজিন ট্যাগ ও মাল্টি-ক্যাটাগরি সেট করতে পারবে
3. ✅ অ্যাডমিন পুরো কুইজিন ট্যাক্সোনমি নিয়ন্ত্রণ করতে পারবে
4. ✅ ডিশ একাধিক কুইজিন ও ক্যাটাগরিতে দেখাবে — discovery বাড়বে
5. ✅ শেয়ারযোগ্য ফিল্টার URL — মার্কেটিং ও SEO-তে সাহায্য
6. ✅ AI-assisted tagging — মার্চেন্টের কাজ সহজ হবে
7. ✅ Zero dead-end UX — কোনো ফিল্টারে ০ রেজাল্ট পেলেও সাজেশন দেবে
8. ✅ Existing infrastructure reuse — `merchant_categories` ও `merchant_category_map` enhance করা, নতুন table minimize
