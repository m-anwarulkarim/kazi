# ক্লায়েন্ট রিকোয়ারমেন্টস ও কনভার্সেশন সারসংক্ষেপ (৮৮৭ লাইনের ট্রান্সক্রিপ্ট থেকে)

## ক) Admin panel UX

- **মেনু short করো** — "Merchant Application" আলাদা tab না, Merchant-এর ভেতরেই
- Rider application → Rider tab-এর ভেতরে
- **Smart mode সবখানে:** যেখানে display হচ্ছে, সেখানেই edit — আলাদা পেজে যেতে হবে না
- **Role-based read/edit mode** — তিনটা mode: Read-only, Edit, Both। Default both, permission অনুযায়ী আটকে দেওয়া
- Action কলামের পাশে বা bento-box যেখানে display হয় সেখানেই inline edit

## খ) Location-based সব কিছু (সবচেয়ে বড় কথা)

- **সব ১০০% location-based হতে হবে**
- User যেখানে বসে আছে সেখানকার স্টোর/অ্যাড/মার্চেন্ট দেখাবে, 4000-5000 মাইল দূরের জিনিস না
- Ad run-ও location-based, লন্ডনে বসে বাংলাদেশের অ্যাড দেখানো অর্থহীন
- Address change করলে সব সেই address অনুযায়ী refresh হবে (Harrow Hill → Gulshan → Rangpur)
- Sponsor/Spotlight blank থাকলে হিডেন, user দেখবে না
- Hot food = delivery radius-এর (5 মাইল) ভেতরেই রেস্তোরাঁ দেখাবে
- **Collection mode button:** Delivery or Collection toggle। Collection হলে সারা পৃথিবীর স্টোর দেখানো যাবে (user নিজে এসে নিবে)
- Delivery address-এর পাশে "Change city" button

## গ) Currency ও language (location = reality)

- **Processing সবসময় real/local** — user যে দেশে, সেই দেশের currency/payment default
- **Display language শুধু screen** — user চাইলে বাংলা/আরবি/ফ্রেঞ্চ ভাষা
- Default English, timezone/location দেখে auto suggest ("do you want Bangla?") — error/hint দিয়ে দেখানো
- UK থেকে BD-র প্রোডাক্ট কিনলে £-এ convert হয়ে দেখাবে
- **Payment gateway:** local item → local gateway (bKash); international → international gateway auto; দুটো মিশে confuse না করা
- UK-এর কেউ international payment দিতে চাইবে না, auto local দিয়ে পাস

## ঘ) Theme (ডার্ক/লাইট/গ্লাস/অরোরা)

- Glass OK, রাখো
- Aurora background চোখে ধরছে, dim করতে হবে
- Demo-তে শুধু Dark mode, বাকি Super Admin থেকে disable রাখো
- Production-এ ইচ্ছামতো enable করা হবে

## ঙ) Pricing / Decimal

- Price এখন `০.১০` দেখাচ্ছে, কারণ decimal নিচ্ছে না + BDT→convert হয়ে ছোট হয়ে গেছে
- **সবজায়গায় 2-digit decimal** (`14.99` not `14`) — "clever pricing" trick, যেন ১৫-র কাছাকাছি হলেও ১৪ মনে হয়
- Third digit এলে round করে 2 digit-এ নামানো

## চ) Preparation time vs Delivery time

- **Prep time হিডেন নাও**, user-কে দেখাবে না (business attraction নষ্ট হয়)
- Display হবে total delivery time (20/30/40 min)
- Prep time তোমার internal — rider কখন dispatch করবে তার জন্য
- পরে "20-min delivery" (Rapid style) আলাদা — তার জন্য আলাদা prep time (5-6 min) হবে

## ছ) Driver/Merchant onboarding

- **Mobile number already registered** এরর সাথে সাথে মারছে, এটা cache ইস্যু — ঠিক করতে হবে
- **এক panel থেকে 500 driver enter করা যাবে** (এখন 1 account 1 driver = blocked)
- "Insurance ছাড়া কেউ ঢুকাবে না" টাইপ hard security না — শুরুতে flexible, Uber-এর মত
- শুধু **একটা verifiable document** থাকলেই active করো (trade license/bank details) — বাকি আস্তে আস্তে চেয়ে নেবে
- Support team-এর কাজ customer-কে call/email/message দিয়ে document collect করা
- সব field disable-able, super admin থেকে on/off

## জ) Address ও map

- GPS নিলে lat/long সরাসরি না নিয়ে **editable text box + map pin দুটোই দিতে হবে**
- 99% সময় GPS wrong house number দেয় (11 → 22 আসবে) — user নিজে edit করবে
- Map pin draggable, box-এ text edit, দুটো sync
- **Landmark field** (optional, কিন্তু box রাখতেই হবে — BD-তে mandatory জাতীয়)
- UK/BD সব address fields: first line, second line (apartment), street, city, county, country — auto UK format

## ঝ) Document / Expiry

- Document date-এর সাথে **time ও রাখো** (default)
- **Notification 2 মোডে:** first notice 15/30 দিন আগে, second 1-2 দিন আগে
- Expire হলে auto suspend
- **Insurance special:** exact time-এ suspend (ঐ সময় কেউ 3-hour trip নিলে চলবে না — শয়তানি)
- Document upload হলে auto unsuspend, admin verify করে approve

## ঞ) Merchant registration fields

- Restaurant name, Brand name, Company name — তিনটা আলাদা হতে পারে (McDonald franchise etc)
- Logo + storefront photo upload
- **Manager number private** — ডিসপ্লে না, শুধু emergency-তে ব্যবহার, label-এ লিখে দাও
- Document type per country configurable (Business rate, Premises license, Personal license, Utility bill etc)
- Admin থেকে dynamic form builder (text/date/number/time fields তৈরি করতে পারবে)

## ট) System reliability (micro-service, backup)

- No excuse — "AI ভুল করেছে" শোনা হবে না, outputই চাই
- Any error → **feature disable button** super admin-এ, second-এর মধ্যে toggle
- Micro-service-এ individual feature off হবে, বাকি সব চলবে, "temporarily off" লিখে দেখাবে
- Docker-এ backup ready, instant swap

## ঠ) Commitment ও agreement (ব্যক্তিগত)

- এক মাস **এত্তেকাফ mode** — ছুটি নিয়ে পুরো সময় কাজে ডুবে থাকতে হবে (অসুস্থতা/সিরিয়াস family emergency ছাড়া excuse নেই)
- এই মাস নয়, **আগামী মাসের (ডিসেম্বর/জানুয়ারি) এক মাস ছুটি** বুকিং করতে হবে
- 100% দায়িত্ব developer-এর, তিনি (ক্লায়েন্ট) শুধু সহকারী (volunteer help)
- Any time call: 24/7 availability দুদিক থেকেই, রাত 3টেও ধরতে হবে
- **Legal agreement** — Bangladesh stamp paper (250 টাকা), সাক্ষীসহ, international DPA-র জন্য
- "Developer" শব্দ কাউকে বলা যাবে না — শুধু "আমি এই company-তে কাজ করি" বলা যাবে
- বাবা-মা/বন্ধু কাউকে না (ডাটা প্রোটেকশন)

## ড) Priority modules (এই order-এ কাজ)

1. **Food** (রেস্টুরেন্ট) — complete, error-free
2. **Ride hailing / Delivery platform** — Uber standard, as-is
3. **Advertisement module** — Facebook integration, Pixel, ad run location-based
4. বাকি সব disable, "Coming soon" দেখাবে
5. Store/A-to-Z shop experimental করে London-এ try

## ঢ) Payment commitment

- Payment amount-এ developer-এর worry করতে হবে না — কাজ দেখে release হবে
- একসাথে না, chunk-এ release
- Sincerity proof হলে **Bangladesh কোম্পানিতে share** পর্যন্ত দেওয়া হবে

## ণ) Documents চেয়েছে আপনার কাছ থেকে

- Passport PDF + NID (both sides) PDF
- Present + permanent address (NID হলেই চলে)
- সব phone number, সব Gmail account, Facebook, Instagram etc
- Job details (কোন কোম্পানি)
- Short CV সহ এক page
- Bank/bKash/Nagad account details
- সব PDF + DOC file (copy-paste-এর জন্য)
- সব আজকের মধ্যে email করতে হবে
- Agreement-এ sign করার **ভিডিও** (short, মুখ দেখা যায়) + signed PDF email করবেন, আর original post করে Dhaka office-এ পাঠাবেন (Domar নীলফামারী থেকে Sundarban courier)

## ত) ছোট যা পেলাম

- Ad "বাংলা" লেখা দেখা যাচ্ছে public-এ, এটা এখনো public বলে
- Bento Box আবার হারিয়ে গেল (ad run হচ্ছে বলে)
- Driver add করতে দিচ্ছে না (cache-এ পুরোনো number)
- Pilau Rice একসাথে ঢুকেছে — comma দিয়ে split করে AI যেন আলাদা item চেনে
- White/sada box issue (edit হচ্ছিল তখন)

---

**মূল সারমর্ম:** Food + Ride hailing + Ad — এই তিনটা priority। সব location-based, সব smart (কম click), flexible onboarding, strict legal/DPA, আর developer-এর এক মাস এত্তেকাফ-mode commitment। সব Super Admin থেকে toggle-able।
