# 🚀 On-Demand Food, Grocery & Hybrid Courier Super-App

_(Foodpanda, Uber Eats, Rappi, Grab এবং Uber Bonjour-এর অভিজ্ঞতার আলোকে)_

এই রিপোজিটরিতে সম্পূর্ণ প্ল্যাটফর্মের আর্কিটেকচার, ডেটাবেস স্কিমা, ব্যাকএন্ড ইঞ্জিনিয়ারিং, ইউআই/ইউএক্স এবং বিজনেস লজিকের সম্পূর্ণ স্পেসিফিকেশন সংরক্ষিত রয়েছে।

---

## 📚 প্রজেক্ট ডকুমেন্টেশন ইনডেক্স (`docs/` ফোল্ডার)

সকল বিস্তারিত পরিকল্পনা ও টেকনিক্যাল স্পেসিফিকেশন **`docs/`** ফোল্ডারে সুবিন্যস্তভাবে সাজানো রয়েছে:

| বিষয়                                 | ফাইল পাথ                                                                   | বিবরণ                                                                    |
| :----------------------------------- | :------------------------------------------------------------------------- | :----------------------------------------------------------------------- |
| 🌟 **মাস্টার ব্লুপ্রিন্ট (সংবিধান)** | [`docs/MASTER_PROJECT_BLUEPRINT.md`](docs/MASTER_PROJECT_BLUEPRINT.md)     | পুরো প্রজেক্টের অল-ইন-ওয়ান সিঙ্গেল ফাইল মাস্টার গাইড                    |
| 🛠️ **কোর টেকনোলজি ও স্কেলিং**        | [`docs/SYSTEM_ARCHITECTURE_SPEC.md`](docs/SYSTEM_ARCHITECTURE_SPEC.md)     | Go, GORM, Postgres, Redis, কন্টেইনার ও ১০k+ RPS আর্কিটেকচার              |
| ⚙️ **Golang ব্যাকএন্ড ইঞ্জিনিয়ারিং** | [`docs/BACKEND_ARCHITECTURE_SPEC.md`](docs/BACKEND_ARCHITECTURE_SPEC.md)   | Go ব্যাকএন্ডের ৭টি মডিউল, WebSockets Hub, Asynq কিউ ও সিকিউরিটি          |
| 🗄️ **ডেটাবেস আর্কিটেকচার**           | [`docs/DATABASE_ARCHITECTURE_SPEC.md`](docs/DATABASE_ARCHITECTURE_SPEC.md) | PostgreSQL স্কিমা, PostGIS স্প্যাশিয়াল কুয়েরি ও Redis ক্যাশিং           |
| 💳 **পেমেন্ট ও ফাইন্যান্স**          | [`docs/PAYMENT_FINANCE_SPEC.md`](docs/PAYMENT_FINANCE_SPEC.md)             | ওয়ালেট, bKash টোকেনাইজড পেমেন্ট, রাইডার COD লিমিট ও মার্চেন্ট সেটেলমেন্ট |
| 🌐 **পাবলিক ওয়েবসাইট**               | [`docs/PUBLIC_WEBSITE_SPEC.md`](docs/PUBLIC_WEBSITE_SPEC.md)               | কাস্টমার স্টোরফ্রন্ট, অটো GPS, মেনু ফিল্টার ও গ্রুপ অর্ডার               |
| 👤 **কাস্টমার ড্যাশবোর্ড**           | [`docs/CUSTOMER_DASHBOARD_SPEC.md`](docs/CUSTOMER_DASHBOARD_SPEC.md)       | লাইভ ম্যাপ ট্র্যাকিং, ১-ক্লিক রি-অর্ডার, ঠিকানা বুক ও মেম্বারশিপ পোর্টাল |
| 👑 **অ্যাডমিন কন্ট্রোল সেন্টার**     | [`docs/ADMIN_DASHBOARD_SPEC.md`](docs/ADMIN_DASHBOARD_SPEC.md)             | সুপার অ্যাডমিন, লাইভ ফ্লিট ম্যাপ, থার্ড-পার্টি কুরিয়ার হাব ও ফাইন্যান্স  |
| 🍔 **মার্চেন্ট কিচেন ড্যাশবোর্ড**    | [`docs/MERCHANT_DASHBOARD_SPEC.md`](docs/MERCHANT_DASHBOARD_SPEC.md)       | রেস্তোরাঁ কিচেন ডিসপ্লে (KDS), সাউন্ড অ্যালার্ট ও স্টক অন/অফ             |
| 🛵 **রাইডার পার্টনার সিস্টেম**       | [`docs/RIDER_SYSTEM_SPEC.md`](docs/RIDER_SYSTEM_SPEC.md)                   | রাইডার মোবাইল ট্রিপ রাডার, টার্ন-বাই-টার্ন নেভিগেশন ও ওয়ালেট             |

---

## 🎨 ডিজাইন রেফারেন্স

- ইউআই ডিজাইন ও স্ক্রিনশট রেফারেন্স সংরক্ষিত আছে: `style/dashborde/` ডিরেক্টরিতে।

1 docker compose up -d --build backend frontend worker

docker compose down; docker compose build --no-cache; docker compose up -d

docker compose build backend worker frontend; docker compose up -d
