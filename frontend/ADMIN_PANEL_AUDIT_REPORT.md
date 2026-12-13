# KAZI SuperApp — Admin Panel Audit Report
**তারিখ:** ২০২৬-১২-১৪  
**অডিটর:** Claude (Code-based audit — login protected তাই code review)

---

## সারসংক্ষেপ

Admin panel-এর ৮০+ page কোড রিভিউ করা হয়েছে। Live site (`kaziai.tech/admin/login`) login-protected থাকায় code-based audit করা হয়েছে। নিচে সব findings তালিকাভুক্ত করা হলো:

---

## CRITICAL (অবশ্যই ঠিক করতে হবে)

### 1. Customers Page — কোনো Pagination নেই
**ফাইল:** `routes/(admin)/admin/customers/+page.svelte`  
**সমস্যা:** সব customer একবারে লোড হচ্ছে (`api.get('/admin/customers')`) — কোনো limit/offset নেই।  
**ঝুঁকি:** ১০,০০০+ customer থাকলে page hang/crash হবে, server-এ memory spike হবে।  
**সমাধান:** Pagination যোগ করতে হবে (limit=20, offset URL-এ sync, StoresPagination component ব্যবহার)।

### 2. Customers Page — সম্পূর্ণ Dark Mode অনুপস্থিত
**ফাইল:** `routes/(admin)/admin/customers/+page.svelte`  
**সমস্যা:** পুরো page-এ ০ টি `dark:` class আছে। সব color hardcoded light-mode:
- `text-slate-900`, `bg-white`, `bg-slate-50`, `border-slate-200` ইত্যাদি (৯+ জায়গায়)  
**ঝুঁকি:** Dark/Obsidian/Glass/Aurora theme-এ page অব্যবহার্য — সাদা background-এ সাদা text।  
**সমাধান:** সব hardcoded light-mode class-এ `dark:` variant যোগ করতে হবে।

---

## HIGH (দ্রুত ঠিক করা উচিত)

### 3. ব্যাপক Hardcoded English Text — ৩০+ Admin Page-এ
**পরিসংখ্যান:**
- 284 টি hardcoded English placeholder (79 টি ফাইলে)
- 95 টি hardcoded English aria-label (50 টি ফাইলে)
- 40+ টি hardcoded empty state / action text

**সবচেয়ে বেশি affected ফাইল:**

| ফাইল | Hardcoded Count |
|------|-----------------|
| `riders/new/+page.svelte` | 19 |
| `catalog/products/_components/AdminProductForm.svelte` | 20 |
| `countries/_components/CountryForm.svelte` | 13 |
| `stores/_components/StoreForm.svelte` | 12 |
| `verticals-tree/+page.svelte` | 8 |
| `settings/courier/+page.svelte` | 11 |
| `blog-posts/_components/BlogPostForm.svelte` | 8 |
| `approvals/+page.svelte` | 5 |

**সবচেয়ে সাধারণ hardcoded শব্দ:**
- `'Save'`, `'Saving...'`, `'Delete'`, `'Deleting...'`, `'Cancel'`
- `'Edit'`, `'Actions'`, `'Search'`, `'Clear search'`
- `'No ... match your search'`, `'No ... yet'`
- Search placeholders: "Search by name, phone, email...", "Search alerts by title...", "Search by action, user..." ইত্যাদি

**ঝুঁকি:** বাংলা (bn) locale switch করলে এই সব text English-ই থাকবে — mixed-language UI।  
**সমাধান:** সব hardcoded text-কে `t('key')` দিয়ে i18n key তে রূপান্তর করতে হবে।

### 4. Customers Page — ভুল i18n Key ব্যবহার
**ফাইল:** `routes/(admin)/admin/customers/+page.svelte:178`  
**সমস্যা:** Empty state-এ `t('admin_no_recent_orders')` ব্যবহার হচ্ছে — এটা orders page-এর key, customers-এর না।  
**সমাধান:** `t('admin_no_customers_found')` বা নতুন key তৈরি করতে হবে।

### 5. Dashboard — Hardcoded Hex Colors (#5B4DFF)
**ফাইল:** `routes/(admin)/admin/+page.svelte`  
**সমস্যা:** `bg-[#5B4DFF]`, `text-[#5B4DFF]`, `border-[#5B4DFF]/30` — 7 জায়গায় hardcoded brand color।  
**ঝুঁকি:** Theme change করলে এই color গুলো change হবে না। Theme-unaware।  
**সমাধান:** CSS variable বা Tailwind theme color (যেমন `bg-primary`) ব্যবহার করতে হবে।

### 6. Dashboard — Status Badge-এ Dark Mode Missing
**ফাইল:** `routes/(admin)/admin/+page.svelte`  
**সমস্যা:** Status badge class-এ `bg-blue-50`, `bg-purple-50` ইত্যাদি light-mode-only color — কোনো `dark:` variant নেই।  
**ঝুঁকি:** Dark mode-এ badge গুলো সাদা/হালকা background-এ invisible হবে।

---

## MEDIUM (যখন সুযোগ পাওয়া যায় ঠিক করা উচিত)

### 7. SvelteKit Navigation Bypass
**ফাইল এবং সমস্যা:**

| ফাইল | Line | সমস্যা |
|------|------|--------|
| `catalog/categories/create/+page.svelte` | 100 | `window.location.search` — SvelteKit `page.url.searchParams` ব্যবহার করা উচিত |
| `+layout.svelte` | 177-204 | `window.location.pathname` ও `window.location.replace()` — auth redirect-এ আংশিক গ্রহণযোগ্য তবে `goto()` ভালো |

**ঝুঁকি:** Full page reload হয়, SvelteKit এর client-side routing এর benefit হারায়।

### 8. Missing `$state()` Reactivity
**ফাইল এবং সমস্যা:**

| ফাইল | Variable | সমস্যা |
|------|----------|--------|
| `+layout.svelte:52` | `roleRefreshTried` | `let roleRefreshTried = false;` — template-এ reactively ব্যবহার হলে `$state()` দরকার |
| `merchant-applications/+page.svelte:28` | `initialFilterApplied` | একই issue |
| `rider-applications/+page.svelte:31` | `initialFilterApplied` | একই issue |
| `settings/payment-methods/+page.svelte:30` | `leaving` | একই issue |

**ঝুঁকি:** Svelte 5 runes mode-এ এই variable গুলো template update trigger করবে না।

### 9. Dispatch Components — Inline Bengali/English Objects
**ফাইল:** `dispatch/_components/CancelConfirmModal.svelte`, `DelayPanel.svelte`  
**সমস্যা:** `{ en: 'No rider available', bn: '' }` — inline language objects ব্যবহার হচ্ছে i18n system-এর বাইরে, আর বাংলা translation খালি।  
**সমাধান:** i18n system-এ key যোগ করে `t()` ব্যবহার করতে হবে।

### 10. Admin Layout — Hardcoded "Access Restricted" Text
**ফাইল:** `+layout.svelte:378`  
**সমস্যা:** "Access Restricted" text hardcoded English — `t()` দিয়ে i18n করা হয়নি।

---

## LOW (ভবিষ্যতে Improve করা যায়)

### 11. Live Map — innerHTML ব্যবহার
**ফাইল:** `fleet/live-map/+page.svelte:589`  
**সমস্যা:** Leaflet popup-এ raw HTML string build হচ্ছে (`routeBtnHtml`). XSS risk কম (admin-only), তবে sanitization ভালো practice।

### 12. Verticals Tree — অতিরিক্ত Hardcoded Text
**ফাইল:** `verticals-tree/+page.svelte`  
**সমস্যা:** `'Saving...'`, `'Save'`, `'Deleting...'`, `'Delete'` — সব hardcoded।  
**সমাধান:** Common action keys (`t('saving')`, `t('deleting')`) তৈরি করে ব্যবহার করা যায়।

### 13. Group Orders — Multiple Hardcoded Strings
**ফাইল:** `group-orders/+page.svelte`  
**সমস্যা:** `'Search'`, `'Actions'`, `'Cancel'`, `'Delete'` — সব hardcoded English।

---

## ভালো যা পাওয়া গেছে (Positive Findings)

1. **Orders page** — proper pagination, URL sync, auto-refresh, bulk selection, presence avatars
2. **Stores page** — well-componentized (StoresHeader, StoresKpiCards, StoresToolbar, StoresTable, StoresPagination)
3. **Riders page** — auto-refresh (15s), GPS age tracking, proper status filters
4. **Settings page** — proper i18n (`t()` ব্যবহার), category tabs, configured status tracking
5. **Dashboard** — DashboardData class, error handling (overviewFailed, partialFailure banners), Promise.allSettled
6. **Admin Layout** — portalTheme integration, RBAC permission check, Caller360 drawer, presence system
7. **Login page** — proper SvelteKit APIs (`goto()`, `page`), error feedback system, role-based redirect
8. **Order detail page** — well-componentized modals, UUID validation
9. **কোনো `console.log` নেই** — clean production code
10. **SearchToolbar** component — reused across 30+ pages (consistent pattern)

---

## Improvement সুপারিশ (নতুন Feature/Enhancement)

### A. Global "Common Actions" i18n Keys তৈরি করা
একবার `t('btn_save')`, `t('btn_delete')`, `t('btn_cancel')`, `t('btn_edit')`, `t('btn_search')`, `t('btn_clear')`, `t('label_actions')`, `t('state_saving')`, `t('state_deleting')`, `t('empty_no_match')` ইত্যাদি key তৈরি করলে 30+ page-এ reuse হবে।

### B. Dark Mode Audit — সব Admin Page
Customers page ছাড়াও অন্য page গুলোতে spot check করে dark mode compliance নিশ্চিত করা উচিত।

### C. Pagination Component Reuse
StoresPagination component যেটা stores page-এ আছে, সেটা customers page সহ অন্যান্য list page-এ reuse করা যায়।

### D. SearchToolbar Placeholder i18n
SearchToolbar-এর placeholder সব জায়গায় hardcoded English — component level-এ default i18n placeholder সেট করা যায়।

---

## Priority Summary

| Priority | Count | Effort |
|----------|-------|--------|
| CRITICAL | 2 | Medium (pagination + dark mode) |
| HIGH | 4 | Large (i18n 284+ strings, colors) |
| MEDIUM | 4 | Small-Medium |
| LOW | 3 | Small |
| **মোট** | **13** | — |
