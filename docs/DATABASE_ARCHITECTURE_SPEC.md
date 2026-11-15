# ডেটাবেস আর্কিটেকচার ও স্কিমা স্পেসিফিকেশন (Database Blueprint)
## অন-ডিমান্ড ফুড, গ্রোসারি ও হাইব্রিড কুরিয়ার সুপার-অ্যাপ প্ল্যাটফর্ম

> **ডকুমেন্ট টাইপ:** কমপ্লিট রিলেশনাল, স্প্যাশিয়াল ও ইন-মেমোরি ডেটাবেস ডিজাইন  
> **প্রযুক্তি:** PostgreSQL + PostGIS (প্রাইমারি) + Redis (ক্যাশ ও জিও) + GORM (Go ORM)  
> **সংস্করণ:** ১.০ (ফাইনাল)  
> **সংরক্ষিত ফাইল পাথ:** `d:\anwarul karim\Kazi\DATABASE_ARCHITECTURE_SPEC.md`  

---

## ১. ডেটাবেস আর্কিটেকচার ওভারভিউ (Hybrid Data Engine)

আমাদের প্ল্যাটফর্মের ডেটাবেস সিস্টেম মূলত **৩টি বিশেষায়িত লেয়ারের** সমন্বয়ে গঠিত:

```
┌────────────────────────────────────────────────────────────────────────┐
│                          ১. ইন-মেমোরি লেয়ার (Redis)                    │
│   - লাইভ রাইডার GPS কোঅর্ডিনেটস (GEOADD / GEORADIUS)                   │
│   - জনপ্রিয় রেস্তোরাঁ ও মেনু ক্যাশ (মিলিসেকেন্ড রেসপন্স)               │
│   - ওটিপি (OTP) ও সেশন টোকেন ব্লকলিস্ট (২ মিনিট TTL)                   │
└───────────────────────────────────┬────────────────────────────────────┘
                                    │ (নতুন অর্ডার ও পারসিস্টেন্ট ডেটা)
┌───────────────────────────────────▼────────────────────────────────────┐
│                    ২. রিলেশনাল লেয়ার (PostgreSQL + GORM)               │
│   - ACID ট্রানজাকশন (ইউজার, রেস্তোরাঁ, খাবার, অর্ডার, পেমেন্ট ও ইনভয়েস) │
│   - ডাবল-এন্ট্রি ফাইন্যান্সিয়াল ওয়ালেট লেজার                           │
└───────────────────────────────────┬────────────────────────────────────┘
                                    │
┌───────────────────────────────────▼────────────────────────────────────┐
│                  ৩. জিও-স্প্যাশিয়াল লেয়ার (PostGIS)                  │
│   - ডেলিভারি জোন পলিগন (Geofencing Polygon Zones)                      │
│   - ৫ কিলোমিটার ব্যাসার্ধের ভেতর ওপেন রেস্তোরাঁ ফিল্টারিং              │
└────────────────────────────────────────────────────────────────────────┘
```

---

## ২. কোর ডেটাবেস টেবিলসমূহ ও স্কিমা ডিজাইন (Core Entities)

একটি সম্পূর্ণ সুপার-অ্যাপ পরিচালনার জন্য **৯টি প্রধান টেবিল গ্রুপ** থাকবে:

---

### গ্রুপ ১: ইউজার, রোল ও সিকিউরিটি (`users`, `addresses`)

#### ১. `users` টেবিল
| কলাম | টাইপ | বিবরণ |
| :--- | :--- | :--- |
| `id` | `BIGSERIAL (PK)` | ইউনিক ইউজার আইডি |
| `full_name` | `VARCHAR(100)` | ইউজারের পুরো নাম |
| `phone` | `VARCHAR(20) UNIQUE` | মোবাইল নম্বর (লগইনের প্রাইমারি কি) |
| `email` | `VARCHAR(100) UNIQUE` | ইমেইল অ্যাড্রেস |
| `password_hash` | `VARCHAR(255)` | Bcrypt এনক্রিপ্টেড পাসওয়ার্ড (মার্চেন্ট ও অ্যাডমিনের জন্য) |
| `role` | `VARCHAR(20)` | `CUSTOMER`, `MERCHANT`, `RIDER`, `ADMIN` |
| `avatar_url` | `VARCHAR(255)` | প্রোফাইল ছবি (Cloudflare R2) |
| `is_active` | `BOOLEAN` | অ্যাকাউন্ট সক্রিয় কিনা |
| `is_verified` | `BOOLEAN` | ফোন নম্বর ভেরিফাইড কিনা |
| `created_at`, `updated_at`, `deleted_at` | `TIMESTAMPTZ` | টাইমস্ট্যাম্প ও সফট ডিলিট |

#### ২. `addresses` টেবিল (কাস্টমারের সেভ করা ঠিকানা)
| কলাম | টাইপ | বিবরণ |
| :--- | :--- | :--- |
| `id` | `BIGSERIAL (PK)` | ঠিকানা আইডি |
| `user_id` | `BIGINT (FK)` | কোন ইউজারের ঠিকানা |
| `label` | `VARCHAR(50)` | `Home`, `Work`, `Parents`, `Other` |
| `address_line` | `TEXT` | বাসার নম্বর, রোড, এলাকা |
| `latitude` | `DOUBLE PRECISION` | অক্ষাংশ (GPS Latitude) |
| `longitude` | `DOUBLE PRECISION` | দ্রাঘিমাংশ (GPS Longitude) |
| `location` | `GEOMETRY(Point, 4326)` | PostGIS স্প্যাশিয়াল পয়েন্ট (দূরত্ব হিসাবের জন্য) |
| `delivery_note` | `VARCHAR(255)` | রাইডারের জন্য বিশেষ নির্দেশনা (যেমন: "৪র্থ তলা") |
| `is_default` | `BOOLEAN` | ডিফল্ট ঠিকানা কিনা |

---

### গ্রুপ ২: রেস্তোরাঁ ও মেনু ক্যাটালগ (`restaurants`, `categories`, `menu_items`, `item_addons`)

#### ৩. `restaurants` টেবিল
| কলাম | টাইপ | বিবরণ |
| :--- | :--- | :--- |
| `id` | `BIGSERIAL (PK)` | রেস্তোরাঁ আইডি |
| `owner_id` | `BIGINT (FK)` | রেস্তোরাঁ মালিকের ইউজার আইডি |
| `name` | `VARCHAR(150)` | রেস্তোরাঁর নাম |
| `slug` | `VARCHAR(150) UNIQUE`| এসইও ফ্রেন্ডলি ইউআরএল (যেমন: `kacchi-bhai-dhanmondi`) |
| `banner_url` | `VARCHAR(255)` | কভার ব্যানার ছবি |
| `logo_url` | `VARCHAR(255)` | লোগো ছবি |
| `latitude`, `longitude` | `DOUBLE PRECISION` | রেস্তোরাঁর অবস্থান |
| `location` | `GEOMETRY(Point, 4326)` | PostGIS লোকেশন |
| `zone_id` | `BIGINT (FK)` | কোন ডেলিভারি জোনের আওতায় |
| `commission_rate` | `DECIMAL(5,2)` | প্ল্যাটফর্ম কমিশন (যেমন: `15.00`%) |
| `avg_prep_time` | `INT` | গড় রান্নার সময় (মিনিট) |
| `is_busy` | `BOOLEAN` | রাশ আওয়ার মোড অন কিনা (+১৫ মিনিট যোগ হবে) |
| `is_active` | `BOOLEAN` | রেস্তোরাঁ খোলা নাকি সাময়িক বন্ধ |
| `status` | `VARCHAR(20)` | `PENDING_APPROVAL`, `APPROVED`, `SUSPENDED` |

#### ৪. `menu_items` টেবিল (খাবারের তালিকা)
| কলাম | টাইপ | বিবরণ |
| :--- | :--- | :--- |
| `id` | `BIGSERIAL (PK)` | খাবারের আইডি |
| `restaurant_id` | `BIGINT (FK)` | কোন রেস্তোরাঁর খাবার |
| `category_id` | `BIGINT (FK)` | ক্যাটাগরি (Appetizer, Main, Drink) |
| `name` | `VARCHAR(150)` | খাবারের নাম |
| `description` | `TEXT` | খাবারের বিবরণ |
| `image_url` | `VARCHAR(255)` | খাবারের ছবি |
| `base_price` | `DECIMAL(10,2)` | মূল দাম |
| `discount_price`| `DECIMAL(10,2)` | অফার মূল্য (যদি থাকে) |
| `is_available` | `BOOLEAN` | ইনস্ট্যান্ট আউট-অব-স্টক সুইচ (In/Out of Stock) |
| `food_type` | `VARCHAR(20)` | `HALAL`, `VEG`, `NON_VEG` |

#### ৫. `item_addons` টেবিল (খাবারের ভ্যারিয়েন্ট ও এক্সট্রা টপিংস)
| কলাম | টাইপ | বিবরণ |
| :--- | :--- | :--- |
| `id` | `BIGSERIAL (PK)` | অ্যাড-অন আইডি |
| `menu_item_id` | `BIGINT (FK)` | কোন খাবারের সাথে যুক্ত |
| `addon_group` | `VARCHAR(100)` | গ্রুপ নাম (যেমন: "Size", "Extra Toppings") |
| `name` | `VARCHAR(100)` | অ্যাড-অনের নাম (যেমন: "Large", "Extra Cheese") |
| `price` | `DECIMAL(10,2)` | অতিরিক্ত দাম (যেমন: `40.00`) |
| `is_required` | `BOOLEAN` | নেওয়া বাধ্যতামূলক কিনা (রেডিও বনাম চেকবক্স) |

---

### গ্রুপ ৩: ফুড ও পার্সেল অর্ডার ম্যানেজমেন্ট (`orders`, `order_items`)

#### ৬. `orders` টেবিল
| কলাম | টাইপ | বিবরণ |
| :--- | :--- | :--- |
| `id` | `BIGSERIAL (PK)` | অর্ডার আইডি |
| `order_number` | `VARCHAR(50) UNIQUE`| মানবপাঠ্য অর্ডার কোড (যেমন: `ORD-202611-1024`) |
| `customer_id` | `BIGINT (FK)` | কাস্টমার ইউজার আইডি |
| `restaurant_id`| `BIGINT (FK, NULL)` | রেস্তোরাঁ আইডি (পার্সেল অর্ডারে নাল থাকবে) |
| `rider_id` | `BIGINT (FK, NULL)` | কোন রাইডার ডেলিভারি দিচ্ছে |
| `order_type` | `VARCHAR(20)` | `FOOD`, `GROCERY`, `PARCEL_P2P`, `COURIER_3PL` |
| `status` | `VARCHAR(30)` | অর্ডারের লাইফসাইকেল স্ট্যাটাস (নিচে বিস্তারিত) |
| `items_total` | `DECIMAL(10,2)` | খাবারের মোট দাম |
| `delivery_fee` | `DECIMAL(10,2)` | ডেলিভারি চার্জ |
| `platform_fee` | `DECIMAL(10,2)` | প্ল্যাটফর্ম সার্ভিস ফি |
| `discount_amount`| `DECIMAL(10,2)` | কুপন বা প্রোমো ছাড় |
| `rider_tip` | `DECIMAL(10,2)` | রাইডারকে দেওয়া বকশিশ |
| `grand_total` | `DECIMAL(10,2)` | কাস্টমারের প্রদেয় সর্বমোট টাকা |
| `payment_method`| `VARCHAR(20)` | `CASH_ON_DELIVERY`, `BKASH`, `NAGAD`, `CARD`, `WALLET` |
| `payment_status`| `VARCHAR(20)` | `UNPAID`, `PAID`, `REFUNDED` |
| `handover_pin` | `VARCHAR(4)` | রেস্তোরাঁ থেকে পিক-আপের ৪ ডিজিট পিন |
| `delivery_otp` | `VARCHAR(4)` | কাস্টমারকে হস্তান্তরের ৪ ডিজিট ওটিপি |
| `prep_time_minutes`| `INT` | রেস্তোরাঁর নির্ধারণ করা রান্নার সময় |
| `delivery_lat`, `delivery_lng` | `DOUBLE PRECISION` | ডেলিভারির গন্তব্য কোঅর্ডিনেট |

#### ৭. অর্ডারের স্টেট মেশিন (Order Lifecycle Finite State Machine)
```text
PLACED ➔ ACCEPTED_BY_REST ➔ PREPARING ➔ READY_FOR_PICKUP ➔ RIDER_ASSIGNED ➔ PICKED_UP ➔ DELIVERED
   │              │
   ▼              ▼
CANCELLED     CANCELLED
```

---

### গ্রুপ ৪: হাইব্রিড কুরিয়ার ও পার্সেল (`parcels`, `courier_consignments`)

#### ৮. `courier_consignments` টেবিল (Steadfast / Pathao থার্ড-পার্টি কুরিয়ার)
| কলাম | টাইপ | বিবরণ |
| :--- | :--- | :--- |
| `id` | `BIGSERIAL (PK)` | কনসাইনমেন্ট আইডি |
| `order_id` | `BIGINT (FK)` | কোন অর্ডারের পার্সেল |
| `courier_name` | `VARCHAR(50)` | `STEADFAST`, `PATHAO`, `REDX` |
| `tracking_code`| `VARCHAR(100)` | কুরিয়ারের ট্র্যাকিং নম্বর |
| `consignment_id`| `VARCHAR(100)` | কুরিয়ারের সার্ভার আইডি |
| `courier_status`| `VARCHAR(50)` | `PENDING`, `IN_TRANSIT`, `DELIVERED`, `RETURNED` |
| `cod_amount` | `DECIMAL(10,2)` | কুরিয়ারের কাস্টমার থেকে আদায়যোগ্য টাকা |
| `courier_charge`| `DECIMAL(10,2)` | কুরিয়ারের ডেলিভারি সার্ভিস চার্জ |

---

### গ্রুপ ৫: ফাইন্যান্স, ওয়ালেট ও ডাবল-এন্ট্রি লেজার (`wallets`, `wallet_transactions`)

#### ৯. `wallet_transactions` টেবিল (অর্থের নিখুঁত হিসাব)
| কলাম | টাইপ | বিবরণ |
| :--- | :--- | :--- |
| `id` | `BIGSERIAL (PK)` | ট্রানজাকশন আইডি |
| `user_id` | `BIGINT (FK)` | কাস্টমার, রাইডার বা রেস্তোরাঁ ওনার |
| `amount` | `DECIMAL(12,2)` | টাকার পরিমাণ |
| `type` | `VARCHAR(10)` | `CREDIT` (ব্যালেন্স যোগ), `DEBIT` (ব্যালেন্স বিয়োগ) |
| `source` | `VARCHAR(50)` | `ORDER_PAY`, `COMMISSION_CUT`, `RIDER_PAYOUT`, `COD_COLLECTED`, `REFUND` |
| `reference_id` | `VARCHAR(100)` | সংশ্লিষ্ট অর্ডার বা ট্রানজাকশন নম্বর |
| `balance_after`| `DECIMAL(12,2)` | এই লেনদেনের পর বর্তমান ওয়ালেট ব্যালেন্স |
| `created_at` | `TIMESTAMPTZ` | লেনদেনের সঠিক সময় |

---

### গ্রুপ ৬: জিওফেন্সিং জোন ও সার্জ প্রাইসিং (`zones`, `surge_rules`)

#### ১০. `zones` টেবিল (Geofencing Polygon)
| কলাম | টাইপ | বিবরণ |
| :--- | :--- | :--- |
| `id` | `BIGSERIAL (PK)` | জোন আইডি |
| `name` | `VARCHAR(100)` | জোনের নাম (ধানমন্ডি, উত্তরা, গুলশান) |
| `boundary` | `GEOMETRY(Polygon, 4326)` | ম্যাপে ড্র করা সীমানা পলিগন |
| `base_delivery_fee`| `DECIMAL(10,2)`| এই জোনের সর্বনিম্ন ডেলিভারি চার্জ |
| `per_km_fee` | `DECIMAL(10,2)` | প্রতি কিলোমিটারের ভাড়া |
| `surge_multiplier` | `DECIMAL(3,2)` | সার্জ রেট (ডিফল্ট `1.00`, বৃষ্টিতে `1.50`) |

---

## ৩. PostGIS ম্যাজিক: জিও-স্প্যাশিয়াল কোয়েরি উদাহরণ

### ক. ৫ কিলোমিটারের মধ্যে খোলা রেস্তোরাঁ খোঁজার কোয়েরি:
কাস্টমার যখন অ্যাপে ঢুকবে, তার অবস্থান (`$1, $2`) থেকে ৫ কিমি ব্যাসার্ধের সব রেস্তোরাঁ এক লাইনে বের হবে:

```sql
SELECT id, name, avg_prep_time,
       ST_Distance(location, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography) AS distance_meters
FROM restaurants
WHERE is_active = true 
  AND status = 'APPROVED'
  AND ST_DWithin(location, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography, 5000)
ORDER BY distance_meters ASC;
```

### খ. কাস্টমার কোন ডেলিভারি জোনের ভেতর পড়েছে তা শনাক্তকরণ:
কাস্টমারের দেওয়া পিন পয়েন্ট কোন পলিগনের ভেতর পড়েছে:

```sql
SELECT id, name, base_delivery_fee, surge_multiplier
FROM zones
WHERE ST_Contains(boundary, ST_SetSRID(ST_MakePoint($1, $2), 4326))
LIMIT 1;
```

---

## ৪. Redis ডেটা আর্কিটেকচার ও ডেটা স্ট্রাকচারস

Redis-এ কোন ডেটা কীভাবে থাকবে:

```text
1. রাইডারের লাইভ লোকেশন (প্রতি ৩ সেকেন্ডে আপডেট):
   কমান্ড: GEOADD riders:locations 90.3742 23.7461 "rider_101"
   নিকটস্থ ৩ কিমির রাইডার খোঁজা: GEORADIUS riders:locations 90.3742 23.7461 3 km WITHDIST

2. রেস্তোরাঁর মেনু ক্যাশ (TTL: 1 hour):
   কি (Key): restaurant:1024:menu
   ভ্যালু: JSON ডেটা (Postgres হিট না করেই ১ মিলিসেকেন্ডে মেনু লোড হবে)

3. ওটিপি ও সেশন কন্ট্রোল (TTL: 2 minutes):
   কি: otp:verify:+8801700000000 ➔ ভ্যালু: "582910"
```

---

## ৫. ডেটাবেস ইনডেক্সিং স্ট্র্যাটেজি (১০k+ RPS-এর জন্য)

ডেটাবেস যেন কখনো স্লো না হয়, তার জন্য নিচের কলামগুলোতে ইনডেক্স থাকবে:

* **B-Tree Indexes:**
  - `orders(customer_id, status)` ➔ কাস্টমারের অর্ডার হিস্টোরি পলকে আনার জন্য।
  - `orders(restaurant_id, created_at)` ➔ কিচেন ড্যাশবোর্ডের লাইভ অর্ডারের জন্য।
  - `menu_items(restaurant_id, is_available)` ➔ রেস্তোরাঁর স্টকে থাকা খাবার দ্রুত ফিল্টারের জন্য।
* **GiST Spatial Indexes (অত্যন্ত দ্রুত মানচিত্র কোয়েরি):**
  - `restaurants USING GIST(location)`
  - `addresses USING GIST(location)`
  - `zones USING GIST(boundary)`

---

## ৬. Golang GORM-এ কানেকশন পুলিং টিউনিং

Go ব্যাকএন্ডে ডেটাবেস কানেকশন পুল এভাবে কনফিগার করা হবে যাতে সার্ভারে কোনো ট্রাফিক জ্যাম না হয়:

```go
sqlDB, err := db.DB()
// সর্বোচ্চ খোলা কানেকশন (ট্রাফিকের চাপেও ৫০-১০০ কানেকশন যথেষ্ট)
sqlDB.SetMaxOpenConns(100)
// অলস বসে থাকা কানেকশন
sqlDB.SetMaxIdleConns(25)
// কানেকশন রিফ্রেশ হওয়ার সময়
sqlDB.SetConnMaxLifetime(5 * time.Minute)
```

---
*এই ডকুমেন্টটি প্ল্যাটফর্মের ডেটাবেস স্কিমা, টেবিল স্ট্রাকচার ও কুয়েরি অপ্টিমাইজেশনের একমাত্র প্রাতিষ্ঠানিক ব্লুপ্রিন্ট।*
